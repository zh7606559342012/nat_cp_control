package server

import (
	"encoding/json"
	"io"
	"net/http"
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

// forwardBsQuery 把网页查询转发到 bs_network agent 的 path，
// 原样返回 agent 的 data；agent 不通或返回异常时回 502。
func forwardBsQuery(agentURL, path string) gin.HandlerFunc {
	log := logrus.WithField("module", "server")
	return func(c *gin.Context) {
		resp, err := bsAgentClient.Get(agentURL + path)
		if err != nil {
			log.WithError(err).WithField("path", path).Error("query bs agent failed")
			c.JSON(http.StatusBadGateway, gin.H{
				"code":    "502",
				"message": "bs agent unreachable: " + err.Error(),
			})
			return
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.WithError(err).WithField("path", path).Error("read bs agent response failed")
			c.JSON(http.StatusBadGateway, gin.H{
				"code":    "502",
				"message": "read bs agent response failed: " + err.Error(),
			})
			return
		}
		if resp.StatusCode != http.StatusOK {
			log.WithFields(logrus.Fields{
				"path":   path,
				"status": resp.StatusCode,
				"body":   string(body),
			}).Error("bs agent returned error")
			c.JSON(http.StatusBadGateway, gin.H{
				"code":    "502",
				"message": "bs agent error: " + string(body),
			})
			return
		}
		var agent agentResponse
		if err := json.Unmarshal(body, &agent); err != nil {
			log.WithError(err).WithField("path", path).Error("parse bs agent response failed")
			c.JSON(http.StatusBadGateway, gin.H{
				"code":    "502",
				"message": "parse bs agent response failed: " + err.Error(),
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"code":      agent.Code,
			"message":   agent.Message,
			"timeStamp": agent.TimeStamp,
			"data":      agent.Data,
		})
	}
}
