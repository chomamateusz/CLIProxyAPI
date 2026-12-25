package auth

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/MoeForge/moego/ojson"
	internalconfig "github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/constant"
	log "github.com/sirupsen/logrus"
)

const (
	claudeOrganizationsEndpoint = "https://api.anthropic.com/api/organizations/"
	resetGrantProgram           = "cedar_ember"
	autoRedeemTimeout           = 25 * time.Second
	autoRedeemRetryDelay        = 2 * time.Minute
	autoRedeemMaxAttempts       = 3
	autoRedeemPendingGrace      = 10 * time.Minute
	autoRedeemMinRecheck        = time.Minute
	autoRedeemMaxRecheck        = 5 * time.Minute
	autoRedeemFinalRecheckLead  = 30 * time.Second
	autoRedeemQuotaBarMaxAge    = 30 * time.Minute

	redeemResultReset               = "reset"
	redeemResultAlreadyUsed         = "already_used"
	redeemResultRateLimited         = "rate_limited"
	redeemResultAuthError           = "auth_error"
	redeemResultUnknown             = "unknown"
	redeemResultSpent               = "spent"
	redeemResultGrantGone           = "grant_gone"
	redeemResultOrganizationChanged = "organization_changed"
	redeemResultNotSent             = "not_sent"
)

var (
	redeemProviderResults = []string{redeemResultReset, redeemResultAlreadyUsed, "not_limited", "cooldown", "ineligible", "unavailable"}
	resetGrantQuotaBars   = map[string]string{"five_hour": "session_5h", resetGrantWindowWeekly: "weekly_all", resetGrantWindowFable: "weekly_fable"}
)

type autoRedeemSettings struct {
	enabled     bool
	lead        time.Duration
	minUsagePct float64
}

func autoRedeemSettingsFor(cfg *internalconfig.Config) autoRedeemSettings {
	var routing internalconfig.UseOrLoseConfig
	if cfg != nil {
		routing = cfg.Routing.UseOrLose
	}
	return autoRedeemSettings{
		enabled:     routing.EffectiveAutoRedeemExpiringResets(),
		lead:        time.Duration(routing.EffectiveAutoRedeemBeforeExpiryMinutes()) * time.Minute,
		minUsagePct: routing.EffectiveAutoRedeemMinUsagePct(),
	}
}

func (m *Manager) autoRedeemSettings() autoRedeemSettings {
	if m == nil {
		return autoRedeemSettings{}
	}
	cfg, _ := m.runtimeConfig.Load().(*internalconfig.Config)
	return autoRedeemSettingsFor(cfg)
}

func (s autoRedeemSettings) recheckInterval() time.Duration {
	return min(autoRedeemMaxRecheck, max(autoRedeemMinRecheck, s.lead/6))
}

type redeemGate struct {
	mu     sync.Mutex
	ctx    context.Context
	cancel context.CancelFunc
}

func (g *redeemGate) set(enabled bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	switch {
	case enabled && g.ctx == nil:
		g.ctx, g.cancel = context.WithCancel(context.Background())
	case !enabled && g.ctx != nil:
		g.cancel()
		g.ctx, g.cancel = nil, nil
	}
}

func (g *redeemGate) enter(parent context.Context) (context.Context, func(), bool) {
	g.mu.Lock()
	enablement := g.ctx
	g.mu.Unlock()
	if enablement == nil || parent.Err() != nil {
		return nil, nil, false
	}
	ctx, cancel := context.WithCancel(enablement)
	detach := context.AfterFunc(parent, cancel)
	return ctx, func() {
		detach()
		cancel()
	}, true
}

type redeemKey struct {
	authID  string
	grantID string
	endsAt  int64
}

func redeemKeyFor(authID string, grant resetGrant) redeemKey {
	return redeemKey{authID: authID, grantID: grant.id, endsAt: grant.endsAt.Round(time.Minute).Unix()}
}

