package server

import (
	"bufio"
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
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	ProviderLocal              = "local"
	HarnessAgy                 = "agy"
	HarnessClaude              = "claude"
	defaultLocalSessionTimeout = 180 * time.Second
	agyLSTimeout               = 3 * time.Second
	agyCLITimeout              = 5 * time.Second
	maxClaudeSessionFiles      = 25
	maxClaudeReadBytes         = 512 << 10
	maxClaudeReadLines         = 200
)

var (
	uuidPattern      = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)
	agyCLIRowPattern = regexp.MustCompile(`^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})\s+.+?\s+(\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2})\s+(\S+)(?:\s+(.*))?$`)
)

type LocalAgentSession struct {
	ID          string    `json:"id"`
	Harness     string    `json:"harness"`
	Title       string    `json:"title"`
	ProjectPath string    `json:"projectPath,omitempty"`
	Branch      string    `json:"branch,omitempty"`
	Status      string    `json:"status"`
	MatchesRepo bool      `json:"matchesRepo"`
	IsCurrent   bool      `json:"isCurrent"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type LocalAgentSessionsResponse struct {
	Sessions        []LocalAgentSession `json:"sessions"`
	AgyAvailable    bool                `json:"agyAvailable"`
	ClaudeAvailable bool                `json:"claudeAvailable"`
}

func resolveAgyBinary() (string, bool) {
	if override := strings.TrimSpace(os.Getenv("REVIEW_AGY_BIN")); override != "" {
		return override, true
	}
	path, err := exec.LookPath("agy")
	if err != nil {
		return "", false
	}
	return path, true
}

func resolveClaudeBinary() (string, bool) {
	if override := strings.TrimSpace(os.Getenv("REVIEW_CLAUDE_BIN")); override != "" {
		return override, true
	}
	path, err := exec.LookPath("claude")
	if err != nil {
		return "", false
	}
	return path, true
}

func (m *AgentManager) DiscoverLocalSessions(ctx context.Context) LocalAgentSessionsResponse {
	agyBin, agyAvail := resolveAgyBinary()
	_, claudeAvail := resolveClaudeBinary()

	sessions := make([]LocalAgentSession, 0)
	seen := make(map[string]struct{})
	addUnique := func(list []LocalAgentSession) {
		for _, sess := range list {
			key := sess.Harness + ":" + sess.ID
			if sess.ID == "" {
				continue
			}
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			sessions = append(sessions, sess)
		}
	}

	agySessions := m.discoverAgySessions(ctx, agyBin, agyAvail)
	addUnique(agySessions)

	claudeSessions := m.discoverClaudeSessions()
	addUnique(claudeSessions)

	sortLocalAgentSessions(sessions)

	return LocalAgentSessionsResponse{
		Sessions:        sessions,
		AgyAvailable:    agyAvail,
		ClaudeAvailable: claudeAvail,
	}
}

func (m *AgentManager) discoverAgySessions(ctx context.Context, agyBin string, agyAvail bool) []LocalAgentSession {
	currentConvID := strings.TrimSpace(os.Getenv("ANTIGRAVITY_CONVERSATION_ID"))
	currentProjectID := strings.TrimSpace(os.Getenv("ANTIGRAVITY_PROJECT_ID"))

	if list, ok := discoverAgyFromLS(ctx, currentConvID, currentProjectID); ok {
		return list
	}

	if agyAvail {
		if list := discoverAgyFromCLI(ctx, agyBin, currentConvID); len(list) > 0 {
			return list
		}
	}

	return discoverAgyFromBrainDir(currentConvID)
}

func discoverAgyFromLS(ctx context.Context, currentConvID, currentProjectID string) ([]LocalAgentSession, bool) {
	addr := strings.TrimSpace(os.Getenv("ANTIGRAVITY_LS_ADDRESS"))
	csrf := strings.TrimSpace(os.Getenv("ANTIGRAVITY_CSRF_TOKEN"))
	if addr == "" || csrf == "" {
		return nil, false
	}

	endpoint := addr
	if !strings.HasPrefix(endpoint, "http://") && !strings.HasPrefix(endpoint, "https://") {
		endpoint = "http://" + endpoint
	}
	endpoint = strings.TrimRight(endpoint, "/") + "/product.v1.ConversationService/ListConversations"

	reqCtx, cancel := context.WithTimeout(ctx, agyLSTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, strings.NewReader(`{"pageSize":20,"includeArchived":false}`))
	if err != nil {
		return nil, false
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connect-Protocol-Version", "1")
	req.Header.Set("x-antigravity-csrf-token", csrf)

	client := &http.Client{Timeout: agyLSTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, false
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, false
	}

	var parsed struct {
		Conversations []struct {
			ID       string `json:"id"`
			Metadata struct {
				CreateTime           string `json:"createTime"`
				ProjectID            string `json:"projectId"`
				ParentConversationID string `json:"parentConversationId"`
			} `json:"metadata"`
			Annotations struct {
				Title    string `json:"title"`
				Archived bool   `json:"archived"`
			} `json:"annotations"`
			State struct {
				Summary    string `json:"summary"`
				RunState   string `json:"runState"`
				UpdateTime string `json:"updateTime"`
			} `json:"state"`
		} `json:"conversations"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, false
	}

	out := make([]LocalAgentSession, 0, len(parsed.Conversations))
	for _, conv := range parsed.Conversations {
		id := strings.TrimSpace(conv.ID)
		if id == "" || conv.Annotations.Archived || strings.TrimSpace(conv.Metadata.ParentConversationID) != "" {
			continue
		}
		title := strings.TrimSpace(conv.Annotations.Title)
		if title == "" {
			title = strings.TrimSpace(conv.State.Summary)
		}
		if title == "" {
			title = "Antigravity " + shortSessionID(id)
		}

		status := "idle"
		if conv.State.RunState == "RUN_STATE_RUNNING" {
			status = "running"
		}

		updatedAt := parseTimestamp(conv.State.UpdateTime)
		if updatedAt.IsZero() {
			updatedAt = parseTimestamp(conv.Metadata.CreateTime)
		}

		isCurrent := currentConvID != "" && id == currentConvID
		matchesRepo := isCurrent || (currentProjectID != "" && conv.Metadata.ProjectID == currentProjectID)

		out = append(out, LocalAgentSession{
			ID:          id,
			Harness:     HarnessAgy,
			Title:       truncateSessionTitle(title, 80),
			Status:      status,
			MatchesRepo: matchesRepo,
			IsCurrent:   isCurrent,
			UpdatedAt:   updatedAt,
		})
	}
	return out, true
}

