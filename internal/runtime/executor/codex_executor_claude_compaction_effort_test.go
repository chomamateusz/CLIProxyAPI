package executor

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MoeForge/moego/ojson"
	"github.com/gorilla/websocket"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	cliproxyauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
	cliproxyexecutor "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/executor"
	coreusage "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/usage"
	sdktranslator "github.com/router-for-me/CLIProxyAPI/v8/sdk/translator"
)

const claudeCodeCompactionPromptFixture = "CRITICAL: Respond with TEXT ONLY. Do NOT call any tools.\n\n- Do NOT use Read, Bash, Grep, Glob, Edit, Write, or ANY other tool.\n\nYour task is to create a detailed summary of the conversation so far.\n\n<summary>\n1. Primary Request and Intent:\n</summary>\n\nREMINDER: Do NOT call any tools. Respond with plain text only — a <summary> block. Tool calls will be rejected and you will fail the task."

func claudeCodeTurnPayload(lastUserContent string, effort string) []byte {
	payload := `{"model":"gpt-6.1-sol","max_tokens":64000,"stream":true,` +
		`"thinking":{"type":"adaptive","display":"omitted"},` +
		`"context_management":{"edits":[{"type":"clear_thinking_20251015","keep":"all"}]},` +
		`"output_config":{"effort":"` + effort + `"},` +
		`"tools":[{"name":"Bash","description":"Run a shell command","input_schema":{"type":"object","properties":{"command":{"type":"string"}},"required":["command"]}}],` +
		`"messages":[{"role":"user","content":"Fix the bug."},{"role":"assistant","content":[{"type":"text","text":"Done."}]},` +
		`{"role":"user","content":` + lastUserContent + `}]}`
	return []byte(payload)
}

func claudeCodeMidTurnPayload(lastUserContent string, effort string) []byte {
	payload := `{"model":"gpt-6.3-astra","max_tokens":64000,"stream":true,` +
		`"thinking":{"type":"adaptive","display":"omitted"},` +
		`"context_management":{"edits":[{"type":"clear_thinking_20251015","keep":"all"}]},` +
		`"output_config":{"effort":"` + effort + `"},` +
		`"tools":[{"name":"Bash","description":"Run a shell command","input_schema":{"type":"object","properties":{"command":{"type":"string"}},"required":["command"]}}],` +
		`"messages":[{"role":"user","content":[{"type":"text","text":"<system-reminder>ctx</system-reminder>"},{"type":"text","text":"run echo hi"}]},` +
		`{"role":"system","content":"# Environment"},` +
		`{"role":"assistant","content":[{"type":"tool_use","id":"toolu_1","name":"Bash","input":{"command":"echo hi"}}]},` +
		`{"role":"user","content":` + lastUserContent + `}]}`
	return []byte(payload)
}

