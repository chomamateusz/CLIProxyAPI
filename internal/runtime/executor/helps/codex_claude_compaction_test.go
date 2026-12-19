package helps

import (
	"strings"
	"testing"

	"github.com/MoeForge/moego/json"
	"github.com/MoeForge/moego/ojson"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
	sdktranslator "github.com/router-for-me/CLIProxyAPI/v8/sdk/translator"
	log "github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"
)

const compactionPromptFixture = "CRITICAL: Respond with TEXT ONLY. Do NOT call any tools.\n\n- Do NOT use Read, Bash, Grep, Glob, Edit, Write, or ANY other tool.\n\nYour task is to create a detailed summary of the conversation so far.\n\n<summary>\n1. Primary Request and Intent:\n</summary>\n\nREMINDER: Do NOT call any tools. Respond with plain text only — a <summary> block. Tool calls will be rejected and you will fail the task."

func TestIsClaudeCodeCompactionRequest(t *testing.T) {
	for _, tt := range []struct {
		name    string
		payload string
		want    bool
	}{
		{name: "string prompt", payload: `{"messages":[{"role":"user","content":` + compactionJSONString(compactionPromptFixture) + `}]}`, want: true},
		{name: "text block after system reminder", payload: `{"messages":[{"role":"user","content":[{"type":"text","text":"<system-reminder>ctx</system-reminder>"},{"type":"text","text":` + compactionJSONString("\n"+compactionPromptFixture) + `,"cache_control":{"type":"ephemeral"}}]}]}`, want: true},
		{name: "mid-turn auto-compaction after a tool result", payload: `{"messages":[{"role":"user","content":"Fix it."},{"role":"assistant","content":[{"type":"tool_use","id":"t","name":"Bash","input":{"command":"ls"}}]},{"role":"user","content":[{"type":"tool_result","tool_use_id":"t","content":"a.go","is_error":false},{"type":"text","text":` + compactionJSONString(compactionPromptFixture) + `}]}]}`, want: true},
		{name: "mid-turn auto-compaction after parallel tool results and a reminder", payload: `{"messages":[{"role":"user","content":[{"type":"tool_result","tool_use_id":"a","content":[{"type":"text","text":"x"}],"cache_control":{"type":"ephemeral"}},{"type":"tool_result","tool_use_id":"b","content":"y","is_error":true},{"type":"text","text":"<system-reminder>ctx</system-reminder>"},{"type":"text","text":` + compactionJSONString(compactionPromptFixture) + `}]}]}`, want: true},
		{name: "normal turn", payload: `{"messages":[{"role":"user","content":"Summarize the diff."}]}`},
		{name: "prompt quoted mid message", payload: `{"messages":[{"role":"user","content":` + compactionJSONString("Look at this:\n"+compactionPromptFixture) + `}]}`},
		{name: "prompt quoted in second text block", payload: `{"messages":[{"role":"user","content":[{"type":"text","text":"analyze this quoted prompt"},{"type":"text","text":` + compactionJSONString(compactionPromptFixture) + `,"cache_control":{"type":"ephemeral"}}]}]}`},
		{name: "prompt next to an image", payload: `{"messages":[{"role":"user","content":[{"type":"image","source":{}},{"type":"text","text":` + compactionJSONString(compactionPromptFixture) + `}]}]}`},
		{name: "user prompt with the header asking for a summary", payload: `{"messages":[{"role":"user","content":"CRITICAL: Respond with TEXT ONLY. Do NOT call any tools. Your task is to create a detailed summary of this repo inside <summary></summary>."}]}`},
		{name: "prompt without the closing reminder", payload: `{"messages":[{"role":"user","content":"CRITICAL: Respond with TEXT ONLY. Do NOT call any tools.\n\nYour task is to create a detailed summary of the conversation so far.\n\n<summary>\n</summary>"}]}`},
		{name: "prompt in earlier message", payload: `{"messages":[{"role":"user","content":` + compactionJSONString(compactionPromptFixture) + `},{"role":"assistant","content":"x"},{"role":"user","content":"next"}]}`},
		{name: "prompt in tool result", payload: `{"messages":[{"role":"user","content":[{"type":"tool_result","tool_use_id":"t","content":` + compactionJSONString(compactionPromptFixture) + `}]}]}`},
		{name: "tool result after the prompt", payload: `{"messages":[{"role":"user","content":[{"type":"text","text":` + compactionJSONString(compactionPromptFixture) + `},{"type":"tool_result","tool_use_id":"t","content":"x"}]}]}`},
		{name: "tool result with prompt and extra user text", payload: `{"messages":[{"role":"user","content":[{"type":"tool_result","tool_use_id":"t","content":"x"},{"type":"text","text":"also do this"},{"type":"text","text":` + compactionJSONString(compactionPromptFixture) + `}]}]}`},
		{name: "tool result with quoted prompt", payload: `{"messages":[{"role":"user","content":[{"type":"tool_result","tool_use_id":"t","content":"x"},{"type":"text","text":` + compactionJSONString("Why does this fail?\n"+compactionPromptFixture) + `}]}]}`},
		{name: "tool result with image next to the prompt", payload: `{"messages":[{"role":"user","content":[{"type":"tool_result","tool_use_id":"t","content":"x"},{"type":"image","source":{}},{"type":"text","text":` + compactionJSONString(compactionPromptFixture) + `}]}]}`},
		{name: "last message from assistant", payload: `{"messages":[{"role":"assistant","content":` + compactionJSONString(compactionPromptFixture) + `}]}`},
		{name: "no messages", payload: `{}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsClaudeCodeCompactionRequest([]byte(tt.payload)); got != tt.want {
				t.Fatalf("IsClaudeCodeCompactionRequest = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestApplyCodexClaudeCompactionLimitsDoc(t *testing.T) {
	compaction := []byte(`{"tools":[{"name":"Bash"}],"messages":[{"role":"user","content":` + compactionJSONString(compactionPromptFixture) + `}]}`)
	doc := ojson.NewDocString(`{"reasoning":{"effort":"xhigh","summary":"auto"},"tools":[{"type":"function","name":"Bash"}],"input":[{"type":"configuration_update","reasoning":{"effort":"max"}},{"type":"configuration_update","reasoning":{"effort":"minimal"}},{"type":"configuration_update","reasoning":{"effort":"medium"}},{"type":"message","role":"user"}]}`)
	if !ApplyCodexClaudeCompactionLimitsDoc(doc, sdktranslator.FormatClaude, compaction) {
		t.Fatal("expected compaction effort to be capped")
	}
	for path, want := range map[string]string{
		"reasoning.effort":         "medium",
		"reasoning.summary":        "auto",
		"input.0.reasoning.effort": "medium",
		"input.1.reasoning.effort": "minimal",
		"input.2.reasoning.effort": "medium",
		"input.3.reasoning.effort": "",
		"input.3.type":             "message",
		"tools.0.name":             "Bash",
	} {
		if got := doc.Get(path).String(); got != want {
			t.Fatalf("%s = %q, want %q", path, got, want)
		}
	}

	other := ojson.NewDocString(`{"reasoning":{"effort":"xhigh"}}`)
	if ApplyCodexClaudeCompactionLimitsDoc(other, sdktranslator.FormatOpenAIResponse, compaction) {
		t.Fatal("non-Claude source must not be capped")
	}
	if got := other.Get("reasoning.effort").String(); got != "xhigh" {
		t.Fatalf("reasoning.effort = %q, want xhigh", got)
	}

	missing := ojson.NewDocString(`{"model":"gpt"}`)
	if ApplyCodexClaudeCompactionLimitsDoc(missing, sdktranslator.FormatClaude, compaction) || missing.Get("reasoning").Exists() {
		t.Fatalf("absent effort must not be introduced: %s", missing.Bytes())
	}

	for effort, want := range map[string]bool{"none": false, "minimal": false, "low": false, "medium": false, " Medium ": false, "high": true, "HIGH": true, "xhigh": true, "max": true, "ultra": true} {
		within := ojson.NewDocString(`{"reasoning":{"effort":"` + effort + `"}}`)
		if got := ApplyCodexClaudeCompactionLimitsDoc(within, sdktranslator.FormatClaude, compaction); got != want {
			t.Fatalf("effort %q capped = %v, want %v", effort, got, want)
		}
		if wantEffort := map[bool]string{true: "medium", false: effort}[want]; within.Get("reasoning.effort").String() != wantEffort {
			t.Fatalf("effort %q became %q, want %q", effort, within.Get("reasoning.effort").String(), wantEffort)
		}
	}
}

func TestApplyCodexClaudeCompactionLimitsDocDropsInjectedToolsForToollessCompaction(t *testing.T) {
	injected := `{"model":"gpt-6.1-sol","reasoning":{"effort":"medium"},"tools":[{"type":"image_generation","output_format":"png"}],"tool_choice":"auto","parallel_tool_calls":true}`
	for _, claudeTools := range []string{``, `"tools":[],`} {
		toolless := []byte(`{` + claudeTools + `"messages":[{"role":"user","content":` + compactionJSONString(compactionPromptFixture) + `}]}`)
		doc := ojson.NewDocString(injected)
		if !ApplyCodexClaudeCompactionLimitsDoc(doc, sdktranslator.FormatClaude, toolless) {
			t.Fatalf("expected injected tools to be dropped for %q", claudeTools)
		}
		for _, path := range []string{"tools", "tool_choice", "parallel_tool_calls"} {
			if doc.Get(path).Exists() {
				t.Fatalf("%s kept for tool-less compaction %q: %s", path, claudeTools, doc.Bytes())
			}
		}
		if doc.Get("reasoning.effort").String() != "medium" {
			t.Fatalf("effort changed: %s", doc.Bytes())
		}
	}

	normal := ojson.NewDocString(injected)
	if ApplyCodexClaudeCompactionLimitsDoc(normal, sdktranslator.FormatClaude, []byte(`{"messages":[{"role":"user","content":"Continue."}]}`)) || !normal.Get("tools.0").Exists() || !normal.Get("tool_choice").Exists() {
		t.Fatalf("tool-less normal turn must keep injected tools: %s", normal.Bytes())
	}

	nothingToDo := ojson.NewDocString(`{"reasoning":{"effort":"medium"}}`)
	toolless := []byte(`{"messages":[{"role":"user","content":` + compactionJSONString(compactionPromptFixture) + `}]}`)
	if ApplyCodexClaudeCompactionLimitsDoc(nothingToDo, sdktranslator.FormatClaude, toolless) {
		t.Fatalf("compaction already within limits must report no change: %s", nothingToDo.Bytes())
	}
}

func TestApplyCodexClaudeCompactionLimitsDocLogsShapeWithoutPromptText(t *testing.T) {
	hook := logtest.NewGlobal()
	t.Cleanup(hook.Reset)
	previousLevel := log.GetLevel()
	log.SetLevel(log.DebugLevel)
	t.Cleanup(func() { log.SetLevel(previousLevel) })
	modelRegistry := registry.GetGlobalRegistry()
	modelRegistry.RegisterClient("compaction-log-test", "codex", []*registry.ModelInfo{{ID: "gpt-6.3-astra", Type: "codex"}})
	t.Cleanup(func() { modelRegistry.UnregisterClient("compaction-log-test") })

	midTurn := []byte(`{"messages":[{"role":"user","content":[{"type":"tool_result","tool_use_id":"t","content":"x"},{"type":"text","text":` + compactionJSONString(compactionPromptFixture) + `}]}]}`)
	doc := ojson.NewDocString(`{"model":"gpt-6.3-astra","reasoning":{"effort":"xhigh"}}`)
	if !ApplyCodexClaudeCompactionLimitsDoc(doc, sdktranslator.FormatClaude, midTurn) {
		t.Fatal("expected mid-turn compaction effort to be capped")
	}
	entry := hook.LastEntry()
	if entry == nil || entry.Level != log.InfoLevel || entry.Message != "codex executor: applied Claude Code compaction limits" {
		t.Fatalf("expected one info entry, got %+v", hook.AllEntries())
	}
	for key, want := range map[string]any{"model": "gpt-6.3-astra", "old_effort": "xhigh", "new_effort": "medium", "tools_dropped": false} {
		if entry.Data[key] != want {
			t.Fatalf("%s = %v, want %v", key, entry.Data[key], want)
		}
	}

	hook.Reset()
	quoted := []byte(`{"messages":[{"role":"user","content":[{"type":"tool_result","tool_use_id":"t","content":"x"},{"type":"text","text":"also"},{"type":"text","text":` + compactionJSONString(compactionPromptFixture) + `}]}]}`)
	kept := ojson.NewDocString(`{"model":"gpt-6.3-astra","reasoning":{"effort":"xhigh"}}`)
	if ApplyCodexClaudeCompactionLimitsDoc(kept, sdktranslator.FormatClaude, quoted) {
		t.Fatal("extra user text must keep the effort")
	}
	entries := hook.AllEntries()
	if len(entries) != 1 || entries[0].Level != log.DebugLevel {
		t.Fatalf("expected one debug diagnostic entry, got %+v", entries)
	}
	want := map[string]any{"model": "gpt-6.3-astra", "blocks": 3, "text_blocks": 2, "reminders": 0, "tool_results": 1, "other_blocks": 0, "has_prefix": true, "has_suffix": true}
	for key, value := range want {
		if entries[0].Data[key] != value {
			t.Fatalf("%s = %v, want %v", key, entries[0].Data[key], value)
		}
	}
	line, errLine := entries[0].String()
	if errLine != nil {
		t.Fatal(errLine)
	}
	for _, fragment := range []string{"Your task", "CRITICAL", "REMINDER", "also"} {
		if strings.Contains(line, fragment) {
			t.Fatalf("diagnostic leaks prompt text %q: %s", fragment, line)
		}
	}

	hook.Reset()
	arbitrary := ojson.NewDocString(`{"model":"review-model@example.invalid","reasoning":{"effort":"review-secret@example.invalid"}}`)
	if !ApplyCodexClaudeCompactionLimitsDoc(arbitrary, sdktranslator.FormatClaude, midTurn) {
		t.Fatal("expected an unknown effort to be capped")
	}
	entry = hook.LastEntry()
	if entry == nil || entry.Data["old_effort"] != "other" || entry.Data["model"] != "unregistered" {
		t.Fatalf("expected sanitized fields, got %+v", hook.AllEntries())
	}
	line, errLine = entry.String()
	if errLine != nil {
		t.Fatal(errLine)
	}
	if strings.Contains(line, "review-") || strings.Contains(line, "example.invalid") {
		t.Fatalf("cap log leaks request strings: %s", line)
	}

	hook.Reset()
	if !ApplyCodexClaudeCompactionLimitsDoc(ojson.NewDocString(`{"model":"gpt-6.3-astra","reasoning":{"effort":"high"}}`), sdktranslator.FormatClaude, midTurn) {
		t.Fatal("expected a high effort to be capped")
	}
	if entry = hook.LastEntry(); entry == nil || entry.Data["old_effort"] != "high" || entry.Data["new_effort"] != "medium" {
		t.Fatalf("expected old_effort high and new_effort medium, got %+v", hook.AllEntries())
	}

	hook.Reset()
	if ApplyCodexClaudeCompactionLimitsDoc(ojson.NewDocString(`{"model":"gpt-6.3-astra","reasoning":{"effort":"low"}}`), sdktranslator.FormatClaude, midTurn) || len(hook.AllEntries()) != 0 {
		t.Fatalf("compaction at low must stay silent: %+v", hook.AllEntries())
	}

	hook.Reset()
	if !ApplyCodexClaudeCompactionLimitsDoc(ojson.NewDocString(`{"model":"gpt-6.3-astra","reasoning":{"effort":""}}`), sdktranslator.FormatClaude, midTurn) {
		t.Fatal("expected an empty effort to be capped")
	}
	if entry = hook.LastEntry(); entry == nil || entry.Data["old_effort"] != "unset" {
		t.Fatalf("expected old_effort unset, got %+v", hook.AllEntries())
	}

	hook.Reset()
	if ApplyCodexClaudeCompactionLimitsDoc(ojson.NewDocString(`{"reasoning":{"effort":"xhigh"}}`), sdktranslator.FormatClaude, []byte(`{"messages":[{"role":"user","content":"Continue."}]}`)) || len(hook.AllEntries()) != 0 {
		t.Fatalf("normal turn must stay silent: %+v", hook.AllEntries())
	}
}

func compactionJSONString(s string) string {
	out, errMarshal := json.Marshal(s)
	if errMarshal != nil {
		panic(errMarshal)
	}
	return string(out)
}
