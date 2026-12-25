package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/access"
)

func TestFleetDeployedConfigShapeLoads(t *testing.T) {
	const keyEntries = `api-keys:
  - key: fixture-client-one
    name: laptop
    models: [claude-*]
    excluded-models: [claude-fable-*]
    credentials: [work-*]
    excluded-credentials: [work-old]
    issued-by: automation
    created-at: "2026-11-01T00:00:00Z"
    expires-at: "2026-12-01T00:00:00Z"
  - key: fixture-client-two
    name: workstation
    models: [gpt-*]
    credentials: [personal]
  - fixture-client-plain
key-issuer-keys:
  - key: fixture-issuer
    name: automation
`
	const routing = `routing:
  strategy: use-or-lose
  use-or-lose:
    short-window-cap-pct: 75
    drain-ending-credentials: true
    drain-ending-resets: false
`
	const shared = `oauth-excluded-models-until:
  claude:
    claude-legacy: "2026-12-01T00:00:00Z"
fleet-alerts:
  webhook-url: https://alerts.example.invalid/credential-health
`
	const agent = "claude-cli/2.1.321 (external, cli)"
	const panel = "https://github.com/example/fixture-panel"
	v8 := "config-version: 8\nserver:\n  port: 9431\naccess:\n" +
		"  " + strings.ReplaceAll(strings.TrimSuffix(keyEntries, "\n"), "\n", "\n  ") + "\n" +
		routing + "  cooldown:\n    save-cooldown-status: false\n" +
		"oauth:\n  excluded-models:\n    claude: [claude-legacy]\n" + shared +
		"upstream:\n  claude:\n    header-defaults:\n      user-agent: " + agent + "\n" +
		"management:\n  panel-github-repository: " + panel + "\n"
	legacy := "port: 9431\n" + keyEntries + routing + "save-cooldown-status: false\n" +
		"oauth-excluded-models:\n  claude: [claude-legacy]\n" + shared +
		"claude-header-defaults:\n  user-agent: " + agent + "\n" +
		"remote-management:\n  panel-github-repository: " + panel + "\n"
	for _, tc := range []struct {
		name, raw, generatedPrefix string
	}{
		{name: "v8", raw: v8},
		{name: "legacy", raw: legacy, generatedPrefix: "server:\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, []byte(tc.raw), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, err := LoadConfig(path)
			if err != nil {
				t.Fatal(err)
			}
			wantKeys := []string{"fixture-client-one", "fixture-client-two", "fixture-client-plain"}
			wantPolicies := []access.KeyPolicy{
				{
					Key: wantKeys[0], Name: "laptop", IssuedBy: "automation",
					CreatedAt: "2026-11-01T00:00:00Z", ExpiresAt: "2026-12-01T00:00:00Z",
					Models: []string{"claude-*"}, ExcludedModels: []string{"claude-fable-*"},
					Credentials: []string{"work-*"}, ExcludedCredentials: []string{"work-old"},
				},
				{Key: wantKeys[1], Name: "workstation", Models: []string{"gpt-*"}, Credentials: []string{"personal"}},
			}
			if !reflect.DeepEqual(cfg.APIKeys, wantKeys) || !reflect.DeepEqual(cfg.APIKeyPolicies, wantPolicies) {
				t.Fatalf("client key entries did not round-trip: %d keys, %d policies", len(cfg.APIKeys), len(cfg.APIKeyPolicies))
			}
			if !reflect.DeepEqual(cfg.KeyIssuerKeys, []KeyIssuerKey{{Key: "fixture-issuer", Name: "automation"}}) {
				t.Fatal("issuer key entry did not round-trip")
			}
			if cfg.Routing.Strategy != "use-or-lose" || !cfg.Routing.SessionAffinity ||
				cfg.Routing.UseOrLose.EffectiveShortWindowCapPct() != 75 ||
				!cfg.Routing.UseOrLose.EffectiveDrainEndingCredentials() || cfg.Routing.UseOrLose.EffectiveDrainEndingResets() {
				t.Fatalf("unexpected routing configuration: %+v", cfg.Routing)
			}
			if !reflect.DeepEqual(cfg.OAuthExcludedModels, map[string][]string{"claude": {"claude-legacy"}}) ||
				!reflect.DeepEqual(cfg.OAuthExcludedModelsUntil, map[string]map[string]string{"claude": {"claude-legacy": "2026-12-01T00:00:00Z"}}) {
				t.Fatal("OAuth exclusions and their end times did not round-trip")
			}
			if cfg.FleetAlerts.WebhookURL != "https://alerts.example.invalid/credential-health" ||
				cfg.ClaudeHeaderDefaults.UserAgent != agent || cfg.RemoteManagement.PanelGitHubRepository != panel || cfg.SaveCooldownStatus {
				t.Fatal("fleet alerts, header defaults, panel repository or cooldown persistence did not round-trip")
			}
			if cfg.ServerID == "" || cfg.SourceHash == "" {
				t.Fatal("expected startup to generate a server ID and report a source hash")
			}
			if set := cfg.Routing.UseOrLose; set.AutoRedeemExpiringResets != nil || set.AutoRedeemBeforeExpiryMinutes != 0 || set.AutoRedeemMinUsagePct != nil || set.EffectiveAutoRedeemExpiringResets() {
				t.Fatalf("absent auto-redeem settings were materialised: %+v", set)
			}
			written, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			generated := tc.generatedPrefix + "  server-id: " + cfg.ServerID + "\n"
			if !strings.Contains(string(written), generated) || strings.Replace(string(written), generated, "", 1) != tc.raw {
				t.Fatalf("startup changed more than the generated server ID in the synthetic fixture\nwritten:\n%s\noriginal:\n%s", written, tc.raw)
			}
			reloaded, err := LoadConfig(path)
			if err != nil {
				t.Fatal(err)
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if reloaded.ServerID != cfg.ServerID || reloaded.SourceHash != cfg.SourceHash || string(after) != string(written) {
				t.Fatal("a second startup changed the rewritten config")
			}
		})
	}
}
