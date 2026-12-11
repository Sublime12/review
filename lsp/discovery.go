package lsp

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type ServerConfig struct {
	Name         string   `json:"name"`
	Language     string   `json:"language"`
	Command      string   `json:"command"`
	Args         []string `json:"args,omitempty"`
	Source       string   `json:"source"`
	ResolvedPath string   `json:"resolvedPath,omitempty"`
	Available    bool     `json:"available"`
}

type DiscoveryResult struct {
	MasonBinDir   string                  `json:"masonBinDir"`
	MasonBinFound bool                    `json:"masonBinFound"`
	Servers       map[string]ServerConfig `json:"servers"`
}

type builtinServerSpec struct {
	Name      string
	Command   string
	Args      []string
	Languages []string
}

var builtinCatalog = []builtinServerSpec{
	{
		Name:      "gopls",
		Command:   "gopls",
		Languages: []string{"go"},
	},
	{
		Name:      "typescript-language-server",
		Command:   "typescript-language-server",
		Args:      []string{"--stdio"},
		Languages: []string{"typescript", "typescriptreact", "javascript", "javascriptreact"},
	},
	{
		Name:      "pyright",
		Command:   "pyright-langserver",
		Args:      []string{"--stdio"},
		Languages: []string{"python"},
	},
	{
		Name:      "basedpyright",
		Command:   "basedpyright-langserver",
		Args:      []string{"--stdio"},
		Languages: []string{"python"},
	},
	{
		Name:      "pylsp",
		Command:   "pylsp",
		Languages: []string{"python"},
	},
	{
		Name:      "rust-analyzer",
		Command:   "rust-analyzer",
		Languages: []string{"rust"},
	},
	{
		Name:      "clangd",
		Command:   "clangd",
		Languages: []string{"c", "cpp"},
	},
	{
		Name:      "lua-language-server",
		Command:   "lua-language-server",
		Languages: []string{"lua"},
	},
	{
		Name:      "zls",
		Command:   "zls",
		Languages: []string{"zig"},
	},
	{
		Name:      "bash-language-server",
		Command:   "bash-language-server",
		Args:      []string{"start"},
		Languages: []string{"shellscript"},
	},
	{
		Name:      "vscode-json-language-server",
		Command:   "vscode-json-language-server",
		Args:      []string{"--stdio"},
		Languages: []string{"json"},
	},
	{
		Name:      "yaml-language-server",
		Command:   "yaml-language-server",
		Args:      []string{"--stdio"},
		Languages: []string{"yaml"},
	},
	{
		Name:      "vscode-html-language-server",
		Command:   "vscode-html-language-server",
		Args:      []string{"--stdio"},
		Languages: []string{"html"},
	},
	{
		Name:      "vscode-css-language-server",
		Command:   "vscode-css-language-server",
		Args:      []string{"--stdio"},
		Languages: []string{"css", "scss"},
	},
	{
		Name:      "ruby-lsp",
		Command:   "ruby-lsp",
		Languages: []string{"ruby"},
	},
	{
		Name:      "jdtls",
		Command:   "jdtls",
		Languages: []string{"java"},
	},
	{
		Name:      "intelephense",
		Command:   "intelephense",
		Args:      []string{"--stdio"},
		Languages: []string{"php"},
	},
	{
		Name:      "marksman",
		Command:   "marksman",
		Args:      []string{"server"},
		Languages: []string{"markdown"},
	},
	{
		Name:      "terraform-ls",
		Command:   "terraform-ls",
		Args:      []string{"serve"},
		Languages: []string{"terraform"},
	},
	{
		Name:      "svelteserver",
		Command:   "svelteserver",
		Args:      []string{"--stdio"},
		Languages: []string{"svelte"},
	},
	{
		Name:      "vue-language-server",
		Command:   "vue-language-server",
		Args:      []string{"--stdio"},
		Languages: []string{"vue"},
	},
	{
		Name:      "elixir-ls",
		Command:   "elixir-ls",
		Languages: []string{"elixir"},
	},
	{
		Name:      "csharp-ls",
		Command:   "csharp-ls",
		Languages: []string{"csharp"},
	},
}

type overrideFile struct {
	Servers map[string]overrideEntry `json:"servers"`
}

type overrideEntry struct {
	Name     string   `json:"name"`
	Command  string   `json:"command"`
	Args     []string `json:"args"`
	Disabled bool     `json:"disabled"`
}

func Discover() DiscoveryResult {
	masonDir := resolveMasonBinDir()

	res := DiscoveryResult{
		MasonBinDir:   masonDir,
		MasonBinFound: dirExists(masonDir),
		Servers:       make(map[string]ServerConfig),
	}

	for _, spec := range builtinCatalog {
		resolved, source := resolveBinaryWithSource(spec.Command, masonDir)
		for _, lang := range spec.Languages {
			existing, exists := res.Servers[lang]
			if !exists || (!existing.Available && resolved != "") {
				res.Servers[lang] = ServerConfig{
					Name:         spec.Name,
					Language:     lang,
					Command:      spec.Command,
					Args:         cloneStrings(spec.Args),
					Source:       source,
					ResolvedPath: resolved,
					Available:    resolved != "",
				}
			}
		}
	}

	if raw := strings.TrimSpace(os.Getenv("REVIEW_LSP_CONFIG")); raw != "" {
		applyOverrides(raw, masonDir, res.Servers)
	}

	return res
}

func resolveMasonBinDir() string {
	if xdg := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); xdg != "" {
		return filepath.Join(xdg, "nvim", "mason", "bin")
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".local", "share", "nvim", "mason", "bin")
	}
	return ""
}

func dirExists(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func resolveBinaryWithSource(command, masonBinDir string) (string, string) {
	if command == "" {
		return "", "default"
	}
	if strings.ContainsRune(command, os.PathSeparator) || strings.ContainsRune(command, '/') {
		if info, err := os.Stat(command); err == nil && !info.IsDir() {
			return command, "path"
		}
		return "", "default"
	}
	if masonBinDir != "" {
		candidate := filepath.Join(masonBinDir, command)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, "mason"
		}
	}
	if p, err := exec.LookPath(command); err == nil {
		return p, "path"
	}
	return "", "default"
}

func applyOverrides(raw, masonDir string, servers map[string]ServerConfig) {
	var data []byte
	if strings.HasPrefix(raw, "{") {
		data = []byte(raw)
	} else {
		var err error
		data, err = os.ReadFile(raw)
		if err != nil {
			return
		}
	}

	var cfg overrideFile
	if err := json.Unmarshal(data, &cfg); err != nil {
		return
	}

	for key, entry := range cfg.Servers {
		lang := strings.ToLower(strings.TrimSpace(key))
		if lang == "" {
			continue
		}
		if entry.Disabled {
			delete(servers, lang)
			continue
		}
		name := entry.Name
		if name == "" {
			name = entry.Command
		}
		resolved, _ := resolveBinaryWithSource(entry.Command, masonDir)
		servers[lang] = ServerConfig{
			Name:         name,
			Language:     lang,
			Command:      entry.Command,
			Args:         cloneStrings(entry.Args),
			Source:       "override",
			ResolvedPath: resolved,
			Available:    resolved != "",
		}
	}
}

func cloneStrings(s []string) []string {
	if len(s) == 0 {
		return nil
	}
	out := make([]string, len(s))
	copy(out, s)
	return out
}
