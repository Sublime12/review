package server

import (
	"bytes"
	"embed"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCodebaseAndCommentEndpoints(t *testing.T) {
	t.Setenv("REVIEW_CONFIG_DIR", t.TempDir())
	tempDir, err := os.MkdirTemp("", "server-codebase-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	cmd := exec.Command("git", "-C", tempDir, "init")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init failed: %v\n%s", err, string(out))
	}

	if err := os.WriteFile(filepath.Join(tempDir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tempDir, "logo.bin"), []byte{0x00, 0x01, 0x02}, 0644); err != nil {
		t.Fatal(err)
	}

	srv := NewServer(tempDir, embed.FS{})
	srv.SetDefaultMode("codebase")
	handler := srv.Handler()

	// /api/status should include default mode
	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/status status = %d", rec.Code)
	}
	var statusResp map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &statusResp); err != nil {
		t.Fatal(err)
	}
	if statusResp["mode"] != "codebase" {
		t.Errorf("Expected status mode 'codebase', got %v", statusResp["mode"])
	}
	wantProject := filepath.Base(filepath.Clean(tempDir))
	if statusResp["projectName"] != wantProject {
		t.Errorf("Expected status projectName %q, got %v", wantProject, statusResp["projectName"])
	}

	// /api/codebase/files should list both untracked non-ignored files
	req = httptest.NewRequest(http.MethodGet, "/api/codebase/files", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/codebase/files status = %d: %s", rec.Code, rec.Body.String())
	}
	var filesResp struct {
		Files       []string        `json:"files"`
		FileLines   map[string]int  `json:"fileLines"`
		BinaryFiles map[string]bool `json:"binaryFiles"`
		TotalLines  int             `json:"totalLines"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &filesResp); err != nil {
		t.Fatal(err)
	}
	if len(filesResp.Files) != 2 || filesResp.Files[0] != "logo.bin" || filesResp.Files[1] != "main.go" {
		t.Fatalf("Unexpected files list: %+v", filesResp.Files)
	}
	if filesResp.TotalLines != 3 || filesResp.FileLines["main.go"] != 3 || !filesResp.BinaryFiles["logo.bin"] {
		t.Fatalf("Unexpected codebase summary stats: totalLines=%d fileLines=%+v binaryFiles=%+v", filesResp.TotalLines, filesResp.FileLines, filesResp.BinaryFiles)
	}

	// /api/codebase/file for text file
	req = httptest.NewRequest(http.MethodGet, "/api/codebase/file?path=main.go", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/codebase/file status = %d: %s", rec.Code, rec.Body.String())
	}
	var fileResp struct {
		Path       string `json:"path"`
		Binary     bool   `json:"binary"`
		TotalLines int    `json:"totalLines"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &fileResp); err != nil {
		t.Fatal(err)
	}
	if fileResp.Binary || fileResp.TotalLines != 3 {
		t.Fatalf("Unexpected fileResp: %+v", fileResp)
	}

	// /api/codebase/file for binary file
	req = httptest.NewRequest(http.MethodGet, "/api/codebase/file?path=logo.bin", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET binary file status = %d", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &fileResp); err != nil {
		t.Fatal(err)
	}
	if !fileResp.Binary {
		t.Errorf("Expected binary=true for logo.bin")
	}

	// /api/codebase/file blocks traversal
	req = httptest.NewRequest(http.MethodGet, "/api/codebase/file?path=../secret.txt", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 for path traversal, got %d", rec.Code)
	}

	// /api/comments accepts general, file-level, and inline comments
	postComment := func(payload string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/api/comments", bytes.NewBufferString(payload))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}

	if w := postComment(`{"text":"   "}`); w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 for empty comment text, got %d", w.Code)
	}
	if w := postComment(`{"filePath":"","line":0,"text":"Adopt layered architecture"}`); w.Code != http.StatusOK {
		t.Errorf("Expected 200 for general comment, got %d: %s", w.Code, w.Body.String())
	}
	if w := postComment(`{"filePath":"main.go","line":0,"text":"Move entrypoint logic to internal/app"}`); w.Code != http.StatusOK {
		t.Errorf("Expected 200 for file comment, got %d: %s", w.Code, w.Body.String())
	}
	if w := postComment(`{"filePath":"main.go","line":3,"text":"Handle errors here"}`); w.Code != http.StatusOK {
		t.Errorf("Expected 200 for inline comment, got %d: %s", w.Code, w.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/api/export", bytes.NewBufferString(`{}`))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/export failed: %d", rec.Code)
	}
	var exportResp struct {
		Prompt string `json:"prompt"`
		Count  int    `json:"count"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &exportResp); err != nil {
		t.Fatal(err)
	}
	if exportResp.Count != 3 {
		t.Errorf("Expected 3 comments exported, got %d", exportResp.Count)
	}
	for _, want := range []string{
		"review (general): Adopt layered architecture",
		"review: Move entrypoint logic to internal/app\nmain.go",
		"review: Handle errors here\nmain.go:3",
	} {
		if !strings.Contains(exportResp.Prompt, want) {
			t.Errorf("Prompt missing %q:\n%s", want, exportResp.Prompt)
		}
	}

	// /api/context supports totalLines, line range, and target line context
	req = httptest.NewRequest(http.MethodGet, "/api/context?file=main.go", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/context?file=main.go failed: %d", rec.Code)
	}
	var totalResp struct {
		TotalLines int `json:"totalLines"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &totalResp); err != nil || totalResp.TotalLines != 3 {
		t.Fatalf("Expected totalLines=3, got %+v err=%v", totalResp, err)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/context?file=main.go&start=1&end=2", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/context range failed: %d", rec.Code)
	}
	var rangeResp struct {
		Context []struct {
			LineNumber int `json:"lineNumber"`
		} `json:"context"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &rangeResp); err != nil || len(rangeResp.Context) != 2 {
		t.Fatalf("Expected 2 context lines for range, got %+v err=%v", rangeResp, err)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/context?file=main.go&line=2&radius=1", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/context line failed: %d: %s", rec.Code, rec.Body.String())
	}
	var lineResp struct {
		Line    int `json:"line"`
		Context []struct {
			LineNumber int  `json:"lineNumber"`
			IsTarget   bool `json:"isTarget"`
		} `json:"context"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &lineResp); err != nil || lineResp.Line != 2 || len(lineResp.Context) != 3 {
		t.Fatalf("Expected line=2 with 3 context lines, got %+v err=%v", lineResp, err)
	}
	if !lineResp.Context[1].IsTarget || lineResp.Context[1].LineNumber != 2 {
		t.Errorf("Expected middle context line to be target line 2, got %+v", lineResp.Context)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/context?file=main.go&start=1", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 for partial range query, got %d", rec.Code)
	}

	// Updating an existing comment preserves createdAt and snippet
	req = httptest.NewRequest(http.MethodGet, "/api/comments", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var comments []Comment
	if err := json.Unmarshal(rec.Body.Bytes(), &comments); err != nil {
		t.Fatal(err)
	}
	var inlineComment Comment
	for _, c := range comments {
		if c.Line == 3 && c.FilePath == "main.go" {
			inlineComment = c
			break
		}
	}
	if inlineComment.ID == "" || len(inlineComment.Snippet) == 0 {
		t.Fatalf("Expected inline comment with ID and snippet, got %+v", inlineComment)
	}

	updatePayload := `{"id":"` + inlineComment.ID + `","filePath":"main.go","line":3,"text":"Updated error check"}`
	w := postComment(updatePayload)
	if w.Code != http.StatusOK {
		t.Fatalf("Update comment failed: %d %s", w.Code, w.Body.String())
	}
	var updated Comment
	if err := json.Unmarshal(w.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if updated.Text != "Updated error check" {
		t.Errorf("Expected updated text, got %q", updated.Text)
	}
	if !updated.CreatedAt.Equal(inlineComment.CreatedAt) {
		t.Errorf("Expected CreatedAt preserved (%v), got %v", inlineComment.CreatedAt, updated.CreatedAt)
	}
	if len(updated.Snippet) != len(inlineComment.Snippet) {
		t.Errorf("Expected snippet length %d preserved, got %d", len(inlineComment.Snippet), len(updated.Snippet))
	}
}
