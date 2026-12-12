package e2e

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Sublime12/local_code_review/git"
	"github.com/Sublime12/local_code_review/server"
	"github.com/Sublime12/local_code_review/web"
	"github.com/mxschmitt/playwright-go"
)

var (
	pw            *playwright.Playwright
	browser       playwright.Browser
	testRepoRoot  string
	testConfigDir string
)

func TestMain(m *testing.M) {
	if os.Getenv("E2E_MOCK_LSP") == "1" {
		runE2EMockLSP()
		os.Exit(0)
	}
	os.Exit(runTests(m))
}

func runE2EMockLSP() {
	repoRoot := os.Getenv("E2E_MOCK_LSP_ROOT")
	toURI := func(rel string) string {
		abs := filepath.Join(repoRoot, rel)
		return (&url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}).String()
	}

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
				return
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
			return
		}
		var msg struct {
			ID     *json.RawMessage `json:"id"`
			Method string           `json:"method"`
			Params json.RawMessage  `json:"params"`
		}
		if err := json.Unmarshal(body, &msg); err != nil {
			continue
		}
		switch msg.Method {
		case "initialize":
			writeReply(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      msg.ID,
				"result":  map[string]interface{}{"capabilities": map[string]interface{}{"hoverProvider": true}},
			})
		case "textDocument/hover":
			writeReply(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      msg.ID,
				"result": map[string]interface{}{
					"contents": map[string]string{
						"kind":  "markdown",
						"value": "```go\nfunc NewServer(repoRoot string, webFS embed.FS, defaultRef ...string) *Server\n```\nCreates the local code review HTTP server.",
					},
				},
			})
		case "textDocument/definition":
			var p struct {
				TextDocument struct {
					URI string `json:"uri"`
				} `json:"textDocument"`
			}
			_ = json.Unmarshal(msg.Params, &p)
			target := "server/server.go"
			targetLine := 22
			if strings.HasSuffix(p.TextDocument.URI, "/server/server.go") {
				target = "main.go"
				targetLine = 40
			}
			writeReply(map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      msg.ID,
				"result": []map[string]interface{}{
					{
						"uri": toURI(target),
						"range": map[string]interface{}{
							"start": map[string]int{"line": targetLine, "character": 5},
							"end":   map[string]int{"line": targetLine, "character": 14},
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
						"uri": toURI("server/server.go"),
						"range": map[string]interface{}{
							"start": map[string]int{"line": 14, "character": 5},
							"end":   map[string]int{"line": 14, "character": 11},
						},
					},
					{
						"uri": toURI("server/config.go"),
						"range": map[string]interface{}{
							"start": map[string]int{"line": 14, "character": 5},
							"end":   map[string]int{"line": 14, "character": 14},
						},
					},
				},
			})
		case "shutdown":
			writeReply(map[string]interface{}{"jsonrpc": "2.0", "id": msg.ID, "result": nil})
		case "exit":
			return
		}
	}
}

func runTests(m *testing.M) int {
	var err error
	testRepoRoot, err = git.GetRepoRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to find git repo root: %v\n", err)
		return 1
	}
	if err := os.Chdir(testRepoRoot); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to chdir to repo root: %v\n", err)
		return 1
	}

	testConfigDir, err = os.MkdirTemp("", "review-e2e-config-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create temp config dir: %v\n", err)
		return 1
	}
	defer os.RemoveAll(testConfigDir)
	_ = os.Setenv("REVIEW_CONFIG_DIR", testConfigDir)

	readmePath := filepath.Join(testRepoRoot, "README.md")
	originalReadme, readErr := os.ReadFile(readmePath)
	if readErr == nil {
		_ = os.WriteFile(readmePath, append(originalReadme, []byte("\n<!-- test-diff-marker -->\n")...), 0644)
		defer func() {
			_ = os.WriteFile(readmePath, originalReadme, 0644)
		}()
	}
	defer os.Remove(filepath.Join(testRepoRoot, ".review.md"))

	pw, err = playwright.Run()
	if err != nil && os.Getenv("PLAYWRIGHT_NODEJS_PATH") == "" {
		if nodePath, lookErr := exec.LookPath("node"); lookErr == nil {
			_ = os.Setenv("PLAYWRIGHT_NODEJS_PATH", nodePath)
			pw, err = playwright.Run()
		}
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start Playwright: %v\n", err)
		return 1
	}
	defer func() {
		_ = pw.Stop()
	}()

	browser, err = pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(true),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to launch Chromium: %v\n", err)
		return 1
	}
	defer func() {
		_ = browser.Close()
	}()

	return m.Run()
}

func startServer(t *testing.T, extraArgs ...string) (string, func()) {
	t.Helper()

	defaultRef := ""
	codebaseMode := false
	for i := 0; i < len(extraArgs); i++ {
		if extraArgs[i] == "-ref" && i+1 < len(extraArgs) {
			defaultRef = extraArgs[i+1]
			i++
		} else if extraArgs[i] == "-codebase" || extraArgs[i] == "--codebase" {
			codebaseMode = true
		}
	}

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to allocate port: %v", err)
	}
	port := l.Addr().(*net.TCPAddr).Port

	srv := server.NewServer(testRepoRoot, web.Assets, defaultRef)
	if codebaseMode {
		srv.SetDefaultMode("codebase")
	}
	httpServer := &http.Server{
		Handler: srv.Handler(),
	}

	go func() {
		_ = httpServer.Serve(l)
	}()

	baseURL := fmt.Sprintf("http://127.0.0.1:%d", port)
	cleanup := func() {
		srv.Close()
		_ = httpServer.Close()
		_ = l.Close()
	}

	return baseURL, cleanup
}

func resetServerState(t *testing.T, baseURL string) {
	t.Helper()
	resp, err := http.Post(baseURL+"/api/clear", "application/json", bytes.NewBuffer([]byte("{}")))
	if err == nil {
		_ = resp.Body.Close()
	}
	_ = os.Remove(filepath.Join(testRepoRoot, ".review.md"))
	if cfgPath, err := server.ConfigFilePath(); err == nil {
		_ = os.Remove(cfgPath)
	}
	if sessPath, err := server.SessionsFilePath(); err == nil {
		_ = os.Remove(sessPath)
	}
}

func newTestPage(t *testing.T) playwright.Page {
	t.Helper()
	context, err := browser.NewContext(playwright.BrowserNewContextOptions{
		Permissions: []string{"clipboard-read", "clipboard-write"},
	})
	if err != nil {
		t.Fatalf("Failed to create browser context: %v", err)
	}
	t.Cleanup(func() { _ = context.Close() })
	page, err := context.NewPage()
	if err != nil {
		t.Fatalf("Failed to create page: %v", err)
	}
	return page
}

func getFirstClickableLine(page playwright.Page) playwright.Locator {
	return page.Locator(".d2h-code-linenumber:not(.d2h-info), .d2h-code-side-linenumber:not(.d2h-info):not(.d2h-emptyplaceholder)").First()
}

func TestDashboardLoad(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate to %s: %v", baseURL, err)
	}

	if err := page.Locator(".d2h-file-wrapper .d2h-file-name").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("File wrapper did not appear: %v", err)
	}

	expectedProject := filepath.Base(filepath.Clean(testRepoRoot))

	title, err := page.Title()
	if err != nil || !strings.Contains(title, expectedProject) || !strings.Contains(title, "Local Code Review") {
		t.Errorf("Unexpected title: %q (expected to contain %q and 'Local Code Review')", title, expectedProject)
	}

	brand, err := page.TextContent(".brand h1")
	if err != nil || strings.TrimSpace(brand) != expectedProject {
		t.Errorf("Unexpected brand text: %q (expected %q)", strings.TrimSpace(brand), expectedProject)
	}

	branch, err := page.TextContent(".branch-badge")
	if err != nil || strings.TrimSpace(branch) == "" {
		t.Errorf("Branch badge is empty: %q", branch)
	}
	fileNames, err := page.Locator(".d2h-file-wrapper .d2h-file-name").AllTextContents()
	if err != nil || len(fileNames) == 0 {
		t.Fatalf("Expected file wrappers with names, got: %v (err: %v)", fileNames, err)
	}
	for i, name := range fileNames {
		if strings.TrimSpace(name) == "" {
			t.Errorf("File name at index %d is empty", i)
		}
	}

	viewSelect := page.Locator("select").Nth(1)
	selectedView, err := viewSelect.InputValue()
	if err != nil || selectedView != "line-by-line" {
		t.Errorf("Expected default view mode to be 'line-by-line', got: %q", selectedView)
	}

	diffSummary, err := page.Locator(".sidebar-summary-bar").TextContent()
	if err != nil || !strings.Contains(diffSummary, "lines updated") {
		t.Errorf("Expected diff sidebar summary to contain 'lines updated', got %q (err=%v)", diffSummary, err)
	}
}

func TestUnifiedViewCommentFlow(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	line := getFirstClickableLine(page)
	if err := line.Click(); err != nil {
		t.Fatalf("Failed to click line number: %v", err)
	}

	textarea := page.Locator(".inline-comment-box textarea")
	testComment := "Go E2E unified view test comment"
	if err := textarea.Fill(testComment); err != nil {
		t.Fatalf("Failed to fill comment: %v", err)
	}

	if err := page.Locator(".inline-comment-box .btn-save").Click(); err != nil {
		t.Fatalf("Failed to click save button: %v", err)
	}

	commentCard := page.Locator(".existing-comment-card")
	if err := commentCard.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Comment card did not become visible in unified view: %v", err)
	}

	cardText, _ := commentCard.TextContent()
	if !strings.Contains(cardText, testComment) {
		t.Errorf("Card text %q does not contain %q", cardText, testComment)
	}

	badge := page.Locator(".badge")
	badgeText, _ := badge.TextContent()
	if strings.TrimSpace(badgeText) != "1" {
		t.Errorf("Expected badge text '1', got %q", badgeText)
	}

	delBtn := commentCard.Locator("button:has-text('Delete')")
	if err := delBtn.Click(); err != nil {
		t.Fatalf("Failed to click delete: %v", err)
	}

	if err := commentCard.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}); err != nil {
		t.Fatalf("Comment card did not disappear: %v", err)
	}
}

func TestSideBySideCommentFlow(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	viewSelect := page.Locator("select").Nth(1)
	if _, err := viewSelect.SelectOption(playwright.SelectOptionValues{Values: playwright.StringSlice("side-by-side")}); err != nil {
		t.Fatalf("Failed to select side-by-side view: %v", err)
	}

	lineNumbers := page.Locator(".d2h-code-side-linenumber:not(.d2h-info):not(.d2h-emptyplaceholder)")
	if err := lineNumbers.First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Side-by-side line numbers did not appear: %v", err)
	}
	count, err := lineNumbers.Count()
	if err != nil || count == 0 {
		t.Fatalf("Expected line numbers, got count: %d (err: %v)", count, err)
	}

	firstLine := lineNumbers.First()
	if err := firstLine.Click(); err != nil {
		t.Fatalf("Failed to click line number: %v", err)
	}

	commentBox := page.Locator(".inline-comment-box")
	visible, err := commentBox.IsVisible()
	if err != nil || !visible {
		t.Fatalf("Inline comment box not visible")
	}

	textarea := page.Locator(".inline-comment-box textarea")
	testComment := "Go E2E side-by-side test comment"
	if err := textarea.Fill(testComment); err != nil {
		t.Fatalf("Failed to fill comment: %v", err)
	}

	if err := page.Locator(".inline-comment-box .btn-save").Click(); err != nil {
		t.Fatalf("Failed to click save button: %v", err)
	}

	commentCard := page.Locator(".existing-comment-card")
	if err := commentCard.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Comment card did not become visible: %v", err)
	}

	cardText, _ := commentCard.TextContent()
	if !strings.Contains(cardText, testComment) {
		t.Errorf("Comment card text %q does not contain %q", cardText, testComment)
	}
}

func TestPersistentCommentsAcrossViewSwitch(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	line := getFirstClickableLine(page)
	if err := line.Click(); err != nil {
		t.Fatalf("Failed to click line number: %v", err)
	}

	textarea := page.Locator(".inline-comment-box textarea")
	commentText := "Comment persistent across view switch"
	_ = textarea.Fill(commentText)
	_ = page.Locator(".inline-comment-box .btn-save").Click()

	commentCard := page.Locator(".existing-comment-card")
	if err := commentCard.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Comment card not visible: %v", err)
	}

	viewSelect := page.Locator("select").Nth(1)
	_, _ = viewSelect.SelectOption(playwright.SelectOptionValues{Values: playwright.StringSlice("side-by-side")})

	if err := commentCard.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Comment card disappeared after switching to side-by-side view: %v", err)
	}

	_, _ = viewSelect.SelectOption(playwright.SelectOptionValues{Values: playwright.StringSlice("line-by-line")})
	if err := commentCard.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Comment card disappeared after switching back to line-by-line view: %v", err)
	}
}

func TestConfigPersistence(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	viewSelect := page.Locator("select").Nth(1)
	if _, err := viewSelect.SelectOption(playwright.SelectOptionValues{Values: playwright.StringSlice("side-by-side")}); err != nil {
		t.Fatalf("Failed to switch view: %v", err)
	}

	time.Sleep(200 * time.Millisecond)

	cfgPath, err := server.ConfigFilePath()
	if err != nil {
		t.Fatalf("Failed to get config path: %v", err)
	}
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		t.Fatalf("Expected config file %s to exist on disk", cfgPath)
	}

	if _, err := page.Reload(); err != nil {
		t.Fatalf("Failed to reload: %v", err)
	}

	val, err := page.Locator("select").Nth(1).InputValue()
	if err != nil || val != "side-by-side" {
		t.Errorf("Expected viewMode to persist as 'side-by-side', got %q", val)
	}
}

func TestSaveToFileAndToast(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	line := getFirstClickableLine(page)
	_ = line.Click()
	commentText := "Save to file security audit comment"
	_ = page.Locator(".inline-comment-box textarea").Fill(commentText)
	_ = page.Locator(".inline-comment-box .btn-save").Click()

	_ = page.Locator(".existing-comment-card").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible})

	if err := page.Locator("button:has-text('Save to .review.md')").Click(); err != nil {
		t.Fatalf("Failed to click save to file: %v", err)
	}

	saveToast := page.Locator(".toast:has-text('Saved review to .review.md')")
	if err := saveToast.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Toast notification did not appear: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(testRepoRoot, ".review.md"))
	if err != nil {
		t.Fatalf("Failed to read .review.md: %v", err)
	}
	if !strings.Contains(string(content), commentText) {
		t.Errorf(".review.md does not contain %q. Full content:\n%s", commentText, string(content))
	}
}

func TestCopyForAgentAndToast(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	line := getFirstClickableLine(page)
	_ = line.Click()
	_ = page.Locator(".inline-comment-box textarea").Fill("Prompt export test")
	_ = page.Locator(".inline-comment-box .btn-save").Click()

	_ = page.Locator(".existing-comment-card").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible})

	if err := page.Locator("button:has-text('Copy for Agent')").Click(); err != nil {
		t.Fatalf("Failed to click copy for agent: %v", err)
	}

	copyToast := page.Locator(".toast:has-text('Copied formatted prompt')")
	if err := copyToast.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Toast notification did not appear: %v", err)
	}
}

func TestCtrlEnterAndCancel(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	line := getFirstClickableLine(page)
	_ = line.Click()

	cancelBtn := page.Locator(".inline-comment-box .btn-cancel")
	if err := cancelBtn.Click(); err != nil {
		t.Fatalf("Failed to click cancel: %v", err)
	}
	visible, _ := page.Locator(".inline-comment-box").IsVisible()
	if visible {
		t.Fatalf("Comment box did not close on cancel")
	}

	_ = getFirstClickableLine(page).Click()
	textarea := page.Locator(".inline-comment-box textarea")
	_ = textarea.Fill("Saved with Ctrl+Enter in Go E2E")
	if err := textarea.Press("Control+Enter"); err != nil {
		t.Fatalf("Failed to press Control+Enter: %v", err)
	}

	commentCard := page.Locator(".existing-comment-card")
	if err := commentCard.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Comment card did not appear after Ctrl+Enter: %v", err)
	}
}

func TestFileExplorerTreeAndNavigation(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	sidebar := page.Locator(".file-explorer-sidebar")
	if err := sidebar.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Sidebar is not visible: %v", err)
	}

	title, err := page.TextContent(".sidebar-title-text, .sidebar-title span")
	if err != nil || !strings.Contains(title, "Files changed") {
		t.Fatalf("Unexpected sidebar title: %q", title)
	}

	fileRows := page.Locator(".tree-row.is-file")
	if err := fileRows.First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("File rows did not appear in tree: %v", err)
	}
	fileCount, err := fileRows.Count()
	if err != nil || fileCount == 0 {
		t.Fatalf("Expected file rows in tree, got count: %d", fileCount)
	}

	firstFile := fileRows.First()
	if err := firstFile.Click(); err != nil {
		t.Fatalf("Failed to click first file: %v", err)
	}

	activeFile := page.Locator(".tree-row.is-file.is-active")
	activeCount, err := activeFile.Count()
	if err != nil || activeCount == 0 {
		t.Fatalf("Expected active file row after click")
	}

	folderRows := page.Locator(".tree-row.is-folder")
	folderCount, _ := folderRows.Count()
	if folderCount > 0 {
		firstFolder := folderRows.First()
		initialVisibleFiles, _ := fileRows.Count()
		if err := firstFolder.Click(); err != nil {
			t.Fatalf("Failed to click folder row: %v", err)
		}
		afterCollapseFiles, _ := fileRows.Count()
		if afterCollapseFiles > initialVisibleFiles {
			t.Fatalf("File count should not increase after collapsing folder")
		}

		if err := firstFolder.Click(); err != nil {
			t.Fatalf("Failed to re-expand folder: %v", err)
		}
	}
}

func TestFileExplorerFilter(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	filterInput := page.Locator(".sidebar-filter-input")
	if err := filterInput.Fill("nonexistent_filename_xyz"); err != nil {
		t.Fatalf("Failed to fill filter: %v", err)
	}

	emptyNotice := page.Locator(".tree-empty")
	if err := emptyNotice.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Empty notice did not appear for non-matching filter: %v", err)
	}

	clearBtn := page.Locator(".filter-clear-btn")
	if err := clearBtn.Click(); err != nil {
		t.Fatalf("Failed to click clear filter: %v", err)
	}

	if err := emptyNotice.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}); err != nil {
		t.Fatalf("Empty notice did not hide after clearing filter: %v", err)
	}
}

func TestFileExplorerSidebarToggleAndPersistence(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	sidebar := page.Locator(".file-explorer-sidebar")
	if err := sidebar.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Sidebar not visible initially: %v", err)
	}

	collapseBtn := page.Locator(".icon-btn[title='Collapse sidebar']")
	if err := collapseBtn.Click(); err != nil {
		t.Fatalf("Failed to click collapse button: %v", err)
	}

	if err := sidebar.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}); err != nil {
		t.Fatalf("Sidebar did not hide after collapse: %v", err)
	}

	expandTab := page.Locator(".sidebar-expand-tab")
	if err := expandTab.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expand tab not visible when sidebar is collapsed: %v", err)
	}

	if err := expandTab.Click(); err != nil {
		t.Fatalf("Failed to click expand tab: %v", err)
	}

	if err := sidebar.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Sidebar did not reopen from expand tab: %v", err)
	}

	topToggleBtn := page.Locator(".sidebar-toggle-btn")
	if err := topToggleBtn.Click(); err != nil {
		t.Fatalf("Failed to click top toggle button: %v", err)
	}

	if err := sidebar.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}); err != nil {
		t.Fatalf("Sidebar did not hide after top toggle click: %v", err)
	}

	time.Sleep(300 * time.Millisecond)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to reload: %v", err)
	}

	time.Sleep(300 * time.Millisecond)
	isVisible, err := page.Locator(".file-explorer-sidebar").IsVisible()
	if err != nil || isVisible {
		t.Fatalf("Sidebar should remain closed after reload based on saved config (isVisible: %v, err: %v)", isVisible, err)
	}
}

func TestUnifiedLineNumbersSingleRowAlignment(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	cntxCell := page.Locator("td.d2h-code-linenumber.d2h-cntx").First()
	if err := cntxCell.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Context line number cell not visible: %v", err)
	}

	result, err := page.Evaluate(`() => {
		const cell = document.querySelector('td.d2h-code-linenumber.d2h-cntx');
		if (!cell) return { error: 'no context cell' };
		const tr = cell.closest('tr');
		const num1 = cell.querySelector('.line-num1');
		const num2 = cell.querySelector('.line-num2');
		const codeLine = tr.querySelector('.d2h-code-line');
		const r1 = num1.getBoundingClientRect();
		const r2 = num2.getBoundingClientRect();
		const rc = codeLine.getBoundingClientRect();
		const rtr = tr.getBoundingClientRect();
		return {
			top1: r1.top,
			top2: r2.top,
			topCode: rc.top,
			left1: r1.left,
			left2: r2.left,
			leftCode: rc.left,
			rowHeight: rtr.height
		};
	}`)
	if err != nil {
		t.Fatalf("Failed to evaluate bounding rects: %v", err)
	}

	metrics, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("Unexpected metrics type: %T", result)
	}
	if errMsg, hasErr := metrics["error"]; hasErr {
		t.Fatalf("Evaluate error: %v", errMsg)
	}

	top1 := toFloat64(metrics["top1"])
	top2 := toFloat64(metrics["top2"])
	topCode := toFloat64(metrics["topCode"])
	left1 := toFloat64(metrics["left1"])
	left2 := toFloat64(metrics["left2"])
	rowHeight := toFloat64(metrics["rowHeight"])

	if top1 != top2 {
		t.Errorf("Expected line-num1 and line-num2 on same horizontal line, got top1=%v, top2=%v", top1, top2)
	}
	if top1 != topCode {
		t.Errorf("Expected line numbers and code on same horizontal line, got top1=%v, topCode=%v", top1, topCode)
	}
	if left1 >= left2 {
		t.Errorf("Expected line-num1 to the left of line-num2, got left1=%v, left2=%v", left1, left2)
	}
	if rowHeight > 24 {
		t.Errorf("Expected single-line row height (<= 24px), got %v", rowHeight)
	}
}

