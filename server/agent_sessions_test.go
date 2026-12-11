package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeMockSessionCLI(t *testing.T, dir, name string) string {
	t.Helper()
	scriptPath := filepath.Join(dir, name)
	var script string
	if name == HarnessAgy {
		script = `#!/bin/sh
if [ "$1" != "--resume" ] || [ -z "$2" ] || [ "$3" != "-p" ] || [ "$#" -lt 4 ]; then
  echo "flag needs an argument: -p" >&2
  exit 2
fi
printf "MOCK[agy] RESUME:%s|PWD:%s|PROMPT:%s" "$2" "$PWD" "$4"
`
	} else {
		script = `#!/bin/sh
prompt=$(cat)
printf "MOCK[%s] ARGS:%s|PWD:%s|PROMPT:%s" "` + name + `" "$*" "$PWD" "$prompt"
`
	}
	if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
		t.Fatalf("write mock CLI %s: %v", name, err)
	}
	return scriptPath
}

func TestDiscoverAgySessionsFromLS(t *testing.T) {
	_, handler, _ := newAgentTestServer(t)

	var gotCSRF string
	var gotConnectProto string
	var gotPath string

	mockLS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotCSRF = r.Header.Get("x-antigravity-csrf-token")
		gotConnectProto = r.Header.Get("Connect-Protocol-Version")

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"conversations": []map[string]interface{}{
				{
					"id": "11111111-1111-1111-1111-111111111111",
					"metadata": map[string]interface{}{
						"createTime": "2026-12-10T10:00:00Z",
						"projectId":  "proj-other",
					},
					"annotations": map[string]interface{}{
						"title":    "Other Active Session",
						"archived": false,
					},
					"state": map[string]interface{}{
						"summary":    "Fallback summary",
						"runState":   "RUN_STATE_RUNNING",
						"updateTime": "2026-12-10T12:00:00Z",
					},
				},
				{
					"id": "22222222-2222-2222-2222-222222222222",
					"metadata": map[string]interface{}{
						"createTime": "2026-12-10T09:00:00Z",
						"projectId":  "proj-current",
					},
					"annotations": map[string]interface{}{
						"title":    "",
						"archived": false,
					},
					"state": map[string]interface{}{
						"summary":    "Current Repo Review Session",
						"runState":   "RUN_STATE_IDLE",
						"updateTime": "2026-12-10T11:30:00Z",
					},
				},
				{
					"id": "33333333-3333-3333-3333-333333333333",
					"annotations": map[string]interface{}{
						"title":    "Archived Session",
						"archived": true,
					},
					"state": map[string]interface{}{
						"runState":   "RUN_STATE_IDLE",
						"updateTime": "2026-12-10T12:05:00Z",
					},
				},
				{
					"id": "44444444-4444-4444-4444-444444444444",
					"metadata": map[string]interface{}{
						"createTime":           "2026-12-10T12:01:00Z",
						"projectId":            "proj-current",
						"parentConversationId": "22222222-2222-2222-2222-222222222222",
					},
					"annotations": map[string]interface{}{
						"title":    "(untitled)",
						"archived": false,
					},
					"state": map[string]interface{}{
						"runState":   "RUN_STATE_RUNNING",
						"updateTime": "2026-12-10T12:06:00Z",
					},
				},
			},
		})
	}))
	defer mockLS.Close()

	lsAddr := strings.TrimPrefix(mockLS.URL, "http://")
	t.Setenv("ANTIGRAVITY_LS_ADDRESS", lsAddr)
	t.Setenv("ANTIGRAVITY_CSRF_TOKEN", "csrf-secret-xyz")
	t.Setenv("ANTIGRAVITY_CONVERSATION_ID", "22222222-2222-2222-2222-222222222222")
	t.Setenv("ANTIGRAVITY_PROJECT_ID", "proj-current")
	t.Setenv("REVIEW_CLAUDE_PROJECTS_DIR", t.TempDir())
	t.Setenv("REVIEW_AGY_BIN", "/usr/bin/true")

	req := httptest.NewRequest(http.MethodGet, "/api/agent/sessions", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	if gotPath != "/product.v1.ConversationService/ListConversations" {
		t.Errorf("unexpected LS path: %q", gotPath)
	}
	if gotCSRF != "csrf-secret-xyz" {
		t.Errorf("expected csrf token header, got %q", gotCSRF)
	}
	if gotConnectProto != "1" {
		t.Errorf("expected Connect-Protocol-Version=1, got %q", gotConnectProto)
	}

	var resp LocalAgentSessionsResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode sessions response: %v", err)
	}
	if !resp.AgyAvailable {
		t.Errorf("expected agyAvailable=true")
	}
	if len(resp.Sessions) != 2 {
		t.Fatalf("expected 2 non-archived sessions, got %d: %+v", len(resp.Sessions), resp.Sessions)
	}

	// Current conversation should be sorted first
	first := resp.Sessions[0]
	if first.ID != "22222222-2222-2222-2222-222222222222" || !first.IsCurrent || !first.MatchesRepo {
		t.Errorf("expected current session first, got %+v", first)
	}
	if first.Title != "Current Repo Review Session" || first.Status != "idle" || first.Harness != HarnessAgy {
		t.Errorf("unexpected first session fields: %+v", first)
	}

	second := resp.Sessions[1]
	if second.ID != "11111111-1111-1111-1111-111111111111" || second.Status != "running" || second.Title != "Other Active Session" {
		t.Errorf("unexpected second session fields: %+v", second)
	}
}

