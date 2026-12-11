package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

type Location struct {
	URI   string `json:"uri"`
	Range Range  `json:"range"`
}

type LocationLink struct {
	OriginSelectionRange *Range `json:"originSelectionRange,omitempty"`
	TargetURI            string `json:"targetUri"`
	TargetRange          Range  `json:"targetRange"`
	TargetSelectionRange Range  `json:"targetSelectionRange"`
}

type HoverResult struct {
	Contents string `json:"contents"`
	Range    *Range `json:"range,omitempty"`
}

type rpcMessage struct {
	JSONRPC string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id,omitempty"`
	Method  string           `json:"method,omitempty"`
	Params  json.RawMessage  `json:"params,omitempty"`
	Result  json.RawMessage  `json:"result,omitempty"`
	Error   *rpcError        `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *rpcError) Error() string {
	return fmt.Sprintf("lsp error %d: %s", e.Code, e.Message)
}

type rpcResponse struct {
	result json.RawMessage
	err    error
}

type Client struct {
	stdin   io.WriteCloser
	stdout  io.ReadCloser
	closer  func() error
	writeMu sync.Mutex

	nextID atomic.Int64

	pendingMu sync.Mutex
	pending   map[int64]chan rpcResponse

	done     chan struct{}
	closeErr error
	closeMu  sync.Mutex
	closed   bool
}

func NewClient(command string, args []string, workDir string, extraEnv []string) (*Client, error) {
	cmd := exec.Command(command, args...)
	if workDir != "" {
		cmd.Dir = workDir
	}
	if len(extraEnv) > 0 {
		cmd.Env = append(os.Environ(), extraEnv...)
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return nil, fmt.Errorf("stdout pipe: %w", err)
	}
	cmd.Stderr = io.Discard

	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		_ = stdout.Close()
		return nil, fmt.Errorf("start %s: %w", command, err)
	}

	closer := func() error {
		_ = stdin.Close()
		_ = stdout.Close()
		done := make(chan error, 1)
		go func() {
			done <- cmd.Wait()
		}()
		select {
		case err := <-done:
			return err
		case <-time.After(1500 * time.Millisecond):
			if cmd.Process != nil {
				_ = cmd.Process.Kill()
			}
			<-done
			return nil
		}
	}

	return NewClientFromPipes(stdin, stdout, closer), nil
}

func NewClientFromPipes(stdin io.WriteCloser, stdout io.ReadCloser, closer func() error) *Client {
	c := &Client{
		stdin:   stdin,
		stdout:  stdout,
		closer:  closer,
		pending: make(map[int64]chan rpcResponse),
		done:    make(chan struct{}),
	}
	go c.readLoop()
	return c
}

func (c *Client) readLoop() {
	defer func() {
		c.failAllPending(errors.New("lsp connection closed"))
		close(c.done)
	}()

	reader := bufio.NewReader(c.stdout)
	for {
		payload, err := readFramedMessage(reader)
		if err != nil {
			c.closeMu.Lock()
			c.closeErr = err
			c.closeMu.Unlock()
			return
		}

		var msg rpcMessage
		if err := json.Unmarshal(payload, &msg); err != nil {
			continue
		}

		if msg.Method != "" && msg.ID != nil {
			go c.handleServerRequest(msg)
			continue
		}

		if msg.Method != "" && msg.ID == nil {
			continue
		}

		if msg.ID != nil {
			var id int64
			if err := json.Unmarshal(*msg.ID, &id); err != nil {
				continue
			}
			c.pendingMu.Lock()
			ch, ok := c.pending[id]
			if ok {
				delete(c.pending, id)
			}
			c.pendingMu.Unlock()
			if ok {
				var resp rpcResponse
				if msg.Error != nil {
					resp.err = msg.Error
				} else {
					resp.result = msg.Result
				}
				ch <- resp
			}
		}
	}
}

func (c *Client) handleServerRequest(msg rpcMessage) {
	var result interface{}
	if msg.Method == "workspace/configuration" {
		var params struct {
			Items []json.RawMessage `json:"items"`
		}
		if err := json.Unmarshal(msg.Params, &params); err == nil && len(params.Items) > 0 {
			arr := make([]interface{}, len(params.Items))
			for i := range arr {
				arr[i] = map[string]interface{}{}
			}
			result = arr
		} else {
			result = []interface{}{}
		}
	}

	reply := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      msg.ID,
		"result":  result,
	}
	_ = c.writeMessage(reply)
}

func (c *Client) failAllPending(err error) {
	c.pendingMu.Lock()
	defer c.pendingMu.Unlock()
	for id, ch := range c.pending {
		ch <- rpcResponse{err: err}
		delete(c.pending, id)
	}
}

func (c *Client) writeMessage(msg interface{}) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(data))

	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	if _, err := io.WriteString(c.stdin, header); err != nil {
		return err
	}
	_, err = c.stdin.Write(data)
	return err
}

func readFramedMessage(r *bufio.Reader) ([]byte, error) {
	contentLength := -1
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		trimmed := strings.TrimRight(line, "\r\n")
		if trimmed == "" {
			if contentLength >= 0 {
				break
			}
			continue
		}
		if idx := strings.IndexByte(trimmed, ':'); idx > 0 {
			key := strings.TrimSpace(trimmed[:idx])
			val := strings.TrimSpace(trimmed[idx+1:])
			if strings.EqualFold(key, "Content-Length") {
				n, err := strconv.Atoi(val)
				if err != nil || n < 0 {
					return nil, fmt.Errorf("invalid Content-Length: %q", val)
				}
				contentLength = n
			}
		}
	}

	body := make([]byte, contentLength)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, err
	}
	return body, nil
}

func (c *Client) Call(ctx context.Context, method string, params interface{}, out interface{}) error {
	id := c.nextID.Add(1)
	ch := make(chan rpcResponse, 1)

	c.pendingMu.Lock()
	select {
	case <-c.done:
		c.pendingMu.Unlock()
		return errors.New("lsp client is closed")
	default:
		c.pending[id] = ch
	}
	c.pendingMu.Unlock()

	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
		"params":  params,
	}
	if err := c.writeMessage(req); err != nil {
		c.pendingMu.Lock()
		delete(c.pending, id)
		c.pendingMu.Unlock()
		return err
	}

	select {
	case resp := <-ch:
		if resp.err != nil {
			return resp.err
		}
		if out != nil && len(resp.result) > 0 && string(resp.result) != "null" {
			return json.Unmarshal(resp.result, out)
		}
		return nil
	case <-ctx.Done():
		c.pendingMu.Lock()
		delete(c.pending, id)
		c.pendingMu.Unlock()
		return ctx.Err()
	case <-c.done:
		return errors.New("lsp connection closed")
	}
}

func (c *Client) Notify(method string, params interface{}) error {
	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  method,
		"params":  params,
	}
	return c.writeMessage(req)
}

func (c *Client) Initialize(ctx context.Context, rootURI string) error {
	params := map[string]interface{}{
		"processId": os.Getpid(),
		"rootUri":   rootURI,
		"capabilities": map[string]interface{}{
			"textDocument": map[string]interface{}{
				"hover": map[string]interface{}{
					"contentFormat": []string{"markdown", "plaintext"},
				},
				"definition": map[string]interface{}{
					"linkSupport": true,
				},
				"typeDefinition": map[string]interface{}{
					"linkSupport": true,
				},
				"synchronization": map[string]interface{}{
					"didSave": false,
				},
			},
			"workspace": map[string]interface{}{
				"workspaceFolders": true,
			},
		},
		"workspaceFolders": []map[string]interface{}{
			{
				"uri":  rootURI,
				"name": "workspace",
			},
		},
	}

	var result json.RawMessage
	if err := c.Call(ctx, "initialize", params, &result); err != nil {
		return fmt.Errorf("initialize: %w", err)
	}
	if err := c.Notify("initialized", map[string]interface{}{}); err != nil {
		return fmt.Errorf("initialized: %w", err)
	}
	return nil
}

func (c *Client) DidOpen(uri, languageID string, version int, text string) error {
	params := map[string]interface{}{
		"textDocument": map[string]interface{}{
			"uri":        uri,
			"languageId": languageID,
			"version":    version,
			"text":       text,
		},
	}
	return c.Notify("textDocument/didOpen", params)
}

func (c *Client) DidChange(uri string, version int, text string) error {
	params := map[string]interface{}{
		"textDocument": map[string]interface{}{
			"uri":     uri,
			"version": version,
		},
		"contentChanges": []map[string]interface{}{
			{
				"text": text,
			},
		},
	}
	return c.Notify("textDocument/didChange", params)
}

func (c *Client) Hover(ctx context.Context, uri string, line, character int) (*HoverResult, error) {
	params := map[string]interface{}{
		"textDocument": map[string]interface{}{"uri": uri},
		"position":     Position{Line: line, Character: character},
	}
	var raw json.RawMessage
	if err := c.Call(ctx, "textDocument/hover", params, &raw); err != nil {
		return nil, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}

	var parsed struct {
		Contents json.RawMessage `json:"contents"`
		Range    *Range          `json:"range,omitempty"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}

	text := parseHoverContents(parsed.Contents)
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	return &HoverResult{
		Contents: text,
		Range:    parsed.Range,
	}, nil
}