func discoverAgyFromCLI(ctx context.Context, agyBin, currentConvID string) []LocalAgentSession {
	runCtx, cancel := context.WithTimeout(ctx, agyCLITimeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, agyBin, "conversations", "list", "--sort", "age", "--limit", "0")
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return nil
	}

	raw := strings.TrimSpace(stdout.String())
	if raw == "" {
		return nil
	}

	// Support JSON output if agy ever emits structured JSON.
	if strings.HasPrefix(raw, "{") || strings.HasPrefix(raw, "[") {
		if parsed := parseAgyCLIJSON(raw, currentConvID); len(parsed) > 0 {
			return parsed
		}
	}

	lines := strings.Split(raw, "\n")
	out := make([]LocalAgentSession, 0, len(lines))
	now := time.Now().UTC()
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		var (
			id        string
			title     string
			status    string
			updatedAt time.Time
		)

		if m := agyCLIRowPattern.FindStringSubmatch(trimmed); m != nil {
			id = m[1]
			modifiedStr := strings.Join(strings.Fields(m[2]), " ")
			if parsedTime, err := time.ParseInLocation("2006-01-02 15:04", modifiedStr, time.Local); err == nil {
				updatedAt = parsedTime.UTC()
			}
			switch strings.ToLower(strings.TrimSpace(m[3])) {
			case "active", "running":
				status = "running"
			case "idle":
				status = "idle"
			default:
				status = "recent"
			}
			title = strings.TrimSpace(m[4])
		} else {
			id = uuidPattern.FindString(trimmed)
			if id == "" {
				continue
			}
			rest := strings.TrimSpace(strings.Replace(trimmed, id, "", 1))
			title = strings.Trim(rest, " \t|-:")
			status = "recent"
		}

		isCurrent := currentConvID != "" && id == currentConvID
		if strings.EqualFold(title, "(untitled)") && status != "running" && !isCurrent {
			continue
		}
		if title == "" {
			title = "Antigravity " + shortSessionID(id)
		}
		if status == "recent" && isCurrent {
			status = "idle"
		}
		if updatedAt.IsZero() {
			updatedAt = now.Add(-time.Duration(i) * time.Second)
		}

		out = append(out, LocalAgentSession{
			ID:          id,
			Harness:     HarnessAgy,
			Title:       truncateSessionTitle(title, 80),
			Status:      status,
			MatchesRepo: isCurrent,
			IsCurrent:   isCurrent,
			UpdatedAt:   updatedAt,
		})
	}
	return out
}

