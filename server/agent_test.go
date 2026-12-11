package server

import (
	"bytes"
	"embed"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newAgentTestServer(t *testing.T) (*Server, http.Handler, string) {
	t.Helper()
	cfgDir := t.TempDir()
	t.Setenv("REVIEW_CONFIG_DIR", cfgDir)
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("OPENAI_API_KEY", "")

	repoDir := t.TempDir()
	srv := NewServer(repoDir, embed.FS{})
	return srv, srv.Handler(), cfgDir
}

func TestAgentConfigPersistenceAndSecretProtection(t *testing.T) {
	_, handler, cfgDir := newAgentTestServer(t)

	// Default config
	req := httptest.NewRequest(http.MethodGet, "/api/agent/config", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var initial AgentConfigResponse
	if err := json.NewDecoder(rr.Body).Decode(&initial); err != nil {
		t.Fatalf("decode initial config: %v", err)
	}
	if initial.Provider != ProviderAnthropic || initial.Model != DefaultAnthropicMod || initial.HasAPIKey {
		t.Fatalf("unexpected default config: %+v", initial)
	}

	// Save config with API key
	body := `{"provider":"anthropic","model":"claude-test","baseUrl":"https://example.test/","apiKey":"sk-ant-secret-123"}`
	req = httptest.NewRequest(http.MethodPost, "/api/agent/config", strings.NewReader(body))
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 saving config, got %d: %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), "sk-ant-secret-123") {
		t.Fatalf("POST response leaked raw API key: %s", rr.Body.String())
	}
	var saved AgentConfigResponse
	if err := json.NewDecoder(rr.Body).Decode(&saved); err != nil {
		t.Fatalf("decode saved config: %v", err)
	}
	if !saved.HasAPIKey || saved.BaseURL != "https://example.test" || saved.Model != "claude-test" {
		t.Fatalf("unexpected saved config: %+v", saved)
	}

	// Verify file permissions are 0600
	agentPath := filepath.Join(cfgDir, ConfigAppDirName, AgentConfigFileName)
	info, err := os.Stat(agentPath)
	if err != nil {
		t.Fatalf("expected agent.json to exist: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Fatalf("expected 0600 permissions on agent.json, got %o", perm)
	}

	// GET must never echo raw apiKey
	req = httptest.NewRequest(http.MethodGet, "/api/agent/config", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if strings.Contains(rr.Body.String(), "sk-ant-secret-123") {
		t.Fatalf("GET response leaked raw API key: %s", rr.Body.String())
	}

	// Partial update without apiKey preserves existing key
	body = `{"provider":"anthropic","model":"claude-updated","baseUrl":"https://example.test"}`
	req = httptest.NewRequest(http.MethodPost, "/api/agent/config", strings.NewReader(body))
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	var updated AgentConfigResponse
	_ = json.NewDecoder(rr.Body).Decode(&updated)
	if !updated.HasAPIKey || updated.Model != "claude-updated" {
		t.Fatalf("expected existing API key preserved, got %+v", updated)
	}

	// Clear API key explicitly
	body = `{"provider":"anthropic","model":"claude-updated","baseUrl":"https://example.test","clearApiKey":true}`
	req = httptest.NewRequest(http.MethodPost, "/api/agent/config", strings.NewReader(body))
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	var cleared AgentConfigResponse
	_ = json.NewDecoder(rr.Body).Decode(&cleared)
	if cleared.HasAPIKey {
		t.Fatalf("expected API key to be cleared, got %+v", cleared)
	}
}

func TestAgentAnthropicProviderAndIncludeComments(t *testing.T) {
	srv, handler, _ := newAgentTestServer(t)

	var receivedHeaders http.Header
	var receivedBody map[string]interface{}
	callCount := 0

	mockAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if r.URL.Path != "/v1/messages" {
			t.Errorf("unexpected path: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		receivedHeaders = r.Header.Clone()
		_ = json.NewDecoder(r.Body).Decode(&receivedBody)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"content": []map[string]string{
				{"type": "text", "text": "Anthropic reply #" + string(rune('0'+callCount))},
			},
		})
	}))
	defer mockAPI.Close()

	t.Setenv("ANTHROPIC_API_KEY", "env-ant-key")
	cfgPayload, _ := json.Marshal(map[string]interface{}{
		"provider": ProviderAnthropic,
		"model":    "claude-sonnet-4-20250514",
		"baseUrl":  mockAPI.URL,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/agent/config", bytes.NewReader(cfgPayload))
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("config save failed: %d %s", rr.Code, rr.Body.String())
	}

	// Add a review comment
	srv.store.AddOrUpdate(&Comment{
		FilePath: "main.go",
		Line:     12,
		Text:     "Handle error here",
	})

	// Send with includeComments=true
	sendPayload := `{"message":"Please suggest a fix.","includeComments":true}`
	req = httptest.NewRequest(http.MethodPost, "/api/agent/send", strings.NewReader(sendPayload))
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	if receivedHeaders.Get("x-api-key") != "env-ant-key" {
		t.Errorf("expected x-api-key env-ant-key, got %q", receivedHeaders.Get("x-api-key"))
	}
	if receivedHeaders.Get("anthropic-version") != "2023-06-01" {
		t.Errorf("expected anthropic-version header, got %q", receivedHeaders.Get("anthropic-version"))
	}

	var sendResp struct {
		Reply    string         `json:"reply"`
		Messages []AgentMessage `json:"messages"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&sendResp); err != nil {
		t.Fatalf("decode send response: %v", err)
	}
	if sendResp.Reply != "Anthropic reply #1" {
		t.Fatalf("unexpected reply: %q", sendResp.Reply)
	}
	if len(sendResp.Messages) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(sendResp.Messages))
	}
	if !strings.Contains(sendResp.Messages[0].Content, "Handle error here") || !strings.Contains(sendResp.Messages[0].Content, "Please suggest a fix.") {
		t.Errorf("expected user message to include review comments and user text, got %q", sendResp.Messages[0].Content)
	}

	// Follow-up message should send prior conversation context
	req = httptest.NewRequest(http.MethodPost, "/api/agent/send", strings.NewReader(`{"message":"Follow up","includeComments":false}`))
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 on follow-up, got %d: %s", rr.Code, rr.Body.String())
	}
	msgsRaw, ok := receivedBody["messages"].([]interface{})
	if !ok || len(msgsRaw) != 3 {
		t.Fatalf("expected 3 messages in follow-up request context, got %v", receivedBody["messages"])
	}

	// GET and DELETE /api/agent/messages
	req = httptest.NewRequest(http.MethodGet, "/api/agent/messages", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	var listResp struct {
		Messages []AgentMessage `json:"messages"`
	}
	_ = json.NewDecoder(rr.Body).Decode(&listResp)
	if len(listResp.Messages) != 4 {
		t.Fatalf("expected 4 stored messages, got %d", len(listResp.Messages))
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/agent/messages", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting messages, got %d", rr.Code)
	}
	if len(srv.agent.ListMessages()) != 0 {
		t.Fatalf("expected messages cleared")
	}
}

func TestAgentOpenAIProvider(t *testing.T) {
	_, handler, _ := newAgentTestServer(t)

	var authHeader string
	var gotModel string
	mockAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		authHeader = r.Header.Get("Authorization")
		var payload struct {
			Model    string `json:"model"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		gotModel = payload.Model

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"choices": []map[string]interface{}{
				{"message": map[string]string{"role": "assistant", "content": "OpenAI response ok"}},
			},
		})
	}))
	defer mockAPI.Close()

	cfgPayload, _ := json.Marshal(map[string]interface{}{
		"provider": ProviderOpenAI,
		"model":    "gpt-4o-mini",
		"baseUrl":  mockAPI.URL,
		"apiKey":   "sk-openai-test",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/agent/config", bytes.NewReader(cfgPayload))
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("save config failed: %d", rr.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/agent/send", strings.NewReader(`{"message":"Hello OpenAI"}`))
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if authHeader != "Bearer sk-openai-test" {
		t.Errorf("expected Bearer auth header, got %q", authHeader)
	}
	if gotModel != "gpt-4o-mini" {
		t.Errorf("expected model gpt-4o-mini, got %q", gotModel)
	}
	var resp struct {
		Reply string `json:"reply"`
	}
	_ = json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Reply != "OpenAI response ok" {
		t.Fatalf("unexpected reply: %q", resp.Reply)
	}
}

func TestAgentCLIProvider(t *testing.T) {
	srv, handler, _ := newAgentTestServer(t)

	// 1. Stdin mode via `cat`
	cfgPayload, _ := json.Marshal(map[string]interface{}{
		"provider":   ProviderCLI,
		"cliCommand": "cat",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/agent/config", bytes.NewReader(cfgPayload))
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("save cli config failed: %d", rr.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/agent/send", strings.NewReader(`{"message":"Echo via stdin"}`))
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 from cat CLI, got %d: %s", rr.Code, rr.Body.String())
	}
	var resp struct {
		Reply string `json:"reply"`
	}
	_ = json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Reply != "Echo via stdin" {
		t.Fatalf("expected 'Echo via stdin', got %q", resp.Reply)
	}

	// 2. Verify cwd is repoRoot via `pwd`
	srv.agent.ClearMessages()
	cfgPayload, _ = json.Marshal(map[string]interface{}{
		"provider":   ProviderCLI,
		"cliCommand": "pwd",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/agent/config", bytes.NewReader(cfgPayload))
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	req = httptest.NewRequest(http.MethodPost, "/api/agent/send", strings.NewReader(`{"message":"where am i"}`))
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 from pwd CLI, got %d: %s", rr.Code, rr.Body.String())
	}
	_ = json.NewDecoder(rr.Body).Decode(&resp)
	wantDir, _ := filepath.EvalSymlinks(srv.repoRoot)
	gotDir, _ := filepath.EvalSymlinks(resp.Reply)
	if gotDir != wantDir {
		t.Errorf("expected CLI cwd %q, got %q", wantDir, gotDir)
	}

	// 3. Arg placeholder mode `{{prompt}}`
	srv.agent.ClearMessages()
	cfgPayload, _ = json.Marshal(map[string]interface{}{
		"provider":   ProviderCLI,
		"cliCommand": "printf 'arg:%s' {{prompt}}",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/agent/config", bytes.NewReader(cfgPayload))
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	req = httptest.NewRequest(http.MethodPost, "/api/agent/send", strings.NewReader(`{"message":"hello-arg"}`))
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 from printf CLI, got %d: %s", rr.Code, rr.Body.String())
	}
	_ = json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Reply != "arg:hello-arg" {
		t.Errorf("expected 'arg:hello-arg', got %q", resp.Reply)
	}

	// 4. Timeout handling
	srv.agent.cliTimeout = 100 * time.Millisecond
	cfgPayload, _ = json.Marshal(map[string]interface{}{
		"provider":   ProviderCLI,
		"cliCommand": "sleep 2",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/agent/config", bytes.NewReader(cfgPayload))
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	req = httptest.NewRequest(http.MethodPost, "/api/agent/send", strings.NewReader(`{"message":"slow"}`))
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadGateway {
		t.Fatalf("expected 502 on CLI timeout, got %d: %s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "timed out") {
		t.Errorf("expected timeout message, got %s", rr.Body.String())
	}
}

func TestAgentValidationErrors(t *testing.T) {
	_, handler, _ := newAgentTestServer(t)

	// Empty message without comments
	req := httptest.NewRequest(http.MethodPost, "/api/agent/send", strings.NewReader(`{"message":"   ","includeComments":true}`))
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty message without comments, got %d", rr.Code)
	}

	// Missing API key for Anthropic
	req = httptest.NewRequest(http.MethodPost, "/api/agent/send", strings.NewReader(`{"message":"hi"}`))
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing Anthropic API key, got %d: %s", rr.Code, rr.Body.String())
	}
}
