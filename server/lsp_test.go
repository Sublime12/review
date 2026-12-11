package server

import (
	"bufio"
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Sublime12/local_code_review/lsp"
)

func TestHelperServerMockLSP(t *testing.T) {
	if os.Getenv("GO_WANT_SERVER_MOCK_LSP") != "1" {
		return
	}
	targetFile := os.Getenv("SERVER_MOCK_LSP_TARGET")
	targetURI := (&url.URL{Scheme: "file", Path: filepath.ToSlash(targetFile)}).String()

	r := bufio.NewReader(os.Stdin)
	writeReply := func(v interface{}) {
		data, _ := json.Marshal(v)
		_, _ = fmt.Fprintf(os.Stdout, "Content-Length: %d\r\n\r\n%s", len(data), data)
	}

	for {
		contentLength := -1
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				os.Exit(0)
			}
			trimmed := strings.TrimRight(line, "\r\n")
			if trimmed == "" {
				if contentLength >= 0 {
					break
				}
				continue
			}
			if idx := strings.IndexByte(trimmed, ':'); idx > 0 {
				if strings.EqualFold(strings.TrimSpace(trimmed[:idx]), "Content-Length") {
					contentLength, _ = strconv.Atoi(strings.TrimSpace(trimmed[idx+1:]))
				}
			}
		}
		body := make([]byte, contentLength)
		if _, err := io.ReadFull(r, body); err != nil {
			os.Exit(0)
		}
		var msg struct {
			ID     *json.RawMessage `json:"id"`
			Method string           `json:"method"`
		}
		if err := json.Unmarshal(body, &msg); err != nil {
			continue
		}
		switch msg.Method {
		case "initialize":
			writeReply(map[string]interface{}{"jsonrpc": "2.0", "id": msg.ID, "result": map[string]interface{}{"capabilities": map[string]interface{}{}}})
		case "textDocument/hover":
			writeReply(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      msg.ID,
				"result": map[string]interface{}{
					"contents": map[string]string{"kind": "markdown", "value": "```go\nvar Answer int = 42\n```"},
				},
			})
		case "textDocument/definition", "textDocument/typeDefinition":
			writeReply(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      msg.ID,
				"result": []map[string]interface{}{
					{
						"uri": targetURI,
						"range": map[string]interface{}{
							"start": map[string]int{"line": 1, "character": 4},
							"end":   map[string]int{"line": 1, "character": 10},
						},
					},
				},
			})
		case "shutdown":
			writeReply(map[string]interface{}{"jsonrpc": "2.0", "id": msg.ID, "result": nil})
		case "exit":
			os.Exit(0)
		}
	}
}

func TestLSPEndpoints(t *testing.T) {
	repoDir := t.TempDir()
	sampleFile := filepath.Join(repoDir, "sample.go")
	if err := os.WriteFile(sampleFile, []byte("package sample\nvar Answer = 42\n"), 0644); err != nil {
		t.Fatalf("write sample.go: %v", err)
	}

	t.Setenv("GO_WANT_SERVER_MOCK_LSP", "1")
	t.Setenv("SERVER_MOCK_LSP_TARGET", sampleFile)

	var emptyFS embed.FS
	srv := NewServer(repoDir, emptyFS)
	srv.SetLSPManager(lsp.NewManagerWithDiscovery(repoDir, lsp.DiscoveryResult{
		Servers: map[string]lsp.ServerConfig{
			"go": {
				Name:         "mock-gopls",
				Language:     "go",
				Command:      os.Args[0],
				Args:         []string{"-test.run=TestHelperServerMockLSP"},
				Source:       "override",
				ResolvedPath: os.Args[0],
				Available:    true,
			},
		},
	}))
	defer srv.Close()

	handler := srv.Handler()

	// GET /api/lsp/status
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/lsp/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status expected 200, got %d", rec.Code)
	}
	var statusResp lsp.StatusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &statusResp); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if len(statusResp.Servers) != 1 || statusResp.Servers[0].Server != "mock-gopls" {
		t.Fatalf("unexpected status servers: %+v", statusResp.Servers)
	}

	// POST /api/lsp/hover
	body := bytes.NewBufferString(`{"file":"sample.go","line":2,"character":4}`)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/lsp/hover", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("hover expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var hoverResp lsp.HoverResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &hoverResp); err != nil {
		t.Fatalf("decode hover: %v", err)
	}
	if !strings.Contains(hoverResp.Contents, "var Answer int = 42") {
		t.Errorf("unexpected hover contents: %+v", hoverResp)
	}

	// POST /api/lsp/definition
	body = bytes.NewBufferString(`{"file":"sample.go","line":2,"character":4}`)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/lsp/definition", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("definition expected 200, got %d", rec.Code)
	}
	var defResp lsp.LocationsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &defResp); err != nil {
		t.Fatalf("decode definition: %v", err)
	}
	if len(defResp.Locations) != 1 || defResp.Locations[0].File != "sample.go" || defResp.Locations[0].Line != 2 {
		t.Errorf("unexpected definition locations: %+v", defResp)
	}

	// POST /api/lsp/type-definition
	body = bytes.NewBufferString(`{"file":"sample.go","line":2,"character":4}`)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/lsp/type-definition", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("type-definition expected 200, got %d", rec.Code)
	}

	// Validation: method not allowed & invalid body
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/lsp/hover", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405 for GET hover, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/lsp/hover", bytes.NewBufferString(`{"file":"","line":1,"character":0}`)))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for empty file, got %d", rec.Code)
	}
}

func TestLSPWarmupEndpoint(t *testing.T) {
	repoDir := t.TempDir()
	sampleFile := filepath.Join(repoDir, "sample.go")
	if err := os.WriteFile(sampleFile, []byte("package sample\nvar Answer = 42\n"), 0644); err != nil {
		t.Fatalf("write sample.go: %v", err)
	}

	t.Setenv("GO_WANT_SERVER_MOCK_LSP", "1")
	t.Setenv("SERVER_MOCK_LSP_TARGET", sampleFile)

	var emptyFS embed.FS
	srv := NewServer(repoDir, emptyFS)
	srv.SetLSPManager(lsp.NewManagerWithDiscovery(repoDir, lsp.DiscoveryResult{
		Servers: map[string]lsp.ServerConfig{
			"go": {
				Name:         "mock-gopls",
				Language:     "go",
				Command:      os.Args[0],
				Args:         []string{"-test.run=TestHelperServerMockLSP"},
				Source:       "override",
				ResolvedPath: os.Args[0],
				Available:    true,
			},
		},
	}))
	defer srv.Close()

	handler := srv.Handler()

	// GET /api/lsp/warmup -> 405
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/lsp/warmup", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405 for GET warmup, got %d", rec.Code)
	}

	// POST /api/lsp/warmup with files returns warmed-up running status
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/lsp/warmup", bytes.NewBufferString(`{"files":["sample.go"]}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("warmup expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var statusResp lsp.StatusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &statusResp); err != nil {
		t.Fatalf("decode warmup status: %v", err)
	}
	if len(statusResp.Servers) != 1 || statusResp.Servers[0].Server != "mock-gopls" || !statusResp.Servers[0].Running {
		t.Fatalf("expected mock-gopls running=true after warmup, got %+v", statusResp.Servers)
	}
}
