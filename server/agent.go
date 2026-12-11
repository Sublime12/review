package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Sublime12/local_code_review/git"
)

const (
	AgentConfigFileName  = "agent.json"
	ProviderAnthropic    = "anthropic"
	ProviderOpenAI       = "openai"
	ProviderCLI          = "cli"
	DefaultAnthropicURL  = "https://api.anthropic.com"
	DefaultAnthropicMod  = "claude-sonnet-4-20250514"
	DefaultOpenAIURL     = "https://api.openai.com"
	DefaultOpenAIModel   = "gpt-4o"
	DefaultCLICommand    = "claude -p"
	defaultAgentTimeout  = 120 * time.Second
	defaultAgentSystem   = "You are a concise, expert code review assistant helping a developer inspect and improve a local repository."
)

type AgentConfig struct {
	Provider       string `json:"provider"`
	Model          string `json:"model"`
	BaseURL        string `json:"baseUrl"`
	CLICommand     string `json:"cliCommand"`
	APIKey         string `json:"apiKey,omitempty"`
	SessionHarness string `json:"sessionHarness,omitempty"`
	SessionID      string `json:"sessionId,omitempty"`
	SessionTitle   string `json:"sessionTitle,omitempty"`
}

type AgentConfigResponse struct {
	Provider       string `json:"provider"`
	Model          string `json:"model"`
	BaseURL        string `json:"baseUrl"`
	CLICommand     string `json:"cliCommand"`
	HasAPIKey      bool   `json:"hasApiKey"`
	EnvKeySet      bool   `json:"envKeySet"`
	SessionHarness string `json:"sessionHarness"`
	SessionID      string `json:"sessionId"`
	SessionTitle   string `json:"sessionTitle"`
}

type AgentConfigUpdate struct {
	Provider       string `json:"provider"`
	Model          string `json:"model"`
	BaseURL        string `json:"baseUrl"`
	CLICommand     string `json:"cliCommand"`
	APIKey         string `json:"apiKey"`
	ClearAPIKey    bool   `json:"clearApiKey"`
	SessionHarness string `json:"sessionHarness"`
	SessionID      string `json:"sessionId"`
	SessionTitle   string `json:"sessionTitle"`
}