func TestDiscoverClaudeSessionsFromProjectsDir(t *testing.T) {
	srv, handler, _ := newAgentTestServer(t)

	claudeProjects := t.TempDir()
	matchingProjDir := filepath.Join(claudeProjects, encodeClaudeProjectPath(srv.repoRoot))
	otherProjDir := filepath.Join(claudeProjects, "-tmp-some-other-repo")
	if err := os.MkdirAll(matchingProjDir, 0755); err != nil {
		t.Fatalf("mkdir matching proj: %v", err)
	}
	if err := os.MkdirAll(otherProjDir, 0755); err != nil {
		t.Fatalf("mkdir other proj: %v", err)
	}

	// Matching repo session with summary + malformed line to verify resilience
	matchingLines := strings.Join([]string{
		`not valid json at all`,
		`{"type":"user","sessionId":"claude-match-1","cwd":` + mustJSONString(t, srv.repoRoot) + `,"gitBranch":"feat/sessions","timestamp":"2026-12-10T10:00:00Z","message":{"role":"user","content":"Help review the diff"}}`,
		`{"type":"summary","summary":"Reviewing local session discovery","timestamp":"2026-12-10T10:05:00Z"}`,
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(matchingProjDir, "claude-match-1.jsonl"), []byte(matchingLines), 0644); err != nil {
		t.Fatalf("write matching claude jsonl: %v", err)
	}

	// Subagent file that must be skipped
	if err := os.WriteFile(filepath.Join(matchingProjDir, "agent-sub-1.jsonl"), []byte(`{"type":"user","sessionId":"agent-sub-1"}`+"\n"), 0644); err != nil {
		t.Fatalf("write subagent jsonl: %v", err)
	}

	// Non-matching repo session with array-style user content
	otherLines := `{"type":"user","sessionId":"claude-other-2","cwd":"/tmp/some/other/repo","gitBranch":"main","timestamp":"2026-12-10T11:00:00Z","message":{"role":"user","content":[{"type":"text","text":"Fix CSS layout bug\nwith wrapping"}]}}` + "\n"
	otherPath := filepath.Join(otherProjDir, "claude-other-2.jsonl")
	if err := os.WriteFile(otherPath, []byte(otherLines), 0644); err != nil {
		t.Fatalf("write other claude jsonl: %v", err)
	}
	oldTime := time.Now().Add(-2 * time.Hour)
	_ = os.Chtimes(otherPath, oldTime, oldTime)

	// Isolate from host agy LS/brain
	t.Setenv("ANTIGRAVITY_LS_ADDRESS", "")
	t.Setenv("ANTIGRAVITY_CSRF_TOKEN", "")
	t.Setenv("REVIEW_AGY_BIN", "")
	t.Setenv("REVIEW_AGY_DIR", t.TempDir())
	t.Setenv("REVIEW_CLAUDE_PROJECTS_DIR", claudeProjects)
	t.Setenv("REVIEW_CLAUDE_BIN", "/usr/bin/true")

	req := httptest.NewRequest(http.MethodGet, "/api/agent/sessions", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp LocalAgentSessionsResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !resp.ClaudeAvailable {
		t.Errorf("expected claudeAvailable=true")
	}

	var claudeSessions []LocalAgentSession
	for _, s := range resp.Sessions {
		if s.Harness == HarnessClaude {
			claudeSessions = append(claudeSessions, s)
		}
	}
	if len(claudeSessions) != 2 {
		t.Fatalf("expected 2 claude sessions (skipping agent-*.jsonl), got %d: %+v", len(claudeSessions), claudeSessions)
	}

	// Matching repo session should be sorted ahead of non-matching
	first := claudeSessions[0]
	if first.ID != "claude-match-1" || !first.MatchesRepo {
		t.Errorf("expected matching repo session first, got %+v", first)
	}
	if first.Title != "Reviewing local session discovery" || first.Branch != "feat/sessions" {
		t.Errorf("unexpected matching session metadata: %+v", first)
	}

	second := claudeSessions[1]
	if second.ID != "claude-other-2" || second.MatchesRepo {
		t.Errorf("expected non-matching session second, got %+v", second)
	}
	if second.Title != "Fix CSS layout bug with wrapping" || second.Branch != "main" {
		t.Errorf("unexpected second session metadata: %+v", second)
	}
}

func TestForwardMessageToLocalAgyAndClaudeSessions(t *testing.T) {
	srv, handler, _ := newAgentTestServer(t)
	binDir := t.TempDir()
	mockAgy := writeMockSessionCLI(t, binDir, "agy")
	mockClaude := writeMockSessionCLI(t, binDir, "claude")

	t.Setenv("REVIEW_AGY_BIN", mockAgy)
	t.Setenv("REVIEW_CLAUDE_BIN", mockClaude)

	// Seed a review comment to verify includeComments forwarding
	srv.store.AddOrUpdate(&Comment{
		FilePath: "server/agent.go",
		Line:     42,
		Text:     "Check session timeout handling",
	})

	// 1. Save config targeting local agy session
	cfgPayload, _ := json.Marshal(map[string]interface{}{
		"provider":       ProviderLocal,
		"sessionHarness": HarnessAgy,
		"sessionId":      "aaaa-1111-agy",
		"sessionTitle":   "Active Agy Session",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/agent/config", bytes.NewReader(cfgPayload))
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("save local config failed: %d %s", rr.Code, rr.Body.String())
	}
	var saved AgentConfigResponse
	if err := json.NewDecoder(rr.Body).Decode(&saved); err != nil {
		t.Fatalf("decode saved config: %v", err)
	}
	if saved.Provider != ProviderLocal || saved.SessionHarness != HarnessAgy || saved.SessionID != "aaaa-1111-agy" || saved.SessionTitle != "Active Agy Session" {
		t.Fatalf("unexpected saved local config: %+v", saved)
	}

	// Send message with includeComments=true
	req = httptest.NewRequest(http.MethodPost, "/api/agent/send", strings.NewReader(`{"message":"Explain this diff","includeComments":true}`))
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 forwarding to agy, got %d: %s", rr.Code, rr.Body.String())
	}
	var agyResp struct {
		Reply string `json:"reply"`
	}
	_ = json.NewDecoder(rr.Body).Decode(&agyResp)
	if !strings.Contains(agyResp.Reply, "MOCK[agy]") {
		t.Errorf("expected mock agy reply, got %q", agyResp.Reply)
	}
	if !strings.Contains(agyResp.Reply, "RESUME:aaaa-1111-agy|") {
		t.Errorf("expected --resume aaaa-1111-agy -p <prompt> args, got %q", agyResp.Reply)
	}
	if !strings.Contains(agyResp.Reply, "Check session timeout handling") || !strings.Contains(agyResp.Reply, "Explain this diff") {
		t.Errorf("expected -p prompt argument to contain review comment and user message, got %q", agyResp.Reply)
	}

	wantDir, _ := filepath.EvalSymlinks(srv.repoRoot)
	if wantDir != "" && !strings.Contains(agyResp.Reply, "PWD:"+wantDir+"|") && !strings.Contains(agyResp.Reply, "PWD:"+srv.repoRoot+"|") {
		t.Errorf("expected cwd %q in mock output, got %q", srv.repoRoot, agyResp.Reply)
	}

	// 2. Forward directly to a claude session via request override
	req = httptest.NewRequest(http.MethodPost, "/api/agent/send", strings.NewReader(`{"message":"Check tests","includeComments":false,"sessionHarness":"claude","sessionId":"bbbb-2222-claude"}`))
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 forwarding to claude, got %d: %s", rr.Code, rr.Body.String())
	}
	var claudeResp struct {
		Reply string `json:"reply"`
	}
	_ = json.NewDecoder(rr.Body).Decode(&claudeResp)
	if !strings.Contains(claudeResp.Reply, "MOCK[claude]") {
		t.Errorf("expected mock claude reply, got %q", claudeResp.Reply)
	}
	if !strings.Contains(claudeResp.Reply, "ARGS:--resume bbbb-2222-claude -p|") {
		t.Errorf("expected --resume bbbb-2222-claude -p args, got %q", claudeResp.Reply)
	}
	if !strings.Contains(claudeResp.Reply, "PROMPT:Check tests") {
		t.Errorf("expected stdin prompt 'Check tests', got %q", claudeResp.Reply)
	}

	// 3. Reject invalid session ID starting with '-'
	req = httptest.NewRequest(http.MethodPost, "/api/agent/send", strings.NewReader(`{"message":"hi","sessionHarness":"claude","sessionId":"--bad-flag"}`))
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for flag-like sessionId, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestDiscoverAgySessionsFromCLITable(t *testing.T) {
	_, handler, _ := newAgentTestServer(t)

	binDir := t.TempDir()
	mockAgy := filepath.Join(binDir, "agy")
	script := `#!/bin/sh
if [ "$1" != "conversations" ] || [ "$2" != "list" ] || [ "$3" != "--sort" ] || [ "$4" != "age" ] || [ "$5" != "--limit" ] || [ "$6" != "0" ]; then
  echo "unexpected args: $*" >&2
  exit 2
fi
cat <<'EOF'
Saved conversations: 7 (total 118.6 MB)

ID                                    SIZE     MODIFIED          STATUS  TITLE
b4394c07-c546-47de-bc61-1a1b160f55a8  1.1 MB   2026-11-18 18:35  idle    Debugging Code Error
9570993d-a900-4e56-a722-5f5988b3d159  1.9 MB   2026-12-10 21:06  idle    (untitled)
aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee  512 KB   2026-12-10 21:10  idle    (UNTITLED)
11111111-2222-3333-4444-555555555555  3.2 MB   2026-12-10 21:15  idle    Refactor Diff Parser
22222222-3333-4444-5555-666666666666  4.0 MB   2026-12-10 21:20  active  (untitled)
33333333-4444-5555-6666-777777777777  2.5 MB   2026-12-10 20:00  idle    (untitled)
d0be0342-b3b0-49b7-a9b6-eae3e87755fa  27.4 MB  2026-12-10 22:26  active  GitHub Issue Review And Implementation
EOF
`
	if err := os.WriteFile(mockAgy, []byte(script), 0755); err != nil {
		t.Fatalf("write mock agy CLI: %v", err)
	}

	t.Setenv("ANTIGRAVITY_LS_ADDRESS", "")
	t.Setenv("ANTIGRAVITY_CSRF_TOKEN", "")
	t.Setenv("ANTIGRAVITY_CONVERSATION_ID", "33333333-4444-5555-6666-777777777777")
	t.Setenv("REVIEW_AGY_BIN", mockAgy)
	t.Setenv("REVIEW_AGY_DIR", t.TempDir())
	t.Setenv("REVIEW_CLAUDE_PROJECTS_DIR", t.TempDir())

	req := httptest.NewRequest(http.MethodGet, "/api/agent/sessions", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp LocalAgentSessionsResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode sessions response: %v", err)
	}

	if len(resp.Sessions) != 5 {
		t.Fatalf("expected 5 sessions (2 idle untitled filtered out), got %d: %+v", len(resp.Sessions), resp.Sessions)
	}

	wantTime := func(s string) time.Time {
		t.Helper()
		parsed, err := time.ParseInLocation("2006-01-02 15:04", s, time.Local)
		if err != nil {
			t.Fatalf("parse wantTime %q: %v", s, err)
		}
		return parsed.UTC()
	}

	// Expected sort order:
	// 0: isCurrent (33333333..., idle, (untitled) kept because isCurrent)
	// 1: running newest (d0be0342..., active -> running, 2026-12-10 22:26)
	// 2: running older (22222222..., active -> running, (untitled) kept because running, 2026-12-10 21:20)
	// 3: idle newest (11111111..., idle, 2026-12-10 21:15)
	// 4: idle older (b4394c07..., idle, 2026-11-18 18:35)
	checks := []struct {
		id        string
		title     string
		status    string
		isCurrent bool
		updatedAt time.Time
	}{
		{"33333333-4444-5555-6666-777777777777", "(untitled)", "idle", true, wantTime("2026-12-10 20:00")},
		{"d0be0342-b3b0-49b7-a9b6-eae3e87755fa", "GitHub Issue Review And Implementation", "running", false, wantTime("2026-12-10 22:26")},
		{"22222222-3333-4444-5555-666666666666", "(untitled)", "running", false, wantTime("2026-12-10 21:20")},
		{"11111111-2222-3333-4444-555555555555", "Refactor Diff Parser", "idle", false, wantTime("2026-12-10 21:15")},
		{"b4394c07-c546-47de-bc61-1a1b160f55a8", "Debugging Code Error", "idle", false, wantTime("2026-11-18 18:35")},
	}

	for i, want := range checks {
		got := resp.Sessions[i]
		if got.ID != want.id || got.Title != want.title || got.Status != want.status || got.IsCurrent != want.isCurrent || !got.UpdatedAt.Equal(want.updatedAt) {
			t.Errorf("session[%d] mismatch:\n  got:  id=%q title=%q status=%q isCurrent=%v updatedAt=%v\n  want: id=%q title=%q status=%q isCurrent=%v updatedAt=%v",
				i, got.ID, got.Title, got.Status, got.IsCurrent, got.UpdatedAt,
				want.id, want.title, want.status, want.isCurrent, want.updatedAt)
		}
	}
}

func mustJSONString(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("marshal string: %v", err)
	}
	return string(b)
}
