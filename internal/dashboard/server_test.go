package dashboard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStateAndSelect(t *testing.T) {
	h := NewServer(NewMockWanSelector(WanISPA, ""), "")

	req := httptest.NewRequest(http.MethodGet, "/api/state", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("state status = %d", rec.Code)
	}

	var before DashboardState
	if err := json.NewDecoder(rec.Body).Decode(&before); err != nil {
		t.Fatal(err)
	}
	if before.ActiveWAN != WanISPA {
		t.Fatalf("active WAN = %q", before.ActiveWAN)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/select/isp-b", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("select status = %d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/state", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var after DashboardState
	if err := json.NewDecoder(rec.Body).Decode(&after); err != nil {
		t.Fatal(err)
	}
	if after.ActiveWAN != WanISPB {
		t.Fatalf("active WAN after selection = %q", after.ActiveWAN)
	}
}

func TestRejectsArbitraryTarget(t *testing.T) {
	h := NewServer(NewMockWanSelector(WanISPA, ""), "")
	req := httptest.NewRequest(http.MethodPost, "/api/select/system-reset", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