type redeemOperation struct {
	requestID        string
	organizationUUID string
	endsAt           time.Time
	resetsLeft       int
	usagePct         *float64
	attempts         int
	nextRetry        time.Time
	result           string
	settled          bool
}

type redeemLedger struct {
	mu         sync.Mutex
	busy       map[string]bool
	operations map[redeemKey]redeemOperation
}

func (l *redeemLedger) acquire(authID string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.busy[authID] {
		return false
	}
	if l.busy == nil {
		l.busy = make(map[string]bool)
	}
	l.busy[authID] = true
	return true
}

func (l *redeemLedger) release(authID string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.busy, authID)
}

func (l *redeemLedger) store(key redeemKey, operation redeemOperation) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.operations == nil {
		l.operations = make(map[redeemKey]redeemOperation)
	}
	l.operations[key] = operation
}

func (l *redeemLedger) drop(key redeemKey) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.operations, key)
}

func (l *redeemLedger) prune(now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for key, operation := range l.operations {
		if !operation.endsAt.Add(autoRedeemPendingGrace).After(now) {
			delete(l.operations, key)
		}
	}
}

func (l *redeemLedger) pending(authID string, now time.Time) (redeemKey, redeemOperation, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for key, operation := range l.operations {
		if key.authID == authID && !operation.settled && operation.endsAt.Add(autoRedeemPendingGrace).After(now) {
			return key, operation, true
		}
	}
	return redeemKey{}, redeemOperation{}, false
}

func (l *redeemLedger) settled(key redeemKey) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.operations[key].settled
}

func (s *subscriptionSampler) redeemDue(a *Auth, job *subscriptionSampleJob, now time.Time) time.Time {
	settings := s.manager.autoRedeemSettings()
	if !settings.enabled || a.resetGrants == nil || !resetGrantSampleEligible(a, now) {
		return time.Time{}
	}
	if _, operation, ok := s.redeems.pending(a.ID, now); ok {
		return laterTime(now, laterTime(operation.nextRetry, job.redeemAttempt.Add(autoRedeemRetryDelay)))
	}
	attempt := job.redeemAttempt
	if job.redeemSettings != settings {
		attempt = time.Time{}
	}
	var due time.Time
	for _, grant := range a.resetGrants.grants {
		if grant.resetsLeft <= 0 || grant.paused || !grant.endsAt.After(now) || s.redeems.settled(redeemKeyFor(a.ID, grant)) {
			continue
		}
		wake := laterTime(grant.endsAt.Add(-settings.lead), grant.startsAt)
		if !attempt.Before(wake) {
			wake = attempt.Add(settings.recheckInterval())
			if final := grant.endsAt.Add(-autoRedeemFinalRecheckLead); !wake.Before(grant.endsAt) && attempt.Before(final) {
				wake = final
			}
		}
		wake = laterTime(now, wake)
		if wake.Before(grant.endsAt) && (due.IsZero() || wake.Before(due)) {
			due = wake
		}
	}
	return due
}

func laterTime(first, second time.Time) time.Time {
	if second.After(first) {
		return second
	}
	return first
}

func (g resetGrant) hasNoUsage() bool {
	if !g.givesBackWeekly {
		return false
	}
	windows := g.clears
	if len(windows) == 0 {
		windows = slices.Collect(maps.Keys(g.percentUsed))
	}
	reported := false
	for _, window := range windows {
		percent, known := g.percentUsed[window]
		if percent != 0 {
			return false
		}
		reported = reported || known
	}
	return reported
}

func (g resetGrant) clearedUsagePct(a *Auth, now time.Time) *float64 {
	bars := QuotaLimitsForAuth(a).Bars
	var highest *float64
	for _, window := range g.clears {
		percent, known := g.percentUsed[window]
		if !known {
			percent, known = freshQuotaBarPercent(bars, resetGrantQuotaBars[window], now)
		}
		if known && (highest == nil || percent > *highest) {
			highest = &percent
		}
	}
	return highest
}

