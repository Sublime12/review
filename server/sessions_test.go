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
	"sync"
	"testing"
)

func TestSessionPersistenceAcrossRestarts(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("REVIEW_CONFIG_DIR", configDir)
	repoA := t.TempDir()

	srv1 := NewServer(repoA, embed.FS{})
	h1 := srv1.Handler()

	// Add a comment and mark a file as viewed via /api/sessions
	req := httptest.NewRequest(http.MethodPost, "/api/comments", bytes.NewBufferString(`{"filePath":"app.go","line":10,"text":"Check nil pointer"}`))
	rec := httptest.NewRecorder()
	h1.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/comments failed: %d %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	rec = httptest.NewRecorder()
	h1.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/sessions failed: %d", rec.Code)
	}
	var listResp struct {
		ActiveSessionID string        `json:"activeSessionId"`
		Sessions        []SessionView `json:"sessions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatal(err)
	}
	if listResp.ActiveSessionID == "" || len(listResp.Sessions) != 1 {
		t.Fatalf("Expected 1 active session, got %+v", listResp)
	}
	if len(listResp.Sessions[0].Comments) != 1 {
		t.Fatalf("Expected 1 comment persisted in session, got %d", len(listResp.Sessions[0].Comments))
	}

	// Update viewedFiles and rename
	updateBody := `{"id":"` + listResp.ActiveSessionID + `","name":"Auth Review","viewedFiles":["app.go","README.md","app.go"]}`
	req = httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewBufferString(updateBody))
	rec = httptest.NewRecorder()
	h1.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/sessions update failed: %d %s", rec.Code, rec.Body.String())
	}

	// Simulate server restart for the same repo
	srv2 := NewServer(repoA, embed.FS{})
	h2 := srv2.Handler()

	req = httptest.NewRequest(http.MethodGet, "/api/comments", nil)
	rec = httptest.NewRecorder()
	h2.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/comments after restart failed: %d", rec.Code)
	}
	var restoredComments []Comment
	if err := json.Unmarshal(rec.Body.Bytes(), &restoredComments); err != nil {
		t.Fatal(err)
	}
	if len(restoredComments) != 1 || restoredComments[0].Text != "Check nil pointer" {
		t.Fatalf("Expected restored comment after restart, got %+v", restoredComments)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	rec = httptest.NewRecorder()
	h2.ServeHTTP(rec, req)
	var listResp2 struct {
		ActiveSessionID string        `json:"activeSessionId"`
		Sessions        []SessionView `json:"sessions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp2); err != nil {
		t.Fatal(err)
	}
	if listResp2.ActiveSessionID != listResp.ActiveSessionID {
		t.Errorf("Expected same activeSessionId %q after restart, got %q", listResp.ActiveSessionID, listResp2.ActiveSessionID)
	}
	if listResp2.Sessions[0].Name != "Auth Review" {
		t.Errorf("Expected renamed session 'Auth Review', got %q", listResp2.Sessions[0].Name)
	}
	if len(listResp2.Sessions[0].ViewedFiles) != 2 || listResp2.Sessions[0].ViewedFiles[0] != "README.md" || listResp2.Sessions[0].ViewedFiles[1] != "app.go" {
		t.Errorf("Expected deduplicated sorted viewedFiles [README.md app.go], got %+v", listResp2.Sessions[0].ViewedFiles)
	}

	// Ensure no leftover .tmp files in config dir
	entries, err := os.ReadDir(filepath.Join(configDir, ConfigAppDirName))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".tmp") {
			t.Errorf("Unexpected leftover temp file: %s", entry.Name())
		}
	}
}

