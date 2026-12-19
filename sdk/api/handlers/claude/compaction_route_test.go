package claude

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/MoeForge/moego/json"
	"github.com/MoeForge/moego/ojson"
	"github.com/gin-gonic/gin"
	claudemodels "github.com/router-for-me/CLIProxyAPI/v8/internal/client/claude/models"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/access"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/api/handlers"
	coreauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
	coreexecutor "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/executor"
	log "github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"
)

const (
	compactionRouteSource = "gpt-6.3-astra"
	compactionRouteTarget = "gpt-6.1-sol(medium)"
	compactionRouteServed = "gpt-6.1-sol"
)

const compactionRoutePrompt = "CRITICAL: Respond with TEXT ONLY. Do NOT call any tools.\n\n- Do NOT use Read, Bash, Grep, Glob, Edit, Write, or ANY other tool.\n\nYour task is to create a detailed summary of the conversation so far.\n\n<summary>\n1. Primary Request and Intent:\n</summary>\n\nREMINDER: Do NOT call any tools. Respond with plain text only — a <summary> block. Tool calls will be rejected and you will fail the task."

func compactionRouteBody(t *testing.T, model, lastUserContent string, stream bool) []byte {
	t.Helper()
	body := fmt.Sprintf(`{"model":%q,"max_tokens":64000,"stream":%t,`+
		`"metadata":{"user_id":"user_route_account__session_compaction-route"},`+
		`"thinking":{"type":"adaptive"},"output_config":{"effort":"xhigh"},`+
		`"tools":[{"name":"Bash","description":"Run","input_schema":{"type":"object"}}],"tool_choice":{"type":"auto"},`+
		`"messages":[{"role":"user","content":"Fix the bug."},`+
		`{"role":"assistant","content":[{"type":"thinking","thinking":"","signature":"sig"},{"type":"tool_use","id":"toolu_1","name":"Bash","input":{"command":"ls"}}]},`+
		`{"role":"user","content":%s}]}`, model, stream, lastUserContent)
	if !json.Valid([]byte(body)) {
		t.Fatalf("invalid fixture: %s", body)
	}
	return []byte(body)
}

func compactionRouteJSON(t *testing.T, value string) string {
	t.Helper()
	out, errMarshal := json.Marshal(value)
	if errMarshal != nil {
		t.Fatal(errMarshal)
	}
	return string(out)
}

func registerCompactionRouteModels(t *testing.T, clientID string, models ...string) {
	t.Helper()
	infos := make([]*registry.ModelInfo, 0, len(models))
	for _, model := range models {
		infos = append(infos, &registry.ModelInfo{ID: model})
	}
	registry.GetGlobalRegistry().RegisterClient(clientID, "compaction-route-test", infos)
	t.Cleanup(func() { registry.GetGlobalRegistry().UnregisterClient(clientID) })
}

func TestRouteClaudeCodeCompaction(t *testing.T) {
	registerCompactionRouteModels(t, t.Name(), compactionRouteSource, "gpt-6-astra", compactionRouteServed)
	gin.SetMode(gin.TestMode)
	prompt := compactionRouteJSON(t, compactionRoutePrompt)
	midTurn := `[{"type":"tool_result","tool_use_id":"toolu_1","content":"a.go"},{"type":"text","text":"<system-reminder>ctx</system-reminder>"},{"type":"text","text":` + prompt + `}]`
	for _, tc := range []struct {
		name    string
		body    []byte
		policy  *access.KeyPolicy
		wantNew bool
	}{
		{name: "compaction prompt", body: compactionRouteBody(t, compactionRouteSource, prompt, true), wantNew: true},
		{name: "mid-turn tool_result then prompt", body: compactionRouteBody(t, compactionRouteSource, midTurn, false), wantNew: true},
		{name: "gpt-6-astra compaction", body: compactionRouteBody(t, "gpt-6-astra", prompt, true), wantNew: true},
		{name: "suffixed source model", body: compactionRouteBody(t, compactionRouteSource+"(xhigh)", prompt, true), wantNew: true},
		{name: "allowed by an explicit model list", body: compactionRouteBody(t, compactionRouteSource, prompt, true), policy: &access.KeyPolicy{Models: []string{compactionRouteSource, compactionRouteServed}}, wantNew: true},
		{name: "normal turn", body: compactionRouteBody(t, compactionRouteSource, `"Continue with the refactor."`, true)},
		{name: "tool result alone", body: compactionRouteBody(t, compactionRouteSource, `[{"type":"tool_result","tool_use_id":"toolu_1","content":"a.go"}]`, true)},
		{name: "quoted prompt", body: compactionRouteBody(t, compactionRouteSource, compactionRouteJSON(t, "Why does this fail?\n"+compactionRoutePrompt), true)},
		{name: "prompt with extra user text", body: compactionRouteBody(t, compactionRouteSource, `[{"type":"tool_result","tool_use_id":"toolu_1","content":"a.go"},{"type":"text","text":"also"},{"type":"text","text":`+prompt+`}]`, true)},
		{name: "other model compaction", body: compactionRouteBody(t, "gpt-6.1-terra", prompt, true)},
		{name: "unrouted astra compaction", body: compactionRouteBody(t, "gpt-6.2-astra", prompt, true)},
		{name: "target already", body: compactionRouteBody(t, compactionRouteServed, prompt, true)},
		{name: "target excluded for the key", body: compactionRouteBody(t, compactionRouteSource, prompt, true), policy: &access.KeyPolicy{ExcludedModels: []string{"gpt-6.1-sol"}}},
		{name: "target not listed for the key", body: compactionRouteBody(t, compactionRouteSource, prompt, true), policy: &access.KeyPolicy{Models: []string{compactionRouteSource}}},
		{name: "source denied for the key", body: compactionRouteBody(t, compactionRouteSource, prompt, true), policy: &access.KeyPolicy{Models: []string{compactionRouteServed}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
			c.Request = c.Request.WithContext(access.WithKeyPolicy(c.Request.Context(), tc.policy))
			got := routeClaudeCodeCompaction(c, tc.body)
			if !tc.wantNew {
				if !bytes.Equal(got, tc.body) {
					t.Fatalf("body changed:\n got %s\nwant %s", got, tc.body)
				}
				return
			}
			if model := ojson.GetBytes(got, "model").String(); model != compactionRouteTarget {
				t.Fatalf("model = %q, want %q", model, compactionRouteTarget)
			}
			for _, path := range []string{"tools", "tool_choice"} {
				if ojson.GetBytes(got, path).Exists() {
					t.Fatalf("%s kept: %s", path, got)
				}
			}
			for _, path := range []string{"messages", "metadata", "thinking", "output_config", "stream", "max_tokens"} {
				if ojson.GetBytes(got, path).Raw != ojson.GetBytes(tc.body, path).Raw {
					t.Fatalf("%s changed:\n got %s\nwant %s", path, ojson.GetBytes(got, path).Raw, ojson.GetBytes(tc.body, path).Raw)
				}
			}
		})
	}
}

