package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	internalconfig "github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/constant"
	log "github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"
)

const (
	redeemTestOrganization = "0a1b2c3d-0000-4000-8000-00000000abcd"
	redeemProfileBody      = `{"account":{"has_claude_max":true},"organization":{"uuid":"0A1B2C3D-0000-4000-8000-00000000ABCD","organization_type":"claude_max","subscription_status":"active","subscription_created_at":"2026-10-07T21:09:56Z"}}`
)

type redeemCall struct {
	url       string
	program   string
	grantID   string
	requestID string
}

type redeemUpstream struct {
	*subscriptionUpstream
	t       *testing.T
	mu      sync.Mutex
	answers []func() (*http.Response, error)
	calls   []redeemCall
}

func redeemAnswer(status int, body string) func() (*http.Response, error) {
	return func() (*http.Response, error) {
		response := samplerResponse(body)
		response.StatusCode = status
		return response, nil
	}
}

func redeemTransportError() (*http.Response, error) {
	return nil, errors.New("connection reset")
}

func newRedeemUpstream(t *testing.T, answers ...func() (*http.Response, error)) *redeemUpstream {
	u := &redeemUpstream{subscriptionUpstream: newSubscriptionUpstream(), t: t, answers: answers}
	u.subscriptionUpstream.redeem = u.serve
	u.set("tok-claude", redeemProfileBody, http.StatusOK)
	return u
}

func (u *redeemUpstream) serve(r *http.Request) (*http.Response, error) {
	raw, _ := io.ReadAll(r.Body)
	var body map[string]string
	if err := json.Unmarshal(raw, &body); err != nil || len(body) != 3 {
		u.t.Errorf("redeem body = %s, %v", raw, err)
	}
	for header, want := range map[string]string{
		"Authorization":  "Bearer tok-claude",
		"Content-Type":   "application/json",
		"User-Agent":     constant.ClaudeUserAgent,
		"Anthropic-Beta": "oauth-2025-04-20",
	} {
		if got := r.Header.Get(header); got != want {
			u.t.Errorf("redeem header %s = %q; want %q", header, got, want)
		}
	}
	if deadline, ok := r.Context().Deadline(); !ok || time.Until(deadline) > 25*time.Second {
		u.t.Errorf("redeem deadline = %s, %t; want at most 25s", deadline, ok)
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.calls = append(u.calls, redeemCall{r.URL.String(), body["program"], body["grant_id"], body["request_id"]})
	if len(u.calls) > len(u.answers) {
		u.t.Errorf("unexpected redeem number %d", len(u.calls))
		return redeemTransportError()
	}
	return u.answers[len(u.calls)-1]()
}

func (u *redeemUpstream) seen() []redeemCall {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]redeemCall(nil), u.calls...)
}

func redeemGrant(overrides map[string]any) map[string]any {
	grant := map[string]any{
		"id": "banked", "resets_total": 2, "resets_left": 1, "clears": []string{"five_hour", "seven_day"},
		"usable_now": true, "ends_at": at(time.Now().Add(20 * time.Minute)), "percent_used": map[string]any{"seven_day": 80},
	}
	maps.Copy(grant, overrides)
	return grant
}

func redeemStatus(overrides map[string]any, grants ...map[string]any) string {
	block := map[string]any{"eligible": true, "at_limit": true, "grants": grants}
	maps.Copy(block, overrides)
	raw, _ := json.Marshal(map[string]any{"cedar_ember": block})
	return string(raw)
}

func redeemConfig(enabled bool, minutes int, minUsage *float64) *internalconfig.Config {
	return &internalconfig.Config{Routing: internalconfig.RoutingConfig{UseOrLose: internalconfig.UseOrLoseConfig{
		AutoRedeemExpiringResets: &enabled, AutoRedeemBeforeExpiryMinutes: minutes, AutoRedeemMinUsagePct: minUsage,
	}}}
}

func redeemManager(t *testing.T, upstream *redeemUpstream, status string, auth *Auth) *Manager {
	t.Helper()
	upstream.setGrants("tok-claude", status, http.StatusOK)
	m := NewManager(nil, nil, nil)
	m.SetConfig(redeemConfig(true, 0, nil))
	m.SetRoundTripperProvider(upstream.transport())
	if auth == nil {
		auth = subscriptionAuth("claude", "claude", nil)
	}
	registerAuths(t, m, auth)
	return m
}

func redeemPass(t *testing.T, m *Manager) {
	t.Helper()
	if err := m.sampleResetGrants(context.Background(), "claude"); err != nil {
		t.Fatal(err)
	}
	m.autoRedeemExpiringResets(context.Background(), "claude")
}

func skipRedeemBackoff(t *testing.T, m *Manager) {
	t.Helper()
	key, operation, ok := m.subscriptionSampler.redeems.pending("claude", time.Now())
	if !ok {
		t.Fatal("no pending redeem operation")
	}
	operation.nextRetry = time.Now().Add(-time.Second)
	m.subscriptionSampler.redeems.store(key, operation)
}

