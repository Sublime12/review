package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"
)

func writeFramedTestMsg(w io.Writer, msg interface{}) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(data), data)
	return err
}

func startMockPipeServer(t *testing.T, handler func(msg rpcMessage, reply func(interface{}))) (*Client, func()) {
	t.Helper()
	clientToSrvR, clientToSrvW := io.Pipe()
	srvToClientR, srvToClientW := io.Pipe()

	done := make(chan struct{})
	go func() {
		defer close(done)
		defer srvToClientW.Close()
		reader := bufio.NewReader(clientToSrvR)
		reply := func(v interface{}) {
			_ = writeFramedTestMsg(srvToClientW, v)
		}
		for {
			payload, err := readFramedMessage(reader)
			if err != nil {
				return
			}
			var msg rpcMessage
			if err := json.Unmarshal(payload, &msg); err != nil {
				continue
			}
			handler(msg, reply)
			if msg.Method == "exit" {
				return
			}
		}
	}()

	client := NewClientFromPipes(clientToSrvW, srvToClientR, func() error {
		_ = clientToSrvW.Close()
		_ = srvToClientR.Close()
		<-done
		return nil
	})
	return client, func() {
		_ = client.Shutdown(context.Background())
	}
}

func TestClientLifecycleAndRequests(t *testing.T) {
	var seenMethods []string
	var serverReqReplied bool

	client, cleanup := startMockPipeServer(t, func(msg rpcMessage, reply func(interface{})) {
		if msg.Method != "" {
			seenMethods = append(seenMethods, msg.Method)
		}
		switch msg.Method {
		case "initialize":
			// Send a server->client request before replying to verify no deadlock
			reply(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      999,
				"method":  "workspace/configuration",
				"params": map[string]interface{}{
					"items": []map[string]string{{"section": "gopls"}},
				},
			})
			reply(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      msg.ID,
				"result":  map[string]interface{}{"capabilities": map[string]interface{}{"hoverProvider": true}},
			})
		case "textDocument/hover":
			reply(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      msg.ID,
				"result": map[string]interface{}{
					"contents": map[string]interface{}{
						"kind":  "markdown",
						"value": "```go\nfunc NewServer(repoRoot string) *Server\n```",
					},
				},
			})
		case "textDocument/definition":
			reply(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      msg.ID,
				"result": []map[string]interface{}{
					{
						"targetUri": "file:///repo/server/server.go",
						"targetRange": map[string]interface{}{
							"start": map[string]int{"line": 22, "character": 5},
							"end":   map[string]int{"line": 22, "character": 14},
						},
						"targetSelectionRange": map[string]interface{}{
							"start": map[string]int{"line": 22, "character": 5},
							"end":   map[string]int{"line": 22, "character": 14},
						},
					},
				},
			})
		case "textDocument/typeDefinition":
			reply(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      msg.ID,
				"result": map[string]interface{}{
					"uri": "file:///repo/server/server.go",
					"range": map[string]interface{}{
						"start": map[string]int{"line": 14, "character": 5},
						"end":   map[string]int{"line": 14, "character": 11},
					},
				},
			})
		case "shutdown":
			reply(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      msg.ID,
				"result":  nil,
			})
		default:
			if msg.Method == "" && msg.ID != nil {
				var id int
				if err := json.Unmarshal(*msg.ID, &id); err == nil && id == 999 {
					serverReqReplied = true
				}
			}
		}
	})
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Initialize(ctx, "file:///repo"); err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	if err := client.DidOpen("file:///repo/main.go", "go", 1, "package main\n"); err != nil {
		t.Fatalf("DidOpen failed: %v", err)
	}
	if err := client.DidChange("file:///repo/main.go", 2, "package main\nfunc main() {}\n"); err != nil {
		t.Fatalf("DidChange failed: %v", err)
	}

	hover, err := client.Hover(ctx, "file:///repo/main.go", 0, 5)
	if err != nil {
		t.Fatalf("Hover failed: %v", err)
	}
	if hover == nil || !strings.Contains(hover.Contents, "func NewServer") {
		t.Fatalf("Unexpected hover result: %+v", hover)
	}

	defs, err := client.Definition(ctx, "file:///repo/main.go", 0, 5)
	if err != nil {
		t.Fatalf("Definition failed: %v", err)
	}
	if len(defs) != 1 || defs[0].URI != "file:///repo/server/server.go" || defs[0].Range.Start.Line != 22 {
		t.Fatalf("Unexpected definition result: %+v", defs)
	}

	typeDefs, err := client.TypeDefinition(ctx, "file:///repo/main.go", 0, 5)
	if err != nil {
		t.Fatalf("TypeDefinition failed: %v", err)
	}
	if len(typeDefs) != 1 || typeDefs[0].Range.Start.Line != 14 {
		t.Fatalf("Unexpected typeDefinition result: %+v", typeDefs)
	}

	if err := client.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}

	if !serverReqReplied {
		t.Errorf("Expected client to reply to server-initiated workspace/configuration request")
	}

	expectedMethods := []string{"initialize", "initialized", "textDocument/didOpen", "textDocument/didChange", "textDocument/hover", "textDocument/definition", "textDocument/typeDefinition", "shutdown", "exit"}
	for _, want := range expectedMethods {
		found := false
		for _, got := range seenMethods {
			if got == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected method %q to be sent; got %v", want, seenMethods)
		}
	}
}

func TestParseHoverContentsVariants(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "plain string",
			raw:  `"hello world"`,
			want: "hello world",
		},
		{
			name: "marked string object",
			raw:  `{"language":"go","value":"var x int"}`,
			want: "```go\nvar x int\n```",
		},
		{
			name: "markup content",
			raw:  `{"kind":"markdown","value":"**bold** doc"}`,
			want: "**bold** doc",
		},
		{
			name: "array of marked strings",
			raw:  `[{"language":"ts","value":"const a: number"},"A counter"]`,
			want: "```ts\nconst a: number\n```\n\nA counter",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := parseHoverContents(json.RawMessage(tc.raw))
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
