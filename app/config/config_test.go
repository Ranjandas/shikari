package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMissingDefaultReturnsDefaults(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("SHIKARI_CONFIG", "")
	t.Setenv("SHIKARI_PARALLELISM", "")
	t.Setenv("SHIKARI_SCENARIOS_REPO", "")
	t.Setenv("SHIKARI_SCENARIOS_REF", "")

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() = %v", err)
	}
	if cfg != Default() {
		t.Errorf("cfg = %+v, want %+v", cfg, Default())
	}
}

func TestLoadMissingExplicitFails(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist.yaml")

	if _, err := Load(missing); err == nil {
		t.Error("Load(missing flag) succeeded, want error")
	}

	t.Setenv("SHIKARI_CONFIG", missing)
	if _, err := Load(""); err == nil {
		t.Error("Load(missing SHIKARI_CONFIG) succeeded, want error")
	}
}

func TestLoadPrecedence(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SHIKARI_PARALLELISM", "")
	t.Setenv("SHIKARI_SCENARIOS_REPO", "")
	t.Setenv("SHIKARI_SCENARIOS_REF", "")

	defaultPath := filepath.Join(home, ".shikari", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(defaultPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(defaultPath, []byte("parallelism: 5\nscenarios:\n  repo: acme/default-scenarios\n  ref: v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Default config file overrides built-in defaults
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load(default file) = %v", err)
	}
	if cfg.Parallelism != 5 || cfg.Scenarios.Repo != "acme/default-scenarios" || cfg.Scenarios.Ref != "v1" {
		t.Errorf("default file cfg = %+v", cfg)
	}

	// SHIKARI_CONFIG overrides default config file
	envFile := filepath.Join(t.TempDir(), "env.yaml")
	if err := os.WriteFile(envFile, []byte("parallelism: 4\nscenarios:\n  repo: acme/env-scenarios\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHIKARI_CONFIG", envFile)

	cfg, err = Load("")
	if err != nil {
		t.Fatalf("Load(SHIKARI_CONFIG) = %v", err)
	}
	if cfg.Parallelism != 4 || cfg.Scenarios.Repo != "acme/env-scenarios" || cfg.Scenarios.Ref != DefaultScenariosRef {
		t.Errorf("SHIKARI_CONFIG cfg = %+v", cfg)
	}

	// --config flag overrides SHIKARI_CONFIG
	flagFile := filepath.Join(t.TempDir(), "flag.yaml")
	if err := os.WriteFile(flagFile, []byte("parallelism: 2\nscenarios:\n  ref: release\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err = Load(flagFile)
	if err != nil {
		t.Fatalf("Load(flag) = %v", err)
	}
	if cfg.Parallelism != 2 || cfg.Scenarios.Repo != DefaultScenariosRepo || cfg.Scenarios.Ref != "release" {
		t.Errorf("flag cfg = %+v", cfg)
	}

	// Env vars override config file values
	t.Setenv("SHIKARI_PARALLELISM", "7")
	t.Setenv("SHIKARI_SCENARIOS_REPO", "git@corp.example.com:platform/scenarios.git")
	t.Setenv("SHIKARI_SCENARIOS_REF", "prod")

	cfg, err = Load(flagFile)
	if err != nil {
		t.Fatalf("Load(flag+env) = %v", err)
	}
	if cfg.Parallelism != 7 || cfg.Scenarios.Repo != "git@corp.example.com:platform/scenarios.git" || cfg.Scenarios.Ref != "prod" {
		t.Errorf("env override cfg = %+v", cfg)
	}
}

func TestLoadValidationErrors(t *testing.T) {
	t.Setenv("SHIKARI_CONFIG", "")

	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{"malformed yaml", "parallelism: [unclosed", "invalid config file"},
		{"unknown top-level key", "unknown_key: 1\n", "not found"},
		{"unknown nested key", "scenarios:\n  branch: main\n", "not found"},
		{"zero parallelism", "parallelism: 0\n", "at least 1"},
		{"negative parallelism", "parallelism: -2\n", "at least 1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(p, []byte(tt.content), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := Load(p)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Load(%s) = %v, want error containing %q", tt.name, err, tt.wantErr)
			}
		})
	}
}

func TestLoadEmptyFileReturnsDefaults(t *testing.T) {
	p := filepath.Join(t.TempDir(), "empty.yaml")
	if err := os.WriteFile(p, []byte("   \n# comment\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("SHIKARI_PARALLELISM", "")
	t.Setenv("SHIKARI_SCENARIOS_REPO", "")
	t.Setenv("SHIKARI_SCENARIOS_REF", "")

	cfg, err := Load(p)
	if err != nil {
		t.Fatalf("Load(empty) = %v", err)
	}
	if cfg != Default() {
		t.Errorf("cfg = %+v, want %+v", cfg, Default())
	}
}
