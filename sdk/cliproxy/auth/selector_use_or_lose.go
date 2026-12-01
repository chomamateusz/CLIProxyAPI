package auth

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	cliproxyexecutor "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/executor"
)

const useOrLoseProbeInterval = time.Minute

type UseOrLoseSelector struct {
	ShortWindowCapPct      float64
	DrainEndingCredentials bool
	DrainEndingResets      bool

	mu         sync.Mutex
	probes     map[useOrLoseProbeKey]useOrLoseProbe
	lastPruned time.Time
}

type useOrLoseProbe struct {
	after     time.Time
	seen      time.Time
	attempted time.Time
}

type useOrLoseProbeKey struct {
	provider string
	id       string
	fable    bool
}

type useOrLoseWindow struct {
	reset       time.Time
	utilisation float64
	observed    time.Time
	hasUsage    bool
	rejected    bool
	allowed     bool
}

func (w useOrLoseWindow) usable(now time.Time) bool {
	active := w.reset.After(now) || w.reset.IsZero() && w.allowed && w.utilisation == 0 && w.observed.Add(quotaSampleIdleAge).After(now)
	return w.hasUsage && active && w.observed.Add(7*24*time.Hour).After(now)
}

type useOrLoseSample struct {
	window  useOrLoseWindow
	fable   bool
	sampled bool
	capped  bool
	atLimit bool
}

type useOrLoseSelectionModelsKey struct{}
type useOrLoseSamplerKey struct{}

func useOrLoseSelectionModel(ctx context.Context, auth *Auth, model string) string {
	if ctx != nil {
		models, _ := ctx.Value(useOrLoseSelectionModelsKey{}).(map[string]string)
		if resolved := models[auth.ID]; resolved != "" {
			return resolved
		}
	}
	return model
}

func (s *UseOrLoseSelector) effectiveShortWindowCapPct() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return (config.UseOrLoseConfig{ShortWindowCapPct: s.ShortWindowCapPct}).EffectiveShortWindowCapPct()
}

func (s *UseOrLoseSelector) Pick(ctx context.Context, provider, model string, opts cliproxyexecutor.Options, auths []*Auth) (*Auth, error) {
	return s.pick(ctx, provider, model, auths, time.Now())
}

func (s *UseOrLoseSelector) pick(ctx context.Context, provider, model string, auths []*Auth, now time.Time) (*Auth, error) {
	available, err := getSelectorAvailableAuthsAcrossPriorities(ctx, auths, provider, model, now)
	if err != nil {
		return nil, err
	}
	samples := make(map[*Auth]useOrLoseSample, len(available))
	for _, auth := range available {
		samples[auth] = s.sampleFor(auth, useOrLoseSelectionModel(ctx, auth, model), now)
	}
	ordered := make([]*Auth, 0, len(available))
	for _, auth := range auths {
		if _, ok := samples[auth]; ok {
			ordered = append(ordered, auth)
		}
	}
	ordered = preferUseOrLoseRoom(ordered, samples)
	ordered = highestPriorityAuths(ordered)
	ordered = preferCodexWebsocketAuths(ctx, provider, ordered)
	if len(ordered) == 0 {
		return nil, newAuthUnavailableError(time.Time{}, now)
	}
	var earliest time.Time
	for _, auth := range ordered {
		sample := samples[auth]
		if sample.sampled && !sample.window.reset.IsZero() && (earliest.IsZero() || sample.window.reset.Before(earliest)) {
			earliest = sample.window.reset
		}
	}
	tieUntil := earliest.Add(time.Hour)
	if earliest.Before(now) && s.drainsEndingCredentials() && s.drainsEndingResets() {
		tieUntil = now
	}
	selected := ordered[0]
	found := false
	for _, auth := range ordered {
		sample := samples[auth]
		// Anchor the tie group to the earliest reset; pairwise one-hour comparisons are not transitive.
		if !sample.sampled || !earliest.IsZero() && (sample.window.reset.IsZero() || sample.window.reset.After(tieUntil)) {
			continue
		}
		best := samples[selected].window
		if !found || sample.window.utilisation < best.utilisation || sample.window.utilisation == best.utilisation && sample.window.reset.Before(best.reset) {
			selected, found = auth, true
		}
	}
	selected = s.probeUnsampled(ctx, model, ordered, samples, selected, now)
	s.logPick(ctx, selected, useOrLoseSelectionModel(ctx, selected, model), "", now)
	return selected, nil
}