func parseAgyCLIJSON(raw, currentConvID string) []LocalAgentSession {
	type item struct {
		ID         string `json:"id"`
		Title      string `json:"title"`
		Summary    string `json:"summary"`
		RunState   string `json:"runState"`
		UpdateTime string `json:"updateTime"`
	}
	var items []item
	if strings.HasPrefix(raw, "[") {
		_ = json.Unmarshal([]byte(raw), &items)
	} else {
		var wrapper struct {
			Conversations []item `json:"conversations"`
		}
		_ = json.Unmarshal([]byte(raw), &wrapper)
		items = wrapper.Conversations
	}
	out := make([]LocalAgentSession, 0, len(items))
	for _, it := range items {
		id := strings.TrimSpace(it.ID)
		if id == "" {
			continue
		}
		title := strings.TrimSpace(it.Title)
		if title == "" {
			title = strings.TrimSpace(it.Summary)
		}
		if title == "" {
			title = "Antigravity " + shortSessionID(id)
		}
		status := "recent"
		if it.RunState == "RUN_STATE_RUNNING" {
			status = "running"
		} else if it.RunState == "RUN_STATE_IDLE" {
			status = "idle"
		}
		isCurrent := currentConvID != "" && id == currentConvID
		out = append(out, LocalAgentSession{
			ID:          id,
			Harness:     HarnessAgy,
			Title:       truncateSessionTitle(title, 80),
			Status:      status,
			MatchesRepo: isCurrent,
			IsCurrent:   isCurrent,
			UpdatedAt:   parseTimestamp(it.UpdateTime),
		})
	}
	return out
}

func discoverAgyFromBrainDir(currentConvID string) []LocalAgentSession {
	brainDir := strings.TrimSpace(os.Getenv("REVIEW_AGY_DIR"))
	if brainDir == "" {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return nil
		}
		brainDir = filepath.Join(home, ".gemini", "antigravity-cli", "brain")
	}

	entries, err := os.ReadDir(brainDir)
	if err != nil {
		return nil
	}

	type dirItem struct {
		id      string
		path    string
		modTime time.Time
	}
	dirs := make([]dirItem, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !uuidPattern.MatchString(name) || len(name) != 36 {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		dirs = append(dirs, dirItem{
			id:      name,
			path:    filepath.Join(brainDir, name),
			modTime: info.ModTime().UTC(),
		})
	}

	sort.Slice(dirs, func(i, j int) bool {
		return dirs[i].modTime.After(dirs[j].modTime)
	})
	if len(dirs) > 20 {
		dirs = dirs[:20]
	}

	out := make([]LocalAgentSession, 0, len(dirs))
	for _, d := range dirs {
		title := readAgyBrainTitle(d.path)
		if title == "" {
			title = "Antigravity " + shortSessionID(d.id)
		}
		isCurrent := currentConvID != "" && d.id == currentConvID
		status := "recent"
		if isCurrent || time.Since(d.modTime) < 5*time.Minute {
			status = "idle"
		}
		out = append(out, LocalAgentSession{
			ID:          d.id,
			Harness:     HarnessAgy,
			Title:       truncateSessionTitle(title, 80),
			Status:      status,
			MatchesRepo: isCurrent,
			IsCurrent:   isCurrent,
			UpdatedAt:   d.modTime,
		})
	}
	return out
}

func readAgyBrainTitle(dirPath string) string {
	candidates := []string{"task.md", "implementation_plan.md", "walkthrough.md"}
	for _, name := range candidates {
		data, err := os.ReadFile(filepath.Join(dirPath, name))
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "#") {
				heading := strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
				if heading != "" {
					return heading
				}
			}
		}
	}
	return ""
}

func resolveClaudeProjectsDir() string {
	if override, ok := os.LookupEnv("REVIEW_CLAUDE_PROJECTS_DIR"); ok {
		return strings.TrimSpace(override)
	}
	if cfgDir := strings.TrimSpace(os.Getenv("CLAUDE_CONFIG_DIR")); cfgDir != "" {
		return filepath.Join(cfgDir, "projects")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".claude", "projects")
}