func TestCodexExecutorCapsClaudeCodeCompactionEffort(t *testing.T) {
	compactionString := fmt.Sprintf("%q", claudeCodeCompactionPromptFixture)
	compactionBlocks := fmt.Sprintf(`[{"type":"text","text":%q}]`, claudeCodeCompactionPromptFixture)
	midTurnCompaction := fmt.Sprintf(`[{"type":"tool_result","tool_use_id":"toolu_1","content":"hi","is_error":false},{"type":"text","text":%q}]`, claudeCodeCompactionPromptFixture)
	models := []config.PayloadModelRule{{Name: "gpt-6.1-sol", Protocol: "codex"}}
	for _, tt := range []struct {
		name       string
		content    string
		midTurn    bool
		effort     string
		payload    config.PayloadConfig
		wantEffort string
	}{
		{name: "mid-turn auto-compaction after a tool result is capped", content: midTurnCompaction, midTurn: true, effort: "xhigh", wantEffort: "medium"},
		{name: "mid-turn auto-compaction at max is capped", content: midTurnCompaction, midTurn: true, effort: "max", wantEffort: "medium"},
		{name: "mid-turn auto-compaction at high is capped", content: midTurnCompaction, midTurn: true, effort: "high", wantEffort: "medium"},
		{name: "mid-turn auto-compaction at medium is kept", content: midTurnCompaction, midTurn: true, effort: "medium", wantEffort: "medium"},
		{
			name:       "mid-turn tool result with extra user text keeps xhigh",
			content:    fmt.Sprintf(`[{"type":"tool_result","tool_use_id":"toolu_1","content":"hi"},{"type":"text","text":"also check this"},{"type":"text","text":%q}]`, claudeCodeCompactionPromptFixture),
			midTurn:    true,
			effort:     "xhigh",
			wantEffort: "xhigh",
		},
		{name: "mid-turn tool result alone keeps xhigh", content: `[{"type":"tool_result","tool_use_id":"toolu_1","content":"hi"}]`, midTurn: true, effort: "xhigh", wantEffort: "xhigh"},
		{name: "compaction xhigh is capped", content: compactionString, effort: "xhigh", wantEffort: "medium"},
		{name: "compaction text block is capped", content: compactionBlocks, effort: "xhigh", wantEffort: "medium"},
		{name: "compaction high is capped", content: compactionString, effort: "high", wantEffort: "medium"},
		{name: "compaction max is capped", content: compactionString, effort: "max", wantEffort: "medium"},
		{name: "compaction medium is kept", content: compactionString, effort: "medium", wantEffort: "medium"},
		{name: "compaction low is kept", content: compactionString, effort: "low", wantEffort: "low"},
		{
			name:    "operator override wins over the compaction cap",
			content: compactionString,
			effort:  "xhigh",
			payload: config.PayloadConfig{Override: []config.PayloadRule{
				{Models: models, Params: map[string]any{"reasoning.effort": "xhigh"}},
			}},
			wantEffort: "xhigh",
		},
		{
			name:    "operator default does not lift the compaction cap",
			content: compactionString,
			effort:  "xhigh",
			payload: config.PayloadConfig{Default: []config.PayloadRule{
				{Models: models, Params: map[string]any{"reasoning.effort": "xhigh"}},
			}},
			wantEffort: "medium",
		},
		{
			name:       "quoted prompt in a second text block keeps xhigh",
			content:    fmt.Sprintf(`[{"type":"text","text":"analyze this quoted prompt"},{"type":"text","text":%q,"cache_control":{"type":"ephemeral"}}]`, claudeCodeCompactionPromptFixture),
			effort:     "xhigh",
			wantEffort: "xhigh",
		},
		{name: "normal turn keeps xhigh", content: `"Continue with the refactor."`, effort: "xhigh", wantEffort: "xhigh"},
		{
			name:       "quoted compaction prompt inside a normal turn keeps xhigh",
			content:    fmt.Sprintf("%q", "Why does this prompt fail?\n"+claudeCodeCompactionPromptFixture),
			effort:     "xhigh",
			wantEffort: "xhigh",
		},
	} {
		for _, useWebsocket := range []bool{false, true} {
			for _, stream := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/websocket=%t/stream=%t", tt.name, useWebsocket, stream), func(t *testing.T) {
					req := cliproxyexecutor.Request{Model: "gpt-6.1-sol", Payload: claudeCodeTurnPayload(tt.content, tt.effort)}
					if tt.midTurn {
						req = cliproxyexecutor.Request{Model: "gpt-6.3-astra", Payload: claudeCodeMidTurnPayload(tt.content, tt.effort)}
					}
					body := captureCodexUpstreamBody(t, &config.Config{Payload: tt.payload}, req, useWebsocket, stream)
					if effort := ojson.GetBytes(body, "reasoning.effort"); effort.String() != tt.wantEffort {
						t.Fatalf("upstream reasoning.effort = %s, want %q; body=%s", effort.Raw, tt.wantEffort, body)
					}
				})
			}
		}
	}
}

