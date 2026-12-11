package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHelperMockLSP(t *testing.T) {
	if os.Getenv("GO_WANT_MOCK_LSP") != "1" {
		return
	}
	targetFile := os.Getenv("MOCK_LSP_TARGET_FILE")
	reader := bufio.NewReader(os.Stdin)
	writeReply := func(msg interface{}) {
		data, _ := json.Marshal(msg)
		_, _ = fmt.Fprintf(os.Stdout, "Content-Length: %d\r\n\r\n%s", len(data), data)
	}

	versions := map[string]int{}

	for {
		payload, err := readFramedMessage(reader)
		if err != nil {
			os.Exit(0)
		}
		var msg rpcMessage
		if err := json.Unmarshal(payload, &msg); err != nil {
			continue
		}
		switch msg.Method {
		case "initialize":
			writeReply(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      msg.ID,
				"result":  map[string]interface{}{"capabilities": map[string]interface{}{"hoverProvider": true}},
			})
		case "textDocument/didOpen":
			var p struct {
				TextDocument struct {
					URI     string `json:"uri"`
					Version int    `json:"version"`
				} `json:"textDocument"`
			}
			_ = json.Unmarshal(msg.Params, &p)
			versions[p.TextDocument.URI] = p.TextDocument.Version
		case "textDocument/didChange":
			var p struct {
				TextDocument struct {
					URI     string `json:"uri"`
					Version int    `json:"version"`
				} `json:"textDocument"`
			}
			_ = json.Unmarshal(msg.Params, &p)
			versions[p.TextDocument.URI] = p.TextDocument.Version
		case "textDocument/hover":
			var p struct {
				TextDocument struct {
					URI string `json:"uri"`
				} `json:"textDocument"`
				Position Position `json:"position"`
			}
			_ = json.Unmarshal(msg.Params, &p)
			v := versions[p.TextDocument.URI]
			writeReply(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      msg.ID,
				"result": map[string]interface{}{
					"contents": map[string]interface{}{
						"kind":  "markdown",
						"value": fmt.Sprintf("```go\nfunc Greet(name string) string\n```\nDoc version %d at line %d col %d", v, p.Position.Line, p.Position.Character),
					},
				},
			})
		case "textDocument/definition":
			writeReply(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      msg.ID,
				"result": []map[string]interface{}{
					{
						"uri": pathToURI(targetFile),
						"range": map[string]interface{}{
							"start": map[string]int{"line": 2, "character": 5},
							"end":   map[string]int{"line": 2, "character": 10},
						},
					},
				},
			})
		case "textDocument/typeDefinition":
			writeReply(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      msg.ID,
				"result": []map[string]interface{}{
					{
						"uri": pathToURI(targetFile),
						"range": map[string]interface{}{
							"start": map[string]int{"line": 0, "character": 0},
							"end":   map[string]int{"line": 0, "character": 12},
						},
					},
				},
			})
		case "shutdown":
			writeReply(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      msg.ID,
				"result":  nil,
			})
		case "exit":
			os.Exit(0)
		}
	}
}

