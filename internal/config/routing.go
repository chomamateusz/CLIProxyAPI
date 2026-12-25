package config

import (
	"strings"

	log "github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

const (
	DefaultUseOrLoseShortWindowCapPct    = 95
	DefaultAutoRedeemBeforeExpiryMinutes = 30
	MinAutoRedeemBeforeExpiryMinutes     = 5
	MaxAutoRedeemBeforeExpiryMinutes     = 1440
	DefaultAutoRedeemMinUsagePct         = 50
)

type UseOrLoseConfig struct {
	ShortWindowCapPct      float64 `yaml:"short-window-cap-pct,omitempty" json:"short-window-cap-pct,omitempty"`
	DrainEndingCredentials *bool   `yaml:"drain-ending-credentials,omitempty" json:"drain-ending-credentials,omitempty"`
	DrainEndingResets      *bool   `yaml:"drain-ending-resets,omitempty" json:"drain-ending-resets,omitempty"`

	AutoRedeemExpiringResets      *bool    `yaml:"auto-redeem-expiring-resets,omitempty" json:"auto-redeem-expiring-resets,omitempty"`
	AutoRedeemBeforeExpiryMinutes int      `yaml:"auto-redeem-before-expiry-minutes,omitempty" json:"auto-redeem-before-expiry-minutes,omitempty"`
	AutoRedeemMinUsagePct         *float64 `yaml:"auto-redeem-min-usage-pct,omitempty" json:"auto-redeem-min-usage-pct,omitempty"`
}

func (c UseOrLoseConfig) EffectiveDrainEndingCredentials() bool {
	return c.DrainEndingCredentials == nil || *c.DrainEndingCredentials
}

func (c UseOrLoseConfig) EffectiveDrainEndingResets() bool {
	return c.DrainEndingResets == nil || *c.DrainEndingResets
}

func (c UseOrLoseConfig) EffectiveAutoRedeemExpiringResets() bool {
	return c.AutoRedeemExpiringResets != nil && *c.AutoRedeemExpiringResets
}

func (c UseOrLoseConfig) EffectiveAutoRedeemBeforeExpiryMinutes() int {
	if validAutoRedeemBeforeExpiryMinutes(c.AutoRedeemBeforeExpiryMinutes) {
		return c.AutoRedeemBeforeExpiryMinutes
	}
	return DefaultAutoRedeemBeforeExpiryMinutes
}

func (c UseOrLoseConfig) EffectiveAutoRedeemMinUsagePct() float64 {
	if c.AutoRedeemMinUsagePct != nil && validAutoRedeemMinUsagePct(*c.AutoRedeemMinUsagePct) {
		return *c.AutoRedeemMinUsagePct
	}
	return DefaultAutoRedeemMinUsagePct
}

func validAutoRedeemBeforeExpiryMinutes(value int) bool {
	return value >= MinAutoRedeemBeforeExpiryMinutes && value <= MaxAutoRedeemBeforeExpiryMinutes
}

func validAutoRedeemMinUsagePct(value float64) bool {
	return value >= 0 && value <= 100
}

func (c UseOrLoseConfig) EffectiveShortWindowCapPct() float64 {
	if c.ShortWindowCapPct > 1 && c.ShortWindowCapPct <= 100 {
		return c.ShortWindowCapPct
	}
	return DefaultUseOrLoseShortWindowCapPct
}

func (c *RoutingConfig) UnmarshalYAML(node *yaml.Node) error {
	type plain RoutingConfig
	decoded := plain(*c)
	if err := node.Decode(&decoded); err != nil {
		return err
	}
	var explicit struct {
		SessionAffinity *bool `yaml:"session-affinity"`
		UseOrLose       struct {
			ShortWindowCapPct             *float64 `yaml:"short-window-cap-pct"`
			AutoRedeemBeforeExpiryMinutes *int     `yaml:"auto-redeem-before-expiry-minutes"`
		} `yaml:"use-or-lose"`
	}
	if err := node.Decode(&explicit); err != nil {
		return err
	}
	if value := explicit.UseOrLose.ShortWindowCapPct; value != nil && !(*value > 1 && *value <= 100) {
		log.Warnf("routing.use-or-lose.short-window-cap-pct must be a percentage greater than 1 and at most 100; got %g, using %d", *value, DefaultUseOrLoseShortWindowCapPct)
		decoded.UseOrLose.ShortWindowCapPct = DefaultUseOrLoseShortWindowCapPct
	}
	if value := explicit.UseOrLose.AutoRedeemBeforeExpiryMinutes; value != nil && !validAutoRedeemBeforeExpiryMinutes(*value) {
		log.Warnf("routing.use-or-lose.auto-redeem-before-expiry-minutes must be between %d and %d; got %d, using %d", MinAutoRedeemBeforeExpiryMinutes, MaxAutoRedeemBeforeExpiryMinutes, *value, DefaultAutoRedeemBeforeExpiryMinutes)
		decoded.UseOrLose.AutoRedeemBeforeExpiryMinutes = DefaultAutoRedeemBeforeExpiryMinutes
	}
	if value := decoded.UseOrLose.AutoRedeemMinUsagePct; value != nil && !validAutoRedeemMinUsagePct(*value) {
		log.Warnf("routing.use-or-lose.auto-redeem-min-usage-pct must be a percentage between 0 and 100; got %g, using %d", *value, DefaultAutoRedeemMinUsagePct)
		fallback := float64(DefaultAutoRedeemMinUsagePct)
		decoded.UseOrLose.AutoRedeemMinUsagePct = &fallback
	}
	if strings.EqualFold(strings.TrimSpace(decoded.Strategy), "use-or-lose") {
		if explicit.SessionAffinity == nil {
			decoded.SessionAffinity = true
		}
		decoded.UseOrLose.ShortWindowCapPct = decoded.UseOrLose.EffectiveShortWindowCapPct()
	}
	*c = RoutingConfig(decoded)
	return nil
}