func (m *AgentManager) discoverClaudeSessions() []LocalAgentSession {
	projectsDir := resolveClaudeProjectsDir()
	if projectsDir == "" {
		return nil
	}

	projectEntries, err := os.ReadDir(projectsDir)
	if err != nil {
		return nil
	}

	type sessionFile struct {
		path          string
		parentDirName string
		modTime       time.Time
	}
	var files []sessionFile

	for _, projEntry := range projectEntries {
		projPath := filepath.Join(projectsDir, projEntry.Name())
		if !projEntry.IsDir() {
			if strings.HasSuffix(projEntry.Name(), ".jsonl") && !strings.HasPrefix(projEntry.Name(), "agent-") {
				if info, err := projEntry.Info(); err == nil {
					files = append(files, sessionFile{
						path:          projPath,
						parentDirName: "",
						modTime:       info.ModTime().UTC(),
					})
				}
			}
			continue
		}
		subEntries, err := os.ReadDir(projPath)
		if err != nil {
			continue
		}
		for _, sub := range subEntries {
			if sub.IsDir() {
				continue
			}
			name := sub.Name()
			if !strings.HasSuffix(name, ".jsonl") || strings.HasPrefix(name, "agent-") {
				continue
			}
			info, err := sub.Info()
			if err != nil {
				continue
			}
			files = append(files, sessionFile{
				path:          filepath.Join(projPath, name),
				parentDirName: projEntry.Name(),
				modTime:       info.ModTime().UTC(),
			})
		}
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].modTime.After(files[j].modTime)
	})
	if len(files) > maxClaudeSessionFiles {
		files = files[:maxClaudeSessionFiles]
	}

	cleanRepo := cleanResolvedPath(m.repoRoot)
	encodedRepo := encodeClaudeProjectPath(cleanRepo)

	out := make([]LocalAgentSession, 0, len(files))
	for _, f := range files {
		sess, ok := parseClaudeSessionFile(f.path, f.parentDirName, f.modTime, cleanRepo, encodedRepo)
		if ok {
			out = append(out, sess)
		}
	}
	return out
}

func parseClaudeSessionFile(filePath, parentDirName string, modTime time.Time, cleanRepo, encodedRepo string) (LocalAgentSession, bool) {
	f, err := os.Open(filePath)
	if err != nil {
		return LocalAgentSession{}, false
	}
	defer f.Close()

	stem := strings.TrimSuffix(filepath.Base(filePath), ".jsonl")
	sessionID := stem
	var (
		cwd        string
		gitBranch  string
		summary    string
		firstUser  string
		latestTime time.Time
	)

	reader := bufio.NewReaderSize(io.LimitReader(f, maxClaudeReadBytes), 64<<10)
	for linesRead := 0; linesRead < maxClaudeReadLines; linesRead++ {
		lineBytes, err := reader.ReadBytes('\n')
		if len(lineBytes) > 0 {
			var entry struct {
				Type      string `json:"type"`
				SessionID string `json:"sessionId"`
				CWD       string `json:"cwd"`
				GitBranch string `json:"gitBranch"`
				Summary   string `json:"summary"`
				Timestamp string `json:"timestamp"`
				Message   *struct {
					Role    string          `json:"role"`
					Content json.RawMessage `json:"content"`
				} `json:"message"`
			}
			if jsonErr := json.Unmarshal(bytes.TrimSpace(lineBytes), &entry); jsonErr == nil {
				if entry.SessionID != "" && sessionID == stem {
					sessionID = strings.TrimSpace(entry.SessionID)
				}
				if entry.CWD != "" && cwd == "" {
					cwd = strings.TrimSpace(entry.CWD)
				}
				if entry.GitBranch != "" && gitBranch == "" {
					gitBranch = strings.TrimSpace(entry.GitBranch)
				}
				if ts := parseTimestamp(entry.Timestamp); !ts.IsZero() && ts.After(latestTime) {
					latestTime = ts
				}
				if strings.TrimSpace(entry.Summary) != "" {
					summary = strings.TrimSpace(entry.Summary)
				}
				if firstUser == "" && entry.Message != nil && (entry.Type == "user" || entry.Message.Role == "user") {
					if text := extractClaudeMessageText(entry.Message.Content); text != "" {
						firstUser = text
					}
				}
			}
		}
		if err != nil {
			break
		}
	}

	if sessionID == "" {
		return LocalAgentSession{}, false
	}

	title := summary
	if title == "" {
		title = firstUser
	}
	if title == "" {
		title = "Claude " + shortSessionID(sessionID)
	}

	updatedAt := modTime
	if !latestTime.IsZero() && latestTime.After(updatedAt) {
		updatedAt = latestTime
	}

	matchesRepo := false
	if cleanRepo != "" {
		if cwd != "" {
			matchesRepo = cleanResolvedPath(cwd) == cleanRepo
		} else if parentDirName != "" && encodedRepo != "" {
			matchesRepo = parentDirName == encodedRepo
		}
	}

	status := "recent"
	if time.Since(updatedAt) < 5*time.Minute {
		status = "idle"
	}

	return LocalAgentSession{
		ID:          sessionID,
		Harness:     HarnessClaude,
		Title:       truncateSessionTitle(title, 80),
		ProjectPath: cwd,
		Branch:      gitBranch,
		Status:      status,
		MatchesRepo: matchesRepo,
		IsCurrent:   false,
		UpdatedAt:   updatedAt,
	}, true
}

