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

func TestDetectLanguagesAndSkipDirs(t *testing.T) {
	repoDir := t.TempDir()
	mustWrite := func(rel, content string) {
		t.Helper()
		full := filepath.Join(repoDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}

	mustWrite("cmd/app/main.go", "package main\n")
	mustWrite("web/index.ts", "export const x = 1;\n")
	mustWrite(".git/hooks/script.py", "print('ignored')\n")
	mustWrite("node_modules/pkg/lib.rs", "fn main() {}\n")
	mustWrite("vendor/dep/mod.rb", "puts 'ignored'\n")
	mustWrite("app.py", "print('unavailable server')\n")

	mgr := NewManagerWithDiscovery(repoDir, DiscoveryResult{
		Servers: map[string]ServerConfig{
			"go": {
				Name:         "gopls",
				Language:     "go",
				Command:      "gopls",
				ResolvedPath: "/usr/bin/gopls",
				Available:    true,
			},
			"typescript": {
				Name:         "typescript-language-server",
				Language:     "typescript",
				Command:      "typescript-language-server",
				ResolvedPath: "/usr/bin/typescript-language-server",
				Available:    true,
			},
			"rust": {
				Name:         "rust-analyzer",
				Language:     "rust",
				Command:      "rust-analyzer",
				ResolvedPath: "/usr/bin/rust-analyzer",
				Available:    true,
			},
			"ruby": {
				Name:         "solargraph",
				Language:     "ruby",
				Command:      "solargraph",
				ResolvedPath: "/usr/bin/solargraph",
				Available:    true,
			},
			"python": {
				Name:      "pyright",
				Language:  "python",
				Command:   "pyright-langserver",
				Available: false,
			},
		},
	})
	defer mgr.Close()

	// Repo scan should detect go & typescript, skip .git/node_modules/vendor, and skip unavailable python
	detected := mgr.DetectLanguages(nil)
	if len(detected) != 2 || detected[0] != "go" || detected[1] != "typescript" {
		t.Fatalf("Expected repo scan to detect [go typescript], got %v", detected)
	}

	// Explicit file list should also respect available servers and skip ignored directories
	fromFiles := mgr.DetectLanguages([]string{
		".git/objects/foo.rs",
		"node_modules/dep/main.ts",
		"pkg/service.go",
		"script.py",
	})
	if len(fromFiles) != 1 || fromFiles[0] != "go" {
		t.Fatalf("Expected explicit file list to detect [go], got %v", fromFiles)
	}
}

func TestManagerWarmupStartsDetectedServers(t *testing.T) {
	repoDir := t.TempDir()
	mainFile := filepath.Join(repoDir, "main.go")
	if err := os.WriteFile(mainFile, []byte("package main\nfunc main() {}\n"), 0644); err != nil {
		t.Fatalf("write main.go: %v", err)
	}

	t.Setenv("GO_WANT_MOCK_LSP", "1")
	t.Setenv("MOCK_LSP_TARGET_FILE", mainFile)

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
				Command:   "nonexistent-pyright",
				Source:    "default",
				Available: false,
			},
		},
	})
	defer mgr.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	warmed := mgr.Warmup(ctx, nil)
	if len(warmed) != 1 || warmed[0] != "go" {
		t.Fatalf("Expected Warmup to start [go], got %v", warmed)
	}

	status := mgr.Status()
	foundRunning := false
	for _, s := range status.Servers {
		if s.Language == "go" {
			if !s.Running || s.Starting {
				t.Fatalf("Expected go server Running=true, Starting=false after Warmup, got %+v", s)
			}
			foundRunning = true
		}
	}
	if !foundRunning {
		t.Fatalf("Expected go server in Status(), got %+v", status.Servers)
	}

	// Second Warmup should skip already-running server
	warmedAgain := mgr.Warmup(ctx, []string{"main.go"})
	if len(warmedAgain) != 0 {
		t.Errorf("Expected second Warmup to skip already-running server, got %v", warmedAgain)
	}
}
