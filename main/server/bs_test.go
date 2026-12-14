package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func mockAgent(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/monitor_agent/v1/gnb/count", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":"200","message":"success","timeStamp":"2026-12-14 16:00:00","data":{"count":3}}`))
	})
	mux.HandleFunc("/monitor_agent/v1/gnb/anomaly", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":"200","message":"success","timeStamp":"2026-12-14 16:00:00","data":{"date":"2026-12-13","total":1,"list":[{"station_id":25040300,"ip":"10.0.0.1","score":100.0,"date":"2026-12-13"}]}}`))
	})
	return httptest.NewServer(mux)
}

func TestForwardBsCount(t *testing.T) {
	agent := mockAgent(t)
	defer agent.Close()
	engine := NewEngine(agent.URL)

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/bs/count", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Code string `json:"code"`
		Data struct {
			Count int `json:"count"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Code != "200" || resp.Data.Count != 3 {
		t.Fatalf("unexpected resp: %+v", resp)
	}
}

func TestForwardBsAnomaly(t *testing.T) {
	agent := mockAgent(t)
	defer agent.Close()
	engine := NewEngine(agent.URL)

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/bs/anomaly", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Data struct {
			Total int `json:"total"`
			List  []struct {
				StationID int     `json:"station_id"`
				IP        string  `json:"ip"`
				Score     float64 `json:"score"`
				Date      string  `json:"date"`
			} `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Data.Total != 1 || len(resp.Data.List) != 1 ||
		resp.Data.List[0].StationID != 25040300 || resp.Data.List[0].IP != "10.0.0.1" ||
		resp.Data.List[0].Score != 100.0 || resp.Data.List[0].Date != "2026-12-13" {
		t.Fatalf("unexpected resp: %+v", resp)
	}
}

func TestForwardBsAgentDown(t *testing.T) {
	engine := NewEngine("http://127.0.0.1:1")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/bs/count", nil))
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502, body = %s", rec.Code, rec.Body.String())
	}
}