func toFloat64(v interface{}) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case int:
		return float64(val)
	default:
		return 0
	}
}

func TestStickyFileHeader(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	fileHeader := page.Locator(".d2h-file-header").First()
	if err := fileHeader.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("File header not visible: %v", err)
	}

	res, err := page.Evaluate(`() => {
		const wrapper = document.querySelector('.d2h-file-wrapper');
		const header = wrapper.querySelector('.d2h-file-header');
		const topHeader = document.querySelector('.top-header');
		wrapper.style.minHeight = '2000px';
		document.body.style.minHeight = '3000px';
		window.scrollTo(0, 400);
		const headerStyle = window.getComputedStyle(header);
		const wrapperStyle = window.getComputedStyle(wrapper);
		const headerRect = header.getBoundingClientRect();
		const topHeaderRect = topHeader.getBoundingClientRect();
		return {
			position: headerStyle.position,
			wrapperOverflow: wrapperStyle.overflow,
			headerTop: headerRect.top,
			topHeaderBottom: topHeaderRect.bottom
		};
	}`)
	if err != nil {
		t.Fatalf("Failed to evaluate sticky file header: %v", err)
	}

	data := res.(map[string]interface{})
	if data["position"] != "sticky" {
		t.Errorf("Expected .d2h-file-header position 'sticky', got %v", data["position"])
	}
	headerTop := toFloat64(data["headerTop"])
	topHeaderBottom := toFloat64(data["topHeaderBottom"])
	diff := headerTop - topHeaderBottom
	if diff < -1 || diff > 1 {
		t.Errorf("Expected sticky file header top (%v) to match top-header bottom (%v) when scrolled", headerTop, topHeaderBottom)
	}
}

func TestResizableFileExplorerSidebar(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	sidebar := page.Locator(".file-explorer-sidebar")
	if err := sidebar.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Sidebar not visible: %v", err)
	}

	initialBox, err := sidebar.BoundingBox()
	if err != nil || initialBox == nil {
		t.Fatalf("Failed to get sidebar bounding box: %v", err)
	}
	if initialBox.Width < 289 || initialBox.Width > 291 {
		t.Fatalf("Expected initial sidebar width ~290px, got %v", initialBox.Width)
	}

	resizer := page.Locator(".sidebar-resizer")
	resizerBox, err := resizer.BoundingBox()
	if err != nil || resizerBox == nil {
		t.Fatalf("Failed to get resizer bounding box: %v", err)
	}

	startX := resizerBox.X + resizerBox.Width/2
	startY := resizerBox.Y + 100
	targetWidth := 420.0

	if err := page.Mouse().Move(startX, startY); err != nil {
		t.Fatalf("Mouse move failed: %v", err)
	}
	if err := page.Mouse().Down(); err != nil {
		t.Fatalf("Mouse down failed: %v", err)
	}
	if err := page.Mouse().Move(targetWidth, startY); err != nil {
		t.Fatalf("Mouse drag failed: %v", err)
	}
	if err := page.Mouse().Up(); err != nil {
		t.Fatalf("Mouse up failed: %v", err)
	}

	resizedBox, err := sidebar.BoundingBox()
	if err != nil || resizedBox == nil {
		t.Fatalf("Failed to get resized bounding box: %v", err)
	}
	if resizedBox.Width < 418 || resizedBox.Width > 422 {
		t.Fatalf("Expected resized sidebar width ~420px, got %v", resizedBox.Width)
	}

	time.Sleep(250 * time.Millisecond)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to reload page: %v", err)
	}
	if err := sidebar.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Sidebar not visible after reload: %v", err)
	}

	persistedBox, err := sidebar.BoundingBox()
	if err != nil || persistedBox == nil {
		t.Fatalf("Failed to get persisted bounding box: %v", err)
	}
	if persistedBox.Width < 418 || persistedBox.Width > 422 {
		t.Fatalf("Expected persisted sidebar width ~420px after reload, got %v", persistedBox.Width)
	}
}

func TestExpandDiffContext(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	expandBtn := page.Locator(".hunk-expand-btn").First()
	if err := expandBtn.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Hunk expand button not visible: %v", err)
	}

	initialCntxCount, err := page.Locator("td.d2h-code-linenumber.d2h-cntx").Count()
	if err != nil {
		t.Fatalf("Failed to count initial context lines: %v", err)
	}

	if err := expandBtn.Click(); err != nil {
		t.Fatalf("Failed to click hunk expand button: %v", err)
	}

	expandedRow := page.Locator("tr.d2h-cntx-expanded").First()
	if err := expandedRow.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expanded context rows did not appear after clicking hunk expand button: %v", err)
	}

	afterHunkExpandCount, _ := page.Locator("td.d2h-code-linenumber.d2h-cntx").Count()
	if afterHunkExpandCount <= initialCntxCount {
		t.Fatalf("Expected context line count to increase after hunk expand (before=%d, after=%d)", initialCntxCount, afterHunkExpandCount)
	}

	contextSelect := page.Locator("select.context-select")
	if _, err := contextSelect.SelectOption(playwright.SelectOptionValues{Values: playwright.StringSlice("25")}); err != nil {
		t.Fatalf("Failed to select 25 context lines: %v", err)
	}

	time.Sleep(300 * time.Millisecond)

	widerCntxCount, _ := page.Locator("td.d2h-code-linenumber.d2h-cntx").Count()
	if widerCntxCount <= initialCntxCount {
		t.Fatalf("Expected more context lines with 25-line context setting (initial=%d, got=%d)", initialCntxCount, widerCntxCount)
	}

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to reload page: %v", err)
	}

	selectedVal, err := page.Locator("select.context-select").InputValue()
	if err != nil || selectedVal != "25" {
		t.Fatalf("Expected persisted contextLines '25' after reload, got %q (err: %v)", selectedVal, err)
	}
}

func TestRefComparisonFlow(t *testing.T) {
	baseURL, cleanup := startServer(t, "-ref", "HEAD~1")
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	refBadge := page.Locator(".ref-badge")
	if err := refBadge.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Ref badge not visible when started with -ref HEAD~1: %v", err)
	}
	badgeText, _ := refBadge.TextContent()
	if !strings.Contains(badgeText, "HEAD~1") {
		t.Errorf("Expected ref badge to contain 'HEAD~1', got %q", badgeText)
	}

	refInput := page.Locator("input.ref-input")
	inputVal, err := refInput.InputValue()
	if err != nil || inputVal != "HEAD~1" {
		t.Errorf("Expected ref-input value 'HEAD~1', got %q (err: %v)", inputVal, err)
	}

	if err := page.Locator(".d2h-file-wrapper").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expected diff files when comparing against HEAD~1: %v", err)
	}

	if err := refInput.Fill("HEAD~2"); err != nil {
		t.Fatalf("Failed to fill ref-input: %v", err)
	}
	if err := refInput.Press("Enter"); err != nil {
		t.Fatalf("Failed to press Enter on ref-input: %v", err)
	}

	time.Sleep(250 * time.Millisecond)
	updatedBadge, _ := refBadge.TextContent()
	if !strings.Contains(updatedBadge, "HEAD~2") {
		t.Errorf("Expected updated ref badge to contain 'HEAD~2', got %q", updatedBadge)
	}
}

func TestTreeAndDiffViewOrderConsistency(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	firstWrapper := page.Locator(".d2h-file-wrapper").First()
	if err := firstWrapper.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("File wrapper not visible: %v", err)
	}

	treeFileOrder, err := page.Evaluate(`() => {
		const app = window.Alpine && window.Alpine.$data ? window.Alpine.$data(document.querySelector('[x-data]')) : null;
		if (!app || !app.treeNodes) return [];
		return app.treeNodes.filter(n => !n.isFolder).map(n => n.path);
	}`)
	if err != nil {
		t.Fatalf("Failed to get tree file order: %v", err)
	}

	domFileOrder, err := page.Evaluate(`() => {
		return Array.from(document.querySelectorAll('.d2h-file-wrapper')).map(el => {
			return el.getAttribute('data-file-path') || el.querySelector('.d2h-file-name')?.textContent?.trim() || '';
		}).filter(Boolean);
	}`)
	if err != nil {
		t.Fatalf("Failed to get DOM file order: %v", err)
	}

	treeList, ok1 := treeFileOrder.([]interface{})
	domList, ok2 := domFileOrder.([]interface{})
	if !ok1 || !ok2 {
		t.Fatalf("Expected slices for file orders, got %T and %T", treeFileOrder, domFileOrder)
	}

	if len(treeList) == 0 {
		t.Fatalf("Expected at least one file in tree")
	}
	if len(treeList) != len(domList) {
		t.Fatalf("Mismatch in file count between tree (%d) and view (%d)", len(treeList), len(domList))
	}

	for i := range treeList {
		if treeList[i] != domList[i] {
			t.Errorf("Order mismatch at index %d: tree has %v, diff view has %v", i, treeList[i], domList[i])
		}
	}
}

func TestHunkExpandTopAndBottomButtons(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	firstBtn := page.Locator(".hunk-expand-btn").First()
	if err := firstBtn.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("No hunk expand buttons found: %v", err)
	}

	initialExpandedCount, _ := page.Locator("tr.d2h-cntx-expanded").Count()

	if err := firstBtn.Click(); err != nil {
		t.Fatalf("Failed to click first hunk expand button: %v", err)
	}

	time.Sleep(300 * time.Millisecond)

	afterClickExpandedCount, _ := page.Locator("tr.d2h-cntx-expanded").Count()
	if afterClickExpandedCount <= initialExpandedCount {
		t.Fatalf("Expected expanded rows to increase after clicking expand button (before=%d, after=%d)", initialExpandedCount, afterClickExpandedCount)
	}

	bottomExpander := page.Locator(".d2h-bottom-expander-row .hunk-expand-btn").First()
	bottomCount, _ := bottomExpander.Count()
	if bottomCount > 0 {
		prevTotal, _ := page.Locator("tr.d2h-cntx-expanded").Count()
		if err := bottomExpander.Click(); err != nil {
			t.Fatalf("Failed to click bottom expander button: %v", err)
		}
		time.Sleep(300 * time.Millisecond)
		newTotal, _ := page.Locator("tr.d2h-cntx-expanded").Count()
		if newTotal <= prevTotal {
			t.Fatalf("Expected bottom expansion to add expanded rows (prev=%d, new=%d)", prevTotal, newTotal)
		}
	}
}

func TestUnrecognizedLanguageDefaultHighlighting(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	firstWrapper := page.Locator(".d2h-file-wrapper").First()
	if err := firstWrapper.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("File wrapper not visible: %v", err)
	}

	res, err := page.Evaluate(`() => {
		const app = window.Alpine && window.Alpine.$data ? window.Alpine.$data(document.querySelector('[x-data]')) : null;
		if (!app || !app.hljs) return { error: "no hljs on app" };

		const sampleCode = "pub fn calculate(val: usize) void { while (val > 0) { if (val == 42) return; } }";
		const outZig = app.highlightCode("sample.zig", sampleCode);
		const outGeneric = app.highlightCode("custom.unknown", sampleCode);

		return {
			zigHasKeyword: outZig.includes("hljs-keyword"),
			zigHasTitle: outZig.includes("hljs-title"),
			genericHasKeyword: outGeneric.includes("hljs-keyword"),
			genericHasTitle: outGeneric.includes("hljs-title"),
			outZig: outZig,
			outGeneric: outGeneric
		};
	}`)
	if err != nil {
		t.Fatalf("Failed to evaluate highlightCode: %v", err)
	}

	data, ok := res.(map[string]interface{})
	if !ok {
		t.Fatalf("Expected map result, got %T: %v", res, res)
	}
	if data["error"] != nil {
		t.Fatalf("Highlight evaluation error: %v", data["error"])
	}
	if data["zigHasKeyword"] != true {
		t.Errorf("Expected zig highlighting to contain hljs-keyword: %+v", data)
	}
	if data["zigHasTitle"] != true {
		t.Errorf("Expected zig highlighting to contain hljs-title: %+v", data)
	}
	if data["genericHasKeyword"] != true {
		t.Errorf("Expected unrecognized language highlighting to contain hljs-keyword: %+v", data)
	}
	if data["genericHasTitle"] != true {
		t.Errorf("Expected unrecognized language highlighting to contain hljs-title: %+v", data)
	}
}

func TestCodebaseReviewModeAndArchitectureComments(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	modeSelect := page.Locator(".mode-select")
	if err := modeSelect.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Mode select not visible: %v", err)
	}
	if _, err := modeSelect.SelectOption(playwright.SelectOptionValues{Values: playwright.StringSlice("codebase")}); err != nil {
		t.Fatalf("Failed to select codebase mode: %v", err)
	}

	// Sidebar header updates and diff-only controls are hidden
	sidebarTitle := page.Locator(".sidebar-title")
	if err := page.Locator(".sidebar-title:has-text('Project files')").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Sidebar title did not update to Project files: %v", err)
	}
	if title, err := sidebarTitle.TextContent(); err != nil || !strings.Contains(title, "Project files") {
		t.Errorf("Expected sidebar title 'Project files', got %q", title)
	}
	codebaseSummary, err := page.Locator(".sidebar-summary-bar").TextContent()
	if err != nil || !strings.Contains(codebaseSummary, "total lines") {
		t.Errorf("Expected codebase sidebar summary to show 'total lines', got %q (err=%v)", codebaseSummary, err)
	}
	if visible, err := page.Locator(".context-select").IsVisible(); err != nil || visible {
		t.Errorf("Expected context selector to be hidden in codebase mode (visible=%v, err=%v)", visible, err)
	}

	// Filter for main.go and open it
	filterInput := page.Locator(".sidebar-filter-input")
	if err := filterInput.Fill("main.go"); err != nil {
		t.Fatalf("Failed to fill filter: %v", err)
	}
	mainRow := page.Locator(`.tree-row.is-file[title="main.go"]`)
	if err := mainRow.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("main.go not visible in file tree: %v", err)
	}
	if err := mainRow.Click(); err != nil {
		t.Fatalf("Failed to click main.go: %v", err)
	}

	fileNameLocator := page.Locator(`.d2h-file-name:has-text("main.go")`)
	if err := fileNameLocator.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("main.go viewer did not render: %v", err)
	}

	// Verify full source code lines are clickable
	firstLine := page.Locator(".codebase-linenumber").First()
	if err := firstLine.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Codebase line numbers not visible: %v", err)
	}
	if err := firstLine.Click(); err != nil {
		t.Fatalf("Failed to click line number: %v", err)
	}
	lineTextarea := page.Locator(".inline-comment-row .comment-textarea")
	if err := lineTextarea.Fill("Split flag setup into dedicated config loader"); err != nil {
		t.Fatalf("Failed to fill inline comment: %v", err)
	}
	if err := page.Locator(".inline-comment-row .btn-save").Click(); err != nil {
		t.Fatalf("Failed to submit inline comment: %v", err)
	}
	if err := page.Locator(".rendered-comment-row").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Inline comment card did not appear: %v", err)
	}

	// Add file-level comment on main.go
	if err := page.Locator(".file-comment-btn").Click(); err != nil {
		t.Fatalf("Failed to click Comment on file: %v", err)
	}
	fileTextarea := page.Locator(".inline-file-composer .comment-textarea")
	if err := fileTextarea.Fill("Keep main.go focused strictly on wiring"); err != nil {
		t.Fatalf("Failed to fill file-level comment: %v", err)
	}
	if err := page.Locator(".inline-file-composer .btn-save").Click(); err != nil {
		t.Fatalf("Failed to save file-level comment: %v", err)
	}
	if err := page.Locator(".rendered-file-comment-card").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("File-level comment card did not render: %v", err)
	}

	// Add General / Architecture note
	if err := page.Locator(".add-general-note-btn").Click(); err != nil {
		t.Fatalf("Failed to open general note composer: %v", err)
	}
	generalTextarea := page.Locator(".general-comment-textarea")
	if err := generalTextarea.Fill("Adopt hexagonal architecture separating domain and HTTP handlers"); err != nil {
		t.Fatalf("Failed to fill general note: %v", err)
	}
	if err := page.Locator(".save-general-note-btn").Click(); err != nil {
		t.Fatalf("Failed to save general note: %v", err)
	}
	if err := page.Locator(".general-comment-card").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("General comment card did not appear: %v", err)
	}

	// Verify badge count equals 3
	if badgeText, err := page.Locator("header .badge").TextContent(); err != nil || strings.TrimSpace(badgeText) != "3" {
		t.Errorf("Expected badge count 3, got %q (err=%v)", badgeText, err)
	}

	// Save to .review.md and verify formatted prompt contents
	if err := page.Locator("button:has-text('Save to .review.md')").Click(); err != nil {
		t.Fatalf("Failed to click Save to .review.md: %v", err)
	}
	if err := page.Locator(".toast:has-text('Saved review to .review.md')").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Save toast did not appear: %v", err)
	}

	reviewBytes, err := os.ReadFile(filepath.Join(testRepoRoot, ".review.md"))
	if err != nil {
		t.Fatalf("Failed to read .review.md: %v", err)
	}
	reviewContent := string(reviewBytes)
	expectedFragments := []string{
		"review: Split flag setup into dedicated config loader\nmain.go:1",
		"review: Keep main.go focused strictly on wiring\nmain.go",
		"review (general): Adopt hexagonal architecture separating domain and HTTP handlers",
	}
	for _, frag := range expectedFragments {
		if !strings.Contains(reviewContent, frag) {
			t.Errorf(".review.md missing %q\nContent:\n%s", frag, reviewContent)
		}
	}
}

func TestCodebaseStartupFlagAndFileSwitching(t *testing.T) {
	baseURL, cleanup := startServer(t, "-codebase")
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	if err := page.Locator(".sidebar-title:has-text('Project files')").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expected -codebase startup mode to load Project files: %v", err)
	}
	if err := page.Locator(".d2h-file-wrapper").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expected initial codebase file wrapper to render: %v", err)
	}

	// Open server/comments.go, add comment, switch to server/config.go, switch back
	filterInput := page.Locator(".sidebar-filter-input")
	if err := filterInput.Fill("server/comments.go"); err != nil {
		t.Fatal(err)
	}
	commentsRow := page.Locator(`.tree-row.is-file[title="server/comments.go"]`)
	if err := commentsRow.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatal(err)
	}
	if err := commentsRow.Click(); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(`.d2h-file-name:has-text("server/comments.go")`).WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatal(err)
	}

	lineFive := page.Locator(".codebase-linenumber").Nth(4)
	if err := lineFive.Click(); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".inline-comment-row .comment-textarea").Fill("Consider abstracting persistence interface"); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".inline-comment-row .btn-save").Click(); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".rendered-comment-row").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatal(err)
	}

	// Switch to server/config.go
	if err := filterInput.Fill("server/config.go"); err != nil {
		t.Fatal(err)
	}
	configRow := page.Locator(`.tree-row.is-file[title="server/config.go"]`)
	if err := configRow.Click(); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(`.d2h-file-name:has-text("server/config.go")`).WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatal(err)
	}

	// Switch back to server/comments.go and verify comment is still shown
	if err := filterInput.Fill("server/comments.go"); err != nil {
		t.Fatal(err)
	}
	if err := commentsRow.Click(); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(`.rendered-comment-row:has-text("Consider abstracting persistence interface")`).WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Persisted inline comment not restored after switching back: %v", err)
	}
}

