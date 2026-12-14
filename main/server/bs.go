package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// bsAgentClient 转发网页查询到 bs_network agent 时共用，带超时，
// 避免 agent 无响应时网页请求一直挂着。
var bsAgentClient = &http.Client{Timeout: 10 * time.Second}

// agentResponse 是 bs_network agent 的统一响应信封
// （code/message/timeStamp/data），与 agent 侧 GnbResponse 一致。
type agentResponse struct {
	Code      string          `json:"code"`
	Message   string          `json:"message"`
	TimeStamp string          `json:"timeStamp"`
	Data      json.RawMessage `json:"data"`
}

// bsQueryRequest 是网页下发的查询请求：ips 为要查的网关 IP 数组
// （一个或多个），page/page_size 仅 anomaly 查询用。
type bsQueryRequest struct {
	IPs      []string `json:"ips"`
	Page     int      `json:"page"`
	PageSize int      `json:"page_size"`
}

// agentBaseURL 把网页下发的网关 IP 拼成 agent 地址：
// 裸 IP 用配置 bsAgentURL 的 scheme 与端口（默认 http://<ip>:20000）；
// 已带 scheme 的原样用。ips 为空时用配置的默认 agent 地址。
func agentBaseURL(defaultURL, ip string) string {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return defaultURL
	}
	if strings.Contains(ip, "://") {
		return strings.TrimRight(ip, "/")
	}
	scheme, port := "http", "20000"
	if u, err := url.Parse(defaultURL); err == nil {
		if u.Scheme != "" {
			scheme = u.Scheme
		}
		if u.Port() != "" {
			port = u.Port()
		}
	}
	if strings.Contains(ip, ":") { // 已带端口
		return scheme + "://" + ip
	}
	return fmt.Sprintf("%s://%s:%s", scheme, ip, port)
}

// queryAgent 查单个 agent 的 path，返回其 data 部分。
func queryAgent(baseURL, path string) (json.RawMessage, error) {
	resp, err := bsAgentClient.Get(baseURL + path)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("agent status %d: %s", resp.StatusCode, string(body))
	}
	var agent agentResponse
	if err := json.Unmarshal(body, &agent); err != nil {
		return nil, err
	}
	return agent.Data, nil
}

// queryAgents 并发查多个网关的 agent，返回每个 IP 的结果与错误。
func queryAgents(defaultURL string, ips []string, path string) ([]json.RawMessage, []map[string]string) {
	if len(ips) == 0 {
		ips = []string{""} // 用默认 agent
	}
	results := make([]json.RawMessage, len(ips))
	errs := make([]error, len(ips))
	var wg sync.WaitGroup
	for i, ip := range ips {
		wg.Add(1)
		go func(i int, ip string) {
			defer wg.Done()
			results[i], errs[i] = queryAgent(agentBaseURL(defaultURL, ip), path)
		}(i, ip)
	}
	wg.Wait()
	var failures []map[string]string
	for i, err := range errs {
		if err != nil {
			failures = append(failures, map[string]string{
				"ip":    ips[i],
				"error": err.Error(),
			})
		}
	}
	return results, failures
}

func bindQuery(c *gin.Context) bsQueryRequest {
	var req bsQueryRequest
	// GET 无 body 时忽略绑定错误，按默认 agent 查
	_ = c.ShouldBindJSON(&req)
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 10
	}
	return req
}

func replyOK(c *gin.Context, data gin.H) {
	c.JSON(http.StatusOK, gin.H{
		"code":      "200",
		"message":   "success",
		"timeStamp": time.Now().Format("2006-01-02 15:04:05"),
		"data":      data,
	})
}

func replyAllFailed(c *gin.Context, failures []map[string]string) {
	c.JSON(http.StatusBadGateway, gin.H{
		"code":    "502",
		"message": "all bs agents unreachable",
		"data":    gin.H{"errors": failures},
	})
}

// bsCountHandler 查一个或多个网关的基站总数：
// POST /api/bs/count {"ips":["10.0.0.1","10.0.0.2"]}
// 返回 data: {total, list:[{ip,count}], errors:[{ip,error}]}
func bsCountHandler(defaultURL string) gin.HandlerFunc {
	log := logrus.WithField("module", "server")
	return func(c *gin.Context) {
		req := bindQuery(c)
		results, failures := queryAgents(defaultURL, req.IPs, "/monitor_agent/v1/gnb/count")
		ips := req.IPs
		if len(ips) == 0 {
			ips = []string{""}
		}
		total := 0
		list := []gin.H{}
		for i, raw := range results {
			if raw == nil {
				continue
			}
			var d struct {
				Count int `json:"count"`
			}
			if err := json.Unmarshal(raw, &d); err != nil {
				log.WithError(err).Error("parse bs count failed")
				failures = append(failures, map[string]string{"ip": ips[i], "error": err.Error()})
				continue
			}
			total += d.Count
			list = append(list, gin.H{"ip": ips[i], "count": d.Count})
		}
		if len(list) == 0 {
			replyAllFailed(c, failures)
			return
		}
		replyOK(c, gin.H{"total": total, "list": list, "errors": failures})
	}
}

type anomalyItem struct {
	StationID int     `json:"station_id"`
	IP        string  `json:"ip"`
	Score     float64 `json:"score"`
	Date      string  `json:"date"`
	GatewayIP string  `json:"gateway_ip"`
}

// bsAnomalyHandler 查一个或多个网关的最新异常分数，支持分页：
// POST /api/bs/anomaly {"ips":[...],"page":1,"page_size":10}
// 各 agent 全量拉回后合并、按分数降序，再统一分页；
// 返回 data: {date,total,page,page_size,total_pages,list,errors}
func bsAnomalyHandler(defaultURL string) gin.HandlerFunc {
	log := logrus.WithField("module", "server")
	return func(c *gin.Context) {
		req := bindQuery(c)
		// agent 侧也支持分页；多网关合并分页需全量，单页拉满 1000
		results, failures := queryAgents(defaultURL, req.IPs,
			"/monitor_agent/v1/gnb/anomaly?page=1&page_size=1000")
		ips := req.IPs
		if len(ips) == 0 {
			ips = []string{""}
		}
		var items []anomalyItem
		latestDate := ""
		okCount := 0
		for i, raw := range results {
			if raw == nil {
				continue
			}
			var d struct {
				Date string        `json:"date"`
				List []anomalyItem `json:"list"`
			}
			if err := json.Unmarshal(raw, &d); err != nil {
				log.WithError(err).Error("parse bs anomaly failed")
				failures = append(failures, map[string]string{"ip": ips[i], "error": err.Error()})
				continue
			}
			okCount++
			if d.Date > latestDate {
				latestDate = d.Date
			}
			for _, item := range d.List {
				item.GatewayIP = ips[i]
				items = append(items, item)
			}
		}
		if okCount == 0 {
			replyAllFailed(c, failures)
			return
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Score > items[j].Score })
		total := len(items)
		start := (req.Page - 1) * req.PageSize
		if start > total {
			start = total
		}
		end := start + req.PageSize
		if end > total {
			end = total
		}
		pageItems := items[start:end]
		if pageItems == nil {
			pageItems = []anomalyItem{}
		}
		totalPages := 0
		if total > 0 {
			totalPages = (total + req.PageSize - 1) / req.PageSize
		}
		replyOK(c, gin.H{
			"date":        latestDate,
			"total":       total,
			"page":        req.Page,
			"page_size":   req.PageSize,
			"total_pages": totalPages,
			"list":        pageItems,
			"errors":      failures,
		})
	}
}