func parseHoverContents(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}

	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}

	var markup struct {
		Kind     string `json:"kind"`
		Language string `json:"language"`
		Value    string `json:"value"`
	}
	if err := json.Unmarshal(raw, &markup); err == nil && (markup.Value != "" || markup.Kind != "" || markup.Language != "") {
		if markup.Language != "" && markup.Kind == "" {
			return fmt.Sprintf("```%s\n%s\n```", markup.Language, markup.Value)
		}
		return markup.Value
	}

	var list []json.RawMessage
	if err := json.Unmarshal(raw, &list); err == nil {
		parts := make([]string, 0, len(list))
		for _, item := range list {
			part := strings.TrimSpace(parseHoverContents(item))
			if part != "" {
				parts = append(parts, part)
			}
		}
		return strings.Join(parts, "\n\n")
	}

	return ""
}

func (c *Client) Definition(ctx context.Context, uri string, line, character int) ([]Location, error) {
	return c.locationQuery(ctx, "textDocument/definition", uri, line, character)
}

func (c *Client) TypeDefinition(ctx context.Context, uri string, line, character int) ([]Location, error) {
	return c.locationQuery(ctx, "textDocument/typeDefinition", uri, line, character)
}

func (c *Client) locationQuery(ctx context.Context, method, uri string, line, character int) ([]Location, error) {
	params := map[string]interface{}{
		"textDocument": map[string]interface{}{"uri": uri},
		"position":     Position{Line: line, Character: character},
	}
	var raw json.RawMessage
	if err := c.Call(ctx, method, params, &raw); err != nil {
		return nil, err
	}
	return parseLocations(raw)
}

