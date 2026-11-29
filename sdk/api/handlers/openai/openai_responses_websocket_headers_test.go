package openai

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/MoeForge/moego/ojson"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/interfaces"
	internallogging "github.com/router-for-me/CLIProxyAPI/v8/internal/logging"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/api/handlers"
	coreauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
	coreexecutor "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/executor"
)

func TestResponsesWebsocketErrorMergesSynthesizedHeaders(t *testing.T) {
	for _, addon := range []http.Header{nil, {"Retry-After": {"900"}, "X-Upstream": {"retained"}}} {
		msg := &interfaces.ErrorMessage{StatusCode: http.StatusTooManyRequests, Addon: addon, Headers: http.Header{
			"Retry-After": {"60"}, "Anthropic-Ratelimit-Unified-Reset": {"1793974200"},
			"Set-Cookie": {"private=value"}, "Connection": {"X-Internal"}, "X-Internal": {"private"},
			"Content-Length": {"99"}, "Transfer-Encoding": {"chunked"},
			"Access-Control-Allow-Origin": {"*"}, "X-Cpa-Trace-Id": {"upstream"}, "X-Litellm-Test": {"gateway"},
			"X-Upstream": {},
		}}
		payload, err := buildResponsesWebsocketErrorPayload(msg)
		if err != nil {
			t.Fatal(err)
		}
		headers := ojson.GetBytes(payload, "headers")
		if headers.Get("Retry-After").String() != "60" || headers.Get("Anthropic-Ratelimit-Unified-Reset").String() != "1793974200" || headers.Get("X-Upstream").String() != addon.Get("X-Upstream") {
			t.Fatalf("payload=%s", payload)
		}
		for _, key := range []string{"Set-Cookie", "Connection", "X-Internal", "Content-Length", "Transfer-Encoding", "Access-Control-Allow-Origin", "X-Cpa-Trace-Id", "X-Litellm-Test"} {
			if headers.Get(key).Exists() {
				t.Fatalf("unfiltered %s: %s", key, payload)
			}
		}
		if addon != nil && addon.Get("Retry-After") != "900" {
			t.Fatal("mutated addon headers")
		}
	}
}

type poolExpiryWebsocketExecutor struct{ homeCallbackStreamExecutor }

func (*poolExpiryWebsocketExecutor) Execute(ctx context.Context, _ *coreauth.Auth, _ coreexecutor.Request, _ coreexecutor.Options) (coreexecutor.Response, error) {
	coreexecutor.MarkUpstreamAttempt(ctx)
	internallogging.SetResponseHeaders(ctx, http.Header{"Retry-After": {"17"}})
	hint := 30 * time.Second
	return coreexecutor.Response{}, websocketHintTestError{
		status: http.StatusTooManyRequests,
		msg:    `{"error":{"type":"usage_limit_reached","message":"usage limit reached"}}`,
		hint:   &hint,
	}
}

func TestResponsesWebsocketRetryAfterSurvivesPoolExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const provider = "claude"
		const model = "claude-websocket-pool-expiry-fixture"
		manager := coreauth.NewManager(nil, nil, nil)
		manager.SetRetryConfig(0, 0, 0)
		manager.RegisterExecutor(&poolExpiryWebsocketExecutor{homeCallbackStreamExecutor{provider: provider}})
		auth := &coreauth.Auth{ID: model, Provider: provider, Status: coreauth.StatusActive}
		registry.GetGlobalRegistry().RegisterClient(auth.ID, provider, []*registry.ModelInfo{{ID: model}})
		t.Cleanup(func() { registry.GetGlobalRegistry().UnregisterClient(auth.ID) })
		if _, err := manager.Register(context.Background(), auth); err != nil {
			t.Fatal(err)
		}
		_, err := manager.Execute(context.Background(), []string{provider}, coreexecutor.Request{Model: model}, coreexecutor.Options{})
		var refusal *coreauth.ProviderRefusalError
		var cooldown interface{ IsModelCooldown() bool }
		if !errors.As(err, &refusal) || refusal.ResponseHeaders().Get("Retry-After") != "17" ||
			!errors.As(err, &cooldown) || !cooldown.IsModelCooldown() {
			t.Fatalf("expected a pool cooldown wrapping a provider refusal, got %T: %v", err, err)
		}
		msg := handlers.ExecutionErrorMessage(err)
		assertRetryAfter := func(msg *interfaces.ErrorMessage, want string) {
			t.Helper()
			payload, buildErr := buildResponsesWebsocketErrorPayload(msg)
			if buildErr != nil {
				t.Fatal(buildErr)
			}
			if got := ojson.GetBytes(payload, "headers.Retry-After").String(); got != want {
				t.Errorf("WebSocket Retry-After = %q, want %q (%s)", got, want, payload)
			}
		}
		assertRetryAfter(msg, "30")
		time.Sleep(31 * time.Second)
		assertRetryAfter(msg, "17")
		assertRetryAfter(handlers.ExecutionErrorMessage(err), "17")
	})
}

type trustedWebsocketRetryAfter struct{ error }

func (trustedWebsocketRetryAfter) SafeResponseHeaders() http.Header {
	return http.Header{"Retry-After": {"30"}}
}

func TestResponsesWebsocketErrorKeepsSynthesizedRetryAfter(t *testing.T) {
	cause := errors.New("fixture refusal")
	for _, tc := range []struct {
		name, synthesized, reset, want string
		cause                          error
	}{
		{"synthesized", "900", "1793974200", "900", trustedWebsocketRetryAfter{cause}},
		{"synthesized without trusted deadline", "900", "1793974200", "900", cause},
		{"trusted fallback", "", "", "30", trustedWebsocketRetryAfter{cause}},
		{"raw fallback", "", "", "17", cause},
	} {
		t.Run(tc.name, func(t *testing.T) {
			msg := &interfaces.ErrorMessage{
				StatusCode: http.StatusTooManyRequests,
				Error:      tc.cause,
				Addon:      http.Header{"retry-after": {"17"}, "X-Upstream": {"retained"}},
				Headers:    make(http.Header),
			}
			if tc.synthesized != "" {
				msg.Headers.Set("Retry-After", tc.synthesized)
				msg.Headers.Set("Anthropic-Ratelimit-Unified-Reset", tc.reset)
			}
			payload, err := buildResponsesWebsocketErrorPayload(msg)
			if err != nil {
				t.Fatal(err)
			}
			headers := ojson.GetBytes(payload, "headers")
			retryKey, otherCase := "Retry-After", "retry-after"
			if tc.name == "raw fallback" {
				retryKey, otherCase = otherCase, retryKey
			}
			if headers.Get(retryKey).String() != tc.want || headers.Get(otherCase).Exists() ||
				headers.Get("Anthropic-Ratelimit-Unified-Reset").String() != tc.reset || headers.Get("X-Upstream").String() != "retained" {
				t.Fatalf("unexpected WebSocket headers: %s", headers.Raw)
			}
		})
	}
}