func TestTopBarLayoutNoOverlapOrOverflow(t *testing.T) {
	baseURL, cleanup := startServer(t, "-ref", "HEAD~4")
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}
	if err := page.Locator(".d2h-file-wrapper").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Diff files did not load: %v", err)
	}

	viewports := []struct {
		width  int
		height int
	}{
		{1440, 900},
		{1280, 800},
		{1024, 768},
		{820, 900},
		{640, 800},
	}

	for _, vp := range viewports {
		if err := page.SetViewportSize(vp.width, vp.height); err != nil {
			t.Fatalf("Failed to set viewport %dx%d: %v", vp.width, vp.height, err)
		}
		time.Sleep(150 * time.Millisecond)

		res, err := page.Evaluate(`() => {
			const header = document.querySelector('.top-header');
			const selectors = [
				'.brand > .sidebar-toggle-btn',
				'.brand > h1',
				'.brand > .branch-badge',
				'.brand > .lines-summary-badge',
				'.header-controls .diff-controls-cluster > select',
				'.header-controls .diff-controls-cluster > input',
				'.header-controls .diff-controls-cluster > button',
				'.header-controls .header-utility-strip > button',
				'.header-controls .header-export-actions > button'
			];
			const items = [];
			for (const sel of selectors) {
				for (const el of header.querySelectorAll(sel)) {
					const st = window.getComputedStyle(el);
					if (st.display === 'none' || st.visibility === 'hidden') continue;
					const r = el.getBoundingClientRect();
					if (r.width === 0 && r.height === 0) continue;
					items.push({
						label: (el.textContent || el.value || sel).trim().replace(/\s+/g, ' ').slice(0, 30),
						left: r.left,
						top: r.top,
						right: r.right,
						bottom: r.bottom,
						width: r.width,
						height: r.height
					});
				}
			}
			const overlaps = [];
			for (let i = 0; i < items.length; i++) {
				for (let j = i + 1; j < items.length; j++) {
					const a = items[i];
					const b = items[j];
					const intersects = !(a.right <= b.left + 0.5 || b.right <= a.left + 0.5 || a.bottom <= b.top + 0.5 || b.bottom <= a.top + 0.5);
					if (intersects) {
						overlaps.push(a.label + ' <-> ' + b.label);
					}
				}
			}
			const headerRect = header.getBoundingClientRect();
			const cssHeaderH = parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--top-header-height')) || 0;
			const sidebar = document.querySelector('.file-explorer-sidebar');
			const sidebarPosition = sidebar ? getComputedStyle(sidebar).position : '';
			return {
				docScrollW: document.documentElement.scrollWidth,
				viewportW: window.innerWidth,
				headerHeight: headerRect.height,
				headerBottom: headerRect.bottom,
				cssHeaderH: cssHeaderH,
				sidebarPosition: sidebarPosition,
				outOfBounds: items.filter(it => it.left < -1 || it.right > window.innerWidth + 1 || it.bottom > headerRect.bottom + 1),
				overlaps: overlaps,
				tallItems: items.filter(it => it.height > 42)
			};
		}`)
		if err != nil {
			t.Fatalf("Viewport %dx%d evaluate failed: %v", vp.width, vp.height, err)
		}

		data := res.(map[string]interface{})
		docScrollW := toFloat64(data["docScrollW"])
		viewportW := toFloat64(data["viewportW"])
		headerHeight := toFloat64(data["headerHeight"])
		cssHeaderH := toFloat64(data["cssHeaderH"])
		sidebarPos, _ := data["sidebarPosition"].(string)
		t.Logf("%dx%d: headerHeight=%.1fpx cssHeaderH=%.1fpx sidebarPos=%s", vp.width, vp.height, headerHeight, cssHeaderH, sidebarPos)
		if vp.width >= 1280 && headerHeight > 52 {
			t.Errorf("%dx%d: expected compact single-row desktop header (height <= 52px), got %.1fpx", vp.width, vp.height, headerHeight)
		}
		if cssHeaderH < headerHeight-1.5 || cssHeaderH > headerHeight+1.5 {
			t.Errorf("%dx%d: --top-header-height (%.1fpx) out of sync with header height (%.1fpx)", vp.width, vp.height, cssHeaderH, headerHeight)
		}
		if vp.width < 768 && sidebarPos != "fixed" {
			t.Errorf("%dx%d: expected overlay fixed sidebar on narrow viewport, got position=%q", vp.width, vp.height, sidebarPos)
		}
		if docScrollW > viewportW+1 {
			t.Errorf("%dx%d: document overflows horizontally (scrollWidth=%v > innerWidth=%v)", vp.width, vp.height, docScrollW, viewportW)
		}
		if oob, ok := data["outOfBounds"].([]interface{}); ok && len(oob) > 0 {
			t.Errorf("%dx%d: header items out of bounds: %+v", vp.width, vp.height, oob)
		}
		if ov, ok := data["overlaps"].([]interface{}); ok && len(ov) > 0 {
			t.Errorf("%dx%d: header items overlap: %+v", vp.width, vp.height, ov)
		}
		if tall, ok := data["tallItems"].([]interface{}); ok && len(tall) > 0 {
			t.Errorf("%dx%d: header items unexpectedly wrapped multi-line inside control: %+v", vp.width, vp.height, tall)
		}
		for _, sel := range []string{"button:has-text('Save to .review.md')", "button:has-text('Copy for Agent')", ".sessions-btn", ".lsp-status-btn", ".all-comments-btn", ".agent-chat-btn", ".feedback-btn"} {
			vis, err := page.Locator(sel).IsVisible()
			if err != nil || !vis {
				t.Errorf("%dx%d: expected header control %q to remain visible (vis=%v, err=%v)", vp.width, vp.height, sel, vis, err)
			}
		}
	}
}

func TestLongLineWrapping(t *testing.T) {
	baseURL, cleanup := startServer(t, "-ref", "HEAD~4")
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}
	if err := page.Locator(".d2h-file-wrapper").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Diff files did not load: %v", err)
	}

	// Default wrap-lines should be active on body and prevent horizontal overflow in unified view
	unifiedStats, err := page.Evaluate(`() => {
		const hasClass = document.body.classList.contains('wrap-lines');
		const diffs = Array.from(document.querySelectorAll('.d2h-file-diff'));
		const overflowing = diffs.filter(d => d.scrollWidth > d.clientWidth + 1).length;
		const wrappedRows = Array.from(document.querySelectorAll('.d2h-diff-table tbody tr'))
			.filter(tr => tr.getBoundingClientRect().height > 28).length;
		return { hasClass, diffsCount: diffs.length, overflowing, wrappedRows };
	}`)
	if err != nil {
		t.Fatalf("Failed to evaluate unified wrapping: %v", err)
	}
	uMap := unifiedStats.(map[string]interface{})
	if uMap["hasClass"] != true {
		t.Errorf("Expected body.wrap-lines to be enabled by default")
	}
	if toFloat64(uMap["overflowing"]) > 0 {
		t.Errorf("Expected 0 horizontally overflowing unified file diffs when wrapped, got %v", uMap)
	}
	if toFloat64(uMap["wrappedRows"]) == 0 {
		t.Errorf("Expected at least one long line to wrap (> 28px tall) in unified view, got %v", uMap)
	}

	// Switch to Split (Side-by-Side) view and check wrapping + paired row vertical alignment
	viewSelect := page.Locator("select").Nth(1)
	if _, err := viewSelect.SelectOption(playwright.SelectOptionValues{Values: playwright.StringSlice("side-by-side")}); err != nil {
		t.Fatalf("Failed to switch to side-by-side: %v", err)
	}
	if err := page.Locator(".d2h-file-side-diff").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Split panes did not render: %v", err)
	}
	time.Sleep(250 * time.Millisecond)

	splitStats, err := page.Evaluate(`() => {
		const sides = Array.from(document.querySelectorAll('.d2h-file-side-diff'));
		const overflowing = sides.filter(s => s.scrollWidth > s.clientWidth + 1).length;
		let maxMisalignment = 0;
		for (const fileDiff of document.querySelectorAll('.d2h-files-diff')) {
			const panes = fileDiff.querySelectorAll('.d2h-file-side-diff');
			if (panes.length < 2) continue;
			const lRows = panes[0].querySelectorAll('tbody > tr');
			const rRows = panes[1].querySelectorAll('tbody > tr');
			const n = Math.min(lRows.length, rRows.length);
			for (let i = 0; i < n; i++) {
				const diff = Math.abs(lRows[i].getBoundingClientRect().top - rRows[i].getBoundingClientRect().top);
				if (diff > maxMisalignment) maxMisalignment = diff;
			}
		}
		return { sidesCount: sides.length, overflowing, maxMisalignment };
	}`)
	if err != nil {
		t.Fatalf("Failed to evaluate split wrapping: %v", err)
	}
	sMap := splitStats.(map[string]interface{})
	if toFloat64(sMap["overflowing"]) > 0 {
		t.Errorf("Expected 0 horizontally overflowing split panes when wrapped, got %v", sMap)
	}
	if toFloat64(sMap["maxMisalignment"]) > 1.5 {
		t.Errorf("Expected split left/right rows to stay vertically aligned (<= 1.5px), got %v", sMap["maxMisalignment"])
	}

	// Toggle wrap OFF and verify horizontal scrolling returns and persists across reload
	wrapBtn := page.Locator(".wrap-toggle-btn")
	if err := wrapBtn.Click(); err != nil {
		t.Fatalf("Failed to click wrap toggle: %v", err)
	}
	time.Sleep(250 * time.Millisecond)

	unwrappedStats, err := page.Evaluate(`() => {
		const hasClass = document.body.classList.contains('wrap-lines');
		const overflowing = Array.from(document.querySelectorAll('.d2h-file-side-diff')).filter(s => s.scrollWidth > s.clientWidth + 1).length;
		return { hasClass, overflowing };
	}`)
	if err != nil {
		t.Fatal(err)
	}
	uwMap := unwrappedStats.(map[string]interface{})
	if uwMap["hasClass"] != false || toFloat64(uwMap["overflowing"]) == 0 {
		t.Errorf("Expected horizontal overflow when wrapLines disabled, got %v", uwMap)
	}

	if _, err := page.Reload(); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".d2h-file-side-diff").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatal(err)
	}
	persistedWrap, err := page.Evaluate(`() => document.body.classList.contains('wrap-lines')`)
	if err != nil || persistedWrap != false {
		t.Errorf("Expected wrapLines=false to persist across reload, got %v (err=%v)", persistedWrap, err)
	}

	// Toggle wrap back ON and verify Codebase view also wraps long lines
	if err := page.Locator(".wrap-toggle-btn").Click(); err != nil {
		t.Fatal(err)
	}
	modeSelect := page.Locator(".mode-select")
	if _, err := modeSelect.SelectOption(playwright.SelectOptionValues{Values: playwright.StringSlice("codebase")}); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".codebase-linenumber").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatal(err)
	}
	codebaseOverflow, err := page.Evaluate(`() => {
		const d = document.querySelector('.d2h-file-diff');
		return d ? d.scrollWidth - d.clientWidth : -1;
	}`)
	if err != nil || toFloat64(codebaseOverflow) > 1 {
		t.Errorf("Expected codebase file diff to wrap without horizontal overflow, diff=%v err=%v", codebaseOverflow, err)
	}
}

func TestViewedClosesCurrentAndOpensNext(t *testing.T) {
	baseURL, cleanup := startServer(t, "-ref", "HEAD~4")
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}
	if err := page.Locator(".d2h-file-wrapper").Nth(1).WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expected at least 2 diff files: %v", err)
	}

	// Scroll partway down into the first file before clicking Viewed
	if _, err := page.Evaluate(`() => window.scrollTo(0, 500)`); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)

	firstCollapse := page.Locator(".d2h-file-wrapper").First().Locator(".d2h-file-collapse")
	if err := firstCollapse.Click(); err != nil {
		t.Fatalf("Failed to click Viewed on first file: %v", err)
	}
	time.Sleep(200 * time.Millisecond)

	diffState, err := page.Evaluate(`() => {
		const wrappers = Array.from(document.querySelectorAll('.d2h-file-wrapper'));
		const first = wrappers[0];
		const second = wrappers[1];
		const topHeader = document.querySelector('.top-header');
		const firstPath = first.getAttribute('data-file-path');
		const secondPath = second.getAttribute('data-file-path');
		const secondHeaderRect = second.querySelector('.d2h-file-header').getBoundingClientRect();
		const topHeaderBottom = topHeader.getBoundingClientRect().bottom;
		const app = window.Alpine && window.Alpine.$data ? window.Alpine.$data(document.querySelector('[x-data]')) : null;
		const firstTreeRow = document.querySelector('.tree-row.is-file[title="' + firstPath + '"]');
		return {
			firstPath,
			secondPath,
			firstIsViewed: first.classList.contains('is-viewed'),
			firstDiffHidden: first.querySelector('.d2h-file-diff')?.classList.contains('d2h-d-none') || false,
			secondIsViewed: second.classList.contains('is-viewed'),
			secondDiffHidden: second.querySelector('.d2h-file-diff')?.classList.contains('d2h-d-none') || false,
			secondHeaderTop: secondHeaderRect.top,
			topHeaderBottom: topHeaderBottom,
			activeFile: app ? app.activeFile : '',
			firstTreeViewed: firstTreeRow ? firstTreeRow.classList.contains('is-viewed') : false
		};
	}`)
	if err != nil {
		t.Fatalf("Failed to inspect state after Viewed click: %v", err)
	}
	d := diffState.(map[string]interface{})
	if d["firstIsViewed"] != true || d["firstDiffHidden"] != true {
		t.Errorf("Expected first file to be collapsed/viewed, got %+v", d)
	}
	if d["secondIsViewed"] != false || d["secondDiffHidden"] != false {
		t.Errorf("Expected second file to be open, got %+v", d)
	}
	secondTop := toFloat64(d["secondHeaderTop"])
	topBottom := toFloat64(d["topHeaderBottom"])
	if secondTop < topBottom-2 || secondTop > topBottom+30 {
		t.Errorf("Expected second file header top (%v) right below top-header bottom (%v)", secondTop, topBottom)
	}
	if d["activeFile"] != d["secondPath"] {
		t.Errorf("Expected activeFile to be %v, got %v", d["secondPath"], d["activeFile"])
	}
	if d["firstTreeViewed"] != true {
		t.Errorf("Expected first file sidebar row to have .is-viewed")
	}

	progressText, err := page.Locator(".viewed-progress-text").TextContent()
	if err != nil || !strings.HasPrefix(strings.TrimSpace(progressText), "1/") {
		t.Errorf("Expected viewed progress text '1/...', got %q (err=%v)", progressText, err)
	}

	// Uncheck Viewed on first file -> opens first file again
	if err := firstCollapse.Click(); err != nil {
		t.Fatalf("Failed to uncheck Viewed on first file: %v", err)
	}
	time.Sleep(150 * time.Millisecond)
	reopened, err := page.Evaluate(`() => {
		const first = document.querySelectorAll('.d2h-file-wrapper')[0];
		return !first.classList.contains('is-viewed') && !first.querySelector('.d2h-file-diff')?.classList.contains('d2h-d-none');
	}`)
	if err != nil || reopened != true {
		t.Errorf("Expected first file to reopen when unmarking Viewed, got %v (err=%v)", reopened, err)
	}

	// Codebase mode: clicking Viewed marks current viewed and directly opens next file
	if _, err := page.Locator(".mode-select").SelectOption(playwright.SelectOptionValues{Values: playwright.StringSlice("codebase")}); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".codebase-linenumber").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatal(err)
	}

	codebaseBefore, err := page.Evaluate(`() => {
		const app = window.Alpine.$data(document.querySelector('[x-data]'));
		const paths = app.visibleFilePaths;
		const idx = paths.indexOf(app.activeFile);
		return { current: app.activeFile, next: idx >= 0 ? (paths[idx + 1] || '') : '' };
	}`)
	if err != nil {
		t.Fatal(err)
	}
	cbMap := codebaseBefore.(map[string]interface{})
	if cbMap["current"] == "" || cbMap["next"] == "" {
		t.Fatalf("Expected at least 2 codebase files, got %+v", cbMap)
	}

	if err := page.Locator(".d2h-file-wrapper .d2h-file-collapse").Click(); err != nil {
		t.Fatalf("Failed to click Viewed in codebase mode: %v", err)
	}
	if err := page.Locator(`.d2h-file-name`).WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)

	codebaseAfter, err := page.Evaluate(`(prevFile) => {
		const app = window.Alpine.$data(document.querySelector('[x-data]'));
		return {
			renderedFile: document.querySelector('.d2h-file-name')?.textContent?.trim() || '',
			activeFile: app.activeFile,
			firstViewed: app.isFileViewed(prevFile)
		};
	}`, cbMap["current"])
	if err != nil {
		t.Fatal(err)
	}
	cbAfter := codebaseAfter.(map[string]interface{})
	if cbAfter["renderedFile"] != cbMap["next"] || cbAfter["activeFile"] != cbMap["next"] {
		t.Errorf("Expected codebase mode to advance to %v, got %+v", cbMap["next"], cbAfter)
	}
	if cbAfter["firstViewed"] != true {
		t.Errorf("Expected first codebase file to be marked viewed, got %+v", cbAfter)
	}
}

func TestFileFilterRegexSelectAndHide(t *testing.T) {
	baseURL, cleanup := startServer(t, "-ref", "HEAD~4")
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}
	if err := page.Locator(".tree-row.is-file").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatal(err)
	}

	totalFiles, err := page.Locator(".tree-row.is-file").Count()
	if err != nil || totalFiles < 3 {
		t.Fatalf("Expected multiple changed files, got %d (err=%v)", totalFiles, err)
	}

	// Enable regex mode with Select active and filter for *_test.go
	if err := page.Locator(".filter-regex-btn").Click(); err != nil {
		t.Fatal(err)
	}
	filterInput := page.Locator(".sidebar-filter-input")
	if err := filterInput.Fill(`_test\.go$`); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)

	selectRes, err := page.Evaluate(`() => {
		const treePaths = Array.from(document.querySelectorAll('.tree-row.is-file')).map(el => el.getAttribute('title'));
		const visibleDiffs = Array.from(document.querySelectorAll('#diff-viewer .d2h-file-wrapper:not(.filter-hidden)'))
			.map(el => el.getAttribute('data-file-path'));
		return { treePaths, visibleDiffs };
	}`)
	if err != nil {
		t.Fatal(err)
	}
	sMap := selectRes.(map[string]interface{})
	treePaths := sMap["treePaths"].([]interface{})
	visibleDiffs := sMap["visibleDiffs"].([]interface{})
	if len(treePaths) == 0 || len(visibleDiffs) != len(treePaths) {
		t.Fatalf("Expected matching *_test.go files in both tree and diff view, got tree=%v diffs=%v", treePaths, visibleDiffs)
	}
	for _, p := range treePaths {
		if !strings.HasSuffix(p.(string), "_test.go") {
			t.Errorf("Expected only *_test.go in Select mode, got %v", p)
		}
	}

	// Switch to Hide mode -> excludes *_test.go from both tree and diff view
	if err := page.Locator(".filter-exclude-btn").Click(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)

	hideRes, err := page.Evaluate(`() => {
		const treePaths = Array.from(document.querySelectorAll('.tree-row.is-file')).map(el => el.getAttribute('title'));
		const visibleDiffs = Array.from(document.querySelectorAll('#diff-viewer .d2h-file-wrapper:not(.filter-hidden)'))
			.map(el => el.getAttribute('data-file-path'));
		return { treePaths, visibleDiffs };
	}`)
	if err != nil {
		t.Fatal(err)
	}
	hMap := hideRes.(map[string]interface{})
	hTree := hMap["treePaths"].([]interface{})
	hDiffs := hMap["visibleDiffs"].([]interface{})
	if len(hTree) == 0 || len(hDiffs) != len(hTree) {
		t.Fatalf("Expected non-test files visible in Hide mode, got tree=%v diffs=%v", hTree, hDiffs)
	}
	if len(hTree)+len(treePaths) != totalFiles {
		t.Errorf("Expected Hide (%d) + Select (%d) == total (%d)", len(hTree), len(treePaths), totalFiles)
	}
	for _, p := range hTree {
		if strings.HasSuffix(p.(string), "_test.go") {
			t.Errorf("Expected *_test.go to be excluded in Hide mode, got %v", p)
		}
	}

	// Invalid regex displays inline error message without crashing
	if err := filterInput.Fill(`[unclosed`); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".filter-error-msg").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expected filter error message for invalid regex: %v", err)
	}

	// Clear filter restores all files
	if err := page.Locator(".filter-clear-btn").Click(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	restoredCount, _ := page.Locator(".tree-row.is-file").Count()
	if restoredCount != totalFiles {
		t.Errorf("Expected all %d files restored after clear, got %d", totalFiles, restoredCount)
	}
}

