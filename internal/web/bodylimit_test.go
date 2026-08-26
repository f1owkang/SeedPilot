package web_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutesRejectOversizedBody(t *testing.T) {
	h := testServer(&fakeBackend{})
	big := `{"data_root":"` + strings.Repeat("a", 1<<20+64) + `"}`
	req, _ := http.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(big))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-SeedPilot-Token", testToken)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	var out map[string]any
	_ = json.NewDecoder(w.Result().Body).Decode(&out)
	if w.Code != http.StatusBadRequest || out["error"] == "" {
		t.Fatalf("code=%d body=%v", w.Code, out)
	}
}