func TestMultiProjectSessionsAndSwitching(t *testing.T) {
	t.Setenv("REVIEW_CONFIG_DIR", t.TempDir())
	repoA := filepath.Join(t.TempDir(), "alpha-project")
	repoB := filepath.Join(t.TempDir(), "beta-project")
	_ = os.MkdirAll(repoA, 0755)
	_ = os.MkdirAll(repoB, 0755)

	// Project B adds a comment
	srvB := NewServer(repoB, embed.FS{})
	hB := srvB.Handler()
	req := httptest.NewRequest(http.MethodPost, "/api/comments", bytes.NewBufferString(`{"filePath":"beta.go","line":4,"text":"Beta feedback"}`))
	rec := httptest.NewRecorder()
	hB.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Project B comment failed: %d", rec.Code)
	}
	betaSessionID := srvB.sessions.ActiveID(repoB)

	// Project A starts up and sees both projects' sessions
	srvA := NewServer(repoA, embed.FS{})
	hA := srvA.Handler()

	// Add comment to Project A default session
	req = httptest.NewRequest(http.MethodPost, "/api/comments", bytes.NewBufferString(`{"filePath":"alpha.go","line":1,"text":"Alpha default note"}`))
	rec = httptest.NewRecorder()
	hA.ServeHTTP(rec, req)
	alphaDefaultID := srvA.sessions.ActiveID(repoA)

	// Create second session for Project A (auto-activates & clears active comments)
	req = httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewBufferString(`{"name":"Refactor Pass"}`))
	rec = httptest.NewRecorder()
	hA.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Create session failed: %d %s", rec.Code, rec.Body.String())
	}
	var createResp struct {
		Session         SessionView `json:"session"`
		ActiveSessionID string      `json:"activeSessionId"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &createResp); err != nil {
		t.Fatal(err)
	}
	alphaSecondID := createResp.Session.ID
	if createResp.ActiveSessionID != alphaSecondID {
		t.Fatalf("Expected new session to be active, got %q vs %q", createResp.ActiveSessionID, alphaSecondID)
	}
	if len(srvA.store.List()) != 0 {
		t.Fatalf("Expected empty comment store for new session, got %d", len(srvA.store.List()))
	}

	// Add a comment to the second session
	req = httptest.NewRequest(http.MethodPost, "/api/comments", bytes.NewBufferString(`{"filePath":"alpha.go","line":9,"text":"Second session comment"}`))
	rec = httptest.NewRecorder()
	hA.ServeHTTP(rec, req)

	// GET /api/sessions returns all 3 sessions across both repos with isCurrentRepo flags
	req = httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	rec = httptest.NewRecorder()
	hA.ServeHTTP(rec, req)
	var allResp struct {
		ActiveSessionID string        `json:"activeSessionId"`
		Sessions        []SessionView `json:"sessions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &allResp); err != nil {
		t.Fatal(err)
	}
	if len(allResp.Sessions) != 3 {
		t.Fatalf("Expected 3 total sessions across repos, got %d", len(allResp.Sessions))
	}
	currentCount, otherCount := 0, 0
	for _, s := range allResp.Sessions {
		if s.IsCurrentRepo {
			currentCount++
		} else {
			otherCount++
			if s.ProjectName != "beta-project" {
				t.Errorf("Expected other project name 'beta-project', got %q", s.ProjectName)
			}
		}
	}
	if currentCount != 2 || otherCount != 1 {
		t.Fatalf("Expected 2 current repo sessions and 1 other, got %d and %d", currentCount, otherCount)
	}

	// GET /api/sessions?repo=repoA filters to Project A
	req = httptest.NewRequest(http.MethodGet, "/api/sessions?repo="+repoA, nil)
	rec = httptest.NewRecorder()
	hA.ServeHTTP(rec, req)
	var filteredResp struct {
		Sessions []SessionView `json:"sessions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &filteredResp); err != nil {
		t.Fatal(err)
	}
	if len(filteredResp.Sessions) != 2 {
		t.Fatalf("Expected 2 filtered sessions for repoA, got %d", len(filteredResp.Sessions))
	}

	// Activating Project B's session from Project A should return 400
	req = httptest.NewRequest(http.MethodPost, "/api/sessions/activate", bytes.NewBufferString(`{"id":"`+betaSessionID+`"}`))
	rec = httptest.NewRecorder()
	hA.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 when activating another repo's session, got %d", rec.Code)
	}

	// Switch back to Project A's Default session and verify comments restored
	req = httptest.NewRequest(http.MethodPost, "/api/sessions/activate", bytes.NewBufferString(`{"id":"`+alphaDefaultID+`"}`))
	rec = httptest.NewRecorder()
	hA.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Activate session failed: %d %s", rec.Code, rec.Body.String())
	}
	comments := srvA.store.List()
	if len(comments) != 1 || comments[0].Text != "Alpha default note" {
		t.Fatalf("Expected restored default session comment, got %+v", comments)
	}

	// Delete active session -> falls back to alphaSecondID and restores its comment
	req = httptest.NewRequest(http.MethodDelete, "/api/sessions?id="+alphaDefaultID, nil)
	rec = httptest.NewRecorder()
	hA.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Delete active session failed: %d %s", rec.Code, rec.Body.String())
	}
	if srvA.sessions.ActiveID(repoA) != alphaSecondID {
		t.Errorf("Expected fallback active session %q, got %q", alphaSecondID, srvA.sessions.ActiveID(repoA))
	}
	comments = srvA.store.List()
	if len(comments) != 1 || comments[0].Text != "Second session comment" {
		t.Fatalf("Expected fallback session comment, got %+v", comments)
	}

	// Clear comments auto-persists to active session
	req = httptest.NewRequest(http.MethodPost, "/api/clear", bytes.NewBufferString(`{}`))
	rec = httptest.NewRecorder()
	hA.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/clear failed: %d", rec.Code)
	}
	for _, s := range srvA.sessions.List(repoA) {
		if s.ID == alphaSecondID && len(s.Comments) != 0 {
			t.Errorf("Expected cleared comments persisted, got %d", len(s.Comments))
		}
	}
}

func TestSessionStoreConcurrentAccess(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "sessions.json")
	store := NewSessionStore(filePath)
	repo := "/tmp/concurrent-repo"

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := store.Create(repo, "", "main", "", "all", false)
			if err != nil {
				t.Errorf("Concurrent Create failed: %v", err)
			}
		}()
	}
	wg.Wait()

	sessions := store.List(repo)
	if len(sessions) != 10 {
		t.Fatalf("Expected 10 sessions after concurrent creates, got %d", len(sessions))
	}
}