func freshQuotaBarPercent(bars []QuotaBar, id string, now time.Time) (float64, bool) {
	for _, bar := range bars {
		if bar.ID == id && bar.Percent != nil && bar.ResetsAt.After(now) && now.Sub(bar.SampledAt) <= autoRedeemQuotaBarMaxAge {
			return *bar.Percent, true
		}
	}
	return 0, false
}

func (s autoRedeemSettings) usageMet(usage *float64) bool {
	if usage == nil {
		return false
	}
	return *usage > 0 && *usage >= s.minUsagePct
}

func (s autoRedeemSettings) allows(sample *resetGrantSample, grant resetGrant, usage *float64, now time.Time) bool {
	switch {
	case !s.enabled, !sample.eligible, sample.cooldownUntil.After(now):
		return false
	case !grant.usable(now), !grant.usableNow, grant.endsAt.IsZero(), grant.endsAt.Sub(now) > s.lead:
		return false
	case grant.useRequiresLimit && !sample.atLimit, grant.hasNoUsage():
		return false
	default:
		return sample.atLimit || s.usageMet(usage)
	}
}

func (l *redeemLedger) choose(a *Auth, sample *resetGrantSample, settings autoRedeemSettings, grantID string, now time.Time) (resetGrant, *float64, bool) {
	var chosen resetGrant
	var chosenUsage *float64
	found := false
	if sample == nil {
		return chosen, nil, false
	}
	for _, grant := range sample.grants {
		if grantID != "" && grant.id != grantID || found && !grant.endsAt.Before(chosen.endsAt) || l.settled(redeemKeyFor(a.ID, grant)) {
			continue
		}
		if usage := grant.clearedUsagePct(a, now); settings.allows(sample, grant, usage, now) {
			chosen, chosenUsage, found = grant, usage, true
		}
	}
	return chosen, chosenUsage, found
}

func (m *Manager) autoRedeemExpiringResets(parent context.Context, id string) {
	settings := m.autoRedeemSettings()
	if !settings.enabled || m.subscriptionSampler == nil {
		return
	}
	ledger := &m.subscriptionSampler.redeems
	if !ledger.acquire(id) {
		return
	}
	defer ledger.release(id)
	ctx, leave, open := m.subscriptionSampler.redeemGate.enter(parent)
	if !open {
		return
	}
	defer leave()

	now := time.Now()
	ledger.prune(now)
	base, ok := m.GetByID(id)
	if !ok || !resetGrantSampleEligible(base, now) {
		return
	}
	key, operation, retrying := ledger.pending(id, now)
	grantID := key.grantID
	if retrying {
		if now.Before(operation.nextRetry) {
			return
		}
	} else {
		grant, _, allowed := ledger.choose(base, base.resetGrants, settings, "", now)
		if !allowed {
			return
		}
		grantID = grant.id
	}

	organizationUUID, err := m.redeemOrganizationUUID(ctx, base)
	if err != nil {
		log.Warnf("reset grant auto-redeem skipped: auth=%s reason=%s", m.fleetLogLabel("claude", id), err)
		return
	}
	if retrying && operation.organizationUUID != organizationUUID {
		m.settleRedeem(key, operation, redeemResultOrganizationChanged)
		return
	}
	sample, err := m.fetchResetGrantSample(ctx, base)
	if err != nil {
		log.Warnf("reset grant auto-redeem skipped: auth=%s reason=status read: %s", m.fleetLogLabel("claude", id), err)
		return
	}
	m.applyResetGrantSample(ctx, base, sample)

	if retrying {
		if key, operation, retrying = m.reviewPendingRedeem(ctx, base, key, operation, sample); !retrying {
			return
		}
	}
	now = time.Now()
	current, ok := m.GetByID(id)
	if !ok || !resetGrantSampleEligible(current, now) || current.RegistrationEpoch != base.RegistrationEpoch || quotaAccountChanged(base, current) {
		return
	}
	settings = m.autoRedeemSettings()
	grant, usage, allowed := ledger.choose(current, sample, settings, grantID, now)
	if !allowed || ctx.Err() != nil {
		if retrying {
			operation.nextRetry = now.Add(settings.recheckInterval())
			ledger.store(key, operation)
		}
		return
	}
	if !retrying {
		key = redeemKeyFor(id, grant)
		operation = redeemOperation{requestID: rand.Text(), organizationUUID: organizationUUID, endsAt: grant.endsAt, resetsLeft: grant.resetsLeft}
	}
	unsent := operation
	operation.usagePct = usage
	operation.attempts++
	operation.nextRetry = now.Add(autoRedeemRetryDelay)
	ledger.store(key, operation)

	result := m.postResetGrantRedeem(ctx, current, organizationUUID, grant.id, operation.requestID)
	switch result {
	case redeemResultNotSent:
		if retrying {
			ledger.store(key, unsent)
		} else {
			ledger.drop(key)
		}
	case redeemResultUnknown, redeemResultRateLimited:
		operation.result = result
		operation.nextRetry = time.Now().Add(autoRedeemRetryDelay)
		ledger.store(key, operation)
		m.logRedeem(key, operation).WithField("attempt", operation.attempts).Warn("reset grant auto-redeem not confirmed")
	default:
		m.settleRedeem(key, operation, result)
		if result == redeemResultReset || result == redeemResultAlreadyUsed {
			m.refreshRedeemedAuth(ctx, current)
			if err := m.sampleResetGrants(parent, id); err != nil {
				log.Warnf("reset grant read after auto-redeem failed: auth=%s reason=%s", m.fleetLogLabel("claude", id), err)
			}
		}
	}
}

