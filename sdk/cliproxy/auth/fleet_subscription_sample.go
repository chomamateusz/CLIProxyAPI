package auth

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/MoeForge/moego/ojson"
)

var claudeOrganizationUUIDPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type paidPlanActivity int

const (
	paidPlanUnknown paidPlanActivity = iota
	paidPlanActive
	paidPlanInactive
)

type subscriptionSample struct {
	Provider   string
	SampledAt  time.Time
	HTTPStatus int

	claudeStatusKnown     bool
	SubscriptionStatus    string
	SubscriptionCreatedAt time.Time
	OrganizationType      string
	RateLimitTier         string
	BillingType           string
	HasClaudeMax          *bool
	HasClaudePro          *bool
	organizationUUID      string

	WillRenew             *bool
	CancelsAt             time.Time
	ExpiresAt             time.Time
	RenewsAt              time.Time
	ActiveUntil           time.Time
	IsActive              *bool
	HasActiveSubscription *bool
	IsDelinquent          *bool
	GracePeriodEnd        time.Time
	CancellationOutcome   string
	PlanType              string
}

func parseSubscriptionSample(provider string, body []byte, sampledAt time.Time) (*subscriptionSample, error) {
	if !ojson.ValidBytes(body) || !ojson.ParseBytes(body).IsObject() {
		return nil, errors.New("invalid subscription payload")
	}
	payload := ojson.ParseBytes(body)
	sample := &subscriptionSample{Provider: provider, SampledAt: sampledAt.UTC(), HTTPStatus: 200}
	switch provider {
	case "claude":
		organization := payload.Get("organization")
		sample.claudeStatusKnown = organization.Get("subscription_status").Type == ojson.String
		sample.SubscriptionStatus = organization.Get("subscription_status").String()
		sample.SubscriptionCreatedAt = subscriptionTime(organization.Get("subscription_created_at"))
		sample.OrganizationType = organization.Get("organization_type").String()
		sample.RateLimitTier = organization.Get("rate_limit_tier").String()
		sample.BillingType = organization.Get("billing_type").String()
		sample.organizationUUID = claudeOrganizationUUID(organization.Get("uuid"))
		sample.HasClaudeMax = subscriptionBool(payload.Get("account.has_claude_max"))
		sample.HasClaudePro = subscriptionBool(payload.Get("account.has_claude_pro"))
	case "codex":
		sample.WillRenew = subscriptionBool(payload.Get("will_renew"))
		if sample.WillRenew == nil {
			sample.WillRenew = subscriptionBool(payload.Get("last_active_subscription.will_renew"))
		}
		sample.CancelsAt = subscriptionTime(payload.Get("entitlement.cancels_at"))
		sample.ExpiresAt = subscriptionTime(payload.Get("entitlement.expires_at"))
		sample.RenewsAt = subscriptionTime(payload.Get("entitlement.renews_at"))
		sample.ActiveUntil = subscriptionTime(payload.Get("active_until"))
		sample.IsActive = subscriptionBool(payload.Get("is_active"))
		sample.HasActiveSubscription = subscriptionBool(payload.Get("entitlement.has_active_subscription"))
		sample.IsDelinquent = subscriptionBool(payload.Get("is_delinquent"))
		sample.GracePeriodEnd = subscriptionTime(payload.Get("grace_period_end_timestamp"))
		sample.CancellationOutcome = payload.Get("cancellation_outcome").String()
		sample.PlanType = payload.Get("plan_type").String()
	default:
		return nil, fmt.Errorf("provider %s has no subscription endpoint", provider)
	}
	return sample, nil
}

func claudeOrganizationUUID(value ojson.Result) string {
	id := strings.ToLower(value.String())
	if value.Type != ojson.String || !claudeOrganizationUUIDPattern.MatchString(id) {
		return ""
	}
	return id
}

func subscriptionBool(value ojson.Result) *bool {
	if value.Type != ojson.True && value.Type != ojson.False {
		return nil
	}
	flag := value.Bool()
	return &flag
}

func subscriptionTime(value ojson.Result) time.Time {
	switch value.Type {
	case ojson.Number:
		return subscriptionUnixTime(value.Float())
	case ojson.String:
		raw := strings.TrimSpace(value.String())
		for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999"} {
			if parsed, err := time.Parse(layout, raw); err == nil {
				return parsed.UTC().Truncate(time.Second)
			}
		}
		if seconds, err := strconv.ParseFloat(raw, 64); err == nil {
			return subscriptionUnixTime(seconds)
		}
	}
	return time.Time{}
}

