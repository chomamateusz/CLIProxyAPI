package config

import (
	"testing"

	log "github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"
	"gopkg.in/yaml.v3"
)

func TestUseOrLoseAutoRedeemParsing(t *testing.T) {
	for _, tc := range []struct {
		name, settings string
		enabled        bool
		minutes        int
		usage          float64
		warnings       int
	}{
		{"absent", "", false, 30, 50, 0},
		{"explicit false", "auto-redeem-expiring-resets: false", false, 30, 50, 0},
		{"explicit true", "auto-redeem-expiring-resets: true", true, 30, 50, 0},
		{"lowest values", "auto-redeem-before-expiry-minutes: 5, auto-redeem-min-usage-pct: 0", false, 5, 0, 0},
		{"highest values", "auto-redeem-before-expiry-minutes: 1440, auto-redeem-min-usage-pct: 100", false, 1440, 100, 0},
		{"too low", "auto-redeem-before-expiry-minutes: 4, auto-redeem-min-usage-pct: -1", false, 30, 50, 2},
		{"too high", "auto-redeem-before-expiry-minutes: 1441, auto-redeem-min-usage-pct: 100.5", false, 30, 50, 2},
		{"explicit zero minutes", "auto-redeem-before-expiry-minutes: 0", false, 30, 50, 1},
		{"not a number", "auto-redeem-min-usage-pct: .nan", false, 30, 50, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hook := logtest.NewLocal(log.StandardLogger())
			var cfg Config
			if err := yaml.Unmarshal([]byte("routing: {strategy: use-or-lose, use-or-lose: {"+tc.settings+"}}"), &cfg); err != nil {
				t.Fatal(err)
			}
			got := cfg.Routing.UseOrLose
			if got.EffectiveAutoRedeemExpiringResets() != tc.enabled || got.EffectiveAutoRedeemBeforeExpiryMinutes() != tc.minutes || got.EffectiveAutoRedeemMinUsagePct() != tc.usage {
				t.Fatalf("settings = %t, %d, %g; want %t, %d, %g", got.EffectiveAutoRedeemExpiringResets(), got.EffectiveAutoRedeemBeforeExpiryMinutes(), got.EffectiveAutoRedeemMinUsagePct(), tc.enabled, tc.minutes, tc.usage)
			}
			warnings := 0
			for _, entry := range hook.AllEntries() {
				if entry.Level == log.WarnLevel {
					warnings++
				}
			}
			if warnings != tc.warnings {
				t.Fatalf("%d warnings; want %d", warnings, tc.warnings)
			}
		})
	}
}