func (s *UseOrLoseSelector) sampleFor(auth *Auth, model string, now time.Time) useOrLoseSample {
	observations := quotaObservations(auth)
	var weekly, short useOrLoseWindow
	fableWindow := false
	atLimit := useOrLoseQuotaAtLimit(auth, model, now)
	creditsAvailable := false
	switch strings.ToLower(strings.TrimSpace(auth.Provider)) {
	case "claude":
		weekly, _ = useOrLoseClaudeWindow(observations, "7d")
		atLimit = atLimit || weekly.atLimit(now)
		if strings.Contains(strings.ToLower(model), "fable") {
			fable, _ := useOrLoseClaudeWindow(observations, "7d_oi")
			if fable.observed.Add(7 * 24 * time.Hour).After(now) {
				atLimit = atLimit || fable.atLimit(now)
			}
			if fable.usable(now) {
				weekly, fableWindow = fable, true
			}
		}
		short, _ = useOrLoseClaudeWindow(observations, "5h")
	case "codex":
		if quota, ok := freshestQuotaObservation(observations, "X-Codex-Credits-Has-Credits", "X-Codex-Credits-Unlimited", "X-Codex-Credits-Balance"); ok && quota.ObservedAt.Add(7*24*time.Hour).After(now) {
			hasCredits := quotaSignalBool(quota.Signals["X-Codex-Credits-Has-Credits"])
			unlimited := quotaSignalBool(quota.Signals["X-Codex-Credits-Unlimited"])
			balance, _ := quotaSignalNumber(quota.Signals["X-Codex-Credits-Balance"])
			creditsAvailable = unlimited != nil && *unlimited || hasCredits != nil && *hasCredits || hasCredits == nil && balance > 0
		}
		for _, prefix := range []string{"X-Codex-Primary-", "X-Codex-Secondary-"} {
			quota, ok := freshestQuotaObservation(observations, prefix+"Used-Percent")
			if !ok {
				continue
			}
			minutes, _ := quotaSignalNumber(quota.Signals[prefix+"Window-Minutes"])
			window := useOrLoseWindow{observed: quota.ObservedAt}
			window.utilisation, window.hasUsage = quotaSignalNumber(quota.Signals[prefix+"Used-Percent"])
			window.utilisation /= 100
			window.reset, _ = quotaSignalReset(quota.Signals[prefix+"Reset-At"])
			if window.reset.IsZero() {
				if after, ok := quotaSignalDuration(quota.Signals[prefix+"Reset-After-Seconds"], time.Second); ok {
					window.reset = quota.ObservedAt.Add(after)
				}
			}
			switch minutes {
			case 7 * 24 * 60:
				weekly = window
			case 5 * 60:
				short = window
			}
		}
	}
	shortActive := short.reset.After(now) || short.reset.IsZero() && short.observed.Add(5*time.Hour).After(now)
	capPct := s.effectiveShortWindowCapPct()
	return s.drainEndingCredential(auth, useOrLoseSample{
		window:  weekly,
		fable:   fableWindow,
		sampled: weekly.usable(now),
		capped:  !creditsAvailable && shortActive && (short.hasUsage && short.utilisation >= capPct/100 || short.rejected),
		atLimit: !creditsAvailable && (atLimit || weekly.atLimit(now)),
	}, now)
}

func useOrLoseQuotaAtLimit(auth *Auth, model string, now time.Time) bool {
	authAtLimit := auth.Quota.Exceeded && auth.Quota.NextRecoverAt.After(now)
	if authAtLimit && auth.Quota.Reason == "credential_quota" {
		return true
	}
	modelKey := canonicalModelLookupKey(model)
	var latestModelRecover time.Time
	for stateModel, state := range auth.ModelStates {
		if state == nil || !state.Quota.Exceeded || !state.Quota.NextRecoverAt.After(now) {
			continue
		}
		if modelKey != "" && modelStateLookupKey(auth, stateModel) == modelKey {
			return true
		}
		if state.Quota.NextRecoverAt.After(latestModelRecover) {
			latestModelRecover = state.Quota.NextRecoverAt
		}
	}
	return authAtLimit && auth.Quota.NextRecoverAt.After(latestModelRecover)
}

func (w useOrLoseWindow) atLimit(now time.Time) bool {
	return w.reset.After(now) && (w.hasUsage && w.utilisation >= 1 || w.rejected)
}

func useOrLoseClaudeWindow(observations []QuotaState, name string) (useOrLoseWindow, bool) {
	prefix := "Anthropic-Ratelimit-Unified-" + name + "-"
	quota, ok := freshestQuotaObservation(observations, prefix+"Utilization", prefix+"Reset", prefix+"Status")
	window := useOrLoseWindow{observed: quota.ObservedAt}
	window.utilisation, window.hasUsage = quotaSignalNumber(quota.Signals[prefix+"Utilization"])
	window.reset, _ = quotaSignalReset(quota.Signals[prefix+"Reset"])
	window.rejected = strings.EqualFold(strings.TrimSpace(quota.Signals[prefix+"Status"]), "rejected")
	window.allowed = strings.EqualFold(strings.TrimSpace(quota.Signals[prefix+"Status"]), "allowed")
	return window, ok
}

func preferUseOrLoseRoom(auths []*Auth, samples map[*Auth]useOrLoseSample) []*Auth {
	room := make([]*Auth, 0, len(auths))
	cappedOnly := make([]*Auth, 0, len(auths))
	for _, auth := range auths {
		sample := samples[auth]
		if sample.atLimit {
			continue
		}
		if sample.capped {
			cappedOnly = append(cappedOnly, auth)
		} else {
			room = append(room, auth)
		}
	}
	if len(room) != 0 {
		return room
	}
	if len(cappedOnly) != 0 {
		return cappedOnly
	}
	return auths
}