func TestCodexExecutorSendsToollessClaudeCodeCompactionWithoutTools(t *testing.T) {
	const injectingModel = "gpt-5.4"
	toolless := func(lastUserContent string) []byte {
		payload, errDelete := ojson.DeleteBytes(claudeCodeTurnPayload(lastUserContent, "high"), "tools")
		if errDelete != nil {
			t.Fatal(errDelete)
		}
		payload, errSet := ojson.SetBytes(payload, "model", injectingModel)
		if errSet != nil {
			t.Fatal(errSet)
		}
		return payload
	}
	compaction := toolless(fmt.Sprintf("%q", claudeCodeCompactionPromptFixture))
	normal := toolless(`"Continue with the refactor."`)
	for _, useWebsocket := range []bool{false, true} {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("websocket=%t/stream=%t", useWebsocket, stream), func(t *testing.T) {
				control := captureCodexUpstreamBody(t, &config.Config{}, cliproxyexecutor.Request{Model: injectingModel, Payload: normal}, useWebsocket, stream)
				if !ojson.GetBytes(control, "tools.0").Exists() {
					t.Fatalf("expected the executor to inject a hosted tool into a tool-less normal turn; body=%s", control)
				}
				body := captureCodexUpstreamBody(t, &config.Config{}, cliproxyexecutor.Request{Model: injectingModel, Payload: compaction}, useWebsocket, stream)
				for _, path := range []string{"tools", "tool_choice", "parallel_tool_calls"} {
					if ojson.GetBytes(body, path).Exists() {
						t.Fatalf("upstream %s sent for a tool-less compaction; body=%s", path, body)
					}
				}
				if effort := ojson.GetBytes(body, "reasoning.effort").String(); effort != "medium" {
					t.Fatalf("upstream reasoning.effort = %q, want medium", effort)
				}
			})
		}
	}
}