type AgentMessage struct {
	ID        string    `json:"id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

type agentConfigError struct {
	msg string
}

func (e *agentConfigError) Error() string {
	return e.msg
}

type AgentManager struct {
	mu           sync.RWMutex
	repoRoot     string
	messages     []AgentMessage
	httpClient   *http.Client
	cliTimeout   time.Duration
	localTimeout time.Duration
}

func NewAgentManager(repoRoot string) *AgentManager {
	return &AgentManager{
		repoRoot: repoRoot,
		messages: []AgentMessage{},
		httpClient: &http.Client{
			Timeout: defaultAgentTimeout,
		},
		cliTimeout:   defaultAgentTimeout,
		localTimeout: defaultLocalSessionTimeout,
	}
}

func DefaultAgentConfig() AgentConfig {
	return AgentConfig{
		Provider:   ProviderAnthropic,
		Model:      DefaultAnthropicMod,
		BaseURL:    DefaultAnthropicURL,
		CLICommand: DefaultCLICommand,
	}
}

func AgentConfigFilePath() (string, error) {
	baseDir := os.Getenv("REVIEW_CONFIG_DIR")
	if baseDir == "" {
		var err error
		baseDir, err = os.UserConfigDir()
		if err != nil {
			return "", err
		}
	}
	return filepath.Join(baseDir, ConfigAppDirName, AgentConfigFileName), nil
}

func normalizeAgentConfig(cfg *AgentConfig) {
	cfg.Provider = strings.ToLower(strings.TrimSpace(cfg.Provider))
	switch cfg.Provider {
	case ProviderAnthropic, ProviderOpenAI, ProviderCLI, ProviderLocal:
	default:
		cfg.Provider = ProviderAnthropic
	}

	cfg.Model = strings.TrimSpace(cfg.Model)
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	cfg.CLICommand = strings.TrimSpace(cfg.CLICommand)
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)
	cfg.SessionHarness = strings.ToLower(strings.TrimSpace(cfg.SessionHarness))
	if cfg.SessionHarness != HarnessAgy && cfg.SessionHarness != HarnessClaude {
		cfg.SessionHarness = ""
	}
	cfg.SessionID = strings.TrimSpace(cfg.SessionID)
	cfg.SessionTitle = strings.TrimSpace(cfg.SessionTitle)

	switch cfg.Provider {
	case ProviderAnthropic:
		if cfg.Model == "" {
			cfg.Model = DefaultAnthropicMod
		}
		if cfg.BaseURL == "" {
			cfg.BaseURL = DefaultAnthropicURL
		}
	case ProviderOpenAI:
		if cfg.Model == "" {
			cfg.Model = DefaultOpenAIModel
		}
		if cfg.BaseURL == "" {
			cfg.BaseURL = DefaultOpenAIURL
		}
	case ProviderCLI:
		if cfg.CLICommand == "" {
			cfg.CLICommand = DefaultCLICommand
		}
	}
}

func (m *AgentManager) LoadConfig() AgentConfig {
	cfg := DefaultAgentConfig()
	cfgPath, err := AgentConfigFilePath()
	if err != nil {
		return cfg
	}
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(data, &cfg)
	normalizeAgentConfig(&cfg)
	return cfg
}

func (m *AgentManager) SaveConfig(update AgentConfigUpdate) (AgentConfigResponse, error) {
	existing := m.LoadConfig()
	cfg := AgentConfig{
		Provider:       update.Provider,
		Model:          update.Model,
		BaseURL:        update.BaseURL,
		CLICommand:     update.CLICommand,
		APIKey:         existing.APIKey,
		SessionHarness: existing.SessionHarness,
		SessionID:      existing.SessionID,
		SessionTitle:   existing.SessionTitle,
	}
	if strings.ToLower(strings.TrimSpace(update.Provider)) == ProviderLocal || update.SessionID != "" || update.SessionHarness != "" {
		cfg.SessionHarness = update.SessionHarness
		cfg.SessionID = update.SessionID
		cfg.SessionTitle = update.SessionTitle
	}
	if update.ClearAPIKey {
		cfg.APIKey = ""
	} else if strings.TrimSpace(update.APIKey) != "" {
		cfg.APIKey = strings.TrimSpace(update.APIKey)
	}

	normalizeAgentConfig(&cfg)

	cfgPath, err := AgentConfigFilePath()
	if err != nil {
		return AgentConfigResponse{}, err
	}
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0755); err != nil {
		return AgentConfigResponse{}, err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return AgentConfigResponse{}, err
	}
	data = append(data, '\n')
	if err := os.WriteFile(cfgPath, data, 0600); err != nil {
		return AgentConfigResponse{}, err
	}

	return m.PublicConfig(cfg), nil
}

func (m *AgentManager) PublicConfig(cfg AgentConfig) AgentConfigResponse {
	envKey := envAPIKeyForProvider(cfg.Provider)
	return AgentConfigResponse{
		Provider:       cfg.Provider,
		Model:          cfg.Model,
		BaseURL:        cfg.BaseURL,
		CLICommand:     cfg.CLICommand,
		HasAPIKey:      cfg.APIKey != "" || envKey != "",
		EnvKeySet:      envKey != "",
		SessionHarness: cfg.SessionHarness,
		SessionID:      cfg.SessionID,
		SessionTitle:   cfg.SessionTitle,
	}
}

func envAPIKeyForProvider(provider string) string {
	switch provider {
	case ProviderAnthropic:
		return strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY"))
	case ProviderOpenAI:
		return strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	default:
		return ""
	}
}

func resolveAPIKey(cfg AgentConfig) string {
	if cfg.APIKey != "" {
		return cfg.APIKey
	}
	return envAPIKeyForProvider(cfg.Provider)
}

func (m *AgentManager) ListMessages() []AgentMessage {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]AgentMessage, len(m.messages))
	copy(out, m.messages)
	return out
}

func (m *AgentManager) ClearMessages() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = []AgentMessage{}
}

func (m *AgentManager) Send(ctx context.Context, userContent string) (string, []AgentMessage, error) {
	return m.SendWithSession(ctx, userContent, "", "")
}

func (m *AgentManager) SendWithSession(ctx context.Context, userContent, sessionHarness, sessionID string) (string, []AgentMessage, error) {
	cfg := m.LoadConfig()

	m.mu.RLock()
	history := make([]AgentMessage, len(m.messages), len(m.messages)+1)
	copy(history, m.messages)
	m.mu.RUnlock()

	now := time.Now().UTC()
	userMsg := AgentMessage{
		ID:        fmt.Sprintf("user-%d", now.UnixNano()),
		Role:      "user",
		Content:   userContent,
		Timestamp: now,
	}
	convo := append(history, userMsg)

	overrideHarness := strings.ToLower(strings.TrimSpace(sessionHarness))
	overrideID := strings.TrimSpace(sessionID)

	var (
		reply string
		err   error
	)
	switch {
	case overrideHarness != "" && overrideID != "":
		reply, err = m.callLocalSession(ctx, overrideHarness, overrideID, userContent)
	case cfg.Provider == ProviderLocal:
		reply, err = m.callLocalSession(ctx, cfg.SessionHarness, cfg.SessionID, userContent)
	case cfg.Provider == ProviderAnthropic:
		reply, err = m.callAnthropic(ctx, cfg, convo)
	case cfg.Provider == ProviderOpenAI:
		reply, err = m.callOpenAI(ctx, cfg, convo)
	case cfg.Provider == ProviderCLI:
		reply, err = m.callCLI(ctx, cfg, convo)
	default:
		return "", nil, &agentConfigError{msg: fmt.Sprintf("unsupported agent provider: %s", cfg.Provider)}
	}
	if err != nil {
		return "", nil, err
	}

	replyTime := time.Now().UTC()
	assistantMsg := AgentMessage{
		ID:        fmt.Sprintf("assistant-%d", replyTime.UnixNano()),
		Role:      "assistant",
		Content:   reply,
		Timestamp: replyTime,
	}

	m.mu.Lock()
	m.messages = append(m.messages, userMsg, assistantMsg)
	snapshot := make([]AgentMessage, len(m.messages))
	copy(snapshot, m.messages)
	m.mu.Unlock()

	return reply, snapshot, nil
}

func (m *AgentManager) callAnthropic(ctx context.Context, cfg AgentConfig, convo []AgentMessage) (string, error) {
	apiKey := resolveAPIKey(cfg)
	if apiKey == "" {
		return "", &agentConfigError{msg: "Anthropic API key is required (configure it in Settings or set ANTHROPIC_API_KEY)"}
	}

	type anthropicMessage struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	msgs := make([]anthropicMessage, 0, len(convo))
	for _, msg := range convo {
		msgs = append(msgs, anthropicMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	payload := map[string]interface{}{
		"model":      cfg.Model,
		"max_tokens": 4096,
		"system":     defaultAgentSystem,
		"messages":   msgs,
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	endpoint := cfg.BaseURL + "/v1/messages"
	if strings.HasSuffix(cfg.BaseURL, "/v1") {
		endpoint = cfg.BaseURL + "/messages"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("anthropic request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", fmt.Errorf("failed to read anthropic response: %w", err)
	}

	var parsed struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Error *struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(respBody, &parsed)

	if resp.StatusCode >= 400 {
		if parsed.Error != nil && parsed.Error.Message != "" {
			return "", fmt.Errorf("anthropic API error (%d): %s", resp.StatusCode, parsed.Error.Message)
		}
		return "", fmt.Errorf("anthropic API error (%d): %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	var parts []string
	for _, block := range parsed.Content {
		if block.Type == "text" && block.Text != "" {
			parts = append(parts, block.Text)
		}
	}
	reply := strings.TrimSpace(strings.Join(parts, "\n"))
	if reply == "" {
		return "", errors.New("anthropic API returned an empty response")
	}
	return reply, nil
}

func (m *AgentManager) callOpenAI(ctx context.Context, cfg AgentConfig, convo []AgentMessage) (string, error) {
	apiKey := resolveAPIKey(cfg)
	if apiKey == "" && cfg.BaseURL == DefaultOpenAIURL {
		return "", &agentConfigError{msg: "OpenAI API key is required (configure it in Settings or set OPENAI_API_KEY)"}
	}

	type openAIMessage struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	msgs := make([]openAIMessage, 0, len(convo)+1)
	msgs = append(msgs, openAIMessage{
		Role:    "system",
		Content: defaultAgentSystem,
	})
	for _, msg := range convo {
		msgs = append(msgs, openAIMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	payload := map[string]interface{}{
		"model":    cfg.Model,
		"messages": msgs,
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	endpoint := cfg.BaseURL + "/v1/chat/completions"
	if strings.HasSuffix(cfg.BaseURL, "/v1") {
		endpoint = cfg.BaseURL + "/chat/completions"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("openai request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", fmt.Errorf("failed to read openai response: %w", err)
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(respBody, &parsed)

	if resp.StatusCode >= 400 {
		if parsed.Error != nil && parsed.Error.Message != "" {
			return "", fmt.Errorf("openai API error (%d): %s", resp.StatusCode, parsed.Error.Message)
		}
		return "", fmt.Errorf("openai API error (%d): %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	if len(parsed.Choices) == 0 {
		return "", errors.New("openai API returned no choices")
	}
	reply := strings.TrimSpace(parsed.Choices[0].Message.Content)
	if reply == "" {
		return "", errors.New("openai API returned an empty response")
	}
	return reply, nil
}

func (m *AgentManager) callCLI(ctx context.Context, cfg AgentConfig, convo []AgentMessage) (string, error) {
	if strings.TrimSpace(cfg.CLICommand) == "" {
		return "", &agentConfigError{msg: "CLI command is required"}
	}

	tokens, err := splitCommandArgs(cfg.CLICommand)
	if err != nil || len(tokens) == 0 {
		return "", &agentConfigError{msg: fmt.Sprintf("invalid CLI command: %v", err)}
	}

	prompt := formatCLIPrompt(convo)
	useStdin := true
	args := make([]string, 0, len(tokens)-1)
	for _, tok := range tokens[1:] {
		if strings.Contains(tok, "{{prompt}}") {
			useStdin = false
			tok = strings.ReplaceAll(tok, "{{prompt}}", prompt)
		}
		args = append(args, tok)
	}

	timeout := m.cliTimeout
	if timeout <= 0 {
		timeout = defaultAgentTimeout
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, tokens[0], args...)
	if m.repoRoot != "" {
		cmd.Dir = m.repoRoot
	}
	if useStdin {
		cmd.Stdin = strings.NewReader(prompt)
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			return "", fmt.Errorf("CLI command timed out after %s", timeout)
		}
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = strings.TrimSpace(stdout.String())
		}
		if detail != "" {
			return "", fmt.Errorf("CLI command failed: %v: %s", err, detail)
		}
		return "", fmt.Errorf("CLI command failed: %w", err)
	}

	output := strings.TrimSpace(stdout.String())
	if output == "" {
		output = strings.TrimSpace(stderr.String())
	}
	if output == "" {
		return "", errors.New("CLI command produced no output")
	}
	return output, nil
}

func formatCLIPrompt(convo []AgentMessage) string {
	if len(convo) == 0 {
		return ""
	}
	if len(convo) == 1 {
		return convo[0].Content
	}
	var sb strings.Builder
	for i, msg := range convo {
		if i > 0 {
			sb.WriteString("\n\n")
		}
		if msg.Role == "assistant" {
			sb.WriteString("Assistant:\n")
		} else {
			sb.WriteString("User:\n")
		}
		sb.WriteString(msg.Content)
	}
	return sb.String()
}

func splitCommandArgs(input string) ([]string, error) {
	var args []string
	var cur strings.Builder
	inSingle := false
	inDouble := false
	escaped := false
	hasToken := false

	for _, r := range input {
		if escaped {
			cur.WriteRune(r)
			escaped = false
			hasToken = true
			continue
		}
		if r == '\\' && !inSingle {
			escaped = true
			hasToken = true
			continue
		}
		if r == '\'' && !inDouble {
			inSingle = !inSingle
			hasToken = true
			continue
		}
		if r == '"' && !inSingle {
			inDouble = !inDouble
			hasToken = true
			continue
		}
		if !inSingle && !inDouble && (r == ' ' || r == '\t' || r == '\n') {
			if hasToken {
				args = append(args, cur.String())
				cur.Reset()
				hasToken = false
			}
			continue
		}
		cur.WriteRune(r)
		hasToken = true
	}

	if inSingle || inDouble {
		return nil, errors.New("unterminated quote in CLI command")
	}
	if hasToken {
		args = append(args, cur.String())
	}
	return args, nil
}

func (s *Server) handleAgentConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		cfg := s.agent.LoadConfig()
		writeJSON(w, http.StatusOK, s.agent.PublicConfig(cfg))
	case http.MethodPost:
		var update AgentConfigUpdate
		if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid agent config JSON"})
			return
		}
		pub, err := s.agent.SaveConfig(update)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, pub)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleAgentMessages(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"messages": s.agent.ListMessages(),
		})
	case http.MethodDelete:
		s.agent.ClearMessages()
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"success":  true,
			"messages": []AgentMessage{},
		})
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleAgentSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Message         string `json:"message"`
		IncludeComments bool   `json:"includeComments"`
		SessionHarness  string `json:"sessionHarness"`
		SessionID       string `json:"sessionId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	msgText := strings.TrimSpace(req.Message)
	hasComments := len(s.store.List()) > 0

	var fullPrompt string
	if req.IncludeComments && hasComments {
		reviewPrompt := s.store.GeneratePrompt()
		if msgText != "" {
			fullPrompt = reviewPrompt + "\n\n" + msgText
		} else {
			fullPrompt = reviewPrompt
		}
	} else {
		fullPrompt = msgText
	}

	if fullPrompt == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "message is required"})
		return
	}

	reply, messages, err := s.agent.SendWithSession(r.Context(), fullPrompt, req.SessionHarness, req.SessionID)
	if err != nil {
		status := http.StatusBadGateway
		var cfgErr *agentConfigError
		if errors.As(err, &cfgErr) {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"reply":    reply,
		"messages": messages,
	})
}