func (m *Manager) reviewPendingRedeem(ctx context.Context, base *Auth, key redeemKey, operation redeemOperation, sample *resetGrantSample) (redeemKey, redeemOperation, bool) {
	index := slices.IndexFunc(sample.grants, func(grant resetGrant) bool { return grant.id == key.grantID })
	if index < 0 {
		m.settleRedeem(key, operation, redeemResultGrantGone)
		m.refreshRedeemedAuth(ctx, base)
		return key, operation, false
	}
	now, endsAt := time.Now(), sample.grants[index].endsAt
	if moved := redeemKeyFor(key.authID, sample.grants[index]); moved != key && endsAt.After(now) {
		ledger := &m.subscriptionSampler.redeems
		ledger.drop(key)
		key, operation.endsAt = moved, endsAt
		ledger.store(key, operation)
	}
	switch {
	case sample.grants[index].resetsLeft < operation.resetsLeft:
		m.settleRedeem(key, operation, redeemResultSpent)
		m.refreshRedeemedAuth(ctx, base)
		return key, operation, false
	case operation.attempts >= autoRedeemMaxAttempts, !endsAt.IsZero() && !endsAt.After(now):
		m.settleRedeem(key, operation, operation.result)
		return key, operation, false
	}
	return key, operation, true
}

func (m *Manager) settleRedeem(key redeemKey, operation redeemOperation, result string) {
	operation.settled = true
	operation.result = result
	m.subscriptionSampler.redeems.store(key, operation)
	m.logRedeem(key, operation).Info("reset grant auto-redeem settled")
}

func (m *Manager) logRedeem(key redeemKey, operation redeemOperation) *log.Entry {
	fields := log.Fields{
		"auth":      m.fleetLogLabel("claude", key.authID),
		"grant_id":  key.grantID,
		"result":    operation.result,
		"ends_at":   FormatFleetEndsAt(operation.endsAt),
		"usage_pct": "unknown",
	}
	if operation.usagePct != nil {
		fields["usage_pct"] = *operation.usagePct
	}
	return log.WithFields(fields)
}

func (m *Manager) redeemOrganizationUUID(ctx context.Context, a *Auth) (string, error) {
	readCtx, cancel := context.WithTimeout(ctx, subscriptionSampleTimeout)
	defer cancel()
	body, err := m.fetchSubscriptionBody(readCtx, "claude", a)
	if err != nil {
		return "", errors.New("profile read failed")
	}
	sample, err := parseSubscriptionSample("claude", body, time.Now())
	if err != nil {
		return "", errors.New("profile read failed")
	}
	if sample.organizationUUID == "" {
		return "", errors.New("profile has no organization id")
	}
	m.applySubscriptionSample(ctx, a, sample)
	return sample.organizationUUID, nil
}

