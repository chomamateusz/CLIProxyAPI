package helps

import (
	"testing"

	"github.com/MoeForge/moego/json"
	"github.com/MoeForge/moego/ojson"
	sdktranslator "github.com/router-for-me/CLIProxyAPI/v8/sdk/translator"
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
		{name: "normal turn", payload: `{"messages":[{"role":"user","content":"Summarize the diff."}]}`},
		{name: "prompt quoted mid message", payload: `{"messages":[{"role":"user","content":` + compactionJSONString("Look at this:\n"+compactionPromptFixture) + `}]}`},
		{name: "prompt quoted in second text block", payload: `{"messages":[{"role":"user","content":[{"type":"text","text":"analyze this quoted prompt"},{"type":"text","text":` + compactionJSONString(compactionPromptFixture) + `,"cache_control":{"type":"ephemeral"}}]}]}`},
		{name: "prompt next to an image", payload: `{"messages":[{"role":"user","content":[{"type":"image","source":{}},{"type":"text","text":` + compactionJSONString(compactionPromptFixture) + `}]}]}`},
		{name: "user prompt with the header asking for a summary", payload: `{"messages":[{"role":"user","content":"CRITICAL: Respond with TEXT ONLY. Do NOT call any tools. Your task is to create a detailed summary of this repo inside <summary></summary>."}]}`},
		{name: "prompt without the closing reminder", payload: `{"messages":[{"role":"user","content":"CRITICAL: Respond with TEXT ONLY. Do NOT call any tools.\n\nYour task is to create a detailed summary of the conversation so far.\n\n<summary>\n</summary>"}]}`},
		{name: "prompt in earlier message", payload: `{"messages":[{"role":"user","content":` + compactionJSONString(compactionPromptFixture) + `},{"role":"assistant","content":"x"},{"role":"user","content":"next"}]}`},
		{name: "prompt in tool result", payload: `{"messages":[{"role":"user","content":[{"type":"tool_result","tool_use_id":"t","content":` + compactionJSONString(compactionPromptFixture) + `}]}]}`},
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

func compactionJSONString(s string) string {
	out, errMarshal := json.Marshal(s)
	if errMarshal != nil {
		panic(errMarshal)
	}
	return string(out)
}
