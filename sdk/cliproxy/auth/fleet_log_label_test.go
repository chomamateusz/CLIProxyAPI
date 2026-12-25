package auth

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"strings"
	"syscall"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"
)

type unwritableAuthStore struct{ path string }

func (s *unwritableAuthStore) List(context.Context) ([]*Auth, error) { return nil, nil }

func (s *unwritableAuthStore) Save(context.Context, *Auth) (string, error) {
	return "", &fs.PathError{Op: "open", Path: s.path, Err: syscall.EACCES}
}

func (s *unwritableAuthStore) Delete(context.Context, string) error { return nil }

func TestSamplerLogsHideTheCredentialID(t *testing.T) {
	const id, email = "claude-someone@example.com.json", "someone@example.com"
	now := time.Now()
	headers := func(used string) http.Header {
		h := make(http.Header)
		h.Set("Anthropic-Ratelimit-Unified-7d-Utilization", used)
		h.Set("Anthropic-Ratelimit-Unified-7d-Status", "allowed")
		h.Set("Anthropic-Ratelimit-Unified-7d-Reset", now.Add(time.Hour).Format(time.RFC3339))
		return h
	}
	ended := func(t *testing.T, m *Manager) {
		t.Helper()
		base, _ := m.GetByID(id)
		sample, err := parseSubscriptionSample("claude", []byte(claudeProfileBody("canceled", "2026-10-07T21:09:56Z", "claude_max")), time.Now())
		if err != nil {
			t.Fatal(err)
		}
		m.applySubscriptionSample(context.Background(), base, sample)
	}
	for _, tc := range []struct {
		name  string
		store Store
		run   func(*testing.T, *Manager, *Auth)
		want  string
	}{
		{name: "subscription and grant failures", want: "reset grant sample failed", run: func(_ *testing.T, m *Manager, a *Auth) {
			m.subscriptionSampler.finish(context.Background(), a, &subscriptionSampleJob{}, true, errors.New("status 502"), errors.New("status 502"))
		}},
		{name: "missing grant block", want: "reset grant sample: ", run: func(_ *testing.T, m *Manager, a *Auth) {
			m.subscriptionSampler.finish(context.Background(), a, &subscriptionSampleJob{}, true, nil, errResetGrantNoBlock)
		}},
		{name: "billing anchor failure", want: "subscription sample failed", run: func(_ *testing.T, m *Manager, _ *Auth) {
			m.LatestSubscriptionBillingAnchor(context.Background(), id)
		}},
		{name: "end transition", want: "credential end changed by provider sample", run: func(t *testing.T, m *Manager, _ *Auth) { ended(t, m) }},
		{name: "end not stored", want: "failed to store provider credential end", run: func(t *testing.T, m *Manager, a *Auth) {
			m.mu.Lock()
			m.authEpochs[id] = a.RegistrationEpoch + 1
			m.mu.Unlock()
			ended(t, m)
		}},
		{name: "usage sampled", want: "quota sampled", run: func(_ *testing.T, m *Manager, a *Auth) {
			m.quotaSampler.finish(context.Background(), a, &quotaSampleJob{}, headers("0.1"), nil, time.Now(), time.Now())
		}},
		{name: "usage read failure", want: "quota sample failed", run: func(_ *testing.T, m *Manager, a *Auth) {
			m.quotaSampler.finish(context.Background(), a, &quotaSampleJob{}, nil, errors.New("status 502"), time.Now(), time.Now())
		}},
		{name: "recovery not stored", store: &unwritableAuthStore{path: "/auths/" + id}, want: "failed to persist quota recovery", run: func(_ *testing.T, m *Manager, _ *Auth) {
			m.mu.Lock()
			a := m.auths[id]
			until := time.Now().Add(72 * time.Hour)
			a.Status, a.Unavailable, a.NextRetryAfter = StatusError, true, until
			a.UpdatedAt = time.Now().Add(-time.Hour)
			a.Quota = QuotaState{Exceeded: true, Reason: "credential_quota", NextRecoverAt: until}
			base := a.Clone()
			m.mu.Unlock()
			m.applyQuotaSample(context.Background(), base, headers("0.1"), time.Now())
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := NewManager(nil, nil, nil)
			m.SetRoundTripperProvider(samplerTransport(func(*http.Request) (*http.Response, error) {
				return nil, errors.New("connection reset")
			}))
			registerAuths(t, m, subscriptionAuth(id, "claude", nil))
			if tc.store != nil {
				m.mu.Lock()
				m.store = tc.store
				m.mu.Unlock()
			}
			a, _ := m.GetByID(id)
			level := log.GetLevel()
			log.SetLevel(log.DebugLevel)
			defer log.SetLevel(level)
			hook := logtest.NewLocal(log.StandardLogger())
			defer hook.Reset()
			tc.run(t, m, a)

			found := false
			for _, entry := range hook.AllEntries() {
				line, err := entry.String()
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(line, email) {
					t.Errorf("log line contains the credential id: %s", line)
				}
				found = found || strings.Contains(line, tc.want) && strings.Contains(line, m.fleetLogLabel("claude", id))
			}
			if !found {
				t.Fatalf("no %q line with the opaque label in %d entries", tc.want, len(hook.AllEntries()))
			}
		})
	}
}