func TestAutoRedeemGates(t *testing.T) {
	now := time.Now()
	zero, ninety := 0.0, 90.0
	belowLimit := map[string]any{"at_limit": false}
	noLimitNeeded := func(percent map[string]any) map[string]any {
		return map[string]any{"use_requires_limit": false, "percent_used": percent}
	}
	quota := func(sampled time.Time, name, used string, reset time.Time) func(*Auth) {
		return func(a *Auth) {
			a.Quota = QuotaState{ObservedAt: sampled, Signals: map[string]string{
				"Anthropic-Ratelimit-Unified-" + name + "-Utilization": used,
				"Anthropic-Ratelimit-Unified-" + name + "-Reset":       reset.Format(time.RFC3339),
			}}
		}
	}
	for _, tc := range []struct {
		name    string
		block   map[string]any
		grant   map[string]any
		config  *internalconfig.Config
		prepare func(*Auth)
		want    bool
	}{
		{name: "expiring grant at the limit", want: true},
		{name: "setting off", config: redeemConfig(false, 0, nil)},
		{name: "setting unset", config: &internalconfig.Config{}},
		{name: "account not eligible", block: map[string]any{"eligible": false}},
		{name: "cooldown running", block: map[string]any{"cooldown_until": at(now.Add(time.Hour))}},
		{name: "cooldown over", block: map[string]any{"cooldown_until": at(now.Add(-time.Hour))}, want: true},
		{name: "no resets left", grant: map[string]any{"resets_left": 0}},
		{name: "paused", grant: map[string]any{"paused": true}},
		{name: "not usable now", grant: map[string]any{"usable_now": false}},
		{name: "usable_now missing", grant: map[string]any{"usable_now": nil}},
		{name: "not started", grant: map[string]any{"starts_at": at(now.Add(5 * time.Minute))}},
		{name: "no end date", grant: map[string]any{"ends_at": nil}},
		{name: "already ended", grant: map[string]any{"ends_at": at(now.Add(-time.Minute))}},
		{name: "end outside the window", grant: map[string]any{"ends_at": at(now.Add(40 * time.Minute))}},
		{name: "end inside a longer window", grant: map[string]any{"ends_at": at(now.Add(40 * time.Minute))}, config: redeemConfig(true, 60, nil), want: true},
		{name: "limit required by default", block: belowLimit},
		{name: "limit not required and usage met", block: belowLimit, grant: noLimitNeeded(map[string]any{"seven_day": 50}), want: true},
		{name: "usage below the threshold", block: belowLimit, grant: noLimitNeeded(map[string]any{"seven_day": 49.9})},
		{name: "usage below a raised threshold", block: belowLimit, grant: noLimitNeeded(map[string]any{"seven_day": 80}), config: redeemConfig(true, 0, &ninety)},
		{name: "usage only in a window the grant keeps", block: belowLimit, grant: noLimitNeeded(map[string]any{"seven_day": 0, "five_hour": 0, "seven_day_overage_included": 100})},
		{name: "zero threshold still needs usage", block: belowLimit, grant: noLimitNeeded(map[string]any{"seven_day": 0, "five_hour": 0}), config: redeemConfig(true, 0, &zero)},
		{name: "zero threshold with some usage", block: belowLimit, grant: noLimitNeeded(map[string]any{"seven_day": 1}), config: redeemConfig(true, 0, &zero), want: true},
		{name: "unused week given back", grant: map[string]any{"gives_back_weekly": true, "percent_used": map[string]any{"seven_day": 0}}},
		{name: "unused week given back beside a used window the grant keeps", grant: map[string]any{"gives_back_weekly": true, "clears": []string{"seven_day"}, "percent_used": map[string]any{"seven_day": 0, "five_hour": 100}}},
		{name: "unused week given back without a list of cleared windows", grant: map[string]any{"gives_back_weekly": true, "clears": nil, "percent_used": map[string]any{"seven_day": 0}}},
		{name: "week given back with usage reported only for a kept window", grant: map[string]any{"gives_back_weekly": true, "clears": []string{"seven_day"}, "percent_used": map[string]any{"five_hour": 0}}, want: true},
		{name: "used week given back", grant: map[string]any{"gives_back_weekly": true}, want: true},
		{name: "usage unknown", block: belowLimit, grant: noLimitNeeded(nil)},
		{name: "invalid percentages fall back to the weekly bar", block: belowLimit, grant: noLimitNeeded(map[string]any{"seven_day": 101}), prepare: quota(now, "7d", ".6", now.Add(time.Hour)), want: true},
		{name: "five-hour bar", block: belowLimit, grant: noLimitNeeded(nil), prepare: quota(now, "5h", ".6", now.Add(time.Hour)), want: true},
		{name: "Fable bar for a grant that keeps Fable", block: belowLimit, grant: noLimitNeeded(nil), prepare: quota(now, "7d_oi", ".6", now.Add(time.Hour))},
		{name: "Fable bar", block: belowLimit, grant: map[string]any{"use_requires_limit": false, "percent_used": nil, "clears": []string{"seven_day_overage_included"}}, prepare: quota(now, "7d_oi", ".6", now.Add(time.Hour)), want: true},
		{name: "provider percentage outranks the bar", block: belowLimit, grant: noLimitNeeded(map[string]any{"seven_day": 10}), prepare: quota(now, "7d", ".9", now.Add(time.Hour))},
		{name: "old bar", block: belowLimit, grant: noLimitNeeded(nil), prepare: quota(now.Add(-time.Hour), "7d", ".9", now.Add(time.Hour))},
		{name: "bar of a finished window", block: belowLimit, grant: noLimitNeeded(nil), prepare: quota(now, "7d", ".9", now.Add(-time.Minute))},
		{name: "disabled credential", prepare: func(a *Auth) { a.Disabled = true }},
		{name: "API key credential", prepare: func(a *Auth) { a.Attributes = map[string]string{"api_key": "sk-example"} }},
		{name: "no access token", prepare: func(a *Auth) { a.Metadata["access_token"] = "" }},
		{name: "ended credential", prepare: func(a *Auth) {
			maps.Copy(a.Metadata, endMetadata(now.Add(-time.Hour), FleetEndSourcePlanEnded))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var answers []func() (*http.Response, error)
			if tc.want {
				answers = append(answers, redeemAnswer(http.StatusOK, `{"result":"reset"}`))
			}
			upstream := newRedeemUpstream(t, answers...)
			auth := subscriptionAuth("claude", "claude", nil)
			if tc.prepare != nil {
				tc.prepare(auth)
			}
			m := redeemManager(t, upstream, redeemStatus(tc.block, redeemGrant(tc.grant)), auth)
			if tc.config != nil {
				m.SetConfig(tc.config)
			}
			redeemPass(t, m)
			calls := upstream.seen()
			if got := len(calls) == 1; got != tc.want {
				t.Fatalf("redeem calls = %+v; want one = %t", calls, tc.want)
			}
			if !tc.want {
				return
			}
			if want := "https://api.anthropic.com/api/organizations/" + redeemTestOrganization + "/reset_rate_limits"; calls[0].url != want {
				t.Fatalf("redeem URL = %s; want %s", calls[0].url, want)
			}
			if calls[0].program != "cedar_ember" || calls[0].grantID != "banked" || !regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`).MatchString(calls[0].requestID) {
				t.Fatalf("redeem call = %+v", calls[0])
			}
		})
	}
}

func TestAutoRedeemChecksAFreshStatusBeforeSpending(t *testing.T) {
	upstream := newRedeemUpstream(t)
	m := redeemManager(t, upstream, redeemStatus(nil, redeemGrant(nil)), nil)
	if err := m.sampleResetGrants(context.Background(), "claude"); err != nil {
		t.Fatal(err)
	}
	upstream.setGrants("tok-claude", redeemStatus(map[string]any{"at_limit": false}, redeemGrant(nil)), http.StatusOK)
	m.autoRedeemExpiringResets(context.Background(), "claude")
	upstream.setGrants("tok-claude", "", http.StatusBadGateway)
	m.autoRedeemExpiringResets(context.Background(), "claude")
	if calls := upstream.seen(); len(calls) != 0 {
		t.Fatalf("redeemed on an outdated status: %+v", calls)
	}
}

func TestAutoRedeemStopsWhenDisabledDuringTheStatusRead(t *testing.T) {
	upstream := newRedeemUpstream(t)
	m := redeemManager(t, upstream, redeemStatus(nil, redeemGrant(nil)), nil)
	if err := m.sampleResetGrants(context.Background(), "claude"); err != nil {
		t.Fatal(err)
	}
	transport := upstream.transport()
	m.SetRoundTripperProvider(samplerTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() == claudeResetGrantStatusEndpoint {
			m.SetConfig(redeemConfig(false, 0, nil))
		}
		return transport(r)
	}))
	m.autoRedeemExpiringResets(context.Background(), "claude")
	if calls := upstream.seen(); len(calls) != 0 {
		t.Fatalf("redeemed after the setting was turned off: %+v", calls)
	}
}

type clientSetupTransport struct {
	samplerTransport
	setup func()
}

func (p clientSetupTransport) RoundTripperFor(*Auth) http.RoundTripper {
	p.setup()
	return p.samplerTransport
}

func TestAutoRedeemStopsWhenDisabledRightBeforeThePost(t *testing.T) {
	for _, reenabled := range []bool{false, true} {
		t.Run(fmt.Sprintf("reenabled=%t", reenabled), func(t *testing.T) {
			upstream := newRedeemUpstream(t, redeemAnswer(http.StatusOK, `{"result":"reset"}`))
			m := redeemManager(t, upstream, redeemStatus(nil, redeemGrant(nil)), nil)
			if err := m.sampleResetGrants(context.Background(), "claude"); err != nil {
				t.Fatal(err)
			}
			transport := upstream.transport()
			statusRead, toggled := false, false
			m.SetRoundTripperProvider(clientSetupTransport{
				samplerTransport: func(r *http.Request) (*http.Response, error) {
					statusRead = statusRead || r.URL.String() == claudeResetGrantStatusEndpoint
					return transport(r)
				},
				setup: func() {
					if !statusRead || toggled {
						return
					}
					toggled = true
					m.SetConfig(redeemConfig(false, 0, nil))
					if reenabled {
						m.SetConfig(redeemConfig(true, 0, nil))
					}
				},
			})
			m.autoRedeemExpiringResets(context.Background(), "claude")
			if calls := upstream.seen(); !toggled || len(calls) != 0 {
				t.Fatalf("toggled = %t, redeems = %+v; want none after the setting was turned off", toggled, calls)
			}
			if _, _, pending := m.subscriptionSampler.redeems.pending("claude", time.Now()); pending {
				t.Fatal("an unsent redeem is still pending")
			}
			m.SetConfig(redeemConfig(true, 0, nil))
			redeemPass(t, m)
			if calls := upstream.seen(); len(calls) != 1 {
				t.Fatalf("redeems after enabling again = %+v; want one", calls)
			}
		})
	}
}

func TestAutoRedeemDisableCancelsARunningRequest(t *testing.T) {
	for name, tc := range map[string]struct {
		blocks  func(*http.Request) bool
		pending bool
	}{
		"status read": {blocks: func(r *http.Request) bool { return r.URL.String() == claudeResetGrantStatusEndpoint }},
		"redeem":      {blocks: func(r *http.Request) bool { return r.Method == http.MethodPost }, pending: true},
	} {
		t.Run(name, func(t *testing.T) {
			upstream := newRedeemUpstream(t)
			m := redeemManager(t, upstream, redeemStatus(nil, redeemGrant(nil)), nil)
			if err := m.sampleResetGrants(context.Background(), "claude"); err != nil {
				t.Fatal(err)
			}
			transport := upstream.transport()
			m.SetRoundTripperProvider(samplerTransport(func(r *http.Request) (*http.Response, error) {
				if !tc.blocks(r) {
					return transport(r)
				}
				m.SetConfig(redeemConfig(false, 0, nil))
				select {
				case <-r.Context().Done():
				case <-time.After(5 * time.Second):
					t.Error("turning the setting off did not cancel the request")
				}
				return nil, r.Context().Err()
			}))
			m.autoRedeemExpiringResets(context.Background(), "claude")
			if calls := upstream.seen(); len(calls) != 0 {
				t.Fatalf("redeemed after the setting was turned off: %+v", calls)
			}
			if _, _, pending := m.subscriptionSampler.redeems.pending("claude", time.Now()); pending != tc.pending {
				t.Fatalf("pending = %t; want %t", pending, tc.pending)
			}
		})
	}
}

func sampleRedeemProfile(t *testing.T, m *Manager, body string) {
	t.Helper()
	m.SetClaudeProfileFetcher(func(context.Context, *Auth, string) ([]byte, error) { return []byte(body), nil })
	base, _ := m.GetByID("claude")
	sample, err := m.fetchSubscriptionSample(context.Background(), base)
	if err != nil {
		t.Fatal(err)
	}
	m.applySubscriptionSample(context.Background(), base, sample)
	if current, _ := m.GetByID("claude"); current.subscription == nil || current.subscription.organizationUUID == "" {
		t.Fatal("the sampled profile has no organization id")
	}
}

func TestAutoRedeemIgnoresTheSampledOrganizationID(t *testing.T) {
	upstream := newRedeemUpstream(t, redeemAnswer(http.StatusOK, `{"result":"reset"}`))
	m := redeemManager(t, upstream, redeemStatus(nil, redeemGrant(nil)), nil)
	sampleRedeemProfile(t, m, strings.Replace(redeemProfileBody, "ABCD", "FFFF", 1))
	redeemPass(t, m)
	calls := upstream.seen()
	if reads := upstream.callCount("tok-claude"); reads != 1 || len(calls) != 1 || !strings.Contains(calls[0].url, redeemTestOrganization) {
		t.Fatalf("profile reads = %d, redeems = %+v; want one redeem for the organization read right before it", reads, calls)
	}
}

func TestAutoRedeemReadsTheOrganizationIDWithBoundedRequests(t *testing.T) {
	for name, answer := range map[string]func() *http.Response{
		"redirect": func() *http.Response {
			response := samplerResponse(redeemProfileBody)
			response.StatusCode = http.StatusFound
			response.Header.Set("Location", "https://elsewhere.example/profile")
			return response
		},
		"oversized body": func() *http.Response {
			return samplerResponse(redeemProfileBody + strings.Repeat(" ", 1<<20))
		},
	} {
		t.Run(name, func(t *testing.T) {
			upstream := newRedeemUpstream(t)
			m := redeemManager(t, upstream, redeemStatus(nil, redeemGrant(nil)), nil)
			sampleRedeemProfile(t, m, redeemProfileBody)
			m.SetClaudeProfileFetcher(func(context.Context, *Auth, string) ([]byte, error) {
				t.Error("organization id read through the external profile fetcher")
				return []byte(redeemProfileBody), nil
			})
			transport := upstream.transport()
			profileReads := 0
			m.SetRoundTripperProvider(samplerTransport(func(r *http.Request) (*http.Response, error) {
				switch {
				case r.URL.String() == claudeProfileEndpoint:
					profileReads++
					if deadline, ok := r.Context().Deadline(); !ok || time.Until(deadline) > subscriptionSampleTimeout {
						t.Errorf("profile read deadline = %s, %t", deadline, ok)
					}
					return answer(), nil
				case r.URL.Host != "api.anthropic.com":
					t.Errorf("followed a redirect to %s", r.URL)
				}
				return transport(r)
			}))
			redeemPass(t, m)
			if calls := upstream.seen(); profileReads != 1 || len(calls) != 0 {
				t.Fatalf("profile reads = %d, redeems = %+v; want one refused read", profileReads, calls)
			}
		})
	}
}

func TestAutoRedeemNeedsAnOrganizationID(t *testing.T) {
	upstream := newRedeemUpstream(t, redeemAnswer(http.StatusOK, `{"result":"reset"}`))
	upstream.set("tok-claude", claudeProfileBody("active", "2026-10-07T21:09:56Z", "claude_max"), http.StatusOK)
	m := redeemManager(t, upstream, redeemStatus(nil, redeemGrant(nil)), nil)
	redeemPass(t, m)
	if calls := upstream.seen(); len(calls) != 0 {
		t.Fatalf("redeemed without a valid organization id: %+v", calls)
	}
	upstream.set("tok-claude", redeemProfileBody, http.StatusOK)
	redeemPass(t, m)
	if calls := upstream.seen(); len(calls) != 1 {
		t.Fatalf("redeems = %+v; want one once the profile has an organization id", calls)
	}
}

func TestAutoRedeemReusesRequestIDAfterUnknownOutcome(t *testing.T) {
	upstream := newRedeemUpstream(t,
		redeemTransportError,
		redeemAnswer(http.StatusOK, `{"result":"brand_new"}`),
		redeemAnswer(http.StatusTooManyRequests, `{}`),
	)
	m := redeemManager(t, upstream, redeemStatus(nil, redeemGrant(nil)), nil)
	redeemPass(t, m)
	redeemPass(t, m)
	if calls := upstream.seen(); len(calls) != 1 {
		t.Fatalf("%d redeems before the backoff ended", len(calls))
	}
	for range 4 {
		if _, _, pending := m.subscriptionSampler.redeems.pending("claude", time.Now()); pending {
			skipRedeemBackoff(t, m)
		}
		redeemPass(t, m)
	}
	calls := upstream.seen()
	if len(calls) != 3 || calls[0].requestID == "" || calls[1] != calls[0] || calls[2] != calls[0] {
		t.Fatalf("redeems = %+v; want three with one request id", calls)
	}
	if _, _, pending := m.subscriptionSampler.redeems.pending("claude", time.Now()); pending {
		t.Fatal("operation still pending after its last retry")
	}
}

func TestAutoRedeemRetryStopsOnceTheResetIsSpent(t *testing.T) {
	for name, status := range map[string]string{
		"count dropped":        redeemStatus(nil, redeemGrant(map[string]any{"resets_left": 1})),
		"grant gone":           redeemStatus(nil),
		"organization changed": redeemStatus(nil, redeemGrant(map[string]any{"resets_left": 2})),
	} {
		t.Run(name, func(t *testing.T) {
			upstream := newRedeemUpstream(t, redeemAnswer(http.StatusBadGateway, ``))
			now := time.Now()
			auth := subscriptionAuth("claude", "claude", nil)
			auth.Unavailable, auth.NextRetryAfter = true, now.Add(72*time.Hour)
			auth.Quota = QuotaState{Exceeded: true, Reason: "credential_quota", NextRecoverAt: auth.NextRetryAfter}
			m := redeemManager(t, upstream, redeemStatus(nil, redeemGrant(map[string]any{"resets_left": 2})), auth)
			redeemPass(t, m)
			skipRedeemBackoff(t, m)
			upstream.setGrants("tok-claude", status, http.StatusOK)
			if name == "organization changed" {
				upstream.set("tok-claude", strings.Replace(redeemProfileBody, "ABCD", "FFFF", 1), http.StatusOK)
			}
			redeemPass(t, m)
			redeemPass(t, m)
			if calls := upstream.seen(); len(calls) != 1 {
				t.Fatalf("redeems = %+v; want no retry", calls)
			}
			current, _ := m.GetByID("claude")
			if cooling := hasActiveQuotaCooldown(current, time.Now()); cooling != (name == "organization changed") {
				t.Fatalf("quota cooldown active = %t after the retry was dropped", cooling)
			}
		})
	}
}

func TestAutoRedeemKeepsRequestIDWhenTheGrantEndMoves(t *testing.T) {
	upstream := newRedeemUpstream(t, redeemTransportError, redeemAnswer(http.StatusOK, `{"result":"already_used"}`))
	m := redeemManager(t, upstream, redeemStatus(nil, redeemGrant(nil)), nil)
	redeemPass(t, m)
	skipRedeemBackoff(t, m)
	upstream.setGrants("tok-claude", redeemStatus(nil, redeemGrant(map[string]any{"ends_at": at(time.Now().Add(28 * time.Minute))})), http.StatusOK)
	redeemPass(t, m)
	redeemPass(t, m)
	if calls := upstream.seen(); len(calls) != 2 || calls[0] != calls[1] {
		t.Fatalf("redeems = %+v; want one request id across the moved end", calls)
	}
}

func TestAutoRedeemNeverSpendsTwiceWhenTheCountDropsAndTheEndMoves(t *testing.T) {
	upstream := newRedeemUpstream(t, redeemTransportError)
	m := redeemManager(t, upstream, redeemStatus(nil, redeemGrant(map[string]any{"resets_left": 2})), nil)
	redeemPass(t, m)
	skipRedeemBackoff(t, m)
	upstream.setGrants("tok-claude", redeemStatus(nil, redeemGrant(map[string]any{"resets_left": 1, "ends_at": at(time.Now().Add(28 * time.Minute))})), http.StatusOK)
	for range 3 {
		redeemPass(t, m)
	}
	if calls := upstream.seen(); len(calls) != 1 {
		t.Fatalf("redeems = %+v; want no second request id once the reset is spent", calls)
	}
}

func TestAutoRedeemReconcilesAnUnconfirmedRedeemAfterTheGrantEnd(t *testing.T) {
	const untilEnd, elapsed = 90 * time.Second, 2 * time.Minute
	alreadyUsed := redeemAnswer(http.StatusOK, `{"result":"already_used"}`)
	for _, tc := range []struct {
		name    string
		grant   map[string]any
		shift   time.Duration
		retry   func() (*http.Response, error)
		result  string
		cooling bool
	}{
		{name: "end shifted and reset spent", grant: map[string]any{"resets_left": 1}, shift: 20 * time.Minute, result: redeemResultSpent},
		{name: "end shifted and reset unspent", grant: map[string]any{"resets_left": 2}, shift: 20 * time.Minute, retry: alreadyUsed, result: redeemResultAlreadyUsed},
		{name: "grant expired", grant: map[string]any{"resets_left": 2}, result: redeemResultUnknown, cooling: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				end := time.Now().Add(untilEnd)
				answers := []func() (*http.Response, error){redeemTransportError}
				if tc.retry != nil {
					answers = append(answers, tc.retry)
				}
				upstream := newRedeemUpstream(t, answers...)
				auth := subscriptionAuth("claude", "claude", nil)
				auth.Unavailable, auth.NextRetryAfter = true, end.Add(72*time.Hour)
				auth.Quota = QuotaState{Exceeded: true, Reason: "credential_quota", NextRecoverAt: auth.NextRetryAfter}
				m := redeemManager(t, upstream, redeemStatus(nil, redeemGrant(map[string]any{"resets_left": 2, "ends_at": at(end)})), auth)
				redeemPass(t, m)
				current, _ := m.GetByID("claude")
				job := &subscriptionSampleJob{attempt: time.Now(), redeemAttempt: time.Now(), redeemSettings: m.autoRedeemSettings()}
				if due := m.subscriptionSampler.redeemDue(current, job, time.Now()); !due.Equal(time.Now().Add(elapsed)) {
					t.Fatalf("reconciliation due at %s; want %s after the redeem", due, elapsed)
				}

				time.Sleep(elapsed)
				tc.grant["ends_at"] = at(end.Add(tc.shift))
				upstream.setGrants("tok-claude", redeemStatus(nil, redeemGrant(tc.grant)), http.StatusOK)
				hook := logtest.NewLocal(log.StandardLogger())
				defer hook.Reset()
				redeemPass(t, m)

				var results []any
				for _, entry := range hook.AllEntries() {
					if entry.Data["grant_id"] == "banked" {
						results = append(results, entry.Data["result"])
					}
				}
				if len(results) != 1 || results[0] != tc.result {
					t.Fatalf("settled results = %v; want %s", results, tc.result)
				}
				current, _ = m.GetByID("claude")
				if cooling := hasActiveQuotaCooldown(current, time.Now()); cooling != tc.cooling {
					t.Fatalf("quota cooldown active = %t; want %t", cooling, tc.cooling)
				}
				if due := m.subscriptionSampler.redeemDue(current, job, time.Now()); !due.IsZero() {
					t.Fatalf("settled operation still wakes the sampler at %s", due)
				}
				time.Sleep(elapsed)
				redeemPass(t, m)
				calls := upstream.seen()
				if len(calls) != len(answers) || calls[len(calls)-1] != calls[0] {
					t.Fatalf("redeems = %+v; want %d with one request id", calls, len(answers))
				}
			})
		})
	}
}

func TestRedeemLedgerKeepsAPendingOperationForTheGrace(t *testing.T) {
	end := time.Now()
	var ledger redeemLedger
	ledger.store(redeemKey{authID: "claude", grantID: "banked", endsAt: end.Unix()}, redeemOperation{endsAt: end})
	for _, step := range []struct {
		sinceEnd time.Duration
		kept     bool
	}{
		{autoRedeemPendingGrace - time.Second, true},
		{autoRedeemPendingGrace, false},
	} {
		now := end.Add(step.sinceEnd)
		_, _, pending := ledger.pending("claude", now)
		ledger.prune(now)
		if stored := len(ledger.operations) == 1; pending != step.kept || stored != step.kept {
			t.Fatalf("%s after the end: pending = %t, stored = %t; want %t", step.sinceEnd, pending, stored, step.kept)
		}
	}
}

func TestAutoRedeemStopsOnTerminalResults(t *testing.T) {
	for name, answer := range map[string]func() (*http.Response, error){
		"reset":        redeemAnswer(http.StatusOK, `{"result":"reset"}`),
		"already_used": redeemAnswer(http.StatusOK, `{"result":"already_used"}`),
		"not_limited":  redeemAnswer(http.StatusOK, `{"result":"not_limited"}`),
		"cooldown":     redeemAnswer(http.StatusCreated, `{"result":"cooldown"}`),
		"ineligible":   redeemAnswer(http.StatusOK, `{"result":"ineligible"}`),
		"unavailable":  redeemAnswer(http.StatusOK, `{"result":"unavailable"}`),
		"unauthorized": redeemAnswer(http.StatusUnauthorized, `{}`),
		"forbidden":    redeemAnswer(http.StatusForbidden, `{}`),
	} {
		t.Run(name, func(t *testing.T) {
			upstream := newRedeemUpstream(t, answer)
			m := redeemManager(t, upstream, redeemStatus(nil, redeemGrant(nil)), nil)
			for range 3 {
				redeemPass(t, m)
			}
			if calls := upstream.seen(); len(calls) != 1 {
				t.Fatalf("redeems = %+v; want one", calls)
			}
			current, _ := m.GetByID("claude")
			if due := m.subscriptionSampler.redeemDue(current, &subscriptionSampleJob{}, time.Now()); !due.IsZero() {
				t.Fatalf("settled grant still wakes the sampler at %s", due)
			}
		})
	}
}

func TestAutoRedeemTakesTheSoonestGrantFirst(t *testing.T) {
	upstream := newRedeemUpstream(t, redeemAnswer(http.StatusOK, `{"result":"reset"}`))
	m := redeemManager(t, upstream, redeemStatus(nil,
		redeemGrant(map[string]any{"id": "later"}),
		redeemGrant(map[string]any{"id": "sooner", "ends_at": at(time.Now().Add(10 * time.Minute))}),
	), nil)
	redeemPass(t, m)
	if calls := upstream.seen(); len(calls) != 1 || calls[0].grantID != "sooner" {
		t.Fatalf("redeems = %+v; want only the grant that ends first", calls)
	}
}

func TestAutoRedeemIsSerializedPerCredential(t *testing.T) {
	upstream := newRedeemUpstream(t, func() (*http.Response, error) {
		time.Sleep(20 * time.Millisecond)
		return samplerResponse(`{"result":"reset"}`), nil
	})
	m := redeemManager(t, upstream, redeemStatus(nil, redeemGrant(nil)), nil)
	if err := m.sampleResetGrants(context.Background(), "claude"); err != nil {
		t.Fatal(err)
	}
	var workers sync.WaitGroup
	for range 16 {
		workers.Go(func() {
			m.autoRedeemExpiringResets(context.Background(), "claude")
			current, _ := m.GetByID("claude")
			m.subscriptionSampler.nextDue(current, &subscriptionSampleJob{}, time.Now())
		})
	}
	workers.Wait()
	if calls := upstream.seen(); len(calls) != 1 {
		t.Fatalf("%d concurrent redeems; want one", len(calls))
	}
}

func TestAutoRedeemClearsQuotaStateAfterRedeem(t *testing.T) {
	for _, result := range []string{"reset", "already_used", "not_limited"} {
		t.Run(result, func(t *testing.T) {
			now := time.Now()
			model := "auto-redeem-" + result
			rejected := map[string]string{
				"Anthropic-Ratelimit-Unified-7d-Utilization": "1",
				"Anthropic-Ratelimit-Unified-7d-Status":      "rejected",
				"Anthropic-Ratelimit-Unified-7d-Reset":       now.Add(72 * time.Hour).Format(time.RFC3339),
			}
			quota := QuotaState{Exceeded: true, Reason: "credential_quota", NextRecoverAt: now.Add(72 * time.Hour), ObservedAt: now, Signals: rejected}
			auth := subscriptionAuth("claude", "claude", map[string]any{"email": "someone@example.com"})
			auth.Unavailable, auth.NextRetryAfter, auth.Quota = true, quota.NextRecoverAt, quota
			auth.ModelStates = map[string]*ModelState{model: {Status: StatusError, Unavailable: true, NextRetryAfter: quota.NextRecoverAt, Quota: quota.Clone()}}
			upstream := newRedeemUpstream(t, redeemAnswer(http.StatusOK, `{"result":"`+result+`","note":"raw-upstream-text"}`))
			m := redeemManager(t, upstream, redeemStatus(nil, redeemGrant(nil)), auth)
			m.refusals.record("claude", &providerRefusal{authID: "claude", model: model, status: http.StatusTooManyRequests, at: now})
			started := time.Now()
			hook := logtest.NewLocal(log.StandardLogger())
			defer hook.Reset()
			redeemPass(t, m)

			current, _ := m.GetByID("claude")
			cleared := !hasActiveQuotaCooldown(current, time.Now()) && len(quotaObservations(current)) == 0 && m.refusals.latest("claude", model, model) == nil
			if want := result != "not_limited"; cleared != want {
				t.Fatalf("quota state cleared = %t; want %t: %+v", cleared, want, current.Quota)
			}
			if result == "not_limited" {
				return
			}
			headers := make(http.Header)
			for name, value := range rejected {
				headers.Set(name, value)
			}
			if m.applyQuotaSample(context.Background(), current, headers, started) {
				t.Fatal("a usage read started before the redeem restored the old limit")
			}
			if !m.applyQuotaSample(context.Background(), current, headers, time.Now()) {
				t.Fatal("a usage read started after the redeem was refused")
			}
			if reads := upstream.grantCallCount("tok-claude"); reads != 3 {
				t.Fatalf("%d grant reads; want sample, pre-check and refresh", reads)
			}
			var settled *log.Entry
			for _, entry := range hook.AllEntries() {
				if entry.Data["grant_id"] == "banked" {
					settled = entry
				}
			}
			if settled == nil || settled.Level != log.InfoLevel || settled.Data["result"] != result || settled.Data["usage_pct"] != 80.0 || settled.Data["ends_at"] == nil || settled.Data["auth"] != m.fleetLogLabel("claude", "claude") {
				t.Fatalf("redeem log = %+v", settled)
			}
			line, _ := settled.String()
			for _, private := range []string{"tok-claude", "someone@example.com", "raw-upstream-text", redeemTestOrganization} {
				if strings.Contains(line, private) {
					t.Fatalf("redeem log contains %q: %s", private, line)
				}
			}
		})
	}
}

func TestAutoRedeemLiftsOnlyQuotaCooldowns(t *testing.T) {
	now := time.Now()
	weekEnd, hour := now.Add(72*time.Hour), now.Add(time.Hour)
	limited := QuotaState{Exceeded: true, Reason: "quota", NextRecoverAt: weekEnd}
	siblings := func() map[string]*ModelState {
		return map[string]*ModelState{
			"limited": {Status: StatusError, Unavailable: true, NextRetryAfter: weekEnd, Quota: limited, LastError: &Error{Code: "rate_limit_error", Message: "limit", HTTPStatus: http.StatusTooManyRequests}},
			"missing": {Status: StatusError, Unavailable: true, NextRetryAfter: hour, nonQuotaCooldownUntil: hour, LastError: &Error{Code: "model_not_found", Message: "missing", HTTPStatus: http.StatusNotFound}},
			"failing": {Status: StatusError, Unavailable: true, NextRetryAfter: hour, nonQuotaCooldownUntil: hour, LastError: &Error{Code: "server_error", Message: "failing", HTTPStatus: http.StatusBadGateway}},
			"mixed":   {Status: StatusError, Unavailable: true, NextRetryAfter: weekEnd, nonQuotaCooldownUntil: hour, Quota: limited, LastError: &Error{Code: "rate_limit_error", Message: "limit", HTTPStatus: http.StatusTooManyRequests}},
			"off":     {Status: StatusDisabled, Unavailable: true},
		}
	}
	for _, propagated := range []bool{false, true} {
		t.Run(fmt.Sprintf("propagated=%t", propagated), func(t *testing.T) {
			auth := subscriptionAuth("claude", "claude", nil)
			auth.ModelStates = siblings()
			if propagated {
				credential := QuotaState{Exceeded: true, Reason: "credential_quota", NextRecoverAt: weekEnd}
				auth.Status, auth.Unavailable, auth.NextRetryAfter, auth.Quota = StatusError, true, weekEnd, credential
				auth.LastError = &Error{Code: "rate_limit_error", Message: "limit", HTTPStatus: http.StatusTooManyRequests}
				for name, state := range auth.ModelStates {
					auth.ModelStates[name] = &ModelState{
						Status: StatusError, Unavailable: true, NextRetryAfter: weekEnd, Quota: credential, LastError: auth.LastError,
						credentialQuotaPropagated: true, credentialQuotaShadow: state,
					}
				}
			}
			upstream := newRedeemUpstream(t, redeemAnswer(http.StatusOK, `{"result":"reset"}`))
			m := redeemManager(t, upstream, redeemStatus(nil, redeemGrant(nil)), auth)
			store := &recordingCooldownStateStore{}
			m.SetCooldownStateStore(store)
			redeemPass(t, m)
			if calls := upstream.seen(); len(calls) != 1 {
				t.Fatalf("redeems = %+v; want one", calls)
			}

			current, _ := m.GetByID("claude")
			if current.Unavailable || hasActiveQuotaCooldown(current, time.Now()) {
				t.Fatalf("credential still blocked: %+v", current.Quota)
			}
			if state := current.ModelStates["limited"]; state.Unavailable || state.Status != StatusActive || state.Quota.Exceeded || state.LastError != nil {
				t.Fatalf("quota-limited model = %+v; want it restored", state)
			}
			for name, status := range map[string]int{"missing": http.StatusNotFound, "failing": http.StatusBadGateway} {
				state := current.ModelStates[name]
				if !state.Unavailable || state.Status != StatusError || !state.NextRetryAfter.Equal(hour) || state.LastError == nil || state.LastError.HTTPStatus != status {
					t.Fatalf("%s model = %+v; want its own cooldown kept", name, state)
				}
			}
			if state := current.ModelStates["mixed"]; !state.Unavailable || !state.NextRetryAfter.Equal(hour) || state.Quota.Exceeded {
				t.Fatalf("mixed model = %+v; want only the non-quota cooldown kept", state)
			}
			if state := current.ModelStates["off"]; state.Status != StatusDisabled || !state.Unavailable {
				t.Fatalf("disabled model = %+v; want it disabled", state)
			}
		})
	}
}

func TestResetQuotaCooldownsKeepsCredentialFailures(t *testing.T) {
	now := time.Now()
	hour, weekEnd := now.Add(time.Hour), now.Add(72*time.Hour)
	limited := QuotaState{Exceeded: true, Reason: "credential_quota", NextRecoverAt: weekEnd}
	for _, tc := range []struct {
		name  string
		auth  Auth
		until time.Time
	}{
		{"forbidden", Auth{Status: StatusError, Unavailable: true, NextRetryAfter: hour, nonQuotaCooldownUntil: hour, LastError: &Error{HTTPStatus: http.StatusForbidden}}, hour},
		{"forbidden under a quota cooldown", Auth{Status: StatusError, Unavailable: true, NextRetryAfter: weekEnd, nonQuotaCooldownUntil: hour, Quota: limited, LastError: &Error{HTTPStatus: http.StatusForbidden}}, hour},
		{"unauthorized", Auth{Status: StatusError, Unavailable: true, LastError: &Error{HTTPStatus: http.StatusUnauthorized}}, time.Time{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			auth := tc.auth
			auth.ID, auth.Provider, auth.Metadata = "claude", "claude", map[string]any{"access_token": "tok-claude"}
			m := NewManager(nil, nil, nil)
			registerAuths(t, m, &auth)
			if err := m.resetQuotaCooldownsIf(context.Background(), "claude", func(*Auth) bool { return true }); err != nil {
				t.Fatal(err)
			}
			current, _ := m.GetByID("claude")
			if !current.Unavailable || current.Status != StatusError || !current.NextRetryAfter.Equal(tc.until) || current.LastError == nil || current.Quota.Exceeded {
				t.Fatalf("credential = %+v; want its own failure kept until %s", current, tc.until)
			}
		})
	}
}

func TestRefreshRedeemedAuthSparesAReplacementAccount(t *testing.T) {
	for _, tc := range []struct {
		name    string
		replace func(*Auth)
		cleared bool
	}{
		{name: "same registration", replace: func(*Auth) {}, cleared: true},
		{name: "new registration", replace: func(a *Auth) { a.RegistrationEpoch++ }},
		{name: "other account", replace: func(a *Auth) { a.Metadata["email"] = "second@example.com" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			auth := subscriptionAuth("claude", "claude", map[string]any{"email": "first@example.com"})
			auth.Unavailable, auth.NextRetryAfter = true, now.Add(72*time.Hour)
			auth.Quota = QuotaState{Exceeded: true, Reason: "credential_quota", NextRecoverAt: auth.NextRetryAfter}
			m := NewManager(nil, nil, nil)
			registerAuths(t, m, auth)
			m.refusals.record("claude", &providerRefusal{authID: "claude", model: "opus", status: http.StatusTooManyRequests, at: now})
			base, _ := m.GetByID("claude")
			m.mu.Lock()
			tc.replace(m.auths["claude"])
			m.mu.Unlock()

			m.refreshRedeemedAuth(context.Background(), base)

			current, _ := m.GetByID("claude")
			if cleared := !hasActiveQuotaCooldown(current, time.Now()); cleared != tc.cleared {
				t.Fatalf("cooldown cleared = %t; want %t", cleared, tc.cleared)
			}
			if dropped := m.refusals.latest("claude", "opus", "") == nil; dropped != tc.cleared {
				t.Fatalf("refusals dropped = %t; want %t", dropped, tc.cleared)
			}
		})
	}
}

func TestAutoRedeemStaysSettledWhenTheRefreshReadFails(t *testing.T) {
	var upstream *redeemUpstream
	upstream = newRedeemUpstream(t, func() (*http.Response, error) {
		upstream.setGrants("tok-claude", "", http.StatusBadGateway)
		return samplerResponse(`{"result":"reset"}`), nil
	})
	status := redeemStatus(nil, redeemGrant(map[string]any{"resets_left": 2}))
	m := redeemManager(t, upstream, status, nil)
	redeemPass(t, m)
	upstream.setGrants("tok-claude", status, http.StatusOK)
	redeemPass(t, m)
	if calls := upstream.seen(); len(calls) != 1 {
		t.Fatalf("redeems = %+v; want one", calls)
	}
}

func TestQuotaSamplerResampleDropsTheWait(t *testing.T) {
	s := newQuotaSampler(nil)
	s.manager = &Manager{quotaSampler: s}
	s.jobs["idle"] = &quotaSampleJob{next: time.Now().Add(time.Hour)}
	s.jobs["busy"] = &quotaSampleJob{inFlight: true}
	s.resample("idle")
	s.resample("busy")
	if s.jobs["idle"] != nil || !s.jobs["busy"].rescan || len(s.wake) != 1 {
		t.Fatalf("jobs = %+v, wake = %d", s.jobs, len(s.wake))
	}
}

func TestAutoRedeemWakesBeforeTheGrantEnds(t *testing.T) {
	now := time.Now()
	m := NewManager(nil, nil, nil)
	s := m.subscriptionSampler
	auth := subscriptionAuth("claude", "claude", nil)
	grant := resetGrant{id: "banked", resetsLeft: 1, endsAt: now.Add(2 * time.Hour)}
	sampled := func(grants ...resetGrant) *Auth {
		auth.resetGrants = &resetGrantSample{SampledAt: now, grants: grants}
		return auth
	}
	job := func() *subscriptionSampleJob {
		return &subscriptionSampleJob{attempt: now, redeemAttempt: now, redeemSettings: m.autoRedeemSettings()}
	}
	expect := func(what string, a *Auth, job *subscriptionSampleJob, want time.Time) {
		t.Helper()
		if got := s.nextDue(a, job, now); !got.Equal(want) {
			t.Fatalf("%s: due in %s; want %s", what, got.Sub(now), want.Sub(now))
		}
	}
	poll := now.Add(subscriptionSampleInterval)
	expect("setting off", sampled(grant), job(), poll)
	m.SetConfig(redeemConfig(true, 0, nil))
	expect("two hours before the end", sampled(grant), job(), now.Add(90*time.Minute))
	expect("no end date", sampled(resetGrant{id: "open", resetsLeft: 1}), job(), poll)
	expect("used up", sampled(resetGrant{id: "used", endsAt: grant.endsAt}), job(), poll)
	expect("end after the next poll", sampled(resetGrant{id: "far", resetsLeft: 1, endsAt: now.Add(48 * time.Hour)}), job(), poll)
	expect("starts inside the window", sampled(resetGrant{id: "late", resetsLeft: 1, startsAt: now.Add(110 * time.Minute), endsAt: grant.endsAt}), job(), now.Add(110*time.Minute))

	inside := resetGrant{id: "inside", resetsLeft: 1, endsAt: now.Add(20 * time.Minute)}
	expect("already in the window", sampled(inside), &subscriptionSampleJob{attempt: now}, now)
	expect("checked in the window", sampled(inside), job(), now.Add(5*time.Minute))
	changed := job()
	ten := 10.0
	m.SetConfig(redeemConfig(true, 0, &ten))
	expect("settings changed since the last check", sampled(inside), changed, now)

	key := redeemKeyFor("claude", inside)
	s.redeems.store(key, redeemOperation{endsAt: inside.endsAt, attempts: 1, nextRetry: now.Add(3 * time.Minute)})
	expect("retry waits for its backoff", sampled(inside), changed, now.Add(3*time.Minute))
	s.redeems.store(key, redeemOperation{endsAt: inside.endsAt, settled: true})
	expect("settled", sampled(inside), job(), poll)
}

func TestAutoRedeemRechecksOnceMoreBeforeTheGrantEnds(t *testing.T) {
	now := time.Now()
	m := NewManager(nil, nil, nil)
	m.SetConfig(redeemConfig(true, 0, nil))
	auth := subscriptionAuth("claude", "claude", nil)
	end := now.Add(20 * time.Minute)
	auth.resetGrants = &resetGrantSample{SampledAt: now, grants: []resetGrant{{id: "banked", resetsLeft: 1, endsAt: end}}}
	for _, step := range []struct{ checked, want time.Duration }{
		{-6 * time.Minute, -time.Minute},
		{-5*time.Minute - time.Second, -time.Second},
		{-5 * time.Minute, -30 * time.Second},
		{-time.Minute, -30 * time.Second},
		{-31 * time.Second, -30 * time.Second},
	} {
		checked := end.Add(step.checked)
		job := &subscriptionSampleJob{attempt: now, redeemAttempt: checked, redeemSettings: m.autoRedeemSettings()}
		if got := m.subscriptionSampler.redeemDue(auth, job, checked); !got.Equal(end.Add(step.want)) {
			t.Fatalf("checked %s from the end: next check %s from the end; want %s", step.checked, got.Sub(end), step.want)
		}
	}
	for _, sinceEnd := range []time.Duration{-30 * time.Second, -29 * time.Second, -time.Second} {
		checked := end.Add(sinceEnd)
		job := &subscriptionSampleJob{attempt: now, redeemAttempt: checked, redeemSettings: m.autoRedeemSettings()}
		if got := m.subscriptionSampler.redeemDue(auth, job, checked); !got.IsZero() {
			t.Fatalf("checked %s from the end: another check %s from the end; want none", sinceEnd, got.Sub(end))
		}
	}
}

func TestAutoRedeemHotReloadWakesTheSampler(t *testing.T) {
	m := NewManager(nil, nil, nil)
	wake := m.subscriptionSampler.wake
	usage := 20.0
	for _, step := range []struct {
		name string
		cfg  *internalconfig.Config
		want int
	}{
		{"first config", &internalconfig.Config{}, 0},
		{"enabled", redeemConfig(true, 0, nil), 1},
		{"unchanged", redeemConfig(true, 0, nil), 0},
		{"explicit default", redeemConfig(true, 30, nil), 0},
		{"longer window", redeemConfig(true, 60, nil), 1},
		{"lower threshold", redeemConfig(true, 60, &usage), 1},
		{"disabled", redeemConfig(false, 60, &usage), 1},
	} {
		m.SetConfig(step.cfg)
		if got := len(wake); got != step.want {
			t.Fatalf("%s: %d wake-ups; want %d", step.name, got, step.want)
		}
		for len(wake) > 0 {
			<-wake
		}
	}
}

func TestAutoRedeemRunsFromTheSamplerOnceEnabled(t *testing.T) {
	upstream := newRedeemUpstream(t, redeemAnswer(http.StatusOK, `{"result":"reset"}`))
	m := redeemManager(t, upstream, redeemStatus(nil, redeemGrant(nil)), nil)
	m.SetConfig(redeemConfig(false, 0, nil))
	startSubscriptionSampler(t, m, upstream.subscriptionUpstream)
	waitFor(t, "the grants sampled", func() bool {
		current, _ := m.GetByID("claude")
		return current.resetGrants != nil
	})
	time.Sleep(50 * time.Millisecond)
	if calls := upstream.seen(); len(calls) != 0 {
		t.Fatalf("redeemed while the setting was off: %+v", calls)
	}
	m.SetConfig(redeemConfig(true, 0, nil))
	waitFor(t, "the redeem after the hot reload", func() bool { return len(upstream.seen()) == 1 })
	time.Sleep(100 * time.Millisecond)
	if profiles, reads := upstream.callCount("tok-claude"), upstream.grantCallCount("tok-claude"); profiles != 2 || reads > 5 {
		t.Fatalf("profile reads = %d, grant reads = %d; the sampler is spinning", profiles, reads)
	}
}

func TestParseResetGrantSampleKeepsRedeemFields(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	sample, err := parseResetGrantSample([]byte(`{"cedar_ember":{"eligible":true,"cooldown_until":"`+at(now)+`","grants":[
		{"id":"bare","resets_total":1,"resets_left":1},
		{"id":"full","resets_total":1,"resets_left":1,"usable_now":true,"use_requires_limit":false,"gives_back_weekly":true,"percent_used":{"seven_day":12.5,"mystery":3}},
		{"id":"odd","resets_total":1,"resets_left":1,"percent_used":{"seven_day":12,"five_hour":-1}},
		{"id":"text","resets_total":1,"resets_left":1,"percent_used":{"seven_day":"12"}},
		{"id":"null","resets_total":1,"resets_left":1,"percent_used":{"seven_day":85,"five_hour":null}},
		{"id":"null-and-text","resets_total":1,"resets_left":1,"percent_used":{"seven_day":"12","five_hour":null}}]}}`), now)
	if err != nil {
		t.Fatal(err)
	}
	if !sample.eligible || sample.atLimit || !sample.cooldownUntil.Equal(now) {
		t.Fatalf("status = %+v", sample)
	}
	bare, full := sample.grants[0], sample.grants[1]
	if bare.id != "bare" || bare.usableNow || !bare.useRequiresLimit || bare.givesBackWeekly || len(bare.percentUsed) != 0 {
		t.Fatalf("defaults = %+v", bare)
	}
	if !full.usableNow || full.useRequiresLimit || !full.givesBackWeekly || !maps.Equal(full.percentUsed, map[string]float64{"seven_day": 12.5, "mystery": 3}) {
		t.Fatalf("explicit fields = %+v", full)
	}
	if len(sample.grants[2].percentUsed) != 0 || len(sample.grants[3].percentUsed) != 0 || len(sample.grants[5].percentUsed) != 0 {
		t.Fatalf("invalid percentages kept: %+v", sample.grants[2:])
	}
	if got := sample.grants[4].percentUsed; !maps.Equal(got, map[string]float64{"seven_day": 85}) {
		t.Fatalf("percentages beside a null window = %v; want seven_day kept", got)
	}
}
