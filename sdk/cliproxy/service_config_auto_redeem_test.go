package cliproxy

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	coreauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
)

type autoRedeemTransport func(*http.Request) (*http.Response, error)

func (f autoRedeemTransport) RoundTripperFor(*coreauth.Auth) http.RoundTripper  { return f }
func (f autoRedeemTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestConfigReloadTurnsOnAutoRedeem(t *testing.T) {
	var statusReads, redeems atomic.Int32
	endsAt := time.Now().Add(20 * time.Minute).UTC().Format(time.RFC3339)
	transport := autoRedeemTransport(func(r *http.Request) (*http.Response, error) {
		body := `{"organization":{"uuid":"0a1b2c3d-0000-4000-8000-00000000abcd","organization_type":"claude_max","subscription_status":"active"}}`
		switch {
		case r.Method == http.MethodPost:
			redeems.Add(1)
			body = `{"result":"reset"}`
		case r.URL.Path == "/api/oauth/usage":
			statusReads.Add(1)
			body = fmt.Sprintf(`{"cedar_ember":{"eligible":true,"at_limit":true,"grants":[{"id":"banked","resets_total":1,"resets_left":1,"usable_now":true,"clears":["seven_day"],"ends_at":%q}]}}`, endsAt)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	manager := coreauth.NewManager(nil, nil, nil)
	manager.SetRoundTripperProvider(transport)
	service := &Service{coreManager: manager}
	apply := func(settings config.UseOrLoseConfig) {
		t.Helper()
		if !service.applyManagerConfig(context.Background(), configCommit{cfg: &config.Config{Routing: config.RoutingConfig{Strategy: "use-or-lose", UseOrLose: settings}}}) {
			t.Fatal("applyManagerConfig failed")
		}
	}
	apply(config.UseOrLoseConfig{})
	if _, err := manager.Register(context.Background(), &coreauth.Auth{ID: "claude", Provider: "claude", Status: coreauth.StatusActive, Metadata: map[string]any{"access_token": "tok"}}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	manager.StartSubscriptionSampler(ctx)
	waitUntil := func(what string, counter *atomic.Int32) {
		t.Helper()
		for deadline := time.Now().Add(10 * time.Second); counter.Load() == 0; time.Sleep(5 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", what)
			}
		}
	}
	waitUntil("the first status read", &statusReads)
	time.Sleep(50 * time.Millisecond)
	if count := redeems.Load(); count != 0 {
		t.Fatalf("%d redeems while the setting is unset", count)
	}
	on := true
	apply(config.UseOrLoseConfig{AutoRedeemExpiringResets: &on})
	waitUntil("the redeem after the reload", &redeems)
	time.Sleep(50 * time.Millisecond)
	if count := redeems.Load(); count != 1 {
		t.Fatalf("%d redeems; want one", count)
	}
}
