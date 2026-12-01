package server

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigLoadAndSave(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "config-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	t.Setenv("REVIEW_CONFIG_DIR", tempDir)

	s := &Server{repoRoot: tempDir}

	cfg := s.loadConfig()
	if cfg.ViewMode != "line-by-line" || cfg.DiffMode != "all" || cfg.SidebarOpen == nil || !*cfg.SidebarOpen || cfg.SidebarWidth != 290 || cfg.ContextLines != 3 || cfg.WrapLines == nil || !*cfg.WrapLines {
		t.Fatalf("Expected default config line-by-line/all with sidebar open, width 290, context 3, wrapLines true, got %+v", cfg)
	}

	falseVal := false
	newCfg := AppConfig{
		ViewMode:     "side-by-side",
		DiffMode:     "staged",
		SidebarOpen:  &falseVal,
		SidebarWidth: 420,
		ContextLines: 25,
		WrapLines:    &falseVal,
	}
	if err := s.saveConfig(newCfg); err != nil {
		t.Fatalf("Failed to save config: %v", err)
	}

	configFile := filepath.Join(tempDir, ConfigAppDirName, ConfigFileName)
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		t.Fatalf("Config file was not created in user config dir: %s", configFile)
	}

	loaded := s.loadConfig()
	if loaded.ViewMode != "side-by-side" || loaded.DiffMode != "staged" || loaded.SidebarOpen == nil || *loaded.SidebarOpen != false || loaded.SidebarWidth != 420 || loaded.ContextLines != 25 || loaded.WrapLines == nil || *loaded.WrapLines != false {
		t.Fatalf("Expected loaded config to match, got %+v", loaded)
	}

	trueVal := true
	codebaseCfg := AppConfig{DiffMode: "codebase", WrapLines: &trueVal}
	if err := s.saveConfig(codebaseCfg); err != nil {
		t.Fatalf("Failed to save codebase config: %v", err)
	}
	loadedCodebase := s.loadConfig()
	if loadedCodebase.DiffMode != "codebase" || loadedCodebase.WrapLines == nil || !*loadedCodebase.WrapLines {
		t.Fatalf("Expected DiffMode 'codebase' and WrapLines true, got %+v", loadedCodebase)
	}
}
