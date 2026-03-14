package gnom

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultFileConfig(t *testing.T) {
	cfg := DefaultFileConfig()

	if cfg.MaxWorkers != 0 {
		t.Errorf("MaxWorkers = %d, want 0", cfg.MaxWorkers)
	}
	if cfg.Incremental != false {
		t.Errorf("Incremental = %v, want false", cfg.Incremental)
	}
	if cfg.Enrichment == nil {
		t.Fatal("Enrichment is nil")
	}
	if cfg.Enrichment.MinScore != DefaultMinScore {
		t.Errorf("MinScore = %d, want %d", cfg.Enrichment.MinScore, DefaultMinScore)
	}
	if cfg.Enrichment.Concurrency != DefaultConcurrency {
		t.Errorf("Concurrency = %d, want %d", cfg.Enrichment.Concurrency, DefaultConcurrency)
	}
	if cfg.Enrichment.TokenBudget != DefaultTokenBudget {
		t.Errorf("TokenBudget = %d, want %d", cfg.Enrichment.TokenBudget, DefaultTokenBudget)
	}
	if cfg.Hooks == nil {
		t.Fatal("Hooks is nil")
	}
	if cfg.Hooks.Concurrency.PostParse != 1 {
		t.Errorf("PostParse concurrency = %d, want 1", cfg.Hooks.Concurrency.PostParse)
	}
}

func TestLoadConfig(t *testing.T) {
	content := `{
		"repo_path": "./test-repo",
		"languages": ["go", "python"],
		"max_workers": 8,
		"incremental": true,
		"enrichment": {
			"enabled": true,
			"provider": "anthropic",
			"min_score": 7,
			"concurrency": 4
		}
	}`

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}

	if cfg.RepoPath != "./test-repo" {
		t.Errorf("RepoPath = %q, want ./test-repo", cfg.RepoPath)
	}
	if len(cfg.Languages) != 2 {
		t.Errorf("Languages len = %d, want 2", len(cfg.Languages))
	}
	if cfg.MaxWorkers != 8 {
		t.Errorf("MaxWorkers = %d, want 8", cfg.MaxWorkers)
	}
	if !cfg.Incremental {
		t.Error("Incremental = false, want true")
	}
	if cfg.Enrichment == nil {
		t.Fatal("Enrichment is nil")
	}
	if cfg.Enrichment.MinScore != 7 {
		t.Errorf("MinScore = %d, want 7", cfg.Enrichment.MinScore)
	}
	if cfg.Enrichment.Concurrency != 4 {
		t.Errorf("Concurrency = %d, want 4", cfg.Enrichment.Concurrency)
	}
}

func TestExpandEnvVars(t *testing.T) {
	os.Setenv("GNOM_TEST_VAR", "testvalue")
	defer os.Unsetenv("GNOM_TEST_VAR")

	tests := []struct {
		input    string
		expected string
	}{
		{"${GNOM_TEST_VAR}", "testvalue"},
		{"$GNOM_TEST_VAR", "testvalue"},
		{"prefix_${GNOM_TEST_VAR}_suffix", "prefix_testvalue_suffix"},
		{"no vars here", "no vars here"},
		{"${UNDEFINED_VAR}", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := expandEnvVars(tt.input)
			if result != tt.expected {
				t.Errorf("expandEnvVars(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestApplyDefaults(t *testing.T) {
	cfg := &FileConfig{
		Enrichment: &EnrichmentSpec{
			MinScore:    0,
			Concurrency: 0,
			TokenBudget: 0,
		},
	}

	applyDefaults(cfg)

	if cfg.Enrichment.MinScore != DefaultMinScore {
		t.Errorf("MinScore = %d, want %d", cfg.Enrichment.MinScore, DefaultMinScore)
	}
	if cfg.Enrichment.Concurrency != DefaultConcurrency {
		t.Errorf("Concurrency = %d, want %d", cfg.Enrichment.Concurrency, DefaultConcurrency)
	}
	if cfg.Enrichment.TokenBudget != DefaultTokenBudget {
		t.Errorf("TokenBudget = %d, want %d", cfg.Enrichment.TokenBudget, DefaultTokenBudget)
	}
}

func TestApplyDefaults_NilEnrichment(t *testing.T) {
	cfg := &FileConfig{
		Enrichment: nil,
	}

	applyDefaults(cfg)

	if cfg.Enrichment != nil {
		t.Error("Enrichment should remain nil")
	}
}

func TestHookDefinition_TimeoutDuration(t *testing.T) {
	tests := []struct {
		name     string
		hook     HookDefinition
		expected string
	}{
		{"default", HookDefinition{}, "30s"},
		{"from timeout", HookDefinition{Timeout: DefaultTimeout * 2}, "1m0s"},
		{"from timeout_s", HookDefinition{TimeoutS: 60}, "1m0s"},
		{"timeout takes precedence", HookDefinition{Timeout: DefaultTimeout, TimeoutS: 120}, "30s"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.hook.TimeoutDuration().String()
			if result != tt.expected {
				t.Errorf("TimeoutDuration() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestLoadConfigWithAutoDetect_ExplicitPath(t *testing.T) {
	content := `{"repo_path": "./explicit"}`

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := LoadConfigWithAutoDetect(configPath)
	if err != nil {
		t.Fatalf("LoadConfigWithAutoDetect: %v", err)
	}

	if cfg.RepoPath != "./explicit" {
		t.Errorf("RepoPath = %q, want ./explicit", cfg.RepoPath)
	}
}

func TestLoadConfigWithAutoDetect_NoConfig(t *testing.T) {
	cfg, err := LoadConfigWithAutoDetect("")
	if err != nil {
		t.Fatalf("LoadConfigWithAutoDetect: %v", err)
	}

	if cfg.Enrichment.MinScore != DefaultMinScore {
		t.Errorf("MinScore = %d, want %d", cfg.Enrichment.MinScore, DefaultMinScore)
	}
}
