package helps

import (
	"strconv"
	"strings"

	"github.com/MoeForge/moego/ojson"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
	sdktranslator "github.com/router-for-me/CLIProxyAPI/v8/sdk/translator"
	log "github.com/sirupsen/logrus"
)

const (
	claudeCodeCompactionPromptHead = "CRITICAL: Respond with TEXT ONLY. Do NOT call any tools."
	claudeCodeCompactionPromptTask = "Your task is to create a detailed summary of "
	claudeCodeCompactionPromptTail = "REMINDER: Do NOT call any tools. Respond with plain text only — a <summary> block. Tool calls will be rejected and you will fail the task."
	claudeCodeSystemReminderPrefix = "<system-reminder>"
	codexClaudeCompactionEffortCap = "medium"
)

var codexEffortsWithinCompactionCap = map[string]bool{
	"none":    true,
	"minimal": true,
	"low":     true,
	"medium":  true,
}

var codexEffortLogValues = map[string]string{
	"":        "unset",
	"none":    "none",
	"minimal": "minimal",
	"low":     "low",
	"medium":  "medium",
	"high":    "high",
	"xhigh":   "xhigh",
	"max":     "max",
}

type claudeCodeCompactionTurn struct {
	blocks         int
	textBlocks     int
	reminderBlocks int
	toolResults    int
	otherBlocks    int
	toolResultLast bool
	hasMarker      bool
	hasHead        bool
	hasTail        bool
	matched        bool
}

// IsClaudeCodeCompactionRequest matches on the final user message because Claude
// Code sends compaction with the same headers, tools and thinking as a normal turn.
func IsClaudeCodeCompactionRequest(payload []byte) bool {
	return inspectClaudeCodeCompactionTurn(payload).matched
}

// inspectClaudeCodeCompactionTurn accepts tool_result blocks before the prompt
// because Claude Code merges a mid-turn auto-compaction prompt into the pending
// tool results message.
func inspectClaudeCodeCompactionTurn(payload []byte) claudeCodeCompactionTurn {
	var turn claudeCodeCompactionTurn
	messages := ojson.GetBytesNoCopy(payload, "messages")
	if !messages.IsArray() {
		return turn
	}
	items := messages.Array()
	if len(items) == 0 {
		return turn
	}
	last := items[len(items)-1]
	if last.Get("role").String() != "user" {
		return turn
	}
	content := last.Get("content")
	if content.Type == ojson.String {
		turn.inspectPrompt(content.String())
		turn.textBlocks = 1
		turn.matched = turn.hasHead && turn.hasMarker && turn.hasTail
		return turn
	}
	if !content.IsArray() {
		return turn
	}
	prompt := ""
	content.ForEach(func(_, block ojson.Result) bool {
		turn.blocks++
		switch block.Get("type").String() {
		case "text":
			text := block.Get("text").String()
			if strings.HasPrefix(strings.TrimSpace(text), claudeCodeSystemReminderPrefix) {
				turn.reminderBlocks++
				return true
			}
			turn.textBlocks++
			turn.toolResultLast = false
			prompt = text
		case "tool_result":
			turn.toolResults++
			turn.toolResultLast = true
		default:
			turn.otherBlocks++
		}
		return true
	})
	turn.inspectPrompt(prompt)
	turn.matched = turn.otherBlocks == 0 && turn.textBlocks == 1 && !turn.toolResultLast &&
		turn.hasHead && turn.hasMarker && turn.hasTail
	return turn
}

func (t *claudeCodeCompactionTurn) inspectPrompt(text string) {
	text = strings.TrimSpace(text)
	t.hasHead = strings.HasPrefix(text, claudeCodeCompactionPromptHead)
	t.hasMarker = strings.Contains(text, claudeCodeCompactionPromptTask)
	t.hasTail = strings.HasSuffix(text, claudeCodeCompactionPromptTail)
}

// ApplyCodexClaudeCompactionLimitsDoc exists because Claude Code abandons a
// request after 300 seconds, a long-context summary above medium outlasts that,
// and Claude Code then retries the identical compaction indefinitely.
func ApplyCodexClaudeCompactionLimitsDoc(doc *ojson.Doc, from sdktranslator.Format, claudePayload []byte) bool {
	if doc == nil || !strings.EqualFold(strings.TrimSpace(from.String()), sdktranslator.FormatClaude.String()) {
		return false
	}
	turn := inspectClaudeCodeCompactionTurn(claudePayload)
	if !turn.matched {
		if turn.hasMarker {
			log.WithFields(log.Fields{
				"model":        compactionLogModel(doc),
				"blocks":       turn.blocks,
				"text_blocks":  turn.textBlocks,
				"reminders":    turn.reminderBlocks,
				"tool_results": turn.toolResults,
				"other_blocks": turn.otherBlocks,
				"has_prefix":   turn.hasHead,
				"has_suffix":   turn.hasTail,
			}).Debug("codex executor: Claude Code compaction marker without a compaction turn shape; effort kept")
		}
		return false
	}
	toolsDropped := dropCodexToolsForToollessClaudeTurn(doc, claudePayload)
	oldEffort, capped := capCodexCompactionEffort(doc)
	if !capped && !toolsDropped {
		return false
	}
	fields := log.Fields{"model": compactionLogModel(doc), "tools_dropped": toolsDropped}
	if capped {
		fields["old_effort"] = oldEffort
		fields["new_effort"] = codexClaudeCompactionEffortCap
	}
	log.WithFields(fields).Info("codex executor: applied Claude Code compaction limits")
	return true
}

func capCodexCompactionEffort(doc *ojson.Doc) (string, bool) {
	paths := []string{"reasoning.effort"}
	if input := doc.Get("input"); input.IsArray() {
		input.ForEach(func(index, item ojson.Result) bool {
			if item.Get("type").String() == "configuration_update" {
				paths = append(paths, "input."+strconv.FormatInt(index.Int(), 10)+".reasoning.effort")
			}
			return true
		})
	}
	capped := false
	oldEffort := ""
	for _, path := range paths {
		effort := doc.Get(path)
		if effort.Type != ojson.String {
			continue
		}
		if codexEffortsWithinCompactionCap[strings.ToLower(strings.TrimSpace(effort.String()))] {
			continue
		}
		previous := compactionLogEffort(effort.String())
		if doc.Set(path, codexClaudeCompactionEffortCap) == nil && !capped {
			capped = true
			oldEffort = previous
		}
	}
	return oldEffort, capped
}

func dropCodexToolsForToollessClaudeTurn(doc *ojson.Doc, claudePayload []byte) bool {
	if tools := ojson.GetBytesNoCopy(claudePayload, "tools"); tools.IsArray() && len(tools.Array()) > 0 {
		return false
	}
	dropped := false
	for _, path := range []string{"tools", "tool_choice", "parallel_tool_calls"} {
		if doc.Get(path).Exists() && doc.Delete(path) == nil {
			dropped = true
		}
	}
	return dropped
}

func compactionLogEffort(effort string) string {
	if value, ok := codexEffortLogValues[strings.ToLower(strings.TrimSpace(effort))]; ok {
		return value
	}
	return "other"
}

func compactionLogModel(doc *ojson.Doc) string {
	model := strings.TrimSpace(doc.Get("model").String())
	if registry.LookupModelInfo(model) == nil {
		return "unregistered"
	}
	return strings.Clone(model)
}
