package lsp

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

var extensionToLanguage = map[string]string{
	".go":     "go",
	".ts":     "typescript",
	".tsx":    "typescriptreact",
	".mts":    "typescript",
	".cts":    "typescript",
	".js":     "javascript",
	".jsx":    "javascriptreact",
	".mjs":    "javascript",
	".cjs":    "javascript",
	".py":     "python",
	".pyi":    "python",
	".rs":     "rust",
	".c":      "c",
	".h":      "c",
	".cc":     "cpp",
	".cpp":    "cpp",
	".cxx":    "cpp",
	".hpp":    "cpp",
	".hh":     "cpp",
	".hxx":    "cpp",
	".lua":    "lua",
	".zig":    "zig",
	".sh":     "shellscript",
	".bash":   "shellscript",
	".zsh":    "shellscript",
	".json":   "json",
	".yaml":   "yaml",
	".yml":    "yaml",
	".html":   "html",
	".htm":    "html",
	".css":    "css",
	".scss":   "scss",
	".rb":     "ruby",
	".java":   "java",
	".php":    "php",
	".md":     "markdown",
	".tf":     "terraform",
	".tfvars": "terraform",
	".svelte": "svelte",
	".vue":    "vue",
	".ex":     "elixir",
	".exs":    "elixir",
	".cs":     "csharp",
}

func LanguageForFile(filePath string) string {
	ext := strings.ToLower(filepath.Ext(filePath))
	return extensionToLanguage[ext]
}

type ServerStatus struct {
	Language     string   `json:"language"`
	Server       string   `json:"server"`
	Command      string   `json:"command"`
	Args         []string `json:"args,omitempty"`
	Source       string   `json:"source"`
	ResolvedPath string   `json:"resolvedPath,omitempty"`
	Available    bool     `json:"available"`
	Starting     bool     `json:"starting"`
	Running      bool     `json:"running"`
	Error        string   `json:"error,omitempty"`
}

type StatusResponse struct {
	MasonBinDir   string         `json:"masonBinDir"`
	MasonBinFound bool           `json:"masonBinFound"`
	Servers       []ServerStatus `json:"servers"`
}

type HoverResponse struct {
	Available bool   `json:"available"`
	Contents  string `json:"contents"`
	Range     *Range `json:"range,omitempty"`
	Language  string `json:"language"`
	Server    string `json:"server,omitempty"`
	Error     string `json:"error,omitempty"`
}

type LocationItem struct {
	File         string `json:"file"`
	Line         int    `json:"line"`
	Character    int    `json:"character"`
	EndLine      int    `json:"endLine"`
	EndCharacter int    `json:"endCharacter"`
	Snippet      string `json:"snippet,omitempty"`
	InRepo       bool   `json:"inRepo"`
}

type LocationsResponse struct {
	Available bool           `json:"available"`
	Locations []LocationItem `json:"locations"`
	Language  string         `json:"language"`
	Server    string         `json:"server,omitempty"`
	Error     string         `json:"error,omitempty"`
}

type docState struct {
	version int
	content string
}

type managedClient struct {
	initMu sync.Mutex

	mu         sync.Mutex
	config     ServerConfig
	client     *Client
	starting   bool
	openedDocs map[string]docState
	lastError  string
}

type Manager struct {
	repoRoot  string
	discovery DiscoveryResult

	baseCtx    context.Context
	baseCancel context.CancelFunc
	warmupWG   sync.WaitGroup

	mu      sync.Mutex
	clients map[string]*managedClient
	closed  bool
}

func NewManager(repoRoot string) *Manager {
	absRoot, err := filepath.Abs(repoRoot)
	if err == nil {
		repoRoot = absRoot
	}
	return NewManagerWithDiscovery(repoRoot, Discover())
}

func NewManagerWithDiscovery(repoRoot string, discovery DiscoveryResult) *Manager {
	absRoot, err := filepath.Abs(repoRoot)
	if err == nil {
		repoRoot = absRoot
	}
	if discovery.Servers == nil {
		discovery.Servers = make(map[string]ServerConfig)
	}
	baseCtx, baseCancel := context.WithCancel(context.Background())
	return &Manager{
		repoRoot:   repoRoot,
		discovery:  discovery,
		baseCtx:    baseCtx,
		baseCancel: baseCancel,
		clients:    make(map[string]*managedClient),
	}
}