func TestRouteClaudeCodeCompactionNeedsAServingProvider(t *testing.T) {
	registerCompactionRouteModels(t, t.Name(), compactionRouteSource)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	body := compactionRouteBody(t, compactionRouteSource, compactionRouteJSON(t, compactionRoutePrompt), true)
	if got := routeClaudeCodeCompaction(c, body); !bytes.Equal(got, body) {
		t.Fatalf("body changed without a provider for %s: %s", compactionRouteServed, got)
	}
}

func TestRouteClaudeCodeCompactionLogsOnlyKnownModelNames(t *testing.T) {
	registerCompactionRouteModels(t, t.Name(), compactionRouteSource, compactionRouteServed)
	hook := logtest.NewGlobal()
	t.Cleanup(hook.Reset)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	body := compactionRouteBody(t, " GPT-6.3-Astra(review-secret@example.invalid)", compactionRouteJSON(t, compactionRoutePrompt), true)
	if got := ojson.GetBytes(routeClaudeCodeCompaction(c, body), "model").String(); got != compactionRouteTarget {
		t.Fatalf("model = %q, want %q", got, compactionRouteTarget)
	}
	entry := hook.LastEntry()
	if entry == nil || entry.Level != log.InfoLevel || entry.Data["from"] != compactionRouteSource || entry.Data["to"] != compactionRouteTarget {
		t.Fatalf("expected one routing info entry, got %+v", hook.AllEntries())
	}
	for _, logged := range hook.AllEntries() {
		line, errLine := logged.String()
		if errLine != nil {
			t.Fatal(errLine)
		}
		for _, fragment := range []string{"review-secret", "example.invalid", "Your task", "CRITICAL"} {
			if strings.Contains(line, fragment) {
				t.Fatalf("routing log leaks %q: %s", fragment, line)
			}
		}
	}
}