func parseLocations(raw json.RawMessage) ([]Location, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}

	var single Location
	if err := json.Unmarshal(raw, &single); err == nil && single.URI != "" {
		return []Location{single}, nil
	}

	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}

	result := make([]Location, 0, len(items))
	for _, item := range items {
		var loc Location
		if err := json.Unmarshal(item, &loc); err == nil && loc.URI != "" {
			result = append(result, loc)
			continue
		}
		var link LocationLink
		if err := json.Unmarshal(item, &link); err == nil && link.TargetURI != "" {
			r := link.TargetSelectionRange
			if r.Start == (Position{}) && r.End == (Position{}) {
				r = link.TargetRange
			}
			result = append(result, Location{
				URI:   link.TargetURI,
				Range: r,
			})
		}
	}
	return result, nil
}

func (c *Client) Alive() bool {
	select {
	case <-c.done:
		return false
	default:
		return true
	}
}

func (c *Client) Shutdown(ctx context.Context) error {
	c.closeMu.Lock()
	if c.closed {
		c.closeMu.Unlock()
		return nil
	}
	c.closed = true
	c.closeMu.Unlock()

	if c.Alive() {
		shutCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		_ = c.Call(shutCtx, "shutdown", nil, nil)
		cancel()
		_ = c.Notify("exit", nil)
	}

	if c.closer != nil {
		return c.closer()
	}
	_ = c.stdin.Close()
	_ = c.stdout.Close()
	return nil
}
