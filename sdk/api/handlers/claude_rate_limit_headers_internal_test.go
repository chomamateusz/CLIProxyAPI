package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/interfaces"
	internallogging "github.com/router-for-me/CLIProxyAPI/v8/internal/logging"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
	coreauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
	coreexecutor "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/executor"
	sdkconfig "github.com/router-for-me/CLIProxyAPI/v8/sdk/config"
)

func TestClaudeRateLimitHTTPTransientBackoff(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, scenario := range []string{"transient 429", "transient with rejected window", "quota cooldown"} {
		t.Run(scenario, func(t *testing.T) {
			const model = "claude-sonnet-5-5"
			reset := time.Now().Truncate(time.Second).Add(10 * time.Minute)
			upstream := http.Header{"Retry-After": {"17"}, "Anthropic-Ratelimit-Unified-Status": {"allowed_warning"}, "Anthropic-Ratelimit-Unified-Reset": {"9999999999"}}
			manager := coreauth.NewManager(nil, nil, nil)
			manager.RegisterExecutor(&modelExecutionCaptureExecutor{provider: "claude"})
			auth := &coreauth.Auth{ID: "transient", Provider: "claude", Status: coreauth.StatusActive, Unavailable: true, NextRetryAfter: reset, LastError: &coreauth.Error{HTTPStatus: http.StatusTooManyRequests}}
			claim := "five_hour"
			switch scenario {
			case "transient with rejected window":
				auth.Quota.ObservedAt = time.Now()
				auth.Quota.Signals = map[string]string{"Anthropic-Ratelimit-Unified-5h-Status": "rejected", "Anthropic-Ratelimit-Unified-5h-Reset": strconv.FormatInt(reset.Unix(), 10)}
			case "quota cooldown":
				auth.Quota = coreauth.QuotaState{Exceeded: true, Reason: "credential_quota", NextRecoverAt: reset}
			}
			if _, err := manager.Register(context.Background(), auth); err != nil {
				t.Fatal(err)
			}
			registry.GetGlobalRegistry().RegisterClient(auth.ID, "claude", []*registry.ModelInfo{{ID: model}})
			t.Cleanup(func() { registry.GetGlobalRegistry().UnregisterClient(auth.ID) })
			base := NewBaseAPIHandlers(&sdkconfig.SDKConfig{PassthroughHeaders: true}, manager)
			router := gin.New()
			router.POST("/v1/chat/completions", func(c *gin.Context) {
				err := modelExecutionStatusHeaderError{statusCode: http.StatusTooManyRequests, message: "request throttled", headers: upstream}
				msg := base.executionErrorMessage(c.Request.Context(), []string{"claude"}, coreexecutor.Request{Model: model}, coreexecutor.Options{}, err)
				base.WriteErrorResponse(c, msg)
			})
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil))
			if recorder.Code != http.StatusTooManyRequests {
				t.Fatalf("status=%d", recorder.Code)
			}
			if scenario == "transient 429" {
				for key, values := range upstream {
					if recorder.Header().Get(key) != values[0] {
						t.Fatalf("changed %s: %s", key, recorder.Header().Get(key))
					}
				}
				if recorder.Header().Get("Anthropic-Ratelimit-Unified-Representative-Claim") != "" {
					t.Fatal("synthesized quota claim for transient backoff")
				}
			} else {
				for key, want := range map[string]string{"Anthropic-Ratelimit-Unified-Status": "rejected", "Anthropic-Ratelimit-Unified-Reset": strconv.FormatInt(reset.Unix(), 10), "Anthropic-Ratelimit-Unified-Representative-Claim": claim} {
					if recorder.Header().Get(key) != want {
						t.Fatalf("%s=%s, want %s", key, recorder.Header().Get(key), want)
					}
				}
			}
			t.Logf("%s headers: anthropic-ratelimit-unified-status=%s anthropic-ratelimit-unified-reset=%s anthropic-ratelimit-unified-representative-claim=%q Retry-After=%s", scenario, recorder.Header().Get("Anthropic-Ratelimit-Unified-Status"), recorder.Header().Get("Anthropic-Ratelimit-Unified-Reset"), recorder.Header().Get("Anthropic-Ratelimit-Unified-Representative-Claim"), recorder.Header().Get("Retry-After"))
		})
	}
}

type expiringRefusal struct {
	modelExecutionStatusHeaderError
}

func (expiringRefusal) RetryAfter() *time.Duration {
	hint := 30 * time.Second
	return &hint
}

