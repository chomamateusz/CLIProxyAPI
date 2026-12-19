package claude

import (
	"strings"

	"github.com/MoeForge/moego/ojson"
	"github.com/gin-gonic/gin"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/runtime/executor/helps"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/thinking"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/util"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/api/handlers"
	log "github.com/sirupsen/logrus"
)

// claudeCodeCompactionRoutes exists because astra models can stall a Claude Code
// compaction until the 900-second Codex stream cut, while gpt-6.1-sol at medium
// summarizes the same history within Claude Code's 300-second client timeout on
// the same ChatGPT credentials.
var claudeCodeCompactionRoutes = map[string]string{
	"gpt-6.3-astra": "gpt-6.1-sol(medium)",
	"gpt-6-astra":   "gpt-6.1-sol(medium)",
}

func routeClaudeCodeCompaction(c *gin.Context, rawJSON []byte) []byte {
	requested := ojson.GetBytesNoCopy(rawJSON, "model").String()
	source := strings.ToLower(strings.TrimSpace(thinking.ParseSuffix(requested).ModelName))
	target, routed := claudeCodeCompactionRoutes[source]
	if !routed || !helps.IsClaudeCodeCompactionRequest(rawJSON) {
		return rawJSON
	}
	if !claudeCodeCompactionTargetServable(c, requested, target) {
		log.WithFields(log.Fields{"from": source, "to": target}).Info("claude handler: Claude Code compaction kept on the requested model")
		return rawJSON
	}
	body, errRoute := withClaudeCodeCompactionModel(rawJSON, target)
	if errRoute != nil {
		log.WithFields(log.Fields{"from": source, "to": target}).Warn("claude handler: Claude Code compaction kept on the requested model after a body rewrite failure")
		return rawJSON
	}
	c.Request = c.Request.WithContext(handlers.WithClientRequestedModel(c.Request.Context(), target))
	log.WithFields(log.Fields{"from": source, "to": target}).Info("claude handler: routed Claude Code compaction")
	return body
}

func claudeCodeCompactionTargetServable(c *gin.Context, requested, target string) bool {
	return handlers.ModelAllowedForKey(c, requested) &&
		handlers.ModelAllowedForKey(c, target) &&
		len(util.GetProviderName(thinking.ParseSuffix(target).ModelName)) > 0
}

func withClaudeCodeCompactionModel(rawJSON []byte, model string) ([]byte, error) {
	doc := ojson.NewDoc(rawJSON)
	if errSet := doc.Set("model", model); errSet != nil {
		return nil, errSet
	}
	for _, path := range []string{"tools", "tool_choice"} {
		if !doc.Get(path).Exists() {
			continue
		}
		if errDelete := doc.Delete(path); errDelete != nil {
			return nil, errDelete
		}
	}
	return doc.Bytes(), nil
}
