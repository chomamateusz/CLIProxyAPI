package management

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
)

func TestConfigV8AutoRedeemSettingsRoundTrip(t *testing.T) {
	gin.SetMode(gin.TestMode)
	enabled := func(c config.UseOrLoseConfig) any { return c.EffectiveAutoRedeemExpiringResets() }
	minutes := func(c config.UseOrLoseConfig) any { return c.EffectiveAutoRedeemBeforeExpiryMinutes() }
	usage := func(c config.UseOrLoseConfig) any { return c.EffectiveAutoRedeemMinUsagePct() }
	type put struct {
		body string
		want any
	}
	for _, tc := range []struct {
		setting   string
		effective func(config.UseOrLoseConfig) any
		initial   any
		puts      []put
		invalid   string
	}{
		{"auto-redeem-expiring-resets", enabled, false, []put{{"true", true}, {"false", false}}, `"sometimes"`},
		{"auto-redeem-before-expiry-minutes", minutes, 30, []put{{"45", 45}, {"5", 5}}, `"soon"`},
		{"auto-redeem-min-usage-pct", usage, 50.0, []put{{"72.5", 72.5}, {"0", 0.0}}, `"most"`},
	} {
		t.Run(tc.setting, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, []byte("config-version: 8\nrouting:\n  strategy: use-or-lose\n  use-or-lose:\n    short-window-cap-pct: 90\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, err := config.LoadConfig(path)
			if err != nil {
				t.Fatal(err)
			}
			if got := tc.effective(cfg.Routing.UseOrLose); got != tc.initial {
				t.Fatalf("default = %v; want %v", got, tc.initial)
			}
			h := &Handler{cfg: cfg, configFilePath: path}
			router := gin.New()
			router.GET("/v8/management/config/*path", h.ConfigV8)
			router.PUT("/v8/management/config/*path", h.ConfigV8)
			request := func(method, body string) *httptest.ResponseRecorder {
				recorder := httptest.NewRecorder()
				router.ServeHTTP(recorder, httptest.NewRequest(method, "/v8/management/config/routing/use-or-lose/"+tc.setting, strings.NewReader(body)))
				return recorder
			}
			if recorder := request(http.MethodGet, ""); recorder.Code != http.StatusNotFound {
				t.Fatalf("unset GET status=%d body=%s; want 404 meaning the default", recorder.Code, recorder.Body.String())
			}
			for _, put := range tc.puts {
				if recorder := request(http.MethodPut, put.body); recorder.Code != http.StatusOK {
					t.Fatalf("PUT %s status=%d body=%s", put.body, recorder.Code, recorder.Body.String())
				}
				if recorder := request(http.MethodGet, ""); recorder.Code != http.StatusOK || strings.TrimSpace(recorder.Body.String()) != put.body {
					t.Fatalf("GET after PUT %s: status=%d body=%s", put.body, recorder.Code, recorder.Body.String())
				}
				reloaded, errLoad := config.LoadConfig(path)
				if errLoad != nil {
					t.Fatal(errLoad)
				}
				if saved, runtime := tc.effective(reloaded.Routing.UseOrLose), tc.effective(h.cfg.Routing.UseOrLose); saved != put.want || runtime != put.want {
					t.Fatalf("saved = %v, runtime = %v; want %v", saved, runtime, put.want)
				}
				if other := reloaded.Routing.UseOrLose; other.ShortWindowCapPct != 90 || !other.EffectiveDrainEndingResets() || !other.EffectiveDrainEndingCredentials() {
					t.Fatalf("other use-or-lose settings changed: %+v", other)
				}
			}
			if recorder := request(http.MethodPut, tc.invalid); recorder.Code == http.StatusOK {
				t.Fatalf("invalid value accepted: body=%s", recorder.Body.String())
			}
		})
	}
}