func (m *Manager) isClosed() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.closed
}

var skippedWalkDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"vendor":       true,
	"dist":         true,
	"build":        true,
}

const maxDetectWalkEntries = 2000

func shouldSkipRelPath(relPath string) bool {
	slashed := filepath.ToSlash(filepath.Clean(relPath))
	parts := strings.Split(slashed, "/")
	for i, part := range parts {
		if part == "" || part == "." {
			continue
		}
		isDirPart := i < len(parts)-1
		if isDirPart && (skippedWalkDirs[part] || strings.HasPrefix(part, ".")) {
			return true
		}
	}
	return false
}

func (m *Manager) DetectLanguages(files []string) []string {
	m.mu.Lock()
	availableLangs := make(map[string]bool)
	for lang, cfg := range m.discovery.Servers {
		if cfg.Available && cfg.ResolvedPath != "" {
			availableLangs[lang] = true
		}
	}
	m.mu.Unlock()

	if len(availableLangs) == 0 {
		return nil
	}

	found := make(map[string]bool)
	recordFile := func(p string) bool {
		lang := LanguageForFile(p)
		if lang != "" && availableLangs[lang] {
			found[lang] = true
			if len(found) == len(availableLangs) {
				return true
			}
		}
		return false
	}

	if len(files) > 0 {
		for _, f := range files {
			if shouldSkipRelPath(f) {
				continue
			}
			if recordFile(f) {
				break
			}
		}
	} else if m.repoRoot != "" {
		visited := 0
		_ = filepath.WalkDir(m.repoRoot, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if path == m.repoRoot {
				return nil
			}
			name := d.Name()
			if d.IsDir() {
				if skippedWalkDirs[name] || strings.HasPrefix(name, ".") {
					return filepath.SkipDir
				}
				return nil
			}
			visited++
			if visited > maxDetectWalkEntries {
				return filepath.SkipAll
			}
			if recordFile(path) {
				return filepath.SkipAll
			}
			return nil
		})
	}

	if len(found) == 0 {
		return nil
	}
	result := make([]string, 0, len(found))
	for lang := range found {
		result = append(result, lang)
	}
	sort.Strings(result)
	return result
}

func (m *Manager) Warmup(ctx context.Context, files []string) []string {
	if ctx == nil {
		ctx = context.Background()
	}
	if m.isClosed() {
		return nil
	}

	langs := m.DetectLanguages(files)
	if len(langs) == 0 {
		return nil
	}

	toStart := make([]string, 0, len(langs))
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil
	}
	for _, lang := range langs {
		if mc, ok := m.clients[lang]; ok {
			mc.mu.Lock()
			running := mc.client != nil && mc.client.Alive()
			mc.mu.Unlock()
			if running {
				continue
			}
		}
		toStart = append(toStart, lang)
	}
	if len(toStart) == 0 {
		m.mu.Unlock()
		return nil
	}
	m.warmupWG.Add(1)
	m.mu.Unlock()
	defer m.warmupWG.Done()

	var (
		wg       sync.WaitGroup
		warmedMu sync.Mutex
		warmed   []string
	)
	for _, lang := range toStart {
		wg.Add(1)
		go func(language string) {
			defer wg.Done()
			mc, _, errMsg := m.ensureClient(ctx, language)
			if errMsg == "" && mc != nil {
				warmedMu.Lock()
				warmed = append(warmed, language)
				warmedMu.Unlock()
			}
		}(lang)
	}
	wg.Wait()
	sort.Strings(warmed)
	return warmed
}

func (m *Manager) WarmupAsync(files []string) {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.warmupWG.Add(1)
	baseCtx := m.baseCtx
	m.mu.Unlock()

	filesCopy := cloneStrings(files)
	go func() {
		defer m.warmupWG.Done()
		ctx, cancel := context.WithTimeout(baseCtx, 15*time.Second)
		defer cancel()
		m.Warmup(ctx, filesCopy)
	}()
}