func extractClaudeMessageText(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return ""
	}
	var asStr string
	if err := json.Unmarshal(raw, &asStr); err == nil {
		return cleanPromptPreview(asStr)
	}
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if err := json.Unmarshal(raw, &blocks); err == nil {
		for _, b := range blocks {
			if (b.Type == "" || b.Type == "text") && strings.TrimSpace(b.Text) != "" {
				if preview := cleanPromptPreview(b.Text); preview != "" {
					return preview
				}
			}
		}
	}
	return ""
}

func cleanPromptPreview(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	fields := strings.Fields(s)
	return strings.Join(fields, " ")
}

func truncateSessionTitle(s string, maxRunes int) string {
	s = cleanPromptPreview(s)
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	if maxRunes <= 1 {
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-1]) + "…"
}

func shortSessionID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

func parseTimestamp(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t.UTC()
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.UTC()
	}
	return time.Time{}
}

func cleanResolvedPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	cleaned := filepath.Clean(p)
	if resolved, err := filepath.EvalSymlinks(cleaned); err == nil {
		return filepath.Clean(resolved)
	}
	return cleaned
}

func encodeClaudeProjectPath(p string) string {
	if p == "" {
		return ""
	}
	replacer := strings.NewReplacer("/", "-", "\\", "-", ":", "-")
	return replacer.Replace(filepath.Clean(p))
}

func statusSortRank(status string) int {
	switch status {
	case "running":
		return 0
	case "idle":
		return 1
	default:
		return 2
	}
}

func sortLocalAgentSessions(sessions []LocalAgentSession) {
	sort.SliceStable(sessions, func(i, j int) bool {
		a, b := sessions[i], sessions[j]
		if a.IsCurrent != b.IsCurrent {
			return a.IsCurrent
		}
		if a.MatchesRepo != b.MatchesRepo {
			return a.MatchesRepo
		}
		ra, rb := statusSortRank(a.Status), statusSortRank(b.Status)
		if ra != rb {
			return ra < rb
		}
		if !a.UpdatedAt.Equal(b.UpdatedAt) {
			return a.UpdatedAt.After(b.UpdatedAt)
		}
		return a.ID < b.ID
	})
}

func (m *AgentManager) callLocalSession(ctx context.Context, harness, sessionID, prompt string) (string, error) {
	harness = strings.ToLower(strings.TrimSpace(harness))
	sessionID = strings.TrimSpace(sessionID)

	if harness != HarnessAgy && harness != HarnessClaude {
		return "", &agentConfigError{msg: "select a connected agy or claude session before sending"}
	}
	if sessionID == "" {
		return "", &agentConfigError{msg: "select a connected session ID before sending"}
	}
	if strings.HasPrefix(sessionID, "-") {
		return "", &agentConfigError{msg: "invalid session ID"}
	}

	var (
		bin   string
		found bool
	)
	switch harness {
	case HarnessAgy:
		bin, found = resolveAgyBinary()
	case HarnessClaude:
		bin, found = resolveClaudeBinary()
	}
	if !found {
		return "", &agentConfigError{msg: fmt.Sprintf("%s CLI binary was not found in PATH", harness)}
	}

	timeout := m.localTimeout
	if timeout <= 0 {
		timeout = defaultLocalSessionTimeout
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var cmd *exec.Cmd
	if harness == HarnessAgy {
		cmd = exec.CommandContext(runCtx, bin, "--resume", sessionID, "-p", prompt)
	} else {
		cmd = exec.CommandContext(runCtx, bin, "--resume", sessionID, "-p")
		cmd.Stdin = strings.NewReader(prompt)
	}
	if m.repoRoot != "" {
		cmd.Dir = m.repoRoot
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			return "", fmt.Errorf("%s session timed out after %s", harness, timeout)
		}
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = strings.TrimSpace(stdout.String())
		}
		if detail != "" {
			return "", fmt.Errorf("%s session command failed: %v: %s", harness, err, detail)
		}
		return "", fmt.Errorf("%s session command failed: %w", harness, err)
	}

	output := strings.TrimSpace(stdout.String())
	if output == "" {
		output = strings.TrimSpace(stderr.String())
	}
	if output == "" {
		return "", fmt.Errorf("%s session produced no output", harness)
	}
	return output, nil
}

func (s *Server) handleAgentSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, s.agent.DiscoverLocalSessions(r.Context()))
}
