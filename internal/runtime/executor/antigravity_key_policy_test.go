package executor

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/access"
	cliproxyauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
	cliproxyexecutor "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/executor"
	sdktranslator "github.com/router-for-me/CLIProxyAPI/v8/sdk/translator"
)

func TestAntigravityKeyPolicyChecksSelectedVariant(t *testing.T) {
	for _, tc := range []struct {
		name    string
		refresh bool
		policy  *access.KeyPolicy
	}{
		{name: "unrestricted"},
		{name: "explicit public alias", policy: &access.KeyPolicy{Models: []string{"public-fixture-model"}}},
		{name: "excluded", policy: &access.KeyPolicy{ExcludedModels: []string{reviewLow}}},
		{name: "excluded after refresh", refresh: true, policy: &access.KeyPolicy{ExcludedModels: []string{reviewLow}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			useFakeAntigravityKVClient(t, newFakeAntigravityKVClient(), true, nil)
			credential := newIssue7865TestAuth(t.Name())
			credential.Metadata["disable_cooling"] = true
			catalogAuth := credential
			if tc.refresh {
				credential.Metadata["expired"] = time.Now().Add(-time.Hour).Format(time.RFC3339)
				catalogAuth = credential.Clone()
				catalogAuth.Metadata["refresh_token"] = "fixture-refreshed-grant"
			}
			if !cliproxyauth.StoreAntigravityModelCatalog(t.Context(), catalogAuth, map[string]string{reviewHigh: "HIGH_ENUM", reviewLow: "LOW_ENUM"}, map[string]map[string]int{reviewGroup: {"low": 50000, "high": 60000}}, nil) {
				t.Fatal("could not store fixture catalog")
			}
			var refreshed bool
			ctx := context.WithValue(t.Context(), "cliproxy.roundtripper", roundTripperFunc(func(r *http.Request) (*http.Response, error) {
				if r.URL.Path != "/token" || !tc.refresh || refreshed {
					return nil, errors.New("unexpected transport call")
				}
				refreshed = true
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"access_token":"fixture-refreshed-access","refresh_token":"fixture-refreshed-grant","expires_in":3600}`))}, nil
			}))
			ctx = access.WithKeyPolicy(ctx, tc.policy)
			e := NewAntigravityExecutor(&config.Config{})
			req := cliproxyexecutor.Request{Model: reviewHigh, Payload: []byte(`{"reasoning_effort":"low","messages":[{"role":"user","content":"hi"}]}`)}
			opts := cliproxyexecutor.Options{
				SourceFormat: sdktranslator.FormatOpenAI,
				Metadata:     map[string]any{cliproxyexecutor.RequestedModelMetadataKey: "public-fixture-model"},
			}
			prepared, err := e.prepareAntigravityRequest(ctx, credential, req, opts, reviewHigh, false, false)
			if refreshed != tc.refresh {
				t.Fatalf("token refreshed = %t, want %t", refreshed, tc.refresh)
			}
			if tc.policy != nil && len(tc.policy.ExcludedModels) != 0 {
				var status interface{ StatusCode() int }
				if !errors.As(err, &status) || status.StatusCode() != http.StatusForbidden || prepared.model.ID == reviewLow {
					t.Fatalf("expected variant rejection before translation, got model %q, error %v", prepared.model.ID, err)
				}
				return
			}
			if err != nil || prepared.model.ID != reviewLow {
				t.Fatalf("expected allowed variant, got model %q, error %v", prepared.model.ID, err)
			}
		})
	}
}
