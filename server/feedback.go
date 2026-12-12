package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Sublime12/local_code_review/git"
)

const FeedbackFileName = "feedback.md"

type FeedbackEntry struct {
	Timestamp   string `json:"timestamp"`
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	Description string `json:"description"`
	RepoRoot    string `json:"repoRoot,omitempty"`
	Branch      string `json:"branch,omitempty"`
	Context     string `json:"context,omitempty"`
}

func FeedbackFilePath() (string, error) {
	baseDir := os.Getenv("REVIEW_CONFIG_DIR")
	if baseDir == "" {
		var err error
		baseDir, err = os.UserConfigDir()
		if err != nil {
			return "", err
		}
	}
	return filepath.Join(baseDir, ConfigAppDirName, FeedbackFileName), nil
}

func normalizeFeedbackKind(kind string) (string, bool) {
	k := strings.ToLower(strings.TrimSpace(kind))
	if k == "" {
		return "bug", true
	}
	if k == "bug" || k == "improvement" {
		return k, true
	}
	return "", false
}

func formatFeedbackMarkdownEntry(entry FeedbackEntry) string {
	kindLabel := "Bug"
	if entry.Kind == "improvement" {
		kindLabel = "Improvement"
	}
	headingTitle := entry.Title
	if headingTitle == "" {
		headingTitle = "(Untitled)"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "## [%s] %s\n\n", kindLabel, headingTitle)
	fmt.Fprintf(&b, "- **Timestamp:** %s\n", entry.Timestamp)
	fmt.Fprintf(&b, "- **Kind:** %s\n", entry.Kind)
	if entry.RepoRoot != "" {
		fmt.Fprintf(&b, "- **Repository:** %s\n", entry.RepoRoot)
	}
	if entry.Branch != "" {
		fmt.Fprintf(&b, "- **Branch:** %s\n", entry.Branch)
	}
	if entry.Context != "" {
		fmt.Fprintf(&b, "- **Context:** %s\n", entry.Context)
	}
	if entry.Description != "" {
		b.WriteString("\n")
		b.WriteString(entry.Description)
		b.WriteString("\n")
	}
	b.WriteString("\n---\n\n")
	return b.String()
}

func parseFeedbackMarkdown(content string) []FeedbackEntry {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	var entries []FeedbackEntry

	var current *FeedbackEntry
	var bodyLines []string
	inMeta := false

	flush := func() {
		if current == nil {
			return
		}
		for len(bodyLines) > 0 && strings.TrimSpace(bodyLines[len(bodyLines)-1]) == "" {
			bodyLines = bodyLines[:len(bodyLines)-1]
		}
		if len(bodyLines) > 0 && strings.TrimSpace(bodyLines[len(bodyLines)-1]) == "---" {
			bodyLines = bodyLines[:len(bodyLines)-1]
		}
		for len(bodyLines) > 0 && strings.TrimSpace(bodyLines[len(bodyLines)-1]) == "" {
			bodyLines = bodyLines[:len(bodyLines)-1]
		}
		for len(bodyLines) > 0 && strings.TrimSpace(bodyLines[0]) == "" {
			bodyLines = bodyLines[1:]
		}
		current.Description = strings.Join(bodyLines, "\n")
		entries = append(entries, *current)
		current = nil
		bodyLines = nil
		inMeta = false
	}

	for _, line := range lines {
		if strings.HasPrefix(line, "## [Bug] ") || strings.HasPrefix(line, "## [Improvement] ") {
			flush()
			kind := "bug"
			title := ""
			if strings.HasPrefix(line, "## [Bug] ") {
				title = strings.TrimSpace(strings.TrimPrefix(line, "## [Bug] "))
			} else {
				kind = "improvement"
				title = strings.TrimSpace(strings.TrimPrefix(line, "## [Improvement] "))
			}
			if title == "(Untitled)" {
				title = ""
			}
			current = &FeedbackEntry{
				Kind:  kind,
				Title: title,
			}
			inMeta = true
			continue
		}
		if current == nil {
			continue
		}
		if inMeta {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				if current.Timestamp != "" || current.RepoRoot != "" || current.Branch != "" || current.Context != "" {
					inMeta = false
				}
				continue
			}
			switch {
			case strings.HasPrefix(trimmed, "- **Timestamp:**"):
				current.Timestamp = strings.TrimSpace(strings.TrimPrefix(trimmed, "- **Timestamp:**"))
				continue
			case strings.HasPrefix(trimmed, "- **Kind:**"):
				if k, ok := normalizeFeedbackKind(strings.TrimPrefix(trimmed, "- **Kind:**")); ok {
					current.Kind = k
				}
				continue
			case strings.HasPrefix(trimmed, "- **Repository:**"):
				current.RepoRoot = strings.TrimSpace(strings.TrimPrefix(trimmed, "- **Repository:**"))
				continue
			case strings.HasPrefix(trimmed, "- **Branch:**"):
				current.Branch = strings.TrimSpace(strings.TrimPrefix(trimmed, "- **Branch:**"))
				continue
			case strings.HasPrefix(trimmed, "- **Context:**"):
				current.Context = strings.TrimSpace(strings.TrimPrefix(trimmed, "- **Context:**"))
				continue
			default:
				inMeta = false
			}
		}
		bodyLines = append(bodyLines, line)
	}
	flush()

	// Reverse so newest entries appear first.
	for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
		entries[i], entries[j] = entries[j], entries[i]
	}
	if entries == nil {
		return []FeedbackEntry{}
	}
	return entries
}

func readFeedbackEntries(filePath string) ([]FeedbackEntry, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []FeedbackEntry{}, nil
		}
		return nil, err
	}
	return parseFeedbackMarkdown(string(data)), nil
}

func appendFeedbackEntry(filePath string, entry FeedbackEntry) error {
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return err
	}

	needsHeader := true
	if info, err := os.Stat(filePath); err == nil && info.Size() > 0 {
		needsHeader = false
	}

	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	if needsHeader {
		if _, err := f.WriteString("# Local Code Review Feedback\n\n"); err != nil {
			return err
		}
	}
	_, err = f.WriteString(formatFeedbackMarkdownEntry(entry))
	return err
}

func (s *Server) handleFeedback(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.feedbackMu.Lock()
		defer s.feedbackMu.Unlock()

		filePath, err := FeedbackFilePath()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		entries, err := readFeedbackEntries(filePath)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"filePath": filePath,
			"entries":  entries,
		})

	case http.MethodPost:
		var req struct {
			Kind        string `json:"kind"`
			Title       string `json:"title"`
			Description string `json:"description"`
			Context     string `json:"context"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid feedback JSON"})
			return
		}

		kind, ok := normalizeFeedbackKind(req.Kind)
		if !ok {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "kind must be 'bug' or 'improvement'"})
			return
		}

		title := strings.TrimSpace(req.Title)
		description := strings.TrimSpace(req.Description)
		context := strings.TrimSpace(req.Context)
		if title == "" && description == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title or description is required"})
			return
		}

		entry := FeedbackEntry{
			Timestamp:   time.Now().UTC().Format(time.RFC3339),
			Kind:        kind,
			Title:       title,
			Description: description,
			RepoRoot:    s.repoRoot,
			Branch:      git.GetCurrentBranch(),
			Context:     context,
		}

		s.feedbackMu.Lock()
		defer s.feedbackMu.Unlock()

		filePath, err := FeedbackFilePath()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if err := appendFeedbackEntry(filePath, entry); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		entries, err := readFeedbackEntries(filePath)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"entry":    entry,
			"filePath": filePath,
			"entries":  entries,
		})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
