package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVersion(t *testing.T) {
	engine := NewEngine("", "v1.2.3")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/version", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != `{"version":"v1.2.3"}` {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}