func (m *Manager) postResetGrantRedeem(ctx context.Context, a *Auth, organizationUUID, grantID, requestID string) string {
	ctx, cancel := context.WithTimeout(ctx, autoRedeemTimeout)
	defer cancel()
	payload, err := json.Marshal(struct {
		Program   string `json:"program"`
		GrantID   string `json:"grant_id"`
		RequestID string `json:"request_id"`
	}{resetGrantProgram, grantID, requestID})
	if err != nil {
		return redeemResultUnknown
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, claudeOrganizationsEndpoint+organizationUUID+"/reset_rate_limits", bytes.NewReader(payload))
	if err != nil {
		return redeemResultUnknown
	}
	req.Header.Set("Authorization", "Bearer "+authAccessToken(a))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", constant.ClaudeUserAgent)
	req.Header.Set("Anthropic-Beta", "oauth-2025-04-20")
	client, closeIdle, err := m.samplerHTTPClient(a)
	if err != nil {
		return redeemResultUnknown
	}
	defer closeIdle()
	if ctx.Err() != nil || !m.autoRedeemSettings().enabled {
		return redeemResultNotSent
	}
	response, err := client.Do(req)
	if err != nil {
		return redeemResultUnknown
	}
	defer response.Body.Close()
	switch {
	case response.StatusCode == http.StatusTooManyRequests:
		return redeemResultRateLimited
	case response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden:
		return redeemResultAuthError
	case response.StatusCode < 200 || response.StatusCode > 299:
		return redeemResultUnknown
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, (1<<20)+1))
	if err != nil || len(body) > 1<<20 || !ojson.ValidBytes(body) {
		return redeemResultUnknown
	}
	result := ojson.GetBytes(body, "result")
	if result.Type != ojson.String || !slices.Contains(redeemProviderResults, result.String()) {
		return redeemResultUnknown
	}
	return result.String()
}

func (m *Manager) refreshRedeemedAuth(ctx context.Context, base *Auth) {
	ctx = context.WithoutCancel(ctx)
	unchanged := func(current *Auth) bool { return sameQuotaRegistration(base, current) }
	if err := m.resetQuotaCooldownsIf(ctx, base.ID, unchanged); err != nil {
		log.Warnf("failed to persist quota reset after auto-redeem: auth=%s", m.fleetLogLabel("claude", base.ID))
	}
	m.discardQuotaHistory(ctx, base)
	m.quotaSampler.resample(base.ID)
}

func sameQuotaRegistration(base, current *Auth) bool {
	return current.RegistrationEpoch == base.RegistrationEpoch && !quotaAccountChanged(base, current)
}

func (m *Manager) discardQuotaHistory(ctx context.Context, base *Auth) {
	release, err := m.lockAuthMutationContext(ctx, base.ID)
	if err != nil {
		return
	}
	defer release()
	m.mu.Lock()
	a := m.auths[base.ID]
	if a == nil || !sameQuotaRegistration(base, a) {
		m.mu.Unlock()
		return
	}
	m.refusals.drop(base.ID)
	clearQuotaObservations(a)
	// An empty observation stamped now makes applyQuotaSample refuse a read that started before the reset.
	a.sampledQuota = QuotaState{ObservedAt: time.Now()}
	a.Generation++
	snapshot := a.Clone()
	m.mu.Unlock()
	if m.scheduler != nil {
		m.scheduler.upsertAuth(snapshot)
	}
}

func (s *quotaSampler) resample(id string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	if job := s.jobs[id]; job != nil {
		if job.inFlight {
			job.rescan = true
		} else {
			delete(s.jobs, id)
		}
	}
	s.mu.Unlock()
	s.manager.wakeQuotaSampler()
}