func TestAllCommentsModalFlow(t *testing.T) {
	baseURL, cleanup := startServer(t, "-ref", "HEAD~4")
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}
	if err := page.Locator(".d2h-file-wrapper").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatal(err)
	}

	// 1. Add general note
	if err := page.Locator(".add-general-note-btn").Click(); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".general-comment-textarea").Fill("Modal test general note"); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".save-general-note-btn").Click(); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".general-comment-card").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatal(err)
	}

	// 2. Add file-level comment on first file
	if err := page.Locator(".file-comment-btn").First().Click(); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".inline-file-composer .comment-textarea").Fill("Modal test file note"); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".inline-file-composer .btn-save").Click(); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".rendered-file-comment-card").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatal(err)
	}

	// 3. Add inline comment
	if err := getFirstClickableLine(page).Click(); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".inline-comment-row .comment-textarea").Fill("Modal test inline note"); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".inline-comment-row .btn-save").Click(); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".rendered-comment-row").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatal(err)
	}

	// Open All Comments modal
	if err := page.Locator(".all-comments-btn").Click(); err != nil {
		t.Fatal(err)
	}
	modal := page.Locator(".comments-modal")
	if err := modal.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Comments modal did not open: %v", err)
	}

	if count, err := modal.Locator(".modal-comment-card").Count(); err != nil || count != 3 {
		t.Fatalf("Expected 3 comment cards in modal, got %d (err=%v)", count, err)
	}
	if err := modal.Locator(".modal-snippet-preview").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expected code snippet preview in modal: %v", err)
	}

	// Verify category tabs
	if err := modal.Locator(".modal-tab-btn:has-text('General')").Click(); err != nil {
		t.Fatal(err)
	}
	if count, _ := modal.Locator(".modal-comment-card").Count(); count != 1 {
		t.Errorf("Expected 1 General comment, got %d", count)
	}
	if err := modal.Locator(".modal-tab-btn:has-text('File')").Click(); err != nil {
		t.Fatal(err)
	}
	if count, _ := modal.Locator(".modal-comment-card").Count(); count != 1 {
		t.Errorf("Expected 1 File comment, got %d", count)
	}
	if err := modal.Locator(".modal-tab-btn:has-text('Inline')").Click(); err != nil {
		t.Fatal(err)
	}
	if count, _ := modal.Locator(".modal-comment-card").Count(); count != 1 {
		t.Errorf("Expected 1 Inline comment, got %d", count)
	}
	if err := modal.Locator(".modal-tab-btn:has-text('All')").Click(); err != nil {
		t.Fatal(err)
	}
	if count, _ := modal.Locator(".modal-comment-card").Count(); count != 3 {
		t.Errorf("Expected 3 All comments, got %d", count)
	}

	// Edit inline comment inside modal and verify sync with main diff view
	inlineCard := modal.Locator(".modal-comment-card:has-text('Modal test inline note')")
	if err := inlineCard.Locator(".modal-edit-btn").Click(); err != nil {
		t.Fatal(err)
	}
	if err := modal.Locator(".modal-edit-textarea").Fill("Edited inline note from modal"); err != nil {
		t.Fatal(err)
	}
	if err := modal.Locator(".modal-save-edit-btn").Click(); err != nil {
		t.Fatal(err)
	}
	if err := modal.Locator(".modal-comment-card:has-text('Edited inline note from modal')").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Edited comment did not update inside modal: %v", err)
	}
	if err := page.Locator(".rendered-comment-row:has-text('Edited inline note from modal')").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Edited comment did not update in diff view: %v", err)
	}

	// Preview prompt inside modal
	if err := modal.Locator(".modal-preview-btn").Click(); err != nil {
		t.Fatal(err)
	}
	previewBox := modal.Locator(".prompt-preview-box")
	if err := previewBox.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Prompt preview box not visible: %v", err)
	}
	previewText, _ := previewBox.TextContent()
	if !strings.Contains(previewText, "Edited inline note from modal") {
		t.Errorf("Prompt preview missing edited comment:\n%s", previewText)
	}
	if err := modal.Locator(".modal-preview-btn").Click(); err != nil {
		t.Fatal(err)
	}

	// Jump to inline comment closes modal and keeps inline comment visible
	editedCard := modal.Locator(".modal-comment-card:has-text('Edited inline note from modal')")
	if err := editedCard.Locator(".modal-jump-btn").Click(); err != nil {
		t.Fatal(err)
	}
	if err := modal.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}); err != nil {
		t.Fatalf("Comments modal did not close after Jump: %v", err)
	}
	if err := page.Locator(".rendered-comment-row:has-text('Edited inline note from modal')").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Target inline comment row not visible after Jump: %v", err)
	}

	// Re-open modal, delete one comment, then Clear All with confirmation
	if err := page.Locator(".all-comments-btn").Click(); err != nil {
		t.Fatal(err)
	}
	if err := modal.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatal(err)
	}
	if err := modal.Locator(".modal-delete-btn").First().Click(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if count, _ := modal.Locator(".modal-comment-card").Count(); count != 2 {
		t.Fatalf("Expected 2 comments after deleting one, got %d", count)
	}

	if err := modal.Locator(".modal-clear-btn").Click(); err != nil {
		t.Fatal(err)
	}
	if err := modal.Locator(".modal-confirm-clear-btn").Click(); err != nil {
		t.Fatal(err)
	}
	if err := modal.Locator(".modal-empty-state").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expected modal empty state after Clear All: %v", err)
	}
	if pillText, _ := page.Locator(".all-comments-btn .comments-count-pill").TextContent(); strings.TrimSpace(pillText) != "0" {
		t.Errorf("Expected comments count pill '0', got %q", pillText)
	}
}

func TestInvalidRefErrorState(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}
	if err := page.Locator(".d2h-file-wrapper").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatal(err)
	}

	refInput := page.Locator("input.ref-input")
	if err := refInput.Fill("nonexistent_ref_xyz"); err != nil {
		t.Fatal(err)
	}
	if err := refInput.Press("Enter"); err != nil {
		t.Fatal(err)
	}

	errState := page.Locator(".error-state")
	if err := errState.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expected .error-state for invalid ref: %v", err)
	}
	errText, _ := errState.TextContent()
	if !strings.Contains(errText, "Failed to load git diff") || strings.Contains(errText, "No changes detected") {
		t.Errorf("Unexpected error state text: %q", errText)
	}

	if err := page.Locator(".clear-ref-error-btn").Click(); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".d2h-file-wrapper").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expected diff files to reload after Clear ref: %v", err)
	}
}

func TestKeyboardShortcutsAndCopyPath(t *testing.T) {
	baseURL, cleanup := startServer(t, "-ref", "HEAD~4")
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}
	if err := page.Locator(".d2h-file-wrapper").Nth(1).WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatal(err)
	}

	// '/' focuses filter input and 'Escape' blurs it
	if err := page.Keyboard().Press("/"); err != nil {
		t.Fatal(err)
	}
	focused, err := page.Evaluate(`() => document.activeElement?.classList.contains('sidebar-filter-input') || false`)
	if err != nil || focused != true {
		t.Fatalf("Expected '/' to focus sidebar-filter-input, got %v (err=%v)", focused, err)
	}
	if err := page.Keyboard().Press("Escape"); err != nil {
		t.Fatal(err)
	}
	afterEscTag, _ := page.Evaluate(`() => document.activeElement?.tagName + ':' + document.activeElement?.className`)
	if afterEscTag != "BODY:" && strings.HasPrefix(fmt.Sprint(afterEscTag), "INPUT:") {
		t.Fatalf("Expected Escape to blur sidebar-filter-input, activeElement is %v", afterEscTag)
	}

	// 'w' toggles wrap-lines
	beforeWrap, _ := page.Evaluate(`() => document.body.classList.contains('wrap-lines')`)
	if err := page.Keyboard().Press("w"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	afterWrap, _ := page.Evaluate(`() => document.body.classList.contains('wrap-lines')`)
	if beforeWrap == afterWrap {
		t.Errorf("Expected 'w' shortcut to toggle wrap-lines, remained %v", afterWrap)
	}
	_ = page.Keyboard().Press("w")

	// 'c' opens and closes All Comments modal
	if err := page.Keyboard().Press("c"); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".comments-modal").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expected 'c' to open comments modal: %v", err)
	}
	if err := page.Keyboard().Press("c"); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".comments-modal").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}); err != nil {
		t.Fatalf("Expected 'c' to close comments modal: %v", err)
	}

	// '?' opens and Escape closes keyboard shortcuts modal
	if err := page.Keyboard().Press("?"); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".shortcuts-modal").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expected '?' to open shortcuts modal: %v", err)
	}
	if err := page.Keyboard().Press("Escape"); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".shortcuts-modal").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}); err != nil {
		t.Fatalf("Expected 'Escape' to close shortcuts modal: %v", err)
	}

	// 'j' and 'k' navigate files
	initialFile, _ := page.Evaluate(`() => window.Alpine.$data(document.querySelector('[x-data]')).activeFile`)
	if err := page.Keyboard().Press("j"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	nextFile, _ := page.Evaluate(`() => window.Alpine.$data(document.querySelector('[x-data]')).activeFile`)
	if nextFile == initialFile || nextFile == "" {
		t.Errorf("Expected 'j' to move to next file from %v, got %v", initialFile, nextFile)
	}
	if err := page.Keyboard().Press("k"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	prevFile, _ := page.Evaluate(`() => window.Alpine.$data(document.querySelector('[x-data]')).activeFile`)
	if prevFile != initialFile {
		t.Errorf("Expected 'k' to return to %v, got %v", initialFile, prevFile)
	}

	// Copy file path button copies path and shows toast
	if err := page.Locator(".copy-path-btn").First().Click(); err != nil {
		t.Fatal(err)
	}
	if err := page.Locator(".toast:has-text('Copied path:')").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expected copy path toast: %v", err)
	}
}