func TestDirectProviderRefusalRetryAfterSurvivesPoolExpiry(t *testing.T) {
	gin.SetMode(gin.TestMode)
	synctest.Test(t, func(t *testing.T) {
		const provider = "claude"
		const model = "claude-pool-expiry-fixture"
		base := newModelExecutionHandler(t, model, &modelExecutionCaptureExecutor{
			provider: provider,
			execute: func(ctx context.Context, _ *coreauth.Auth, _ coreexecutor.Request, _ coreexecutor.Options) (coreexecutor.Response, error) {
				coreexecutor.MarkUpstreamAttempt(ctx)
				internallogging.SetResponseHeaders(ctx, http.Header{"Retry-After": {"17"}})
				return coreexecutor.Response{}, expiringRefusal{modelExecutionStatusHeaderError{
					statusCode: http.StatusTooManyRequests, message: `{"error":{"type":"usage_limit_reached","message":"usage limit reached"}}`,
				}}
			},
		}, &sdkconfig.SDKConfig{})
		base.AuthManager.SetRetryConfig(0, 0, 0)
		_, err := base.AuthManager.Execute(context.Background(), []string{provider}, coreexecutor.Request{Model: model}, coreexecutor.Options{})
		var refusal *coreauth.ProviderRefusalError
		var cooldown interface{ IsModelCooldown() bool }
		if !errors.As(err, &refusal) || refusal.ResponseHeaders().Get("Retry-After") != "17" ||
			!errors.As(err, &cooldown) || !cooldown.IsModelCooldown() {
			t.Fatalf("expected a pool cooldown wrapping a provider refusal, got %T: %v", err, err)
		}
		retryAfter := func(msg *interfaces.ErrorMessage) string {
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			base.WriteDirectResponseHeaders(c, msg)
			return recorder.Header().Get("Retry-After")
		}
		before := executionErrorMessage(err)
		if got := retryAfter(before); got != "30" {
			t.Fatalf("live pool Retry-After = %q, want 30", got)
		}
		time.Sleep(31 * time.Second)
		if got := retryAfter(before); got != "17" {
			t.Errorf("Retry-After for an already constructed response = %q, want 17", got)
		}
		if got := retryAfter(executionErrorMessage(err)); got != "17" {
			t.Errorf("Retry-After for a newly constructed response = %q, want 17", got)
		}
		if got := modelExecutionStreamErrorFromMessage(before).Headers.Get("Retry-After"); got != "17" {
			t.Errorf("Retry-After for a model stream response = %q, want 17", got)
		}
	})
}

type trustedRefusalRetryAfter struct{ error }

func (e trustedRefusalRetryAfter) Unwrap() error { return e.error }

func (trustedRefusalRetryAfter) SafeResponseHeaders() http.Header {
	return http.Header{"Retry-After": {"30"}}
}

func TestDirectProviderRefusalKeepsSynthesizedRetryAfter(t *testing.T) {
	const model = "header-priority-fixture-model"
	const body = "{\"error\":\"fixture refusal\"}"
	base := newModelExecutionHandler(t, model, &modelExecutionCaptureExecutor{
		provider: "header-priority-fixture-provider",
		execute: func(ctx context.Context, _ *coreauth.Auth, _ coreexecutor.Request, _ coreexecutor.Options) (coreexecutor.Response, error) {
			internallogging.SetResponseHeaders(ctx, http.Header{"Retry-After": {"17"}})
			return coreexecutor.Response{}, modelExecutionStatusHeaderError{statusCode: http.StatusTooManyRequests, message: body}
		},
	}, &sdkconfig.SDKConfig{PassthroughHeaders: true})
	_, err := base.AuthManager.Execute(context.Background(), []string{"header-priority-fixture-provider"}, coreexecutor.Request{Model: model}, coreexecutor.Options{})
	var refusal *coreauth.ProviderRefusalError
	if !errors.As(err, &refusal) || refusal.ResponseHeaders().Get("Retry-After") != "17" {
		t.Fatalf("expected provider refusal with a raw Retry-After, got %v", err)
	}
	for _, tc := range []struct {
		name, synthesized, reset, want string
		cause                          error
	}{
		{"synthesized", "900", "1793974200", "900", trustedRefusalRetryAfter{refusal}},
		{"trusted fallback", "", "", "30", trustedRefusalRetryAfter{refusal}},
		{"raw fallback", "", "", "17", refusal},
	} {
		t.Run(tc.name, func(t *testing.T) {
			msg := executionErrorMessage(tc.cause)
			msg.Addon = http.Header{"retry-after": {"18"}, "X-Upstream": {"retained"}}
			if tc.synthesized != "" {
				msg.Headers.Set("Retry-After", tc.synthesized)
				msg.Headers.Set("Anthropic-Ratelimit-Unified-Reset", tc.reset)
			}
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
			base.WriteErrorResponse(c, msg)
			if recorder.Code != http.StatusTooManyRequests || recorder.Body.String() != body {
				t.Fatalf("refusal status=%d body=%q", recorder.Code, recorder.Body.String())
			}
			if got := recorder.Header().Values("Retry-After"); len(got) != 1 || got[0] != tc.want {
				t.Fatalf("Retry-After = %v; want [%s]", got, tc.want)
			}
			if got := recorder.Header().Get("Anthropic-Ratelimit-Unified-Reset"); got != tc.reset || recorder.Header().Get("X-Upstream") != "retained" {
				t.Fatalf("unexpected HTTP headers: %v", recorder.Header())
			}
		})
	}
}