func (m *Manager) Status() StatusResponse {
	m.mu.Lock()
	defer m.mu.Unlock()

	servers := make([]ServerStatus, 0, len(m.discovery.Servers))
	for lang, cfg := range m.discovery.Servers {
		st := ServerStatus{
			Language:     lang,
			Server:       cfg.Name,
			Command:      cfg.Command,
			Args:         cloneStrings(cfg.Args),
			Source:       cfg.Source,
			ResolvedPath: cfg.ResolvedPath,
			Available:    cfg.Available,
		}
		if mc, ok := m.clients[lang]; ok {
			mc.mu.Lock()
			if mc.client != nil && mc.client.Alive() {
				st.Running = true
			} else if mc.starting {
				st.Starting = true
			}
			st.Error = mc.lastError
			mc.mu.Unlock()
		}
		servers = append(servers, st)
	}

	sort.Slice(servers, func(i, j int) bool {
		if servers[i].Running != servers[j].Running {
			return servers[i].Running
		}
		if servers[i].Starting != servers[j].Starting {
			return servers[i].Starting
		}
		if servers[i].Available != servers[j].Available {
			return servers[i].Available
		}
		if (servers[i].Source == "mason" || servers[i].Source == "override") != (servers[j].Source == "mason" || servers[j].Source == "override") {
			return servers[i].Source == "mason" || servers[i].Source == "override"
		}
		return servers[i].Language < servers[j].Language
	})

	return StatusResponse{
		MasonBinDir:   m.discovery.MasonBinDir,
		MasonBinFound: m.discovery.MasonBinFound,
		Servers:       servers,
	}
}

func (m *Manager) Hover(ctx context.Context, relFile string, line, character int) (HoverResponse, error) {
	absPath, lang, err := m.validateFile(relFile)
	if err != nil {
		return HoverResponse{}, err
	}
	if lang == "" {
		return HoverResponse{
			Available: false,
			Language:  "",
			Error:     fmt.Sprintf("No LSP language mapping for %s", filepath.Base(relFile)),
		}, nil
	}

	mc, cfg, errMsg := m.ensureClient(ctx, lang)
	if errMsg != "" {
		return HoverResponse{
			Available: false,
			Language:  lang,
			Server:    cfg.Name,
			Error:     errMsg,
		}, nil
	}

	uri, err := m.syncDocument(mc, absPath, lang)
	if err != nil {
		return HoverResponse{
			Available: true,
			Language:  lang,
			Server:    cfg.Name,
			Error:     err.Error(),
		}, nil
	}

	lspLine := line - 1
	if lspLine < 0 {
		lspLine = 0
	}
	if character < 0 {
		character = 0
	}

	client := mc.getClient()
	if client == nil {
		return HoverResponse{
			Available: true,
			Language:  lang,
			Server:    cfg.Name,
			Error:     "language server is not running",
		}, nil
	}

	hover, err := client.Hover(ctx, uri, lspLine, character)
	if err != nil {
		return HoverResponse{
			Available: true,
			Language:  lang,
			Server:    cfg.Name,
			Error:     err.Error(),
		}, nil
	}

	resp := HoverResponse{
		Available: true,
		Language:  lang,
		Server:    cfg.Name,
	}
	if hover != nil {
		resp.Contents = hover.Contents
		resp.Range = hover.Range
	}
	return resp, nil
}

func (m *Manager) Definition(ctx context.Context, relFile string, line, character int) (LocationsResponse, error) {
	return m.queryLocations(ctx, relFile, line, character, false)
}

func (m *Manager) TypeDefinition(ctx context.Context, relFile string, line, character int) (LocationsResponse, error) {
	return m.queryLocations(ctx, relFile, line, character, true)
}