func TestCodebasePrevNextAndScrollReset(t *testing.T) {
	baseURL, cleanup := startServer(t, "-codebase")
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}
	if err := page.Locator(".codebase-next-btn").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatal(err)
	}

	firstFile, _ := page.TextContent(".d2h-file-name")
	if _, err := page.Evaluate(`() => window.scrollTo(0, 600)`); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)

	if err := page.Locator(".codebase-next-btn").Click(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(250 * time.Millisecond)

	secondFile, _ := page.TextContent(".d2h-file-name")
	if secondFile == firstFile || strings.TrimSpace(secondFile) == "" {
		t.Errorf("Expected Next button to load a different file from %q, got %q", firstFile, secondFile)
	}
	scrollY, err := page.Evaluate(`() => window.scrollY`)
	if err != nil || toFloat64(scrollY) != 0 {
		t.Errorf("Expected window.scrollY to reset to 0 after opening next file, got %v (err=%v)", scrollY, err)
	}

	if err := page.Locator(".codebase-prev-btn").Click(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(250 * time.Millisecond)

	backFile, _ := page.TextContent(".d2h-file-name")
	if backFile != firstFile {
		t.Errorf("Expected Prev button to return to %q, got %q", firstFile, backFile)
	}
}

func TestStackedGitHubExpandButtons(t *testing.T) {
	baseURL, cleanup := startServer(t, "-ref", "HEAD~4")
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}
	stacked := page.Locator(".hunk-expand-actions.is-stacked").First()
	if err := stacked.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expected stacked hunk expand controls in unified view: %v", err)
	}

	assertStackedGeometry := func(viewLabel string) {
		t.Helper()
		res, err := page.Evaluate(`() => {
			const group = document.querySelector('.hunk-expand-actions.is-stacked');
			if (!group) return { error: 'no stacked group' };
			const btns = Array.from(group.querySelectorAll('.hunk-expand-btn'));
			if (btns.length !== 2) return { error: 'expected 2 buttons, got ' + btns.length };
			const downBtn = group.querySelector('.expand-down');
			const upBtn = group.querySelector('.expand-up');
			if (!downBtn || !upBtn) return { error: 'missing expand-down or expand-up button' };
			const dr = downBtn.getBoundingClientRect();
			const ur = upBtn.getBoundingClientRect();
			return {
				firstIsDown: btns[0] === downBtn,
				secondIsUp: btns[1] === upBtn,
				downBottom: dr.bottom,
				upTop: ur.top,
				downLeft: dr.left,
				upLeft: ur.left,
				downWidth: dr.width,
				upWidth: ur.width
			};
		}`)
		if err != nil {
			t.Fatalf("%s: evaluate stacked geometry failed: %v", viewLabel, err)
		}
		m := res.(map[string]interface{})
		if errMsg, hasErr := m["error"]; hasErr {
			t.Fatalf("%s: %v", viewLabel, errMsg)
		}
		if m["firstIsDown"] != true || m["secondIsUp"] != true {
			t.Errorf("%s: expected expand-down stacked on top of expand-up: %+v", viewLabel, m)
		}
		if toFloat64(m["downBottom"]) > toFloat64(m["upTop"])+1 {
			t.Errorf("%s: expected expand-down bottom (%v) <= expand-up top (%v)", viewLabel, m["downBottom"], m["upTop"])
		}
		if diff := toFloat64(m["downLeft"]) - toFloat64(m["upLeft"]); diff < -1 || diff > 1 {
			t.Errorf("%s: expected aligned left edges (%v vs %v)", viewLabel, m["downLeft"], m["upLeft"])
		}
		if diff := toFloat64(m["downWidth"]) - toFloat64(m["upWidth"]); diff < -1 || diff > 1 {
			t.Errorf("%s: expected equal button widths (%v vs %v)", viewLabel, m["downWidth"], m["upWidth"])
		}
	}

	assertStackedGeometry("unified")

	// Expand down then up in unified view
	beforeCount, _ := page.Locator("tr.d2h-cntx-expanded").Count()
	if err := stacked.Locator(".expand-down").Click(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(250 * time.Millisecond)
	afterDownCount, _ := page.Locator("tr.d2h-cntx-expanded").Count()
	if afterDownCount <= beforeCount {
		t.Errorf("Expected expand-down to insert context rows (before=%d, after=%d)", beforeCount, afterDownCount)
	}
	if err := stacked.Locator(".expand-up").Click(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(250 * time.Millisecond)
	afterUpCount, _ := page.Locator("tr.d2h-cntx-expanded").Count()
	if afterUpCount <= afterDownCount {
		t.Errorf("Expected expand-up to insert context rows (afterDown=%d, afterUp=%d)", afterDownCount, afterUpCount)
	}

	// Switch to Split view and verify stacked buttons + row alignment with wrap ON and wrap OFF
	viewSelect := page.Locator("select").Nth(1)
	if _, err := viewSelect.SelectOption(playwright.SelectOptionValues{Values: playwright.StringSlice("side-by-side")}); err != nil {
		t.Fatal(err)
	}
	if err := stacked.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expected stacked hunk expand controls in split view: %v", err)
	}
	time.Sleep(200 * time.Millisecond)

	assertStackedGeometry("split-wrapped")

	checkSplitStackedAlignment := func(label string) {
		t.Helper()
		res, err := page.Evaluate(`() => {
			for (const fileDiff of document.querySelectorAll('.d2h-files-diff')) {
				const panes = fileDiff.querySelectorAll('.d2h-file-side-diff');
				if (panes.length < 2) continue;
				const lRows = panes[0].querySelectorAll('tbody > tr');
				const rRows = panes[1].querySelectorAll('tbody > tr');
				for (let i = 0; i < Math.min(lRows.length, rRows.length); i++) {
					if (rRows[i].classList.contains('has-stacked-expanders')) {
						return {
							leftH: lRows[i].getBoundingClientRect().height,
							rightH: rRows[i].getBoundingClientRect().height
						};
					}
				}
			}
			return { error: 'no stacked row in split view' };
		}`)
		if err != nil {
			t.Fatalf("%s: split alignment check failed: %v", label, err)
		}
		m := res.(map[string]interface{})
		if errMsg, hasErr := m["error"]; hasErr {
			t.Fatalf("%s: %v", label, errMsg)
		}
		diff := toFloat64(m["leftH"]) - toFloat64(m["rightH"])
		if diff < -1.5 || diff > 1.5 {
			t.Errorf("%s: expected left and right stacked hunk rows to match height, got left=%v right=%v", label, m["leftH"], m["rightH"])
		}
	}

	checkSplitStackedAlignment("split-wrapped")

	// Toggle wrap OFF and confirm stacked split row alignment still holds
	if err := page.Locator(".wrap-toggle-btn").Click(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	checkSplitStackedAlignment("split-unwrapped")

	// Click stacked expand-down and expand-up in split view
	splitBefore, _ := page.Locator("tr.d2h-cntx-expanded").Count()
	if err := stacked.Locator(".expand-down").Click(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(250 * time.Millisecond)
	splitAfterDown, _ := page.Locator("tr.d2h-cntx-expanded").Count()
	if splitAfterDown <= splitBefore {
		t.Errorf("Expected split expand-down to insert context rows (before=%d, after=%d)", splitBefore, splitAfterDown)
	}
	if err := stacked.Locator(".expand-up").Click(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(250 * time.Millisecond)
	splitAfterUp, _ := page.Locator("tr.d2h-cntx-expanded").Count()
	if splitAfterUp <= splitAfterDown {
		t.Errorf("Expected split expand-up to insert context rows (afterDown=%d, afterUp=%d)", splitAfterDown, splitAfterUp)
	}
}

func TestAgentHarnessChatE2E(t *testing.T) {
	var receivedPrompt string
	var receivedAuth string

	mockAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		receivedAuth = r.Header.Get("Authorization")
		var payload struct {
			Model    string `json:"model"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if len(payload.Messages) > 0 {
			receivedPrompt = payload.Messages[len(payload.Messages)-1].Content
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"choices": []map[string]interface{}{
				{
					"message": map[string]string{
						"role":    "assistant",
						"content": "Looks good! Try this:\n```go\nreturn nil\n```",
					},
				},
			},
		})
	}))
	defer mockAPI.Close()

	baseURL, cleanup := startServer(t)
	defer cleanup()

	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("Could not create page: %v", err)
	}
	defer page.Close()

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Could not goto %s: %v", baseURL, err)
	}
	if err := page.Locator(".d2h-file-wrapper").First().WaitFor(playwright.LocatorWaitForOptions{
		State: playwright.WaitForSelectorStateVisible,
	}); err != nil {
		t.Fatalf("Diff did not render: %v", err)
	}

	// Add a general review comment via API so we can test includeComments
	commentReq, _ := http.NewRequest(http.MethodPost, baseURL+"/api/comments", strings.NewReader(`{"text":"Check error handling in README"}`))
	commentReq.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(commentReq)
	if err != nil {
		t.Fatalf("Failed to seed comment: %v", err)
	}
	resp.Body.Close()

	if _, err := page.Reload(); err != nil {
		t.Fatalf("Reload failed: %v", err)
	}
	if err := page.Locator(".d2h-file-wrapper").First().WaitFor(playwright.LocatorWaitForOptions{
		State: playwright.WaitForSelectorStateVisible,
	}); err != nil {
		t.Fatalf("Diff did not render after reload: %v", err)
	}

	// Open Agent Chat modal
	if err := page.Locator(".agent-chat-btn").Click(); err != nil {
		t.Fatalf("Failed to click Agent button: %v", err)
	}
	modal := page.Locator(".agent-modal")
	if err := modal.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Agent modal did not open: %v", err)
	}

	// Open Settings and configure OpenAI-compatible mock server
	if err := modal.Locator(".agent-settings-toggle-btn").Click(); err != nil {
		t.Fatalf("Failed to open agent settings: %v", err)
	}
	if _, err := modal.Locator(".agent-provider-select").SelectOption(playwright.SelectOptionValues{
		Values: playwright.StringSlice("openai"),
	}); err != nil {
		t.Fatalf("Failed to select openai provider: %v", err)
	}
	if err := modal.Locator(".agent-model-input").Fill("gpt-4o-mock"); err != nil {
		t.Fatalf("Failed to fill model: %v", err)
	}
	if err := modal.Locator(".agent-baseurl-input").Fill(mockAPI.URL); err != nil {
		t.Fatalf("Failed to fill base URL: %v", err)
	}
	if err := modal.Locator(".agent-apikey-input").Fill("sk-e2e-secret"); err != nil {
		t.Fatalf("Failed to fill API key: %v", err)
	}
	if err := modal.Locator(".agent-save-settings-btn").Click(); err != nil {
		t.Fatalf("Failed to save settings: %v", err)
	}
	if err := modal.Locator(".agent-settings-panel").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}); err != nil {
		t.Fatalf("Agent settings panel did not collapse after saving: %v", err)
	}

	// Verify provider summary updated and settings collapsed
	if err := modal.Locator(".agent-provider-pill:has-text('gpt-4o-mock')").WaitFor(playwright.LocatorWaitForOptions{
		State:   playwright.WaitForSelectorStateVisible,
		Timeout: playwright.Float(5000),
	}); err != nil {
		summaryText, _ := modal.Locator(".agent-provider-pill").TextContent()
		t.Fatalf("Expected provider pill to contain gpt-4o-mock, got %q (err=%v)", summaryText, err)
	}

	// Send a message with includeComments enabled
	if err := modal.Locator(".agent-message-input").Fill("Summarize the fix"); err != nil {
		t.Fatalf("Failed to fill message input: %v", err)
	}
	if err := modal.Locator(".agent-send-btn").Click(); err != nil {
		t.Fatalf("Failed to click Send: %v", err)
	}

	// Wait for assistant reply and verify code block rendered
	assistantMsg := modal.Locator(".agent-message-assistant").First()
	if err := assistantMsg.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Assistant message did not appear: %v", err)
	}
	replyText, err := assistantMsg.Locator(".agent-message-body").TextContent()
	if err != nil {
		t.Fatalf("Failed to read assistant reply: %v", err)
	}
	if !strings.Contains(replyText, "Looks good!") || !strings.Contains(replyText, "return nil") {
		t.Errorf("Unexpected assistant reply text: %q", replyText)
	}
	codeBlocks, err := assistantMsg.Locator(".agent-code-block").Count()
	if err != nil || codeBlocks != 1 {
		t.Errorf("Expected 1 rendered code block in assistant message, got %d (err=%v)", codeBlocks, err)
	}

	if receivedAuth != "Bearer sk-e2e-secret" {
		t.Errorf("Expected mock API to receive Bearer sk-e2e-secret, got %q", receivedAuth)
	}
	if !strings.Contains(receivedPrompt, "Check error handling in README") || !strings.Contains(receivedPrompt, "Summarize the fix") {
		t.Errorf("Expected mock API prompt to contain review comment and user message, got %q", receivedPrompt)
	}

	// Clear chat and verify empty state
	if err := modal.Locator(".agent-clear-btn").Click(); err != nil {
		t.Fatalf("Failed to click Clear Chat: %v", err)
	}
	if err := modal.Locator(".modal-empty-state").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expected empty state after clearing chat: %v", err)
	}

	// Close modal and confirm select count is back to normal (3 header selects)
	if err := modal.Locator(".modal-close-btn").Click(); err != nil {
		t.Fatalf("Failed to close modal: %v", err)
	}
	if err := modal.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}); err != nil {
		t.Fatalf("Agent modal did not close: %v", err)
	}
	selectCount, err := page.Locator("select").Count()
	if err != nil || selectCount != 3 {
		t.Errorf("Expected 3 select elements when modal closed, got %d (err=%v)", selectCount, err)
	}
}

func TestSessionsPersistenceAndManagement(t *testing.T) {
	baseURL1, cleanup1 := startServer(t)
	resetServerState(t, baseURL1)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL1); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}
	if err := page.Locator(".d2h-file-wrapper").First().WaitFor(); err != nil {
		t.Fatalf("Diff did not load: %v", err)
	}

	// Add an inline comment and mark the first file as Viewed
	if err := getFirstClickableLine(page).Click(); err != nil {
		t.Fatalf("Failed to click line number: %v", err)
	}
	if err := page.Locator("#diff-viewer textarea.comment-textarea").Fill("Session persistence comment"); err != nil {
		t.Fatalf("Failed to fill comment: %v", err)
	}
	if err := page.Locator(".comment-actions button:has-text('Add Comment')").Click(); err != nil {
		t.Fatalf("Failed to submit comment: %v", err)
	}
	if err := page.Locator(".existing-comment-card").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Comment card did not appear: %v", err)
	}

	firstCollapse := page.Locator(".d2h-file-wrapper").First().Locator(".d2h-file-collapse")
	if err := firstCollapse.Click(); err != nil {
		t.Fatalf("Failed to mark first file as viewed: %v", err)
	}
	time.Sleep(250 * time.Millisecond)

	// Simulate full server restart (stop server 1, start server 2 with same REVIEW_CONFIG_DIR)
	cleanup1()
	baseURL2, cleanup2 := startServer(t)
	defer cleanup2()

	if _, err := page.Goto(baseURL2); err != nil {
		t.Fatalf("Failed to navigate to restarted server: %v", err)
	}
	if err := page.Locator(".d2h-file-wrapper").First().WaitFor(); err != nil {
		t.Fatalf("Diff did not load after restart: %v", err)
	}

	// Verify viewed state persisted across server restart (first file is collapsed)
	firstWrapperClass, _ := page.Locator(".d2h-file-wrapper").First().GetAttribute("class")
	if !strings.Contains(firstWrapperClass, "is-viewed") {
		t.Errorf("Expected first file wrapper to remain viewed after restart, got class %q", firstWrapperClass)
	}

	// Verify comment persisted across server restart (badge shows 1 and comment card is attached in collapsed file)
	if err := page.Locator(".badge").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Comment badge not visible after restart: %v", err)
	}
	badgeText, _ := page.Locator(".badge").TextContent()
	if strings.TrimSpace(badgeText) != "1" {
		t.Errorf("Expected persisted comment badge '1', got %q", badgeText)
	}
	cardText, _ := page.Locator(".existing-comment-card").TextContent()
	if !strings.Contains(cardText, "Session persistence comment") {
		t.Errorf("Expected persisted comment text, got %q", cardText)
	}

	// Open Sessions modal
	if err := page.Locator(".sessions-btn").Click(); err != nil {
		t.Fatalf("Failed to open Sessions modal: %v", err)
	}
	if err := page.Locator(".sessions-modal").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Sessions modal did not open: %v", err)
	}

	// Create a new named session
	if err := page.Locator(".session-name-input").Fill("Refactor Pass"); err != nil {
		t.Fatalf("Failed to fill new session name: %v", err)
	}
	if err := page.Locator(".create-session-btn").Click(); err != nil {
		t.Fatalf("Failed to click New Session: %v", err)
	}
	time.Sleep(250 * time.Millisecond)

	// Verify 2 sessions listed under Current Project and new session is Active
	currentCards := page.Locator(".current-project-sessions .session-card")
	if count, err := currentCards.Count(); err != nil || count != 2 {
		t.Fatalf("Expected 2 current project sessions, got %d (err=%v)", count, err)
	}
	activeText, _ := page.Locator(".current-project-sessions .session-card.is-active .session-name").TextContent()
	if strings.TrimSpace(activeText) != "Refactor Pass" {
		t.Errorf("Expected active session 'Refactor Pass', got %q", activeText)
	}

	// Close modal and verify comments & viewed state are fresh (0)
	if err := page.Locator(".sessions-modal .modal-close-btn").Click(); err != nil {
		t.Fatalf("Failed to close Sessions modal: %v", err)
	}
	if count, _ := page.Locator(".existing-comment-card").Count(); count != 0 {
		t.Errorf("Expected 0 comments in new session, got %d", count)
	}
	firstWrapperClass, _ = page.Locator(".d2h-file-wrapper").First().GetAttribute("class")
	if strings.Contains(firstWrapperClass, "is-viewed") {
		t.Errorf("Expected first file to be unviewed in new session, got class %q", firstWrapperClass)
	}

	// Add a comment in "Refactor Pass"
	if err := getFirstClickableLine(page).Click(); err != nil {
		t.Fatalf("Failed to click line in new session: %v", err)
	}
	if err := page.Locator("#diff-viewer textarea.comment-textarea").Fill("Refactor pass note"); err != nil {
		t.Fatalf("Failed to fill second session comment: %v", err)
	}
	if err := page.Locator(".comment-actions button:has-text('Add Comment')").Click(); err != nil {
		t.Fatalf("Failed to submit second session comment: %v", err)
	}
	if err := page.Locator(".existing-comment-card").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Second session comment card did not appear: %v", err)
	}

	// Re-open Sessions modal and switch back to Default session
	if err := page.Locator(".sessions-btn").Click(); err != nil {
		t.Fatalf("Failed to re-open Sessions modal: %v", err)
	}
	defaultCard := page.Locator(".current-project-sessions .session-card", playwright.PageLocatorOptions{HasText: "Default"})
	if err := defaultCard.Locator(".session-switch-btn").Click(); err != nil {
		t.Fatalf("Failed to switch back to Default session: %v", err)
	}
	time.Sleep(250 * time.Millisecond)

	// Delete "Refactor Pass" session
	refactorCard := page.Locator(".current-project-sessions .session-card", playwright.PageLocatorOptions{HasText: "Refactor Pass"})
	if err := refactorCard.Locator(".session-delete-btn").Click(); err != nil {
		t.Fatalf("Failed to delete Refactor Pass session: %v", err)
	}
	time.Sleep(250 * time.Millisecond)

	if count, err := currentCards.Count(); err != nil || count != 1 {
		t.Fatalf("Expected 1 session after deleting Refactor Pass, got %d (err=%v)", count, err)
	}

	// Close modal and confirm original comment & viewed state were restored
	if err := page.Locator(".sessions-modal .modal-close-btn").Click(); err != nil {
		t.Fatalf("Failed to close Sessions modal: %v", err)
	}
	cardText, _ = page.Locator(".existing-comment-card").TextContent()
	if !strings.Contains(cardText, "Session persistence comment") {
		t.Errorf("Expected original session comment restored, got %q", cardText)
	}
	firstWrapperClass, _ = page.Locator(".d2h-file-wrapper").First().GetAttribute("class")
	if !strings.Contains(firstWrapperClass, "is-viewed") {
		t.Errorf("Expected original viewed state restored, got class %q", firstWrapperClass)
	}
}

func TestSessionsMultiProjectListing(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	// Seed a session belonging to another project in the shared local DB
	sessPath, err := server.SessionsFilePath()
	if err != nil {
		t.Fatalf("SessionsFilePath failed: %v", err)
	}
	otherRepo := filepath.Join(t.TempDir(), "other-awesome-app")
	store := server.NewSessionStore(sessPath)
	created, err := store.Create(otherRepo, "API Audit", "feature/audit", "", "all", true)
	if err != nil {
		t.Fatalf("Failed to seed other project session: %v", err)
	}
	if err := store.SyncCommentsForRepo(otherRepo, "feature/audit", "", "all", []server.Comment{
		{
			ID:       "other-c1",
			FilePath: "handler.go",
			Line:     42,
			Text:     "Validate request payload before decoding",
		},
	}); err != nil {
		t.Fatalf("Failed to seed other project comment: %v", err)
	}
	_ = created

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}
	if err := page.Locator(".d2h-file-wrapper").First().WaitFor(); err != nil {
		t.Fatalf("Diff did not load: %v", err)
	}

	if err := page.Locator(".sessions-btn").Click(); err != nil {
		t.Fatalf("Failed to open Sessions modal: %v", err)
	}
	if err := page.Locator(".sessions-modal").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Sessions modal did not open: %v", err)
	}

	otherCard := page.Locator(".other-project-sessions .other-project-session-card")
	if count, err := otherCard.Count(); err != nil || count != 1 {
		t.Fatalf("Expected 1 other-project session card, got %d (err=%v)", count, err)
	}
	otherText, _ := otherCard.TextContent()
	if !strings.Contains(otherText, "other-awesome-app") || !strings.Contains(otherText, "API Audit") {
		t.Errorf("Expected other project name and session name, got %q", otherText)
	}

	// Click View to inspect read-only comments of the other project's session
	if err := otherCard.Locator(".session-inspect-btn").Click(); err != nil {
		t.Fatalf("Failed to click View on other project session: %v", err)
	}
	inspectText, _ := otherCard.Locator(".session-inspect-panel").TextContent()
	if !strings.Contains(inspectText, "handler.go:42") || !strings.Contains(inspectText, "Validate request payload before decoding") {
		t.Errorf("Expected read-only comment preview, got %q", inspectText)
	}

	// Delete the other project's session
	if err := otherCard.Locator(".session-delete-btn").Click(); err != nil {
		t.Fatalf("Failed to delete other project session: %v", err)
	}
	time.Sleep(250 * time.Millisecond)
	if count, err := otherCard.Count(); err != nil || count != 0 {
		t.Errorf("Expected 0 other-project sessions after delete, got %d (err=%v)", count, err)
	}
}

func startServerWithMockLSP(t *testing.T, extraArgs ...string) (string, func()) {
	t.Helper()
	execPath, err := os.Executable()
	if err != nil {
		execPath, _ = filepath.Abs(os.Args[0])
	}
	cfg := map[string]interface{}{
		"servers": map[string]interface{}{
			"go": map[string]interface{}{
				"name":    "mock-gopls",
				"command": execPath,
				"args":    []string{},
			},
		},
	}
	cfgBytes, _ := json.Marshal(cfg)
	t.Setenv("E2E_MOCK_LSP", "1")
	t.Setenv("E2E_MOCK_LSP_ROOT", testRepoRoot)
	t.Setenv("REVIEW_LSP_CONFIG", string(cfgBytes))
	return startServer(t, extraArgs...)
}

func TestLSPStatusModal(t *testing.T) {
	baseURL, cleanup := startServerWithMockLSP(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	lspBtn := page.Locator(".lsp-status-btn")
	if err := lspBtn.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("LSP button not visible: %v", err)
	}
	if err := lspBtn.Click(); err != nil {
		t.Fatalf("Failed to click LSP button: %v", err)
	}

	modal := page.Locator(".lsp-modal")
	if err := modal.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("LSP modal did not open: %v", err)
	}

	modalText, err := modal.TextContent()
	if err != nil {
		t.Fatalf("Failed to read LSP modal text: %v", err)
	}
	for _, want := range []string{"Language Servers (LSP)", "mock-gopls", "Hover / type info", "Go to definition", "Type definition"} {
		if !strings.Contains(modalText, want) {
			t.Errorf("Expected LSP modal to contain %q, got:\n%s", want, modalText)
		}
	}
	if !strings.Contains(modalText, "Running") && !strings.Contains(modalText, "Starting...") && !strings.Contains(modalText, "Available") {
		t.Errorf("Expected LSP modal to show Running, Starting..., or Available status, got:\n%s", modalText)
	}

	if err := page.Keyboard().Press("Escape"); err != nil {
		t.Fatalf("Failed to press Escape: %v", err)
	}
	if err := modal.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}); err != nil {
		t.Fatalf("LSP modal did not close on Escape: %v", err)
	}
}

func TestLSPAutoWarmupOnStartup(t *testing.T) {
	baseURL, cleanup := startServerWithMockLSP(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	lspBtn := page.Locator(".lsp-status-btn")
	if err := lspBtn.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("LSP button not visible: %v", err)
	}
	if err := lspBtn.Click(); err != nil {
		t.Fatalf("Failed to click LSP button: %v", err)
	}

	modal := page.Locator(".lsp-modal")
	if err := modal.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("LSP modal did not open: %v", err)
	}

	// Without clicking any symbol, mock-gopls should automatically warm up and report Running
	runningPill := modal.Locator("tr", playwright.LocatorLocatorOptions{HasText: "mock-gopls"}).Locator(".lsp-pill.is-running")
	if err := runningPill.WaitFor(playwright.LocatorWaitForOptions{
		State:   playwright.WaitForSelectorStateVisible,
		Timeout: playwright.Float(8000),
	}); err != nil {
		modalText, _ := modal.TextContent()
		t.Fatalf("Expected mock-gopls to automatically warm up and show Running: %v\nModal text:\n%s", err, modalText)
	}

	pillText, _ := runningPill.TextContent()
	if strings.TrimSpace(pillText) != "Running" {
		t.Errorf("Expected status pill text 'Running', got %q", pillText)
	}

	// Header dot should also indicate running state
	if err := page.Locator(".lsp-status-btn .lsp-dot.is-running").WaitFor(playwright.LocatorWaitForOptions{
		State:   playwright.WaitForSelectorStateVisible,
		Timeout: playwright.Float(3000),
	}); err != nil {
		t.Errorf("Expected header LSP dot to show running state: %v", err)
	}
}

func TestLSPHoverNeovimShortcutsAndGoToDefinition(t *testing.T) {
	baseURL, cleanup := startServerWithMockLSP(t, "-codebase")
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	// Open main.go in codebase mode
	mainGoRow := page.Locator(".tree-row.is-file[title='main.go']")
	if err := mainGoRow.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("main.go row not visible: %v", err)
	}
	if err := mainGoRow.Click(); err != nil {
		t.Fatalf("Failed to click main.go: %v", err)
	}

	firstCodeLine := page.Locator(".codebase-code-line .d2h-code-line-ctn").Nth(2)
	if err := firstCodeLine.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Code line in main.go not visible: %v", err)
	}

	// 1. Alt+Click opens LSP Inspector Popover with hover type info
	if err := firstCodeLine.Click(playwright.LocatorClickOptions{
		Modifiers: []playwright.KeyboardModifier{*playwright.KeyboardModifierAlt},
	}); err != nil {
		t.Fatalf("Alt+Click on code line failed: %v", err)
	}

	popover := page.Locator(".lsp-popover")
	if err := popover.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("LSP popover did not open on Alt+Click: %v", err)
	}
	if err := popover.Locator(".lsp-hover-content").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Hover content did not appear: %v", err)
	}
	hoverText, _ := popover.Locator(".lsp-hover-content").TextContent()
	if !strings.Contains(hoverText, "func NewServer") {
		t.Errorf("Expected hover text to contain 'func NewServer', got %q", hoverText)
	}

	// Escape closes the LSP popover
	if err := page.Keyboard().Press("Escape"); err != nil {
		t.Fatalf("Escape failed: %v", err)
	}
	if err := popover.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}); err != nil {
		t.Fatalf("LSP popover did not close on Escape: %v", err)
	}

	// 2. Neovim shortcut: hover over code line and press K
	if err := firstCodeLine.Hover(); err != nil {
		t.Fatalf("Hover over code line failed: %v", err)
	}
	if err := page.Keyboard().Press("Shift+KeyK"); err != nil {
		t.Fatalf("Pressing K failed: %v", err)
	}
	if err := popover.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("LSP popover did not open on K shortcut: %v", err)
	}
	if err := popover.Locator(".lsp-hover-content").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Hover content did not appear on K shortcut: %v", err)
	}

	// 3. Click "Go to Definition" button -> navigates to server/server.go
	if err := popover.Locator(".lsp-goto-def-btn").Click(); err != nil {
		t.Fatalf("Click Go to Definition failed: %v", err)
	}
	if err := popover.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}); err != nil {
		t.Fatalf("Popover should close after single-location navigation: %v", err)
	}

	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		name, _ := page.Locator(".d2h-file-name").First().TextContent()
		if strings.TrimSpace(name) == "server/server.go" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	activeName, _ := page.Locator(".d2h-file-name").First().TextContent()
	if strings.TrimSpace(activeName) != "server/server.go" {
		t.Fatalf("Expected navigation to server/server.go, got %q", activeName)
	}
	cursorMarker := page.Locator("#diff-viewer .lsp-cursor-marker")
	if err := cursorMarker.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Cursor marker did not appear after Go to Definition: %v", err)
	}
	cursorBarPos := page.Locator(".lsp-cursor-bar .lsp-cursor-bar-pos")
	if err := cursorBarPos.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Cursor bar position did not appear after Go to Definition: %v", err)
	}
	posText, _ := cursorBarPos.TextContent()
	if strings.TrimSpace(posText) != "server/server.go:23:6" {
		t.Errorf("Expected cursor bar position 'server/server.go:23:6', got %q", strings.TrimSpace(posText))
	}

	// 4. Neovim shortcut: press gd from the placed cursor in server/server.go -> navigates back to main.go
	if err := page.Keyboard().Press("g"); err != nil {
		t.Fatalf("Pressing g failed: %v", err)
	}
	if err := page.Keyboard().Press("d"); err != nil {
		t.Fatalf("Pressing d failed: %v", err)
	}

	deadline = time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		name, _ := page.Locator(".d2h-file-name").First().TextContent()
		if strings.TrimSpace(name) == "main.go" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	activeName, _ = page.Locator(".d2h-file-name").First().TextContent()
	if strings.TrimSpace(activeName) != "main.go" {
		t.Fatalf("Expected gd shortcut to navigate back to main.go, got %q", activeName)
	}
	if err := cursorMarker.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Cursor marker did not appear after gd to main.go: %v", err)
	}
	posText, _ = cursorBarPos.TextContent()
	if strings.TrimSpace(posText) != "main.go:41:6" {
		t.Errorf("Expected cursor bar position 'main.go:41:6', got %q", strings.TrimSpace(posText))
	}

	// 5. Neovim shortcut: press gy from the placed cursor -> multi-location type definition list
	if err := page.Keyboard().Press("g"); err != nil {
		t.Fatalf("Pressing g failed: %v", err)
	}
	if err := page.Keyboard().Press("y"); err != nil {
		t.Fatalf("Pressing y failed: %v", err)
	}

	if err := popover.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expected multi-location popover on gy shortcut: %v", err)
	}
	locItems := popover.Locator(".lsp-location-item")
	if err := locItems.First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Expected location items in popover: %v", err)
	}
	locCount, _ := locItems.Count()
	if locCount != 2 {
		t.Errorf("Expected 2 type definition locations, got %d", locCount)
	}

	// Click second location (server/config.go) and verify navigation + cursor placement
	if err := locItems.Nth(1).Click(); err != nil {
		t.Fatalf("Failed to click second type definition location: %v", err)
	}
	deadline = time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		name, _ := page.Locator(".d2h-file-name").First().TextContent()
		if strings.TrimSpace(name) == "server/config.go" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	activeName, _ = page.Locator(".d2h-file-name").First().TextContent()
	if strings.TrimSpace(activeName) != "server/config.go" {
		t.Fatalf("Expected navigation to server/config.go, got %q", activeName)
	}
	if err := cursorMarker.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Cursor marker did not appear after clicking multi-location popover item: %v", err)
	}
	posText, _ = cursorBarPos.TextContent()
	if strings.TrimSpace(posText) != "server/config.go:15:6" {
		t.Errorf("Expected cursor bar position 'server/config.go:15:6', got %q", strings.TrimSpace(posText))
	}
}

func TestVisibleCodeCursorAndPeekDefinition(t *testing.T) {
	baseURL, cleanup := startServerWithMockLSP(t, "-codebase")
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	mainGoRow := page.Locator(".tree-row.is-file[title='main.go']")
	if err := mainGoRow.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("main.go row not visible: %v", err)
	}
	if err := mainGoRow.Click(); err != nil {
		t.Fatalf("Failed to click main.go: %v", err)
	}

	// Verify dynamic project title and header branding
	expectedProject := filepath.Base(filepath.Clean(testRepoRoot))
	title, err := page.Title()
	if err != nil || !strings.Contains(title, expectedProject) || !strings.Contains(title, "Local Code Review") {
		t.Errorf("Expected title to contain %q and 'Local Code Review', got %q", expectedProject, title)
	}
	brand, err := page.TextContent(".brand h1")
	if err != nil || strings.TrimSpace(brand) != expectedProject {
		t.Errorf("Expected .brand h1 to be %q, got %q", expectedProject, strings.TrimSpace(brand))
	}

	// Click a code line (line 1: "package main") to place the visible code cursor
	codeLine := page.Locator(".codebase-code-line .d2h-code-line-ctn").First()
	if err := codeLine.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("First code line not visible: %v", err)
	}
	if err := codeLine.Click(); err != nil {
		t.Fatalf("Failed to click code line: %v", err)
	}

	marker := page.Locator("#diff-viewer .lsp-cursor-marker")
	if err := marker.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Visible code cursor marker did not appear: %v", err)
	}
	cursorBar := page.Locator(".lsp-cursor-bar")
	if err := cursorBar.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Cursor status bar did not appear: %v", err)
	}

	getCursorPos := func() (int, int) {
		t.Helper()
		res, evalErr := page.Evaluate(`() => {
			const c = window.Alpine.$data(document.querySelector('[x-data]')).codeCursor;
			return c ? [c.line, c.character] : [-1, -1];
		}`)
		if evalErr != nil {
			t.Fatalf("Failed to read codeCursor: %v", evalErr)
		}
		arr := res.([]interface{})
		return int(toFloat64(arr[0])), int(toFloat64(arr[1]))
	}

	initLine, initChar := getCursorPos()
	if initLine != 1 {
		t.Fatalf("Expected cursor on line 1, got line %d", initLine)
	}

	// Move cursor with ArrowLeft / ArrowRight
	if initChar > 0 {
		if err := page.Keyboard().Press("ArrowLeft"); err != nil {
			t.Fatalf("ArrowLeft failed: %v", err)
		}
		_, afterLeft := getCursorPos()
		if afterLeft != initChar-1 {
			t.Errorf("Expected ArrowLeft to move char from %d to %d, got %d", initChar, initChar-1, afterLeft)
		}
		if err := page.Keyboard().Press("ArrowRight"); err != nil {
			t.Fatalf("ArrowRight failed: %v", err)
		}
		_, afterRight := getCursorPos()
		if afterRight != initChar {
			t.Errorf("Expected ArrowRight to move char back to %d, got %d", initChar, afterRight)
		}
	} else {
		if err := page.Keyboard().Press("ArrowRight"); err != nil {
			t.Fatalf("ArrowRight failed: %v", err)
		}
		_, afterRight := getCursorPos()
		if afterRight != initChar+1 {
			t.Errorf("Expected ArrowRight to move char from %d to %d, got %d", initChar, initChar+1, afterRight)
		}
		if err := page.Keyboard().Press("ArrowLeft"); err != nil {
			t.Fatalf("ArrowLeft failed: %v", err)
		}
		_, afterLeft := getCursorPos()
		if afterLeft != initChar {
			t.Errorf("Expected ArrowLeft to move char back to %d, got %d", initChar, afterLeft)
		}
	}

	// Move cursor down and up with ArrowDown / ArrowUp
	if err := page.Keyboard().Press("ArrowDown"); err != nil {
		t.Fatalf("ArrowDown failed: %v", err)
	}
	afterDownLine, _ := getCursorPos()
	if afterDownLine != initLine+1 {
		t.Errorf("Expected ArrowDown to move to line %d, got %d", initLine+1, afterDownLine)
	}
	if err := page.Keyboard().Press("ArrowUp"); err != nil {
		t.Fatalf("ArrowUp failed: %v", err)
	}
	afterUpLine, _ := getCursorPos()
	if afterUpLine != initLine {
		t.Errorf("Expected ArrowUp to return to line %d, got %d", initLine, afterUpLine)
	}

	// K triggers hover at the visible cursor
	if err := page.Keyboard().Press("Shift+KeyK"); err != nil {
		t.Fatalf("Pressing K failed: %v", err)
	}
	popover := page.Locator(".lsp-popover")
	if err := popover.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("LSP popover did not open on K: %v", err)
	}
	if err := popover.Locator(".lsp-hover-content").WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Hover content did not appear on K: %v", err)
	}

	// First Escape closes LSP popover while keeping the visible code cursor active
	if err := page.Keyboard().Press("Escape"); err != nil {
		t.Fatalf("Escape failed: %v", err)
	}
	if err := popover.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}); err != nil {
		t.Fatalf("LSP popover did not close on Escape: %v", err)
	}
	if vis, _ := cursorBar.IsVisible(); !vis {
		t.Errorf("Expected code cursor bar to remain visible after closing popover with Escape")
	}

	// gP peeks definition in the popover WITHOUT navigating away
	if err := page.Keyboard().Press("g"); err != nil {
		t.Fatalf("Pressing g failed: %v", err)
	}
	if err := page.Keyboard().Press("Shift+KeyP"); err != nil {
		t.Fatalf("Pressing P failed: %v", err)
	}
	if err := popover.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Peek definition popover did not open on gP: %v", err)
	}
	locItem := popover.Locator(".lsp-location-item").First()
	if err := locItem.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Peek definition location item did not appear: %v", err)
	}
	locText, _ := locItem.TextContent()
	if !strings.Contains(locText, "server/server.go:23") {
		t.Errorf("Expected peek definition to show server/server.go:23, got %q", locText)
	}
	stillActiveFile, _ := page.Locator(".d2h-file-name").First().TextContent()
	if strings.TrimSpace(stillActiveFile) != "main.go" {
		t.Errorf("Expected gP peek not to navigate away from main.go, got %q", stillActiveFile)
	}

	// Escape closes peek popover; gd jumps to server/server.go
	if err := page.Keyboard().Press("Escape"); err != nil {
		t.Fatalf("Escape failed: %v", err)
	}
	if err := popover.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}); err != nil {
		t.Fatalf("Peek popover did not close on Escape: %v", err)
	}
	if err := page.Keyboard().Press("g"); err != nil {
		t.Fatalf("Pressing g failed: %v", err)
	}
	if err := page.Keyboard().Press("d"); err != nil {
		t.Fatalf("Pressing d failed: %v", err)
	}

	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		name, _ := page.Locator(".d2h-file-name").First().TextContent()
		if strings.TrimSpace(name) == "server/server.go" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	activeName, _ := page.Locator(".d2h-file-name").First().TextContent()
	if strings.TrimSpace(activeName) != "server/server.go" {
		t.Fatalf("Expected gd from cursor to navigate to server/server.go, got %q", activeName)
	}

	// Verify gd automatically placed the visible cursor at server/server.go:23:6
	if err := marker.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Visible code cursor marker did not appear after gd: %v", err)
	}
	if err := cursorBar.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Cursor bar did not appear after gd: %v", err)
	}
	cursorBarPosText, _ := cursorBar.Locator(".lsp-cursor-bar-pos").TextContent()
	if strings.TrimSpace(cursorBarPosText) != "server/server.go:23:6" {
		t.Errorf("Expected cursor bar to show 'server/server.go:23:6', got %q", strings.TrimSpace(cursorBarPosText))
	}
	activeLineNum, _ := page.Locator("tr.lsp-cursor-line .line-num2").TextContent()
	if strings.TrimSpace(activeLineNum) != "23" {
		t.Errorf("Expected active cursor row line number to be '23', got %q", strings.TrimSpace(activeLineNum))
	}

	// Verify ArrowDown works immediately from the definition cursor, then Escape clears it
	if err := page.Keyboard().Press("ArrowDown"); err != nil {
		t.Fatalf("ArrowDown from definition cursor failed: %v", err)
	}
	afterDefDownLine, _ := getCursorPos()
	if afterDefDownLine != 24 {
		t.Errorf("Expected ArrowDown from line 23 to move to line 24, got %d", afterDefDownLine)
	}
	if err := page.Keyboard().Press("Escape"); err != nil {
		t.Fatalf("Escape to clear cursor failed: %v", err)
	}
	if err := cursorBar.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}); err != nil {
		t.Fatalf("Cursor bar did not hide on Escape: %v", err)
	}
}

func TestAgentConnectedLocalSessionsE2E(t *testing.T) {
	mockLS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/product.v1.ConversationService/ListConversations" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"conversations": []map[string]interface{}{
				{
					"id": "e2e-agy-1111-1111-1111-111111111111",
					"annotations": map[string]interface{}{
						"title":    "Agy Live Code Review",
						"archived": false,
					},
					"state": map[string]interface{}{
						"runState":   "RUN_STATE_RUNNING",
						"updateTime": time.Now().UTC().Format(time.RFC3339),
					},
				},
			},
		})
	}))
	defer mockLS.Close()

	claudeProjectsDir := t.TempDir()
	projDir := filepath.Join(claudeProjectsDir, "e2e-repo")
	if err := os.MkdirAll(projDir, 0755); err != nil {
		t.Fatalf("mkdir claude project dir: %v", err)
	}
	repoJSON, _ := json.Marshal(testRepoRoot)
	claudeJSONL := fmt.Sprintf(
		"{\"type\":\"user\",\"sessionId\":\"e2e-claude-session-1\",\"cwd\":%s,\"gitBranch\":\"main\",\"timestamp\":%q,\"message\":{\"role\":\"user\",\"content\":\"Help refactor\"}}\n"+
			"{\"type\":\"summary\",\"summary\":\"Claude Refactor Assistant\",\"timestamp\":%q}\n",
		string(repoJSON),
		time.Now().UTC().Format(time.RFC3339),
		time.Now().UTC().Format(time.RFC3339),
	)
	if err := os.WriteFile(filepath.Join(projDir, "e2e-claude-session-1.jsonl"), []byte(claudeJSONL), 0644); err != nil {
		t.Fatalf("write claude session file: %v", err)
	}

	binDir := t.TempDir()
	writeMockBin := func(name string) string {
		p := filepath.Join(binDir, name)
		var script string
		if name == "agy" {
			script = "#!/bin/sh\nif [ \"$1\" != \"--resume\" ] || [ -z \"$2\" ] || [ \"$3\" != \"-p\" ] || [ \"$#\" -lt 4 ]; then\n  echo \"flag needs an argument: -p\" >&2\n  exit 2\nfi\nprintf \"Forwarded to agy (--resume %s -p): %s\" \"$2\" \"$4\"\n"
		} else {
			script = fmt.Sprintf("#!/bin/sh\nprompt=$(cat)\nprintf \"Forwarded to %s (%%s): %%s\" \"$*\" \"$prompt\"\n", name)
		}
		if err := os.WriteFile(p, []byte(script), 0755); err != nil {
			t.Fatalf("write mock %s bin: %v", name, err)
		}
		return p
	}

	t.Setenv("ANTIGRAVITY_LS_ADDRESS", strings.TrimPrefix(mockLS.URL, "http://"))
	t.Setenv("ANTIGRAVITY_CSRF_TOKEN", "e2e-csrf-token")
	t.Setenv("ANTIGRAVITY_CONVERSATION_ID", "")
	t.Setenv("REVIEW_CLAUDE_PROJECTS_DIR", claudeProjectsDir)
	t.Setenv("REVIEW_AGY_BIN", writeMockBin("agy"))
	t.Setenv("REVIEW_CLAUDE_BIN", writeMockBin("claude"))

	baseURL, cleanup := startServer(t)
	defer cleanup()

	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("Could not create page: %v", err)
	}
	defer page.Close()

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Could not goto %s: %v", baseURL, err)
	}
	if err := page.Locator(".d2h-file-wrapper").First().WaitFor(playwright.LocatorWaitForOptions{
		State: playwright.WaitForSelectorStateVisible,
	}); err != nil {
		t.Fatalf("Diff did not render: %v", err)
	}

	if err := page.Locator(".agent-chat-btn").Click(); err != nil {
		t.Fatalf("Failed to open Agent modal: %v", err)
	}
	modal := page.Locator(".agent-modal")
	if err := modal.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Agent modal did not open: %v", err)
	}

	agyChip := modal.Locator(".agent-session-chip[data-harness='agy'][data-session-id='e2e-agy-1111-1111-1111-111111111111']")
	claudeChip := modal.Locator(".agent-session-chip[data-harness='claude'][data-session-id='e2e-claude-session-1']")
	if err := agyChip.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible, Timeout: playwright.Float(5000)}); err != nil {
		t.Fatalf("Expected agy session chip to be discovered: %v", err)
	}
	if err := claudeChip.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible, Timeout: playwright.Float(5000)}); err != nil {
		t.Fatalf("Expected claude session chip to be discovered: %v", err)
	}

	// Connect to agy session and forward a message
	if err := agyChip.Click(); err != nil {
		t.Fatalf("Failed to click agy session chip: %v", err)
	}
	if err := modal.Locator(".agent-provider-pill:has-text('Agy Live Code Review')").WaitFor(playwright.LocatorWaitForOptions{
		State:   playwright.WaitForSelectorStateVisible,
		Timeout: playwright.Float(5000),
	}); err != nil {
		pillText, _ := modal.Locator(".agent-provider-pill").TextContent()
		t.Fatalf("Expected provider pill to show Agy Live Code Review, got %q (err=%v)", pillText, err)
	}

	if err := modal.Locator(".agent-message-input").Fill("Review my diff"); err != nil {
		t.Fatalf("Failed to fill agent message: %v", err)
	}
	if err := modal.Locator(".agent-send-btn").Click(); err != nil {
		t.Fatalf("Failed to click Send: %v", err)
	}
	firstReply := modal.Locator(".agent-message-assistant .agent-message-body").First()
	if err := firstReply.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible, Timeout: playwright.Float(5000)}); err != nil {
		t.Fatalf("Agy reply did not appear: %v", err)
	}
	firstReplyText, _ := firstReply.TextContent()
	if !strings.Contains(firstReplyText, "Forwarded to agy (--resume e2e-agy-1111-1111-1111-111111111111 -p): Review my diff") {
		t.Errorf("Unexpected agy forwarded reply: %q", firstReplyText)
	}

	// Switch to claude session and forward a second message
	if err := claudeChip.Click(); err != nil {
		t.Fatalf("Failed to click claude session chip: %v", err)
	}
	if err := modal.Locator(".agent-provider-pill:has-text('Claude Refactor Assistant')").WaitFor(playwright.LocatorWaitForOptions{
		State:   playwright.WaitForSelectorStateVisible,
		Timeout: playwright.Float(5000),
	}); err != nil {
		pillText, _ := modal.Locator(".agent-provider-pill").TextContent()
		t.Fatalf("Expected provider pill to show Claude Refactor Assistant, got %q (err=%v)", pillText, err)
	}

	if err := modal.Locator(".agent-message-input").Fill("Check edge cases"); err != nil {
		t.Fatalf("Failed to fill second agent message: %v", err)
	}
	if err := modal.Locator(".agent-send-btn").Click(); err != nil {
		t.Fatalf("Failed to click Send for claude: %v", err)
	}
	secondReply := modal.Locator(".agent-message-assistant .agent-message-body").Nth(1)
	if err := secondReply.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible, Timeout: playwright.Float(5000)}); err != nil {
		t.Fatalf("Claude reply did not appear: %v", err)
	}
	secondReplyText, _ := secondReply.TextContent()
	if !strings.Contains(secondReplyText, "Forwarded to claude (--resume e2e-claude-session-1 -p): Check edge cases") {
		t.Errorf("Unexpected claude forwarded reply: %q", secondReplyText)
	}
}

func TestSessionsModalResizableAndMultiViewportQA(t *testing.T) {
	mockLS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/product.v1.ConversationService/ListConversations" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		convs := make([]map[string]interface{}, 0, 8)
		for i := 1; i <= 8; i++ {
			convs = append(convs, map[string]interface{}{
				"id": fmt.Sprintf("e2e-agy-resize-%02d", i),
				"annotations": map[string]interface{}{
					"title":    fmt.Sprintf("Session %d — Long Descriptive Title For Wrapping", i),
					"archived": false,
				},
				"state": map[string]interface{}{
					"runState":   "RUN_STATE_RUNNING",
					"updateTime": time.Now().UTC().Add(-time.Duration(i) * time.Minute).Format(time.RFC3339),
				},
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"conversations": convs})
	}))
	defer mockLS.Close()

	t.Setenv("ANTIGRAVITY_LS_ADDRESS", strings.TrimPrefix(mockLS.URL, "http://"))
	t.Setenv("ANTIGRAVITY_CSRF_TOKEN", "e2e-csrf-token")
	t.Setenv("ANTIGRAVITY_CONVERSATION_ID", "")
	t.Setenv("REVIEW_CLAUDE_PROJECTS_DIR", t.TempDir())

	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if err := page.SetViewportSize(1440, 900); err != nil {
		t.Fatalf("Failed to set desktop viewport: %v", err)
	}
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}
	if err := page.Locator(".d2h-file-wrapper").First().WaitFor(playwright.LocatorWaitForOptions{
		State: playwright.WaitForSelectorStateVisible,
	}); err != nil {
		t.Fatalf("Diff did not render: %v", err)
	}

	// 1. Verify dark color-scheme and Review Sessions modal comfortable default height, auto-focus, and Y-resizability
	colorScheme, err := page.Evaluate(`() => getComputedStyle(document.documentElement).colorScheme`, nil)
	if err != nil || !strings.Contains(fmt.Sprint(colorScheme), "dark") {
		t.Fatalf("Expected dark color-scheme on :root for dark scrollbars, got %v (err=%v)", colorScheme, err)
	}

	if err := page.Locator(".sessions-btn").Click(); err != nil {
		t.Fatalf("Failed to open sessions modal: %v", err)
	}
	sessionsModal := page.Locator(".sessions-modal")
	if err := sessionsModal.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Sessions modal did not appear: %v", err)
	}

	sessionsFocused, err := page.Evaluate(`() => document.activeElement && document.activeElement.classList.contains('session-name-input')`, nil)
	if err != nil || sessionsFocused != true {
		t.Errorf("Expected .session-name-input to be auto-focused when opening Sessions modal, got %v (err=%v)", sessionsFocused, err)
	}

	initialBox, err := sessionsModal.BoundingBox()
	if err != nil || initialBox == nil {
		t.Fatalf("Failed to get sessions modal bounding box: %v", err)
	}
	if initialBox.Height < 460 {
		t.Fatalf("Expected comfortable sessions modal default height >= 460px on 1440x900, got %.1fpx", initialBox.Height)
	}

	sessionsResizeCSS, err := sessionsModal.Evaluate(`el => getComputedStyle(el).resize`, nil)
	if err != nil || fmt.Sprint(sessionsResizeCSS) != "vertical" {
		t.Fatalf("Expected .sessions-modal CSS resize: vertical, got %v (err=%v)", sessionsResizeCSS, err)
	}

	sessionsHandle := page.Locator(".sessions-modal-resize-handle")
	handleBox, err := sessionsHandle.BoundingBox()
	if err != nil || handleBox == nil {
		t.Fatalf("Failed to get sessions modal resize handle bounding box: %v", err)
	}

	// Drag handle down to grow taller
	dragX := handleBox.X + handleBox.Width/2
	dragStartY := handleBox.Y + handleBox.Height/2
	if err := page.Mouse().Move(dragX, dragStartY); err != nil {
		t.Fatalf("Mouse move to sessions handle failed: %v", err)
	}
	if err := page.Mouse().Down(); err != nil {
		t.Fatalf("Mouse down on sessions handle failed: %v", err)
	}
	if err := page.Mouse().Move(dragX, dragStartY+50); err != nil {
		t.Fatalf("Mouse drag down on sessions handle failed: %v", err)
	}
	if err := page.Mouse().Up(); err != nil {
		t.Fatalf("Mouse up on sessions handle failed: %v", err)
	}

	grownBox, err := sessionsModal.BoundingBox()
	if err != nil || grownBox == nil {
		t.Fatalf("Failed to get grown sessions modal bounding box: %v", err)
	}
	if grownBox.Height <= initialBox.Height+30 {
		t.Fatalf("Expected sessions modal to grow after dragging handle down: initial=%.1f, grown=%.1f", initialBox.Height, grownBox.Height)
	}

	// Drag handle up to shrink shorter
	handleBox2, err := sessionsHandle.BoundingBox()
	if err != nil || handleBox2 == nil {
		t.Fatalf("Failed to get sessions modal resize handle bounding box after grow: %v", err)
	}
	dragStartY2 := handleBox2.Y + handleBox2.Height/2
	if err := page.Mouse().Move(dragX, dragStartY2); err != nil {
		t.Fatalf("Mouse move for shrink failed: %v", err)
	}
	if err := page.Mouse().Down(); err != nil {
		t.Fatalf("Mouse down for shrink failed: %v", err)
	}
	if err := page.Mouse().Move(dragX, dragStartY2-120); err != nil {
		t.Fatalf("Mouse drag up for shrink failed: %v", err)
	}
	if err := page.Mouse().Up(); err != nil {
		t.Fatalf("Mouse up for shrink failed: %v", err)
	}

	shrunkBox, err := sessionsModal.BoundingBox()
	if err != nil || shrunkBox == nil {
		t.Fatalf("Failed to get shrunk sessions modal bounding box: %v", err)
	}
	if shrunkBox.Height >= grownBox.Height-60 {
		t.Fatalf("Expected sessions modal to shrink after dragging handle up: grown=%.1f, shrunk=%.1f", grownBox.Height, shrunkBox.Height)
	}

	if err := page.Keyboard().Press("Escape"); err != nil {
		t.Fatalf("Failed to close sessions modal: %v", err)
	}

	// 2. Verify Connected Sessions list inside Agent modal is vertically resizable
	if err := page.Locator(".agent-chat-btn").Click(); err != nil {
		t.Fatalf("Failed to open agent modal: %v", err)
	}
	agentModal := page.Locator(".agent-modal")
	if err := agentModal.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Agent modal did not appear: %v", err)
	}
	if err := agentModal.Locator(".agent-session-chip").First().WaitFor(playwright.LocatorWaitForOptions{
		State:   playwright.WaitForSelectorStateVisible,
		Timeout: playwright.Float(5000),
	}); err != nil {
		t.Fatalf("Expected connected sessions chips to appear: %v", err)
	}

	agentSessionsList := agentModal.Locator(".agent-sessions-list")
	listResizeCSS, err := agentSessionsList.Evaluate(`el => getComputedStyle(el).resize`, nil)
	if err != nil || fmt.Sprint(listResizeCSS) != "vertical" {
		t.Fatalf("Expected .agent-sessions-list CSS resize: vertical, got %v (err=%v)", listResizeCSS, err)
	}

	initialListBox, err := agentSessionsList.BoundingBox()
	if err != nil || initialListBox == nil {
		t.Fatalf("Failed to get agent sessions list bounding box: %v", err)
	}
	if initialListBox.Height < 100 {
		t.Fatalf("Expected comfortable default .agent-sessions-list height >= 100px, got %.1fpx", initialListBox.Height)
	}

	agentHandle := agentModal.Locator(".agent-sessions-resize-handle")
	agentHandleBox, err := agentHandle.BoundingBox()
	if err != nil || agentHandleBox == nil {
		t.Fatalf("Failed to get agent sessions resize handle bounding box: %v", err)
	}

	aDragX := agentHandleBox.X + agentHandleBox.Width/2
	aDragStartY := agentHandleBox.Y + agentHandleBox.Height/2
	if err := page.Mouse().Move(aDragX, aDragStartY); err != nil {
		t.Fatalf("Mouse move to agent sessions handle failed: %v", err)
	}
	if err := page.Mouse().Down(); err != nil {
		t.Fatalf("Mouse down on agent sessions handle failed: %v", err)
	}
	if err := page.Mouse().Move(aDragX, aDragStartY+110); err != nil {
		t.Fatalf("Mouse drag down on agent sessions handle failed: %v", err)
	}
	if err := page.Mouse().Up(); err != nil {
		t.Fatalf("Mouse up on agent sessions handle failed: %v", err)
	}

	resizedListBox, err := agentSessionsList.BoundingBox()
	if err != nil || resizedListBox == nil {
		t.Fatalf("Failed to get resized agent sessions list bounding box: %v", err)
	}
	if resizedListBox.Height <= initialListBox.Height+60 {
		t.Fatalf("Expected .agent-sessions-list to grow after dragging handle down: initial=%.1f, resized=%.1f", initialListBox.Height, resizedListBox.Height)
	}

	// Ensure composer stays inside the agent modal after resizing connected sessions taller
	agentModalBox, err := agentModal.BoundingBox()
	if err != nil || agentModalBox == nil {
		t.Fatalf("Failed to get agent modal bounding box: %v", err)
	}
	composerBox, err := agentModal.Locator(".agent-composer").BoundingBox()
	if err != nil || composerBox == nil {
		t.Fatalf("Failed to get agent composer bounding box: %v", err)
	}
	if composerBox.Y+composerBox.Height > agentModalBox.Y+agentModalBox.Height+2 {
		t.Fatalf("Agent composer clipped outside agent modal: composerBottom=%.1f, modalBottom=%.1f",
			composerBox.Y+composerBox.Height, agentModalBox.Y+agentModalBox.Height)
	}

	if err := page.Keyboard().Press("Escape"); err != nil {
		t.Fatalf("Failed to close agent modal: %v", err)
	}

	// 2b. Verify LSP Hover Popover expands horizontally to fit wide signatures without scrollbar & stays inside viewport
	if err := page.Route("**/api/lsp/hover", func(route playwright.Route) {
		_ = route.Fulfill(playwright.RouteFulfillOptions{
			Status:      playwright.Int(200),
			ContentType: playwright.String("application/json"),
			Body:        `{"language":"go","server":"gopls","available":true,"contents":"` + "```go\\nfunc sortLocalAgentSessions(sessions []LocalAgentSession) ([]LocalAgentSession, error)\\n```" + `"}`,
		})
	}); err != nil {
		t.Fatalf("Failed to stub /api/lsp/hover: %v", err)
	}

	firstCodeLine := page.Locator("#diff-viewer .d2h-code-line-ctn").First()
	if err := firstCodeLine.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Code line not visible: %v", err)
	}
	if err := firstCodeLine.Click(playwright.LocatorClickOptions{
		Modifiers: []playwright.KeyboardModifier{*playwright.KeyboardModifierAlt},
	}); err != nil {
		t.Fatalf("Alt+Click on code line failed: %v", err)
	}

	lspPopover := page.Locator(".lsp-popover")
	if err := lspPopover.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible, Timeout: playwright.Float(5000)}); err != nil {
		t.Fatalf("LSP popover did not appear: %v", err)
	}
	if err := lspPopover.Locator(".lsp-hover-code:has-text('sortLocalAgentSessions')").WaitFor(playwright.LocatorWaitForOptions{
		State:   playwright.WaitForSelectorStateVisible,
		Timeout: playwright.Float(5000),
	}); err != nil {
		t.Fatalf("LSP hover signature did not render: %v", err)
	}
	time.Sleep(80 * time.Millisecond)

	popBox, err := lspPopover.BoundingBox()
	if err != nil || popBox == nil {
		t.Fatalf("Failed to get LSP popover bounding box: %v", err)
	}
	if popBox.Width <= 460 {
		t.Errorf("Expected .lsp-popover to expand horizontally beyond 460px to fit wide signature, got %.1fpx", popBox.Width)
	}
	if popBox.X < 0 || popBox.X+popBox.Width > 1440+1 {
		t.Errorf("Expected .lsp-popover to stay within 1440px viewport width: x=%.1f, width=%.1f, right=%.1f",
			popBox.X, popBox.Width, popBox.X+popBox.Width)
	}
	hoverCodeOverflow, err := lspPopover.Locator(".lsp-hover-code").Evaluate(`el => el.scrollWidth - el.clientWidth`, nil)
	if err != nil {
		t.Fatalf("Failed to check .lsp-hover-code horizontal overflow: %v", err)
	}
	if diff, ok := hoverCodeOverflow.(float64); ok && diff > 1 {
		t.Errorf("Expected wide signature in .lsp-hover-code to fit without horizontal scrollbar, got overflow=%.1fpx", diff)
	} else if diffInt, ok := hoverCodeOverflow.(int); ok && diffInt > 1 {
		t.Errorf("Expected wide signature in .lsp-hover-code to fit without horizontal scrollbar, got overflow=%dpx", diffInt)
	}

	if err := page.Keyboard().Press("Escape"); err != nil {
		t.Fatalf("Failed to close LSP popover: %v", err)
	}
	if err := lspPopover.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden, Timeout: playwright.Float(3000)}); err != nil {
		t.Fatalf("LSP popover did not close on Escape: %v", err)
	}

	// 3. Multi-viewport bounds & overflow QA across all modals
	viewports := []struct {
		name   string
		width  int
		height int
	}{
		{"desktop-1440", 1440, 900},
		{"laptop-1280", 1280, 800},
		{"tablet-1024", 1024, 768},
		{"half-820", 820, 900},
		{"narrow-640", 640, 800},
	}

	modalChecks := []struct {
		name          string
		triggerSel    string
		modalSelector string
	}{
		{"sessions", ".sessions-btn", ".sessions-modal"},
		{"agent", ".agent-chat-btn", ".agent-modal"},
		{"lsp", ".lsp-status-btn", ".lsp-modal"},
		{"comments", ".all-comments-btn", ".comments-modal"},
		{"shortcuts", ".shortcuts-help-btn", ".shortcuts-modal"},
	}

	for _, vp := range viewports {
		if err := page.SetViewportSize(vp.width, vp.height); err != nil {
			t.Fatalf("[%s] SetViewportSize failed: %v", vp.name, err)
		}
		for _, mc := range modalChecks {
			if err := page.Locator(mc.triggerSel).Click(); err != nil {
				t.Fatalf("[%s/%s] Failed to click trigger %s: %v", vp.name, mc.name, mc.triggerSel, err)
			}
			modalLoc := page.Locator(mc.modalSelector)
			if err := modalLoc.WaitFor(playwright.LocatorWaitForOptions{
				State:   playwright.WaitForSelectorStateVisible,
				Timeout: playwright.Float(5000),
			}); err != nil {
				t.Fatalf("[%s/%s] Modal %s did not become visible: %v", vp.name, mc.name, mc.modalSelector, err)
			}

			box, err := modalLoc.BoundingBox()
			if err != nil || box == nil {
				t.Fatalf("[%s/%s] Failed to get bounding box: %v", vp.name, mc.name, err)
			}
			if box.X < -1 || box.Y < -1 || box.X+box.Width > float64(vp.width)+1 || box.Y+box.Height > float64(vp.height)+1 {
				t.Errorf("[%s/%s] Modal clipped outside viewport %dx%d: box=(x=%.1f, y=%.1f, w=%.1f, h=%.1f)",
					vp.name, mc.name, vp.width, vp.height, box.X, box.Y, box.Width, box.Height)
			}

			overflowRaw, err := modalLoc.Evaluate(`el => el.scrollWidth - el.clientWidth`, nil)
			if err != nil {
				t.Fatalf("[%s/%s] Failed to measure horizontal overflow: %v", vp.name, mc.name, err)
			}
			if diff, ok := overflowRaw.(float64); ok && diff > 1 {
				t.Errorf("[%s/%s] Modal has horizontal overflow: scrollWidth - clientWidth = %.1fpx", vp.name, mc.name, diff)
			} else if diffInt, ok := overflowRaw.(int); ok && diffInt > 1 {
				t.Errorf("[%s/%s] Modal has horizontal overflow: scrollWidth - clientWidth = %dpx", vp.name, mc.name, diffInt)
			}

			if err := page.Keyboard().Press("Escape"); err != nil {
				t.Fatalf("[%s/%s] Failed to press Escape: %v", vp.name, mc.name, err)
			}
			if err := modalLoc.WaitFor(playwright.LocatorWaitForOptions{
				State:   playwright.WaitForSelectorStateHidden,
				Timeout: playwright.Float(3000),
			}); err != nil {
				t.Fatalf("[%s/%s] Modal did not close on Escape: %v", vp.name, mc.name, err)
			}
		}
	}
}

func TestInlineAskAgentOnCodeLine(t *testing.T) {
	mockLS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/product.v1.ConversationService/ListConversations" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"conversations": []map[string]interface{}{
				{
					"id": "e2e-inline-qa-session-1",
					"annotations": map[string]interface{}{
						"title":    "Inline QA Session",
						"archived": false,
					},
					"state": map[string]interface{}{
						"runState":   "RUN_STATE_RUNNING",
						"updateTime": time.Now().UTC().Format(time.RFC3339),
					},
				},
			},
		})
	}))
	defer mockLS.Close()

	binDir := t.TempDir()
	capturedPromptFile := filepath.Join(binDir, "captured_prompts.log")
	mockAgy := filepath.Join(binDir, "agy")
	script := "#!/bin/sh\n" +
		"prompt=\"\"\n" +
		"while [ $# -gt 0 ]; do\n" +
		"  case \"$1\" in\n" +
		"    -p|--print|--prompt)\n" +
		"      if [ $# -lt 2 ]; then echo \"flag needs an argument: $1\" >&2; exit 2; fi\n" +
		"      prompt=\"$2\"\n" +
		"      shift 2\n" +
		"      ;;\n" +
		"    *)\n" +
		"      shift\n" +
		"      ;;\n" +
		"  esac\n" +
		"done\n" +
		fmt.Sprintf("printf \"===PROMPT===\\n%%s\\n\" \"$prompt\" >> %q\n", capturedPromptFile) +
		"cat <<'EOF'\n" +
		"Here is a quick explanation with `inlineCode`:\n\n" +
		"```go\n" +
		"fmt.Println(\"ok\")\n" +
		"```\n" +
		"EOF\n"
	if err := os.WriteFile(mockAgy, []byte(script), 0755); err != nil {
		t.Fatalf("write mock agy bin: %v", err)
	}

	t.Setenv("ANTIGRAVITY_LS_ADDRESS", strings.TrimPrefix(mockLS.URL, "http://"))
	t.Setenv("ANTIGRAVITY_CSRF_TOKEN", "e2e-inline-qa-csrf")
	t.Setenv("ANTIGRAVITY_CONVERSATION_ID", "")
	t.Setenv("REVIEW_AGY_BIN", mockAgy)

	baseURL, cleanup := startServer(t)
	defer cleanup()

	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("Could not create page: %v", err)
	}
	defer page.Close()
	if err := page.SetViewportSize(1440, 900); err != nil {
		t.Fatalf("SetViewportSize: %v", err)
	}

	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Could not goto %s: %v", baseURL, err)
	}
	if err := page.Locator(".d2h-file-wrapper").First().WaitFor(playwright.LocatorWaitForOptions{
		State: playwright.WaitForSelectorStateVisible,
	}); err != nil {
		t.Fatalf("Diff did not render: %v", err)
	}

	// Connect to the mock local agy session via the Agent modal
	if err := page.Locator(".agent-chat-btn").Click(); err != nil {
		t.Fatalf("Failed to open Agent modal: %v", err)
	}
	modal := page.Locator(".agent-modal")
	if err := modal.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Agent modal did not open: %v", err)
	}
	agyChip := modal.Locator(".agent-session-chip[data-harness='agy'][data-session-id='e2e-inline-qa-session-1']")
	if err := agyChip.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible, Timeout: playwright.Float(5000)}); err != nil {
		t.Fatalf("Expected agy session chip: %v", err)
	}
	if err := agyChip.Click(); err != nil {
		t.Fatalf("Failed to connect agy session: %v", err)
	}
	if err := modal.Locator(".agent-provider-pill:has-text('Inline QA Session')").WaitFor(playwright.LocatorWaitForOptions{
		State:   playwright.WaitForSelectorStateVisible,
		Timeout: playwright.Float(5000),
	}); err != nil {
		t.Fatalf("Expected connected provider pill: %v", err)
	}
	if err := page.Keyboard().Press("Escape"); err != nil {
		t.Fatalf("Failed to close Agent modal: %v", err)
	}
	if err := modal.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}); err != nil {
		t.Fatalf("Agent modal did not close: %v", err)
	}

	// Click a line number in Diff view (unified mode)
	firstLine := page.Locator(".d2h-code-linenumber:not(.d2h-info):not(.d2h-emptyplaceholder)").First()
	if err := firstLine.Click(); err != nil {
		t.Fatalf("Failed to click line number: %v", err)
	}

	composer := page.Locator(".inline-comment-box")
	if err := composer.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Inline composer did not open: %v", err)
	}

	askBtn := composer.Locator(".btn-ask-agent")
	if vis, _ := askBtn.IsVisible(); !vis {
		t.Fatalf("Expected Ask Agent button to be visible in inline composer")
	}
	askTitle, _ := askBtn.GetAttribute("title")
	if !strings.Contains(askTitle, "Inline QA Session") {
		t.Errorf("Expected Ask Agent tooltip to mention connected session, got %q", askTitle)
	}

	if err := composer.Locator("textarea").Fill("What does this line do?"); err != nil {
		t.Fatalf("Failed to fill question: %v", err)
	}
	if err := askBtn.Click(); err != nil {
		t.Fatalf("Failed to click Ask Agent: %v", err)
	}

	qaCard := page.Locator(".inline-agent-qa-card").First()
	if err := qaCard.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible, Timeout: playwright.Float(5000)}); err != nil {
		t.Fatalf("Inline Agent Q&A card did not appear: %v", err)
	}

	// Wait for formatted reply (including code block)
	codeBlock := qaCard.Locator(".agent-code-block")
	if err := codeBlock.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible, Timeout: playwright.Float(5000)}); err != nil {
		cardText, _ := qaCard.TextContent()
		t.Fatalf("Expected formatted code block in Q&A answer, got %q (err=%v)", cardText, err)
	}
	cardText, _ := qaCard.TextContent()
	if !strings.Contains(cardText, "What does this line do?") {
		t.Errorf("Expected user question in Q&A card, got %q", cardText)
	}
	if !strings.Contains(cardText, "Here is a quick explanation with inlineCode") {
		t.Errorf("Expected agent answer in Q&A card, got %q", cardText)
	}

	// Verify captured prompt sent to mock agy binary included file path, line number, code snippet, and question
	capturedBytes, err := os.ReadFile(capturedPromptFile)
	if err != nil {
		t.Fatalf("Failed to read captured prompt file: %v", err)
	}
	capturedPrompt := string(capturedBytes)
	if !strings.Contains(capturedPrompt, "Question about `") ||
		!strings.Contains(capturedPrompt, "(line ") ||
		!strings.Contains(capturedPrompt, " | ") ||
		!strings.Contains(capturedPrompt, "What does this line do?") {
		t.Errorf("Captured prompt missing expected context/question:\n%s", capturedPrompt)
	}

	// Verify review comments count stayed 0
	if badgeVis, _ := page.Locator("header .badge").IsVisible(); badgeVis {
		t.Errorf("Expected header .badge to stay hidden when asking inline questions")
	}
	commentsPill, _ := page.Locator(".all-comments-btn .comments-count-pill").TextContent()
	if strings.TrimSpace(commentsPill) != "0" {
		t.Errorf("Expected review comments count to remain 0, got %q", commentsPill)
	}
	if existingCount, _ := page.Locator(".existing-comment-card").Count(); existingCount != 0 {
		t.Errorf("Expected 0 .existing-comment-card elements, got %d", existingCount)
	}

	// Verify persistence across view mode switch (unified -> side-by-side -> unified)
	if _, err := page.Locator(".view-select").SelectOption(playwright.SelectOptionValues{Values: &[]string{"side-by-side"}}); err != nil {
		t.Fatalf("Failed to switch to side-by-side: %v", err)
	}
	if err := page.Locator(".inline-agent-qa-card").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible, Timeout: playwright.Float(5000)}); err != nil {
		t.Fatalf("Q&A card did not persist in side-by-side view: %v", err)
	}
	if _, err := page.Locator(".view-select").SelectOption(playwright.SelectOptionValues{Values: &[]string{"line-by-line"}}); err != nil {
		t.Fatalf("Failed to switch back to unified: %v", err)
	}
	qaCard = page.Locator(".inline-agent-qa-card").First()
	if err := qaCard.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible, Timeout: playwright.Float(5000)}); err != nil {
		t.Fatalf("Q&A card did not persist back in unified view: %v", err)
	}

	// Ask a follow-up question on the same line
	if err := qaCard.Locator(".btn-qa-followup").Click(); err != nil {
		t.Fatalf("Failed to click Follow up: %v", err)
	}
	followUpInput := qaCard.Locator(".inline-agent-qa-followup-input")
	if err := followUpInput.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Follow-up input did not appear: %v", err)
	}
	if err := followUpInput.Fill("Any edge cases?"); err != nil {
		t.Fatalf("Failed to fill follow-up: %v", err)
	}
	if err := qaCard.Locator(".btn-qa-followup-send").Click(); err != nil {
		t.Fatalf("Failed to submit follow-up: %v", err)
	}
	if err := qaCard.Locator(".inline-agent-qa-exchange").Nth(1).Locator(".inline-agent-qa-answer-body").WaitFor(playwright.LocatorWaitForOptions{
		State:   playwright.WaitForSelectorStateVisible,
		Timeout: playwright.Float(5000),
	}); err != nil {
		t.Fatalf("Follow-up answer did not appear: %v", err)
	}
	if exCount, _ := qaCard.Locator(".inline-agent-qa-exchange").Count(); exCount != 2 {
		t.Errorf("Expected 2 exchanges in inline Q&A thread, got %d", exCount)
	}

	// Verify clean bounds and zero horizontal overflow at 1440x900 and 640x800
	for _, vp := range []struct {
		name   string
		width  int
		height int
	}{
		{"desktop-1440", 1440, 900},
		{"narrow-640", 640, 800},
	} {
		if err := page.SetViewportSize(vp.width, vp.height); err != nil {
			t.Fatalf("[%s] SetViewportSize: %v", vp.name, err)
		}
		if vp.width <= 640 {
			// Collapse mobile sidebar if open so diff area is unobstructed
			if vis, _ := page.Locator(".sidebar-mobile-backdrop").IsVisible(); vis {
				_ = page.Locator(".sidebar-mobile-backdrop").Click()
			}
		}
		box, err := qaCard.BoundingBox()
		if err != nil || box == nil {
			t.Fatalf("[%s] Failed to get Q&A card bounding box: %v", vp.name, err)
		}
		if box.Width <= 0 || box.X < -1 || box.X+box.Width > float64(vp.width)+1 {
			t.Errorf("[%s] Q&A card outside viewport %dx%d: box=(x=%.1f, y=%.1f, w=%.1f, h=%.1f)",
				vp.name, vp.width, vp.height, box.X, box.Y, box.Width, box.Height)
		}
		overflowRaw, err := qaCard.Evaluate(`el => el.scrollWidth - el.clientWidth`, nil)
		if err != nil {
			t.Fatalf("[%s] Failed to measure Q&A card overflow: %v", vp.name, err)
		}
		if diff, ok := overflowRaw.(float64); ok && diff > 1 {
			t.Errorf("[%s] Q&A card has horizontal overflow: %.1fpx", vp.name, diff)
		} else if diffInt, ok := overflowRaw.(int); ok && diffInt > 1 {
			t.Errorf("[%s] Q&A card has horizontal overflow: %dpx", vp.name, diffInt)
		}
	}

	// Dismiss the Q&A card
	if err := qaCard.Locator(".btn-qa-dismiss").Click(); err != nil {
		t.Fatalf("Failed to click Dismiss: %v", err)
	}
	if err := qaCard.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden, Timeout: playwright.Float(3000)}); err != nil {
		t.Fatalf("Q&A card did not dismiss: %v", err)
	}
}