func (m *AgentManager) ProviderLabel(cfg AgentConfig, overrideHarness, overrideID string) string {
	harness := strings.ToLower(strings.TrimSpace(overrideHarness))
	sessID := strings.TrimSpace(overrideID)
	if harness != "" && sessID != "" {
		return fmt.Sprintf("%s · %s", harness, shortSessionID(sessID))
	}
	switch cfg.Provider {
	case ProviderLocal:
		if cfg.SessionID != "" {
			h := cfg.SessionHarness
			if h == "" {
				h = "session"
			}
			label := cfg.SessionTitle
			if label == "" {
				label = shortSessionID(cfg.SessionID)
			}
			return fmt.Sprintf("%s · %s", h, label)
		}
		return "Connected Session"
	case ProviderCLI:
		return fmt.Sprintf("CLI · %s", cfg.CLICommand)
	case ProviderOpenAI:
		return fmt.Sprintf("OpenAI · %s", cfg.Model)
	default:
		return fmt.Sprintf("Anthropic · %s", cfg.Model)
	}
}

func formatInlineAskPrompt(filePath string, line int, snippet []git.CodeLine, question string) string {
	var sb strings.Builder
	filePath = strings.TrimSpace(filePath)
	if filePath != "" && line > 0 {
		fmt.Fprintf(&sb, "Question about `%s` (line %d):\n\n", filePath, line)
		if len(snippet) > 0 {
			sb.WriteString("```\n")
			for _, cl := range snippet {
				marker := " "
				if cl.IsTarget {
					marker = ">"
				}
				fmt.Fprintf(&sb, "%s %4d | %s\n", marker, cl.LineNumber, cl.Content)
			}
			sb.WriteString("```\n\n")
		}
	} else if filePath != "" {
		fmt.Fprintf(&sb, "Question about `%s`:\n\n", filePath)
	}
	sb.WriteString(question)
	return sb.String()
}