func (m *Manager) queryLocations(ctx context.Context, relFile string, line, character int, isTypeDef bool) (LocationsResponse, error) {
	absPath, lang, err := m.validateFile(relFile)
	if err != nil {
		return LocationsResponse{}, err
	}
	if lang == "" {
		return LocationsResponse{
			Available: false,
			Locations: []LocationItem{},
			Error:     fmt.Sprintf("No LSP language mapping for %s", filepath.Base(relFile)),
		}, nil
	}

	mc, cfg, errMsg := m.ensureClient(ctx, lang)
	if errMsg != "" {
		return LocationsResponse{
			Available: false,
			Locations: []LocationItem{},
			Language:  lang,
			Server:    cfg.Name,
			Error:     errMsg,
		}, nil
	}

	uri, err := m.syncDocument(mc, absPath, lang)
	if err != nil {
		return LocationsResponse{
			Available: true,
			Locations: []LocationItem{},
			Language:  lang,
			Server:    cfg.Name,
			Error:     err.Error(),
		}, nil
	}

	lspLine := line - 1
	if lspLine < 0 {
		lspLine = 0
	}
	if character < 0 {
		character = 0
	}

	client := mc.getClient()
	if client == nil {
		return LocationsResponse{
			Available: true,
			Locations: []LocationItem{},
			Language:  lang,
			Server:    cfg.Name,
			Error:     "language server is not running",
		}, nil
	}

	var locs []Location
	if isTypeDef {
		locs, err = client.TypeDefinition(ctx, uri, lspLine, character)
	} else {
		locs, err = client.Definition(ctx, uri, lspLine, character)
	}
	if err != nil {
		return LocationsResponse{
			Available: true,
			Locations: []LocationItem{},
			Language:  lang,
			Server:    cfg.Name,
			Error:     err.Error(),
		}, nil
	}

	items := make([]LocationItem, 0, len(locs))
	for _, loc := range locs {
		items = append(items, m.convertLocation(loc))
	}
	return LocationsResponse{
		Available: true,
		Locations: items,
		Language:  lang,
		Server:    cfg.Name,
	}, nil
}

func (m *Manager) validateFile(relFile string) (string, string, error) {
	relFile = strings.TrimSpace(relFile)
	if relFile == "" {
		return "", "", errors.New("file is required")
	}
	cleaned := filepath.Clean(relFile)
	if filepath.IsAbs(cleaned) || strings.HasPrefix(cleaned, "..") {
		return "", "", errors.New("invalid file path")
	}
	absPath := filepath.Join(m.repoRoot, cleaned)
	relCheck, err := filepath.Rel(m.repoRoot, absPath)
	if err != nil || strings.HasPrefix(relCheck, "..") {
		return "", "", errors.New("file path escapes repository root")
	}
	if info, err := os.Stat(absPath); err != nil || info.IsDir() {
		return "", "", fmt.Errorf("file not found: %s", relFile)
	}
	return absPath, LanguageForFile(absPath), nil
}

func (mc *managedClient) getClient() *Client {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	if mc.client != nil && mc.client.Alive() {
		return mc.client
	}
	return nil
}

func (m *Manager) ensureClient(ctx context.Context, lang string) (*managedClient, ServerConfig, string) {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil, ServerConfig{}, "LSP manager is closed"
	}
	cfg, ok := m.discovery.Servers[lang]
	if !ok {
		m.mu.Unlock()
		return nil, ServerConfig{}, fmt.Sprintf("No language server configured for %s", lang)
	}
	if !cfg.Available || cfg.ResolvedPath == "" {
		m.mu.Unlock()
		return nil, cfg, fmt.Sprintf("Language server %q (%s) is not installed", cfg.Name, cfg.Command)
	}
	mc, exists := m.clients[lang]
	if !exists {
		mc = &managedClient{
			config:     cfg,
			openedDocs: make(map[string]docState),
		}
		m.clients[lang] = mc
	}
	baseCtx := m.baseCtx
	m.mu.Unlock()

	if mc.getClient() != nil {
		return mc, cfg, ""
	}

	mc.initMu.Lock()
	defer mc.initMu.Unlock()

	if m.isClosed() {
		return nil, cfg, "LSP manager is closed"
	}
	if mc.getClient() != nil {
		return mc, cfg, ""
	}

	mc.mu.Lock()
	mc.starting = true
	mc.mu.Unlock()
	defer func() {
		mc.mu.Lock()
		mc.starting = false
		mc.mu.Unlock()
	}()

	initCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	stopCancel := context.AfterFunc(baseCtx, cancel)
	defer stopCancel()

	if err := initCtx.Err(); err != nil {
		return nil, cfg, fmt.Sprintf("Failed to start %s: %v", cfg.Name, err)
	}

	client, err := NewClient(cfg.ResolvedPath, cfg.Args, m.repoRoot, nil)
	if err != nil {
		mc.mu.Lock()
		mc.lastError = err.Error()
		mc.mu.Unlock()
		return nil, cfg, fmt.Sprintf("Failed to start %s: %v", cfg.Name, err)
	}

	if err := client.Initialize(initCtx, pathToURI(m.repoRoot)); err != nil {
		shutCtx, shutCancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		_ = client.Shutdown(shutCtx)
		shutCancel()
		if !m.isClosed() {
			mc.mu.Lock()
			mc.lastError = err.Error()
			mc.mu.Unlock()
		}
		return nil, cfg, fmt.Sprintf("Failed to initialize %s: %v", cfg.Name, err)
	}

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		shutCtx, shutCancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		_ = client.Shutdown(shutCtx)
		shutCancel()
		return nil, cfg, "LSP manager is closed"
	}
	mc.mu.Lock()
	mc.client = client
	mc.openedDocs = make(map[string]docState)
	mc.lastError = ""
	mc.starting = false
	mc.mu.Unlock()
	m.mu.Unlock()
	return mc, cfg, ""
}

