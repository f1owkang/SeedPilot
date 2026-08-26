package web_test

import (
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/seedpilot/seedpilot/internal/web"
)

func (f *fakeBackend) CurrentConfig() web.ConfigView { return f.view }

func (f *fakeBackend) ApplySettings(s web.SettingsPayload) error {
	f.settings = append(f.settings, s)
	return f.settingsErr
}

func TestConfigRouteRequiresAuth(t *testing.T) {
	h := testServer(&fakeBackend{})
	res, _ := get(t, h, "/api/config", "")
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", res.StatusCode)
	}
}

func TestConfigRouteReturnsCurrentValues(t *testing.T) {
	view := web.ConfigView{
		IntervalMinutes: 90,
		DataRoot:        "/data",
		NetworkEnabled:  true,
		Bootstrap:       []string{"/ip4/1.2.3.4/tcp/1/p2p/Qm"},
	}
	h := testServer(&fakeBackend{view: view})
	res, body := get(t, h, "/api/config", testToken)
	if res.StatusCode != 200 {
		t.Fatalf("status=%d", res.StatusCode)
	}
	if body["interval_minutes"].(float64) != 90 || body["data_root"] != "/data" || body["network_enabled"] != true {
		t.Fatalf("body=%v", body)
	}
	bs := body["bootstrap"].([]any)
	if len(bs) != 1 || bs[0] != "/ip4/1.2.3.4/tcp/1/p2p/Qm" {
		t.Fatalf("bootstrap=%v", bs)
	}
}

func TestSettingsRouteRequiresAuth(t *testing.T) {
	h := testServer(&fakeBackend{})
	res, _ := postJSON(t, h, "/api/settings", "", "{}")
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", res.StatusCode)
	}
}

func TestSettingsRouteApplies(t *testing.T) {
	b := &fakeBackend{}
	h := testServer(b)
	off := false
	want := web.SettingsPayload{IntervalMinutes: 45, DataRoot: "/data", NetworkEnabled: &off}
	body := `{"interval_minutes":45,"data_root":"/data","network_enabled":false}`
	res, out := postJSON(t, h, "/api/settings", testToken, body)
	if res.StatusCode != 200 || out["ok"] != true {
		t.Fatalf("status=%d body=%v", res.StatusCode, out)
	}
	if len(b.settings) != 1 || !reflect.DeepEqual(b.settings[0], want) {
		t.Fatalf("applied=%+v want=%+v", b.settings, want)
	}
}

func TestSettingsRouteNilNetworkKeptNil(t *testing.T) {
	b := &fakeBackend{}
	h := testServer(b)
	res, _ := postJSON(t, h, "/api/settings", testToken, `{"interval_minutes":10,"data_root":"/x"}`)
	if res.StatusCode != 200 {
		t.Fatalf("status=%d", res.StatusCode)
	}
	if len(b.settings) != 1 || b.settings[0].NetworkEnabled != nil {
		t.Fatalf("applied=%+v", b.settings)
	}
}

func TestSettingsRouteReportsError(t *testing.T) {
	b := &fakeBackend{settingsErr: errors.New("settings invalid")}
	h := testServer(b)
	res, out := postJSON(t, h, "/api/settings", testToken, `{"interval_minutes":0}`)
	if res.StatusCode != http.StatusBadRequest || out["error"] != "settings invalid" {
		t.Fatalf("status=%d body=%v", res.StatusCode, out)
	}
}

func TestSettingsRouteRejectsMalformedBody(t *testing.T) {
	h := testServer(&fakeBackend{})
	res, out := postJSON(t, h, "/api/settings", testToken, "{not json")
	if res.StatusCode != http.StatusBadRequest || out["error"] == "" {
		t.Fatalf("status=%d body=%v", res.StatusCode, out)
	}
}
