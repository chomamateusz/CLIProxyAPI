package helps

import (
	"strconv"
	"strings"

	"github.com/MoeForge/moego/ojson"
	sdktranslator "github.com/router-for-me/CLIProxyAPI/v8/sdk/translator"
)

const (
	claudeCodeCompactionPromptHead = "CRITICAL: Respond with TEXT ONLY. Do NOT call any tools."
	claudeCodeCompactionPromptTask = "Your task is to create a detailed summary of "
	claudeCodeCompactionPromptTail = "REMINDER: Do NOT call any tools. Respond with plain text only — a <summary> block. Tool calls will be rejected and you will fail the task."
	claudeCodeSystemReminderPrefix = "<system-reminder>"
	codexClaudeCompactionEffortCap = "low"
)

var codexEffortsWithinCompactionCap = map[string]bool{
	"none":    true,
	"minimal": true,
	"low":     true,
}

// IsClaudeCodeCompactionRequest matches on the final user message because Claude
// Code sends compaction with the same headers, tools and thinking as a normal turn.
func IsClaudeCodeCompactionRequest(payload []byte) bool {
	messages := ojson.GetBytesNoCopy(payload, "messages")
	if !messages.IsArray() {
		return false
	}
	items := messages.Array()
	if len(items) == 0 {
		return false
	}
	last := items[len(items)-1]
	if last.Get("role").String() != "user" {
		return false
	}
	content := last.Get("content")
	if content.Type == ojson.String {
		return isClaudeCodeCompactionPrompt(content.String())
	}
	if !content.IsArray() {
		return false
	}
	prompt := ""
	prompts := 0
	onlyText := true
	content.ForEach(func(_, block ojson.Result) bool {
		if block.Get("type").String() != "text" {
			onlyText = false
			return false
		}
		text := block.Get("text").String()
		if strings.HasPrefix(strings.TrimSpace(text), claudeCodeSystemReminderPrefix) {
			return true
		}
		prompt = text
		prompts++
		return true
	})
	return onlyText && prompts == 1 && isClaudeCodeCompactionPrompt(prompt)
}

func isClaudeCodeCompactionPrompt(text string) bool {
	text = strings.TrimSpace(text)
	return strings.HasPrefix(text, claudeCodeCompactionPromptHead) &&
		strings.Contains(text, claudeCodeCompactionPromptTask) &&
		strings.HasSuffix(text, claudeCodeCompactionPromptTail)
}

// CapCodexClaudeCompactionEffortDoc exists because Codex cuts streams at 900
// seconds, a long-context summary at xhigh outlasts that, and Claude Code then
// retries the identical compaction indefinitely.
func CapCodexClaudeCompactionEffortDoc(doc *ojson.Doc, from sdktranslator.Format, claudePayload []byte) bool {
	if doc == nil || !strings.EqualFold(strings.TrimSpace(from.String()), sdktranslator.FormatClaude.String()) || !IsClaudeCodeCompactionRequest(claudePayload) {
		return false
	}
	paths := []string{"reasoning.effort"}
	if input := doc.Get("input"); input.IsArray() {
		input.ForEach(func(index, item ojson.Result) bool {
			if item.Get("type").String() == "configuration_update" {
				paths = append(paths, "input."+strconv.FormatInt(index.Int(), 10)+".reasoning.effort")
			}
			return true
		})
	}
	changed := false
	for _, path := range paths {
		effort := doc.Get(path)
		if effort.Type != ojson.String {
			continue
		}
		if codexEffortsWithinCompactionCap[strings.ToLower(strings.TrimSpace(effort.String()))] {
			continue
		}
		if doc.Set(path, codexClaudeCompactionEffortCap) == nil {
			changed = true
		}
	}
	return changed
}