func (m *Manager) syncDocument(mc *managedClient, absPath, lang string) (string, error) {
	data, err := os.ReadFile(absPath)
	if err != nil {
		return "", err
	}
	content := string(data)
	uri := pathToURI(absPath)

	mc.mu.Lock()
	defer mc.mu.Unlock()

	if mc.client == nil || !mc.client.Alive() {
		return "", errors.New("language server is not running")
	}

	prev, opened := mc.openedDocs[uri]
	if !opened {
		if err := mc.client.DidOpen(uri, lang, 1, content); err != nil {
			return "", err
		}
		mc.openedDocs[uri] = docState{version: 1, content: content}
		return uri, nil
	}

	if prev.content != content {
		nextVersion := prev.version + 1
		if err := mc.client.DidChange(uri, nextVersion, content); err != nil {
			return "", err
		}
		mc.openedDocs[uri] = docState{version: nextVersion, content: content}
	}
	return uri, nil
}

func (m *Manager) convertLocation(loc Location) LocationItem {
	absPath := uriToPath(loc.URI)
	line := loc.Range.Start.Line + 1
	endLine := loc.Range.End.Line + 1
	if line < 1 {
		line = 1
	}
	if endLine < line {
		endLine = line
	}

	item := LocationItem{
		File:         absPath,
		Line:         line,
		Character:    loc.Range.Start.Character,
		EndLine:      endLine,
		EndCharacter: loc.Range.End.Character,
		Snippet:      readLineSnippet(absPath, line),
	}

	if absPath != "" {
		if rel, err := filepath.Rel(m.repoRoot, absPath); err == nil && !strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel) {
			item.File = filepath.ToSlash(rel)
			item.InRepo = true
		}
	}
	return item
}

func (m *Manager) Close() {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.closed = true
	cancelBase := m.baseCancel
	m.mu.Unlock()

	if cancelBase != nil {
		cancelBase()
	}
	m.warmupWG.Wait()

	m.mu.Lock()
	clients := make([]*managedClient, 0, len(m.clients))
	for _, mc := range m.clients {
		clients = append(clients, mc)
	}
	m.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for _, mc := range clients {
		mc.mu.Lock()
		c := mc.client
		mc.client = nil
		mc.starting = false
		mc.mu.Unlock()
		if c != nil {
			_ = c.Shutdown(ctx)
		}
	}
}

func pathToURI(absPath string) string {
	slashed := filepath.ToSlash(absPath)
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed
	}
	u := url.URL{
		Scheme: "file",
		Path:   slashed,
	}
	return u.String()
}

func uriToPath(uri string) string {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" {
		return uri
	}
	p := u.Path
	if len(p) >= 3 && p[0] == '/' && p[2] == ':' {
		p = p[1:]
	}
	return filepath.FromSlash(p)
}

func readLineSnippet(absPath string, line int) string {
	if absPath == "" || line < 1 {
		return ""
	}
	f, err := os.Open(absPath)
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	current := 0
	for scanner.Scan() {
		current++
		if current == line {
			return strings.TrimSpace(scanner.Text())
		}
	}
	return ""
}