func TestFeedbackBugReportOutsideGitRepo(t *testing.T) {
	feedbackPath, err := server.FeedbackFilePath()
	if err != nil {
		t.Fatalf("FeedbackFilePath failed: %v", err)
	}
	_ = os.Remove(feedbackPath)
	defer os.Remove(feedbackPath)

	if strings.HasPrefix(filepath.Clean(feedbackPath), filepath.Clean(testRepoRoot)+string(filepath.Separator)) {
		t.Fatalf("Expected feedback path %q to be outside git repo %q", feedbackPath, testRepoRoot)
	}

	baseURL, cleanup := startServer(t, "-ref", "HEAD~4")
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}
	if err := page.Locator(".d2h-file-wrapper").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Diff files did not load: %v", err)
	}

	// Open Feedback modal
	if err := page.Locator(".feedback-btn").Click(); err != nil {
		t.Fatalf("Failed to click Feedback button: %v", err)
	}
	modal := page.Locator(".feedback-modal")
	if err := modal.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Feedback modal did not open: %v", err)
	}

	// Verify title input is auto-focused and destination path is shown
	focused, err := page.Evaluate(`() => document.activeElement && document.activeElement.classList.contains('feedback-title-input')`)
	if err != nil || focused != true {
		t.Errorf("Expected .feedback-title-input to be auto-focused on open, got %v (err=%v)", focused, err)
	}
	pathText, err := modal.Locator(".feedback-file-path").TextContent()
	if err != nil {
		t.Fatalf("Failed to read feedback path text: %v", err)
	}
	if strings.TrimSpace(pathText) != feedbackPath {
		t.Errorf("Expected displayed feedback path %q, got %q", feedbackPath, strings.TrimSpace(pathText))
	}

	// Submit a Bug report
	if err := modal.Locator(".feedback-title-input").Fill("Sticky header shadow clips dropdown"); err != nil {
		t.Fatalf("Failed to fill bug title: %v", err)
	}
	if err := modal.Locator(".feedback-description-input").Fill("Dropdown menu appears behind file header on Safari."); err != nil {
		t.Fatalf("Failed to fill bug description: %v", err)
	}
	if err := modal.Locator(".feedback-submit-btn").Click(); err != nil {
		t.Fatalf("Failed to submit bug report: %v", err)
	}
	if err := modal.Locator(".feedback-entry-card").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Bug report card did not appear: %v", err)
	}

	// Switch to Improvement and submit a second entry
	if err := modal.Locator(".feedback-kind-btn[data-kind='improvement']").Click(); err != nil {
		t.Fatalf("Failed to select Improvement kind: %v", err)
	}
	if err := modal.Locator(".feedback-title-input").Fill("Keyboard shortcut for feedback modal"); err != nil {
		t.Fatalf("Failed to fill improvement title: %v", err)
	}
	if err := modal.Locator(".feedback-description-input").Fill("Add a quick shortcut to open the feedback dialog from anywhere."); err != nil {
		t.Fatalf("Failed to fill improvement description: %v", err)
	}
	if err := modal.Locator(".feedback-submit-btn").Click(); err != nil {
		t.Fatalf("Failed to submit improvement report: %v", err)
	}
	if err := modal.Locator(".feedback-entry-card").Nth(1).WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Second feedback entry card did not appear: %v", err)
	}

	// Verify file written outside git repo with both entries
	raw, err := os.ReadFile(feedbackPath)
	if err != nil {
		t.Fatalf("Expected feedback.md to exist at %q: %v", feedbackPath, err)
	}
	fileContent := string(raw)
	for _, expected := range []string{
		"## [Bug] Sticky header shadow clips dropdown",
		"Dropdown menu appears behind file header on Safari.",
		"## [Improvement] Keyboard shortcut for feedback modal",
		"Add a quick shortcut to open the feedback dialog from anywhere.",
	} {
		if !strings.Contains(fileContent, expected) {
			t.Errorf("Expected feedback.md to contain %q, got:\n%s", expected, fileContent)
		}
	}

	// Verify modal bounds at 1440x900 and 640x800
	for _, vp := range []struct {
		name   string
		width  int
		height int
	}{
		{"desktop-1440", 1440, 900},
		{"narrow-640", 640, 800},
	} {
		if err := page.SetViewportSize(vp.width, vp.height); err != nil {
			t.Fatalf("[%s] SetViewportSize: %v", vp.name, err)
		}
		time.Sleep(100 * time.Millisecond)
		box, err := modal.BoundingBox()
		if err != nil || box == nil {
			t.Fatalf("[%s] Failed to get feedback modal bounding box: %v", vp.name, err)
		}
		if box.X < -1 || box.Y < -1 || box.X+box.Width > float64(vp.width)+1 || box.Y+box.Height > float64(vp.height)+1 {
			t.Errorf("[%s] Feedback modal exceeds viewport %dx%d: box=(x=%.1f, y=%.1f, w=%.1f, h=%.1f)",
				vp.name, vp.width, vp.height, box.X, box.Y, box.Width, box.Height)
		}
	}

	// Escape closes modal
	if err := page.Keyboard().Press("Escape"); err != nil {
		t.Fatalf("Failed to press Escape: %v", err)
	}
	if err := modal.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateHidden}); err != nil {
		t.Fatalf("Feedback modal did not close on Escape: %v", err)
	}

	// Reload page and verify both saved reports persist
	if err := page.SetViewportSize(1440, 900); err != nil {
		t.Fatalf("Reset viewport failed: %v", err)
	}
	if _, err := page.Reload(); err != nil {
		t.Fatalf("Page reload failed: %v", err)
	}
	if err := page.Locator(".d2h-file-wrapper").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Diff files did not load after reload: %v", err)
	}
	if err := page.Locator(".feedback-btn").Click(); err != nil {
		t.Fatalf("Failed to reopen Feedback modal after reload: %v", err)
	}
	if err := modal.Locator(".feedback-entry-card").Nth(1).WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Saved feedback entries did not persist across reload: %v", err)
	}
	entriesText, err := modal.Locator(".feedback-entries-list").TextContent()
	if err != nil {
		t.Fatalf("Failed to read entries list text: %v", err)
	}
	if !strings.Contains(entriesText, "Sticky header shadow clips dropdown") || !strings.Contains(entriesText, "Keyboard shortcut for feedback modal") {
		t.Errorf("Persisted entries missing expected titles: %q", entriesText)
	}
}

