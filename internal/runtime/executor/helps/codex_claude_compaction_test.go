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

func TestCapCodexClaudeCompactionEffortDoc(t *testing.T) {
	compaction := []byte(`{"messages":[{"role":"user","content":` + compactionJSONString(compactionPromptFixture) + `}]}`)
	doc := ojson.NewDocString(`{"reasoning":{"effort":"xhigh","summary":"auto"},"input":[{"type":"configuration_update","reasoning":{"effort":"high"}},{"type":"configuration_update","reasoning":{"effort":"minimal"}},{"type":"message","role":"user"}]}`)
	if !CapCodexClaudeCompactionEffortDoc(doc, sdktranslator.FormatClaude, compaction) {
		t.Fatal("expected compaction effort to be capped")
	}
	for path, want := range map[string]string{
		"reasoning.effort":         "low",
		"reasoning.summary":        "auto",
		"input.0.reasoning.effort": "low",
		"input.1.reasoning.effort": "minimal",
		"input.2.reasoning.effort": "",
		"input.2.type":             "message",
	} {
		if got := doc.Get(path).String(); got != want {
			t.Fatalf("%s = %q, want %q", path, got, want)
		}
	}

	other := ojson.NewDocString(`{"reasoning":{"effort":"xhigh"}}`)
	if CapCodexClaudeCompactionEffortDoc(other, sdktranslator.FormatOpenAIResponse, compaction) {
		t.Fatal("non-Claude source must not be capped")
	}
	if got := other.Get("reasoning.effort").String(); got != "xhigh" {
		t.Fatalf("reasoning.effort = %q, want xhigh", got)
	}

	missing := ojson.NewDocString(`{"model":"gpt"}`)
	if CapCodexClaudeCompactionEffortDoc(missing, sdktranslator.FormatClaude, compaction) || missing.Get("reasoning").Exists() {
		t.Fatalf("absent effort must not be introduced: %s", missing.Bytes())
	}
}

func TestCapCodexClaudeCompactionEffortDocLogsShapeWithoutPromptText(t *testing.T) {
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
	if !CapCodexClaudeCompactionEffortDoc(doc, sdktranslator.FormatClaude, midTurn) {
		t.Fatal("expected mid-turn compaction effort to be capped")
	}
	entry := hook.LastEntry()
	if entry == nil || entry.Level != log.InfoLevel {
		t.Fatalf("expected one info entry, got %+v", hook.AllEntries())
	}
	for key, want := range map[string]any{"model": "gpt-6.3-astra", "old_effort": "xhigh", "new_effort": "low"} {
		if entry.Data[key] != want {
			t.Fatalf("%s = %v, want %v", key, entry.Data[key], want)
		}
	}

	hook.Reset()
	quoted := []byte(`{"messages":[{"role":"user","content":[{"type":"tool_result","tool_use_id":"t","content":"x"},{"type":"text","text":"also"},{"type":"text","text":` + compactionJSONString(compactionPromptFixture) + `}]}]}`)
	kept := ojson.NewDocString(`{"model":"gpt-6.3-astra","reasoning":{"effort":"xhigh"}}`)
	if CapCodexClaudeCompactionEffortDoc(kept, sdktranslator.FormatClaude, quoted) {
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
	if !CapCodexClaudeCompactionEffortDoc(arbitrary, sdktranslator.FormatClaude, midTurn) {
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
	if !CapCodexClaudeCompactionEffortDoc(ojson.NewDocString(`{"model":"gpt-6.3-astra","reasoning":{"effort":""}}`), sdktranslator.FormatClaude, midTurn) {
		t.Fatal("expected an empty effort to be capped")
	}
	if entry = hook.LastEntry(); entry == nil || entry.Data["old_effort"] != "unset" {
		t.Fatalf("expected old_effort unset, got %+v", hook.AllEntries())
	}

	hook.Reset()
	if CapCodexClaudeCompactionEffortDoc(ojson.NewDocString(`{"reasoning":{"effort":"xhigh"}}`), sdktranslator.FormatClaude, []byte(`{"messages":[{"role":"user","content":"Continue."}]}`)) || len(hook.AllEntries()) != 0 {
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