func captureCodexUpstreamBody(t *testing.T, cfg *config.Config, req cliproxyexecutor.Request, useWebsocket, stream bool) []byte {
	t.Helper()
	requests := make(chan []byte, 1)
	completed := `{"type":"response.completed","response":{"id":"resp_compact","object":"response","status":"completed","model":"gpt-6.1-sol","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"<summary>ok</summary>"}]}]}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if useWebsocket {
			upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
			conn, errUpgrade := upgrader.Upgrade(w, r, nil)
			if errUpgrade != nil {
				t.Errorf("upgrade: %v", errUpgrade)
				return
			}
			defer func() {
				if errClose := conn.Close(); errClose != nil {
					t.Errorf("close websocket: %v", errClose)
				}
			}()
			_, body, errRead := conn.ReadMessage()
			if errRead != nil {
				t.Errorf("read websocket request: %v", errRead)
				return
			}
			requests <- body
			if errWrite := conn.WriteMessage(websocket.TextMessage, []byte(completed)); errWrite != nil {
				t.Errorf("write websocket response: %v", errWrite)
			}
			return
		}
		body, errRead := io.ReadAll(r.Body)
		if errRead != nil {
			t.Errorf("read upstream request: %v", errRead)
		}
		requests <- body
		w.Header().Set("Content-Type", "text/event-stream")
		if _, errWrite := io.WriteString(w, "data: "+completed+"\n\n"); errWrite != nil {
			t.Errorf("write upstream response: %v", errWrite)
		}
	}))
	t.Cleanup(server.Close)

	var executor cliproxyauth.ProviderExecutor = NewCodexExecutor(cfg)
	if useWebsocket {
		executor = NewCodexWebsocketsExecutor(cfg)
	}
	opts := cliproxyexecutor.Options{SourceFormat: sdktranslator.FormatClaude, Stream: stream}
	auth := codexOAuthTestAuth(server.URL)
	auth.ID = "codex-compaction-effort-test"
	if stream {
		result, errStream := executor.ExecuteStream(context.Background(), auth, req, opts)
		if errStream != nil {
			t.Fatalf("ExecuteStream: %v", errStream)
		}
		for chunk := range result.Chunks {
			if chunk.Err != nil {
				t.Fatalf("stream chunk: %v", chunk.Err)
			}
		}
	} else if _, errExecute := executor.Execute(context.Background(), auth, req, opts); errExecute != nil {
		t.Fatalf("Execute: %v", errExecute)
	}
	return <-requests
}

func TestCodexExecutorAttributesRoutedClaudeCodeCompactionUsageToTheServedModel(t *testing.T) {
	routed := []byte(`{"model":"gpt-6.1-sol(medium)","max_tokens":64000,"stream":true,` +
		`"thinking":{"type":"adaptive","display":"omitted"},"output_config":{"effort":"xhigh"},` +
		`"messages":[{"role":"user","content":"Fix the bug."},` +
		`{"role":"assistant","content":[{"type":"tool_use","id":"toolu_1","name":"Bash","input":{"command":"ls"}}]},` +
		`{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_1","content":"a.go"},{"type":"text","text":` + fmt.Sprintf("%q", claudeCodeCompactionPromptFixture) + `}]}]}`)
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprintf("stream=%t", stream), func(t *testing.T) {
			upstream := make(chan []byte, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, errRead := io.ReadAll(r.Body)
				if errRead != nil {
					t.Errorf("read upstream request: %v", errRead)
				}
				upstream <- body
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = io.WriteString(w, `data: {"type":"response.completed","response":{"id":"resp_routed","object":"response","status":"completed","model":"gpt-6.1-sol","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"<summary>ok</summary>"}]}],"usage":{"input_tokens":10,"output_tokens":20,"total_tokens":30}}}`+"\n\n")
			}))
			t.Cleanup(server.Close)

			alias := t.Name()
			capture := &codexResponseModelUsageCapture{alias: alias, records: make(chan coreusage.Record, 4)}
			coreusage.RegisterNamedPlugin(t.Name(), capture)
			t.Cleanup(func() { coreusage.RegisterNamedPlugin(t.Name(), codexResponseModelNoopUsagePlugin{}) })
			ctx := coreusage.WithRequestedModelAlias(context.Background(), alias)

			executor := NewCodexExecutor(&config.Config{})
			req := cliproxyexecutor.Request{Model: "gpt-6.1-sol(medium)", Payload: routed}
			opts := cliproxyexecutor.Options{SourceFormat: sdktranslator.FormatClaude, Stream: stream}
			if stream {
				result, errStream := executor.ExecuteStream(ctx, codexOAuthTestAuth(server.URL), req, opts)
				if errStream != nil {
					t.Fatalf("ExecuteStream: %v", errStream)
				}
				for chunk := range result.Chunks {
					if chunk.Err != nil {
						t.Fatalf("stream chunk: %v", chunk.Err)
					}
				}
			} else if _, errExecute := executor.Execute(ctx, codexOAuthTestAuth(server.URL), req, opts); errExecute != nil {
				t.Fatalf("Execute: %v", errExecute)
			}

			body := <-upstream
			if model := ojson.GetBytes(body, "model").String(); model != "gpt-6.1-sol" {
				t.Fatalf("upstream model = %q, want gpt-6.1-sol; body=%s", model, body)
			}
			if effort := ojson.GetBytes(body, "reasoning.effort").String(); effort != "medium" {
				t.Fatalf("upstream reasoning.effort = %q, want medium; body=%s", effort, body)
			}
			if ojson.GetBytes(body, "tools").Exists() || ojson.GetBytes(body, "tool_choice").Exists() {
				t.Fatalf("routed compaction sent tools upstream; body=%s", body)
			}
			record := capture.await(t)
			if record.Model != "gpt-6.1-sol" || record.ReasoningEffort != "medium" || record.Failed {
				t.Fatalf("usage record model = %q, effort = %q, failed = %t; want gpt-6.1-sol, medium", record.Model, record.ReasoningEffort, record.Failed)
			}
		})
	}
}