func TestCrossFileCodeCursorNavigation(t *testing.T) {
	// Part 1: Diff view (2+ modified text files)
	secondFixture := filepath.Join(testRepoRoot, "e2e_cursor_fixture_2.txt")
	if err := os.WriteFile(secondFixture, []byte("alpha line one\nbeta line two\ngamma line three\n"), 0644); err != nil {
		t.Fatalf("Failed to create second diff fixture: %v", err)
	}
	defer os.Remove(secondFixture)

	baseURL, cleanup := startServer(t)
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	if err := page.Locator(".d2h-file-wrapper").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Diff file wrappers did not load: %v", err)
	}

	fileCount, err := page.Locator("#diff-viewer .d2h-file-wrapper").Count()
	if err != nil || fileCount < 2 {
		t.Fatalf("Expected at least 2 modified files in diff view, got %d (err: %v)", fileCount, err)
	}

	firstWrapper := page.Locator("#diff-viewer .d2h-file-wrapper").Nth(0)
	secondWrapper := page.Locator("#diff-viewer .d2h-file-wrapper").Nth(1)
	file1, _ := firstWrapper.GetAttribute("data-file-path")
	file2, _ := secondWrapper.GetAttribute("data-file-path")
	if file1 == "" || file2 == "" || file1 == file2 {
		t.Fatalf("Expected two distinct diff files, got %q and %q", file1, file2)
	}

	// Click the last selectable code line of file 1
	file1CodeLines := firstWrapper.Locator("tr:not(.inline-comment-row):not(.inline-comment-spacer-row) .d2h-code-line-ctn")
	lineCount1, err := file1CodeLines.Count()
	if err != nil || lineCount1 == 0 {
		t.Fatalf("Expected selectable code lines in first file, got %d (err: %v)", lineCount1, err)
	}
	if err := file1CodeLines.Nth(lineCount1 - 1).Click(); err != nil {
		t.Fatalf("Failed to click last code line of file 1: %v", err)
	}

	cursorBarPos := page.Locator(".lsp-cursor-bar .lsp-cursor-bar-pos")
	if err := cursorBarPos.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Cursor bar did not appear: %v", err)
	}
	pos1, _ := cursorBarPos.TextContent()
	if !strings.HasPrefix(strings.TrimSpace(pos1), file1+":") {
		t.Fatalf("Expected cursor on %q, got %q", file1, strings.TrimSpace(pos1))
	}

	// Press ArrowDown -> cursor crosses into file 2
	if err := page.Keyboard().Press("ArrowDown"); err != nil {
		t.Fatalf("ArrowDown failed: %v", err)
	}
	posAfterDown, _ := cursorBarPos.TextContent()
	if !strings.HasPrefix(strings.TrimSpace(posAfterDown), file2+":") {
		t.Errorf("Expected ArrowDown on last line of %q to move cursor into %q, got %q", file1, file2, strings.TrimSpace(posAfterDown))
	}

	// Press ArrowUp -> cursor crosses back into file 1
	if err := page.Keyboard().Press("ArrowUp"); err != nil {
		t.Fatalf("ArrowUp failed: %v", err)
	}
	posAfterUp, _ := cursorBarPos.TextContent()
	if !strings.HasPrefix(strings.TrimSpace(posAfterUp), file1+":") {
		t.Errorf("Expected ArrowUp on first line of %q to move cursor back into %q, got %q", file2, file1, strings.TrimSpace(posAfterUp))
	}

	// Part 2: Codebase view cross-file cursor navigation
	cbURL, cbCleanup := startServer(t, "-codebase")
	defer cbCleanup()
	resetServerState(t, cbURL)

	cbPage := newTestPage(t)
	if _, err := cbPage.Goto(cbURL); err != nil {
		t.Fatalf("Failed to navigate to codebase mode: %v", err)
	}
	if err := cbPage.Locator(".codebase-line-row").First().WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Codebase lines did not render: %v", err)
	}

	// Gather the first 3 non-binary visible files in codebase mode
	rawFiles, err := cbPage.Evaluate(`() => {
		const app = window.Alpine.$data(document.querySelector('[x-data]'));
		const bin = new Map((app.filesList || []).map(f => [f.path, Boolean(f.isBinary)]));
		return (app.visibleFilePaths || []).filter(p => !bin.get(p));
	}`)
	if err != nil {
		t.Fatalf("Failed to read visibleFilePaths: %v", err)
	}
	rawList := rawFiles.([]interface{})
	if len(rawList) < 3 {
		t.Fatalf("Expected at least 3 non-binary files in codebase mode, got %d", len(rawList))
	}
	prevFile := rawList[0].(string)
	midFile := rawList[1].(string)
	nextFile := rawList[2].(string)

	// Open the middle file so we can test both ArrowUp (to prevFile) and ArrowDown (to nextFile)
	midRow := cbPage.Locator(fmt.Sprintf(`.tree-row.is-file[title="%s"]`, midFile))
	if err := midRow.Click(); err != nil {
		t.Fatalf("Failed to click %s: %v", midFile, err)
	}
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		name, _ := cbPage.Locator(".d2h-file-name").First().TextContent()
		if strings.TrimSpace(name) == midFile {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	// Click line 1 of midFile and press ArrowUp -> opens prevFile at its last line
	if err := cbPage.Locator(".codebase-line-row .d2h-code-line-ctn").First().Click(); err != nil {
		t.Fatalf("Failed to click line 1 of %s: %v", midFile, err)
	}
	cbCursorPos := cbPage.Locator(".lsp-cursor-bar .lsp-cursor-bar-pos")
	if err := cbCursorPos.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Cursor bar not visible in codebase view: %v", err)
	}
	if err := cbPage.Keyboard().Press("ArrowUp"); err != nil {
		t.Fatalf("ArrowUp on line 1 failed: %v", err)
	}

	deadline = time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		txt, _ := cbCursorPos.TextContent()
		if strings.HasPrefix(strings.TrimSpace(txt), prevFile+":") {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	prevPosText, _ := cbCursorPos.TextContent()
	if !strings.HasPrefix(strings.TrimSpace(prevPosText), prevFile+":") {
		t.Fatalf("Expected ArrowUp on line 1 of %s to jump to %s, got %q", midFile, prevFile, strings.TrimSpace(prevPosText))
	}
	// Verify cursor is on the last line of prevFile
	prevLastLine, _ := cbPage.Locator(".codebase-line-row .line-num2").Last().TextContent()
	if !strings.HasPrefix(strings.TrimSpace(prevPosText), prevFile+":"+strings.TrimSpace(prevLastLine)+":") {
		t.Errorf("Expected cursor on last line %s of %s, got %q", strings.TrimSpace(prevLastLine), prevFile, strings.TrimSpace(prevPosText))
	}

	// Press ArrowDown from the last line of prevFile -> jumps back to midFile line 1
	if err := cbPage.Keyboard().Press("ArrowDown"); err != nil {
		t.Fatalf("ArrowDown on last line failed: %v", err)
	}
	deadline = time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		txt, _ := cbCursorPos.TextContent()
		if strings.HasPrefix(strings.TrimSpace(txt), midFile+":1:") {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	midPosText, _ := cbCursorPos.TextContent()
	if !strings.HasPrefix(strings.TrimSpace(midPosText), midFile+":1:") {
		t.Errorf("Expected ArrowDown on last line of %s to jump to %s:1, got %q", prevFile, midFile, strings.TrimSpace(midPosText))
	}

	// Click last line of midFile and press ArrowDown -> jumps to nextFile line 1
	if err := cbPage.Locator(".codebase-line-row .d2h-code-line-ctn").Last().Click(); err != nil {
		t.Fatalf("Failed to click last line of %s: %v", midFile, err)
	}
	if err := cbPage.Keyboard().Press("ArrowDown"); err != nil {
		t.Fatalf("ArrowDown on last line of midFile failed: %v", err)
	}
	deadline = time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		txt, _ := cbCursorPos.TextContent()
		if strings.HasPrefix(strings.TrimSpace(txt), nextFile+":1:") {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	nextPosText, _ := cbCursorPos.TextContent()
	if !strings.HasPrefix(strings.TrimSpace(nextPosText), nextFile+":1:") {
		t.Errorf("Expected ArrowDown on last line of %s to jump to %s:1, got %q", midFile, nextFile, strings.TrimSpace(nextPosText))
	}
}

func TestNavigableURLHistoryAndGoToDefBackForward(t *testing.T) {
	baseURL, cleanup := startServerWithMockLSP(t, "-codebase")
	defer cleanup()
	resetServerState(t, baseURL)

	page := newTestPage(t)
	if _, err := page.Goto(baseURL); err != nil {
		t.Fatalf("Failed to navigate: %v", err)
	}

	// Open main.go and place cursor on line 3
	mainGoRow := page.Locator(".tree-row.is-file[title='main.go']")
	if err := mainGoRow.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("main.go row not visible: %v", err)
	}
	if err := mainGoRow.Click(); err != nil {
		t.Fatalf("Failed to click main.go: %v", err)
	}
	targetLineEl := page.Locator(".codebase-code-line .d2h-code-line-ctn").Nth(2)
	if err := targetLineEl.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Line 3 of main.go not visible: %v", err)
	}
	if err := targetLineEl.Click(); err != nil {
		t.Fatalf("Failed to click line 3 of main.go: %v", err)
	}

	cursorBarPos := page.Locator(".lsp-cursor-bar .lsp-cursor-bar-pos")
	if err := cursorBarPos.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Cursor bar not visible: %v", err)
	}
	originCursorText, _ := cursorBarPos.TextContent()
	originCursorText = strings.TrimSpace(originCursorText)
	if !strings.HasPrefix(originCursorText, "main.go:3:") {
		t.Fatalf("Expected origin cursor at main.go:3:*, got %q", originCursorText)
	}

	// Press gd -> jumps to server/server.go:23:6
	if err := page.Keyboard().Press("g"); err != nil {
		t.Fatalf("Pressing g failed: %v", err)
	}
	if err := page.Keyboard().Press("d"); err != nil {
		t.Fatalf("Pressing d failed: %v", err)
	}

	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		txt, _ := cursorBarPos.TextContent()
		if strings.TrimSpace(txt) == "server/server.go:23:6" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	defPosText, _ := cursorBarPos.TextContent()
	if strings.TrimSpace(defPosText) != "server/server.go:23:6" {
		t.Fatalf("Expected cursor at server/server.go:23:6 after gd, got %q", strings.TrimSpace(defPosText))
	}

	// Verify browser URL updated with file and line
	curURL := page.URL()
	if (!strings.Contains(curURL, "file=server%2Fserver.go") && !strings.Contains(curURL, "file=server/server.go")) ||
		!strings.Contains(curURL, "line=23") {
		t.Errorf("Expected URL to include server/server.go and line=23, got %q", curURL)
	}

	// Browser Back -> returns to main.go with origin cursor restored
	if _, err := page.GoBack(); err != nil {
		t.Fatalf("page.GoBack failed: %v", err)
	}
	deadline = time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		txt, _ := cursorBarPos.TextContent()
		if strings.TrimSpace(txt) == originCursorText {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	backPosText, _ := cursorBarPos.TextContent()
	if strings.TrimSpace(backPosText) != originCursorText {
		t.Errorf("Expected GoBack to restore cursor %q, got %q", originCursorText, strings.TrimSpace(backPosText))
	}

	// Browser Forward -> returns to server/server.go:23:6 with cursor placed
	if _, err := page.GoForward(); err != nil {
		t.Fatalf("page.GoForward failed: %v", err)
	}
	deadline = time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		txt, _ := cursorBarPos.TextContent()
		if strings.TrimSpace(txt) == "server/server.go:23:6" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	fwdPosText, _ := cursorBarPos.TextContent()
	if strings.TrimSpace(fwdPosText) != "server/server.go:23:6" {
		t.Errorf("Expected GoForward to restore server/server.go:23:6, got %q", strings.TrimSpace(fwdPosText))
	}

	// Neovim Ctrl+O shortcut -> jumps back to main.go with origin cursor restored
	if err := page.Keyboard().Press("Control+o"); err != nil {
		t.Fatalf("Pressing Control+o failed: %v", err)
	}
	deadline = time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		txt, _ := cursorBarPos.TextContent()
		if strings.TrimSpace(txt) == originCursorText {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	ctrlOPosText, _ := cursorBarPos.TextContent()
	if strings.TrimSpace(ctrlOPosText) != originCursorText {
		t.Errorf("Expected Control+o to restore cursor %q, got %q", originCursorText, strings.TrimSpace(ctrlOPosText))
	}

	// Deep-linking: fresh page directly at /?mode=codebase&file=server/config.go&line=15
	deepPage := newTestPage(t)
	deepURL := baseURL + "/?mode=codebase&file=server/config.go&line=15"
	if _, err := deepPage.Goto(deepURL); err != nil {
		t.Fatalf("Failed to navigate to deep link %q: %v", deepURL, err)
	}
	deepCursorPos := deepPage.Locator(".lsp-cursor-bar .lsp-cursor-bar-pos")
	if err := deepCursorPos.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err != nil {
		t.Fatalf("Deep link cursor bar did not appear: %v", err)
	}
	deepPosText, _ := deepCursorPos.TextContent()
	if !strings.HasPrefix(strings.TrimSpace(deepPosText), "server/config.go:15:") {
		t.Errorf("Expected deep link cursor at server/config.go:15:*, got %q", strings.TrimSpace(deepPosText))
	}
	deepFileName, _ := deepPage.Locator(".d2h-file-name").First().TextContent()
	if strings.TrimSpace(deepFileName) != "server/config.go" {
		t.Errorf("Expected deep link to open server/config.go, got %q", strings.TrimSpace(deepFileName))
	}
}
