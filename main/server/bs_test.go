package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// mockAgent 模拟一台网关的 bs_network agent；count/anomaly 数据由参数决定。
func mockAgent(t *testing.T, count int, items string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/monitor_agent/v1/gnb/count", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"code":"200","message":"success","timeStamp":"2026-12-14 17:00:00","data":{"count":%d}}`, count)
	})
	mux.HandleFunc("/monitor_agent/v1/gnb/anomaly", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"code":"200","message":"success","timeStamp":"2026-12-14 17:00:00","data":{"date":"2026-12-13","total":3,"page":1,"page_size":1000,"total_pages":1,"list":%s}}`, items)
	})
	return httptest.NewServer(mux)
}

func postJSON(t *testing.T, engine http.Handler, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(rec, req)
	return rec
}

func TestBsCountMultiIP(t *testing.T) {
	a1 := mockAgent(t, 3, `[]`)
	defer a1.Close()
	a2 := mockAgent(t, 5, `[]`)
	defer a2.Close()
	engine := NewEngine("http://127.0.0.1:20000", "dev")

	body := fmt.Sprintf(`{"ips":[%q,%q,"127.0.0.1:1"]}`, a1.URL, a2.URL)
	rec := postJSON(t, engine, "/api/bs/count", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Data struct {
			Total int `json:"total"`
			List  []struct {
				IP    string `json:"ip"`
				Count int    `json:"count"`
			} `json:"list"`
			Errors []map[string]string `json:"errors"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Data.Total != 8 || len(resp.Data.List) != 2 || len(resp.Data.Errors) != 1 {
		t.Fatalf("unexpected resp: %+v", resp.Data)
	}
}

func TestBsAnomalyMultiIPPagination(t *testing.T) {
	a1 := mockAgent(t, 0, `[{"station_id":1,"ip":"10.0.0.1","score":100.0,"date":"2026-12-13"},{"station_id":2,"ip":"10.0.0.2","score":40.0,"date":"2026-12-13"}]`)
	defer a1.Close()
	a2 := mockAgent(t, 0, `[{"station_id":3,"ip":"10.0.1.1","score":80.0,"date":"2026-12-13"}]`)
	defer a2.Close()
	engine := NewEngine("http://127.0.0.1:20000", "dev")

	// 合并后按分数降序 100/80/40，每页 2 条：第1页 100,80；第2页 40
	for page, want := range map[int][]int{1: {1, 3}, 2: {2}} {
		body := fmt.Sprintf(`{"ips":[%q,%q],"page":%d,"page_size":2}`, a1.URL, a2.URL, page)
		rec := postJSON(t, engine, "/api/bs/anomaly", body)
		if rec.Code != http.StatusOK {
			t.Fatalf("page %d status = %d, body = %s", page, rec.Code, rec.Body.String())
		}
		var resp struct {
			Data struct {
				Total      int `json:"total"`
				TotalPages int `json:"total_pages"`
				List       []struct {
					StationID int    `json:"station_id"`
					GatewayIP string `json:"gateway_ip"`
				} `json:"list"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if resp.Data.Total != 3 || resp.Data.TotalPages != 2 || len(resp.Data.List) != len(want) {
			t.Fatalf("page %d unexpected: %+v", page, resp.Data)
		}
		for i, id := range want {
			if resp.Data.List[i].StationID != id || resp.Data.List[i].GatewayIP == "" {
				t.Fatalf("page %d item %d unexpected: %+v", page, i, resp.Data.List[i])
			}
		}
	}
}

func TestBsCountDefaultAgentGET(t *testing.T) {
	agent := mockAgent(t, 7, `[]`)
	defer agent.Close()
	engine := NewEngine(agent.URL, "dev")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/bs/count", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Data struct {
			Total int `json:"total"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Data.Total != 7 {
		t.Fatalf("total = %d, want 7", resp.Data.Total)
	}
}

func TestBsAllAgentsDown(t *testing.T) {
	engine := NewEngine("http://127.0.0.1:20000", "dev")
	rec := postJSON(t, engine, "/api/bs/count", `{"ips":["127.0.0.1:1"]}`)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502, body = %s", rec.Code, rec.Body.String())
	}
}