func TestManagerHoverDefinitionAndResync(t *testing.T) {
	repoDir := t.TempDir()
	mainFile := filepath.Join(repoDir, "main.go")
	helperFile := filepath.Join(repoDir, "helper.go")

	if err := os.WriteFile(mainFile, []byte("package main\n\nfunc main() { Greet(\"world\") }\n"), 0644); err != nil {
		t.Fatalf("write main.go: %v", err)
	}
	if err := os.WriteFile(helperFile, []byte("package main\n\nfunc Greet(name string) string { return name }\n"), 0644); err != nil {
		t.Fatalf("write helper.go: %v", err)
	}

	t.Setenv("GO_WANT_MOCK_LSP", "1")
	t.Setenv("MOCK_LSP_TARGET_FILE", helperFile)

	mgr := NewManagerWithDiscovery(repoDir, DiscoveryResult{
		Servers: map[string]ServerConfig{
			"go": {
				Name:         "mock-gopls",
				Language:     "go",
				Command:      os.Args[0],
				Args:         []string{"-test.run=TestHelperMockLSP"},
				Source:       "override",
				ResolvedPath: os.Args[0],
				Available:    true,
			},
			"python": {
				Name:      "pyright",
				Language:  "python",
				Command:   "nonexistent-pyright-bin",
				Source:    "default",
				Available: false,
			},
		},
	})
	defer mgr.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	hoverResp, err := mgr.Hover(ctx, "main.go", 3, 14)
	if err != nil {
		t.Fatalf("Hover error: %v", err)
	}
	if !hoverResp.Available || hoverResp.Server != "mock-gopls" || !strings.Contains(hoverResp.Contents, "func Greet") {
		t.Fatalf("Unexpected hover response: %+v", hoverResp)
	}
	if !strings.Contains(hoverResp.Contents, "Doc version 1 at line 2 col 14") {
		t.Errorf("Expected 0-based line 2 col 14 and version 1, got: %s", hoverResp.Contents)
	}

	// Verify server is now reported as running in Status()
	status := mgr.Status()
	foundRunning := false
	for _, s := range status.Servers {
		if s.Language == "go" && s.Running {
			foundRunning = true
		}
	}
	if !foundRunning {
		t.Errorf("Expected go server to report Running=true in Status(), got %+v", status.Servers)
	}

	// Modify file on disk and verify didChange increments version
	if err := os.WriteFile(mainFile, []byte("package main\n\nfunc main() { Greet(\"updated\") }\n"), 0644); err != nil {
		t.Fatalf("rewrite main.go: %v", err)
	}
	hoverResp2, err := mgr.Hover(ctx, "main.go", 3, 14)
	if err != nil {
		t.Fatalf("Hover 2 error: %v", err)
	}
	if !strings.Contains(hoverResp2.Contents, "Doc version 2") {
		t.Errorf("Expected version 2 after file change, got: %s", hoverResp2.Contents)
	}

	defResp, err := mgr.Definition(ctx, "main.go", 3, 14)
	if err != nil {
		t.Fatalf("Definition error: %v", err)
	}
	if len(defResp.Locations) != 1 || defResp.Locations[0].File != "helper.go" || defResp.Locations[0].Line != 3 || !defResp.Locations[0].InRepo {
		t.Fatalf("Unexpected definition response: %+v", defResp)
	}
	if !strings.Contains(defResp.Locations[0].Snippet, "func Greet") {
		t.Errorf("Expected snippet to contain func Greet, got %q", defResp.Locations[0].Snippet)
	}

	typeResp, err := mgr.TypeDefinition(ctx, "main.go", 3, 14)
	if err != nil {
		t.Fatalf("TypeDefinition error: %v", err)
	}
	if len(typeResp.Locations) != 1 || typeResp.Locations[0].File != "helper.go" || typeResp.Locations[0].Line != 1 {
		t.Fatalf("Unexpected typeDefinition response: %+v", typeResp)
	}

	// Graceful degradation when server is not installed
	pyFile := filepath.Join(repoDir, "app.py")
	if err := os.WriteFile(pyFile, []byte("print('hi')\n"), 0644); err != nil {
		t.Fatalf("write app.py: %v", err)
	}
	pyHover, err := mgr.Hover(ctx, "app.py", 1, 0)
	if err != nil {
		t.Fatalf("Expected nil error for unavailable server, got %v", err)
	}
	if pyHover.Available || !strings.Contains(pyHover.Error, "not installed") {
		t.Errorf("Expected unavailable response for python, got %+v", pyHover)
	}

	// Path traversal must be rejected
	if _, err := mgr.Hover(ctx, "../outside.go", 1, 0); err == nil {
		t.Errorf("Expected error for path traversal")
	}
}