func (s *UseOrLoseSelector) probeUnsampled(ctx context.Context, model string, auths []*Auth, samples map[*Auth]useOrLoseSample, selected *Auth, now time.Time) *Auth {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.probes == nil {
		s.probes = make(map[useOrLoseProbeKey]useOrLoseProbe)
	}
	keyFor := func(auth *Auth) useOrLoseProbeKey {
		return useOrLoseProbeKey{provider: strings.ToLower(strings.TrimSpace(auth.Provider)), id: auth.ID, fable: strings.Contains(strings.ToLower(useOrLoseSelectionModel(ctx, auth, model)), "fable")}
	}
	var sampler *quotaSampler
	if ctx != nil {
		sampler, _ = ctx.Value(useOrLoseSamplerKey{}).(*quotaSampler)
	}
	var probe *Auth
	var oldest useOrLoseProbe
	for _, auth := range auths {
		key := keyFor(auth)
		if key.provider != "claude" && key.provider != "codex" {
			continue
		}
		if samples[auth].sampled {
			delete(s.probes, key)
			continue
		}
		if sampler.pending(auth) {
			continue
		}
		entry, seen := s.probes[key]
		if !seen {
			entry.after = now
			window := samples[auth].window
			best := samples[selected]
			if best.sampled && window.reset.After(best.window.reset.Add(time.Hour)) {
				entry.after = now.Add(useOrLoseProbeInterval)
			}
		}
		entry.seen = now
		s.probes[key] = entry
		if !entry.after.After(now) && (probe == nil || entry.after.Before(oldest.after) || entry.after.Equal(oldest.after) && entry.attempted.Before(oldest.attempted)) {
			probe, oldest = auth, entry
		}
	}
	if probe != nil {
		selected = probe
	}
	if key := keyFor(selected); !samples[selected].sampled && (key.provider == "claude" || key.provider == "codex") {
		s.probes[key] = useOrLoseProbe{after: now.Add(useOrLoseProbeInterval), seen: now, attempted: now}
	}
	if now.Sub(s.lastPruned) >= useOrLoseProbeInterval {
		for key, entry := range s.probes {
			if entry.seen.Before(now.Add(-10 * time.Minute)) {
				delete(s.probes, key)
			}
		}
		s.lastPruned = now
	}
	return selected
}

func (s *SessionAffinitySelector) preservesTransientFailures() bool {
	_, useOrLose := s.fallback.(*UseOrLoseSelector)
	return s.rebindOnQuotaOnly || s.rebindOnNever || useOrLose
}

func updateUseOrLoseSelector(current, replacement Selector) bool {
	if affinity, ok := current.(*SessionAffinitySelector); ok {
		next, ok := replacement.(*SessionAffinitySelector)
		if !ok || affinity.cache.ttl != next.cache.ttl || affinity.subagentAffinity != next.subagentAffinity || affinity.rebindOnQuotaOnly != next.rebindOnQuotaOnly || affinity.rebindOnNever != next.rebindOnNever {
			return false
		}
		current, replacement = affinity.fallback, next.fallback
	}
	old, ok := current.(*UseOrLoseSelector)
	if !ok {
		return false
	}
	next, ok := replacement.(*UseOrLoseSelector)
	if !ok {
		return false
	}
	capPct := next.effectiveShortWindowCapPct()
	drain := next.drainsEndingCredentials()
	drainResets := next.drainsEndingResets()
	old.mu.Lock()
	old.ShortWindowCapPct = capPct
	old.DrainEndingCredentials = drain
	old.DrainEndingResets = drainResets
	old.mu.Unlock()
	return true
}

func (s *UseOrLoseSelector) logPick(ctx context.Context, auth *Auth, model, reason string, now time.Time) {
	sample := s.sampleFor(auth, model, now)
	if reason == "" {
		switch {
		case sample.atLimit:
			reason = "at-limit"
		case sample.capped:
			reason = "capped"
		case !sample.sampled:
			reason = "unsampled-probe"
		default:
			reason = "room"
		}
	}
	reset, usage := "unknown", "unknown"
	if !sample.window.reset.IsZero() {
		reset = sample.window.reset.UTC().Format(time.RFC3339)
	}
	if sample.window.hasUsage {
		usage = fmt.Sprintf("%.2f", sample.window.utilisation*100)
	}
	selectorLogEntry(ctx).Infof("use-or-lose pick: auth=%s binding-reset=%s utilisation=%s reason=%s", auth.ID, reset, usage, reason)
}

func (s *SessionAffinitySelector) logUseOrLoseAffinity(ctx context.Context, auth *Auth, model string, now time.Time) {
	if selector, ok := s.fallback.(*UseOrLoseSelector); ok {
		selector.logPick(ctx, auth, useOrLoseSelectionModel(ctx, auth, model), "affinity-kept", now)
	}
}
