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
)

func TestFeedbackOutsideGitRepoAndPersistence(t *testing.T) {
	configDir := t.TempDir()
	repoDir := t.TempDir()
	t.Setenv("REVIEW_CONFIG_DIR", configDir)

	srv := NewServer(repoDir, embed.FS{})
	defer srv.Close()
	handler := srv.Handler()

	// Initial GET returns empty list and destination path outside repoDir.
	req := httptest.NewRequest(http.MethodGet, "/api/feedback", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/feedback status = %d, want 200", rec.Code)
	}

	var getResp struct {
		FilePath string          `json:"filePath"`
		Entries  []FeedbackEntry `json:"entries"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &getResp); err != nil {
		t.Fatalf("decode GET response: %v", err)
	}
	expectedPath := filepath.Join(configDir, ConfigAppDirName, FeedbackFileName)
	if getResp.FilePath != expectedPath {
		t.Fatalf("filePath = %q, want %q", getResp.FilePath, expectedPath)
	}
	if strings.HasPrefix(getResp.FilePath, repoDir) {
		t.Fatalf("feedback file path %q should be outside repo %q", getResp.FilePath, repoDir)
	}
	if len(getResp.Entries) != 0 {
		t.Fatalf("expected 0 initial entries, got %d", len(getResp.Entries))
	}

	// Validation: empty title and description rejected.
	badBody := bytes.NewBufferString(`{"kind":"bug","title":"   ","description":""}`)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/feedback", badBody))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty title+description, got %d", rec.Code)
	}

	// Validation: invalid kind rejected.
	badKind := bytes.NewBufferString(`{"kind":"question","title":"Test"}`)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/feedback", badKind))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid kind, got %d", rec.Code)
	}

	// POST a bug report.
	bugPayload := bytes.NewBufferString(`{"kind":"bug","title":"Split diff gutter misaligned","description":"Line numbers drift on wrapped lines.","context":"mode=all view=side-by-side"}`)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/feedback", bugPayload))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST bug status = %d, body=%s", rec.Code, rec.Body.String())
	}

	var postResp struct {
		Entry    FeedbackEntry   `json:"entry"`
		FilePath string          `json:"filePath"`
		Entries  []FeedbackEntry `json:"entries"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &postResp); err != nil {
		t.Fatalf("decode POST bug response: %v", err)
	}
	if postResp.Entry.Kind != "bug" || postResp.Entry.Title != "Split diff gutter misaligned" {
		t.Fatalf("unexpected bug entry: %+v", postResp.Entry)
	}
	if postResp.Entry.Timestamp == "" || postResp.Entry.RepoRoot != repoDir {
		t.Fatalf("expected timestamp and repoRoot=%q, got %+v", repoDir, postResp.Entry)
	}
	if len(postResp.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(postResp.Entries))
	}

	// POST an improvement report (verifies appending multiple entries).
	impPayload := bytes.NewBufferString(`{"kind":"improvement","title":"Add dark/light theme toggle","description":"Allow switching between GitHub Dark and Light themes.\n\nSecond paragraph."}`)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/feedback", impPayload))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST improvement status = %d, body=%s", rec.Code, rec.Body.String())
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &postResp); err != nil {
		t.Fatalf("decode POST improvement response: %v", err)
	}
	if len(postResp.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(postResp.Entries))
	}
	// Newest entry first.
	if postResp.Entries[0].Kind != "improvement" || postResp.Entries[0].Title != "Add dark/light theme toggle" {
		t.Fatalf("expected newest entry to be improvement, got %+v", postResp.Entries[0])
	}
	if !strings.Contains(postResp.Entries[0].Description, "Second paragraph.") {
		t.Fatalf("expected multi-paragraph description preserved, got %q", postResp.Entries[0].Description)
	}
	if postResp.Entries[1].Kind != "bug" || postResp.Entries[1].Context != "mode=all view=side-by-side" {
		t.Fatalf("expected older bug entry with context preserved, got %+v", postResp.Entries[1])
	}

	// Verify file exists outside git repo and contains both entries; repoDir remains clean.
	raw, err := os.ReadFile(expectedPath)
	if err != nil {
		t.Fatalf("expected feedback.md at %q: %v", expectedPath, err)
	}
	content := string(raw)
	for _, want := range []string{
		"# Local Code Review Feedback",
		"## [Bug] Split diff gutter misaligned",
		"## [Improvement] Add dark/light theme toggle",
		repoDir,
		"mode=all view=side-by-side",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("feedback.md missing %q:\n%s", want, content)
		}
	}

	repoEntries, err := os.ReadDir(repoDir)
	if err != nil {
		t.Fatalf("readdir repoDir: %v", err)
	}
	if len(repoEntries) != 0 {
		t.Fatalf("expected repoDir to remain untouched, found %d entries", len(repoEntries))
	}
}
