package lsp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverMasonAndOverrides(t *testing.T) {
	tmp := t.TempDir()
	masonBin := filepath.Join(tmp, "nvim", "mason", "bin")
	if err := os.MkdirAll(masonBin, 0755); err != nil {
		t.Fatalf("mkdir mason bin: %v", err)
	}

	fakeGopls := filepath.Join(masonBin, "gopls")
	if err := os.WriteFile(fakeGopls, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("write fake gopls: %v", err)
	}

	customBin := filepath.Join(tmp, "custom-py-lsp")
	if err := os.WriteFile(customBin, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("write custom python lsp: %v", err)
	}

	overrideCfg := map[string]interface{}{
		"servers": map[string]interface{}{
			"python": map[string]interface{}{
				"name":    "my-py-lsp",
				"command": customBin,
				"args":    []string{"--stdio"},
			},
			"rust": map[string]interface{}{
				"disabled": true,
			},
		},
	}
	overrideBytes, _ := json.Marshal(overrideCfg)
	overridePath := filepath.Join(tmp, "lsp.json")
	if err := os.WriteFile(overridePath, overrideBytes, 0644); err != nil {
		t.Fatalf("write override file: %v", err)
	}

	t.Setenv("XDG_DATA_HOME", tmp)
	t.Setenv("REVIEW_LSP_CONFIG", overridePath)

	res := Discover()
	if !res.MasonBinFound || res.MasonBinDir != masonBin {
		t.Fatalf("Expected Mason bin %q to be found, got dir=%q found=%v", masonBin, res.MasonBinDir, res.MasonBinFound)
	}

	goSrv, ok := res.Servers["go"]
	if !ok || !goSrv.Available || goSrv.ResolvedPath != fakeGopls || goSrv.Source != "mason" {
		t.Errorf("Expected gopls resolved from mason (%q), got %+v", fakeGopls, goSrv)
	}

	pySrv, ok := res.Servers["python"]
	if !ok || !pySrv.Available || pySrv.Name != "my-py-lsp" || pySrv.Source != "override" || pySrv.ResolvedPath != customBin {
		t.Errorf("Expected python override server, got %+v", pySrv)
	}

	if _, exists := res.Servers["rust"]; exists {
		t.Errorf("Expected disabled rust server to be omitted")
	}
}

func TestDiscoverInlineOverrideJSON(t *testing.T) {
	tmp := t.TempDir()
	fakeBin := filepath.Join(tmp, "mock-lsp")
	if err := os.WriteFile(fakeBin, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("write mock-lsp: %v", err)
	}

	inlineJSON := `{"servers":{"go":{"name":"mock-gopls","command":"` + filepath.ToSlash(fakeBin) + `","args":["--mock"]}}}`
	t.Setenv("REVIEW_LSP_CONFIG", inlineJSON)

	res := Discover()
	goSrv := res.Servers["go"]
	if !goSrv.Available || goSrv.Name != "mock-gopls" || goSrv.Source != "override" || len(goSrv.Args) != 1 || goSrv.Args[0] != "--mock" {
		t.Fatalf("Unexpected inline override result: %+v", goSrv)
	}
}