func subscriptionUnixTime(value float64) time.Time {
	if value <= 0 {
		return time.Time{}
	}
	if value > 1e12 {
		value /= 1000
	}
	return time.Unix(int64(value), 0).UTC()
}

func (s *subscriptionSample) paidPlan() paidPlanActivity {
	switch s.Provider {
	case "claude":
		return s.claudePaidPlan()
	case "codex":
		return bothFlags(s.IsActive, s.HasActiveSubscription)
	default:
		return paidPlanUnknown
	}
}

const claudeStatusPastDue = "past_due"

func (s *subscriptionSample) claudePaidPlan() paidPlanActivity {
	if s.claudeExplicitlyNotPaid() {
		return paidPlanInactive
	}
	if s.claudeStatusKnown {
		switch s.SubscriptionStatus {
		case "active", "trialing", claudeStatusPastDue:
			return paidPlanActive
		case "canceled", "unpaid", "incomplete_expired", "paused":
			return paidPlanInactive
		}
	}
	return paidPlanUnknown
}

func (s *subscriptionSample) claudePastDue() bool {
	return s.Provider == "claude" && s.claudeStatusKnown && s.SubscriptionStatus == claudeStatusPastDue && !s.claudeExplicitlyNotPaid()
}

func (s *subscriptionSample) claudeExplicitlyNotPaid() bool {
	return s.HasClaudeMax != nil && !*s.HasClaudeMax && s.HasClaudePro != nil && !*s.HasClaudePro &&
		s.OrganizationType != "" && !claudePaidOrganizationType(s.OrganizationType)
}

func claudePaidOrganizationType(organizationType string) bool {
	return strings.HasPrefix(organizationType, "claude_max") || strings.HasPrefix(organizationType, "claude_pro") || strings.HasPrefix(organizationType, "claude_team")
}

func subscriptionFlag(flag *bool) bool {
	return flag != nil && *flag
}

func bothFlags(first, second *bool) paidPlanActivity {
	switch {
	case first != nil && !*first, second != nil && !*second:
		return paidPlanInactive
	case first != nil && second != nil:
		return paidPlanActive
	default:
		return paidPlanUnknown
	}
}

func (s *subscriptionSample) renews() bool {
	return subscriptionFlag(s.WillRenew) && s.CancelsAt.IsZero()
}

func (s *subscriptionSample) codexEnd() (time.Time, bool) {
	if !s.CancelsAt.IsZero() {
		return s.CancelsAt, true
	}
	if s.WillRenew == nil || *s.WillRenew {
		return time.Time{}, false
	}
	if !s.ActiveUntil.IsZero() {
		return s.ActiveUntil, true
	}
	return s.ExpiresAt, !s.ExpiresAt.IsZero()
}

func (s *subscriptionSample) logFields() map[string]any {
	fields := map[string]any{"provider": s.Provider, "sampled_at": FormatFleetEndsAt(s.SampledAt), "http_status": s.HTTPStatus}
	addTime := func(key string, value time.Time) {
		if !value.IsZero() {
			fields[key] = FormatFleetEndsAt(value)
		}
	}
	addFlag := func(key string, value *bool) {
		if value != nil {
			fields[key] = *value
		}
	}
	if s.Provider == "claude" {
		fields["subscription_status"] = s.SubscriptionStatus
		fields["organization_type"] = s.OrganizationType
		fields["rate_limit_tier"] = s.RateLimitTier
		fields["billing_type"] = s.BillingType
		addTime("subscription_created_at", s.SubscriptionCreatedAt)
		addFlag("has_claude_max", s.HasClaudeMax)
		addFlag("has_claude_pro", s.HasClaudePro)
		return fields
	}
	fields["plan_type"] = s.PlanType
	fields["cancellation_outcome"] = s.CancellationOutcome
	addFlag("will_renew", s.WillRenew)
	addFlag("is_active", s.IsActive)
	addFlag("has_active_subscription", s.HasActiveSubscription)
	addFlag("is_delinquent", s.IsDelinquent)
	addTime("cancels_at", s.CancelsAt)
	addTime("expires_at", s.ExpiresAt)
	addTime("renews_at", s.RenewsAt)
	addTime("active_until", s.ActiveUntil)
	addTime("grace_period_end", s.GracePeriodEnd)
	return fields
}