func TestClaudeMessagesRoutesOnlyCompactionAndKeepsSessionAffinityPerModel(t *testing.T) {
	executor := &compactionRouteExecutor{}
	selector := coreauth.NewSessionAffinitySelectorWithConfig(coreauth.SessionAffinityConfig{Fallback: &coreauth.RoundRobinSelector{}, TTL: time.Minute})
	t.Cleanup(selector.Stop)
	manager := coreauth.NewManager(nil, selector, nil)
	manager.RegisterExecutor(executor)
	for _, id := range []string{t.Name() + "-a", t.Name() + "-b"} {
		auth := &coreauth.Auth{ID: id, Provider: executor.Identifier(), Status: coreauth.StatusActive}
		if _, errRegister := manager.Register(context.Background(), auth); errRegister != nil {
			t.Fatal(errRegister)
		}
		registry.GetGlobalRegistry().RegisterClient(id, executor.Identifier(), []*registry.ModelInfo{{ID: compactionRouteSource}, {ID: compactionRouteServed}})
		t.Cleanup(func() { registry.GetGlobalRegistry().UnregisterClient(id) })
	}
	handler := NewClaudeCodeAPIHandler(handlers.NewBaseAPIHandlers(nil, manager))
	policy := &access.KeyPolicy{Models: []string{compactionRouteSource, compactionRouteServed}}
	alias := claudemodels.EnsureClaudeModelIDPrefix(compactionRouteSource)
	prompt := compactionRouteJSON(t, compactionRoutePrompt)
	send := func(body []byte) compactionRouteCall {
		t.Helper()
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(body))
		c.Request = c.Request.WithContext(access.WithKeyPolicy(c.Request.Context(), policy))
		handler.ClaudeMessages(c)
		if recorder.Code != http.StatusOK {
			t.Fatalf("status = %d; body=%s", recorder.Code, recorder.Body.String())
		}
		return executor.last(t)
	}

	normal := send(compactionRouteBody(t, alias, `"Continue."`, true))
	otherSession := bytes.Replace(compactionRouteBody(t, alias, prompt, true), []byte("session_compaction-route"), []byte("session_other"), 1)
	send(otherSession)
	compaction := send(compactionRouteBody(t, alias, prompt, true))
	nonStreamCompaction := send(compactionRouteBody(t, alias, prompt, false))
	after := send(compactionRouteBody(t, alias, `"Continue."`, true))

	if normal.model != compactionRouteSource || after.model != compactionRouteSource {
		t.Fatalf("normal turns executed as %q and %q, want %q", normal.model, after.model, compactionRouteSource)
	}
	for _, call := range []compactionRouteCall{compaction, nonStreamCompaction} {
		if call.model != compactionRouteTarget || ojson.GetBytes(call.payload, "model").String() != compactionRouteTarget {
			t.Fatalf("compaction executed as %q with payload model %q, want %q", call.model, ojson.GetBytes(call.payload, "model").String(), compactionRouteTarget)
		}
		if ojson.GetBytes(call.payload, "tools").Exists() || ojson.GetBytes(call.payload, "tool_choice").Exists() {
			t.Fatalf("compaction kept tools: %s", call.payload)
		}
	}
	if !ojson.GetBytes(after.payload, "tools.0").Exists() || !ojson.GetBytes(after.payload, "tool_choice").Exists() {
		t.Fatalf("normal turn lost its tools: %s", after.payload)
	}
	if compaction.authID == normal.authID {
		t.Fatalf("precondition: the compaction should bind a different auth than the normal turn, both used %s", normal.authID)
	}
	if after.authID != normal.authID {
		t.Fatalf("normal turn after compaction moved from %s to %s", normal.authID, after.authID)
	}
}

type compactionRouteCall struct {
	authID  string
	model   string
	payload []byte
}

type compactionRouteExecutor struct {
	mu    sync.Mutex
	calls []compactionRouteCall
}

func (*compactionRouteExecutor) Identifier() string { return "compaction-route-test" }

func (e *compactionRouteExecutor) record(auth *coreauth.Auth, req coreexecutor.Request) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.calls = append(e.calls, compactionRouteCall{authID: auth.ID, model: req.Model, payload: bytes.Clone(req.Payload)})
}

func (e *compactionRouteExecutor) last(t *testing.T) compactionRouteCall {
	t.Helper()
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.calls) == 0 {
		t.Fatal("no execution recorded")
	}
	return e.calls[len(e.calls)-1]
}

func (e *compactionRouteExecutor) Execute(_ context.Context, auth *coreauth.Auth, req coreexecutor.Request, _ coreexecutor.Options) (coreexecutor.Response, error) {
	e.record(auth, req)
	return coreexecutor.Response{Payload: []byte(`{"type":"message","role":"assistant","content":[{"type":"text","text":"<summary>ok</summary>"}]}`)}, nil
}

func (e *compactionRouteExecutor) CountTokens(ctx context.Context, auth *coreauth.Auth, req coreexecutor.Request, opts coreexecutor.Options) (coreexecutor.Response, error) {
	return e.Execute(ctx, auth, req, opts)
}

func (e *compactionRouteExecutor) ExecuteStream(_ context.Context, auth *coreauth.Auth, req coreexecutor.Request, _ coreexecutor.Options) (*coreexecutor.StreamResult, error) {
	e.record(auth, req)
	chunks := make(chan coreexecutor.StreamChunk, 1)
	chunks <- coreexecutor.StreamChunk{Payload: []byte("event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")}
	close(chunks)
	return &coreexecutor.StreamResult{Chunks: chunks}, nil
}

func (*compactionRouteExecutor) Refresh(_ context.Context, auth *coreauth.Auth) (*coreauth.Auth, error) {
	return auth, nil
}

func (*compactionRouteExecutor) HttpRequest(context.Context, *coreauth.Auth, *http.Request) (*http.Response, error) {
	return nil, fmt.Errorf("unexpected HTTP execution")
}