func (s *Server) handleAgentAsk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Question       string `json:"question"`
		FilePath       string `json:"filePath"`
		Line           int    `json:"line"`
		SessionHarness string `json:"sessionHarness"`
		SessionID      string `json:"sessionId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	question := strings.TrimSpace(req.Question)
	if question == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "question is required"})
		return
	}
	if req.Line < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "line must be >= 0"})
		return
	}

	filePath := strings.TrimSpace(req.FilePath)
	var snippet []git.CodeLine
	if filePath != "" && req.Line > 0 {
		snippet, _ = git.GetLineContext(s.repoRoot, filePath, req.Line, 5)
	}

	fullPrompt := formatInlineAskPrompt(filePath, req.Line, snippet, question)
	cfg := s.agent.LoadConfig()

	reply, messages, err := s.agent.SendWithSession(r.Context(), fullPrompt, req.SessionHarness, req.SessionID)
	if err != nil {
		status := http.StatusBadGateway
		var cfgErr *agentConfigError
		if errors.As(err, &cfgErr) {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}

	now := time.Now().UTC()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"id":        fmt.Sprintf("qa-%d", now.UnixNano()),
		"filePath":  filePath,
		"line":      req.Line,
		"question":  question,
		"answer":    reply,
		"provider":  s.agent.ProviderLabel(cfg, req.SessionHarness, req.SessionID),
		"timestamp": now,
		"messages":  messages,
	})
}
