package gnom

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	DefaultMinScore    = 6
	DefaultConcurrency = 1
	DefaultTokenBudget = 4000
	DefaultMaxFileSize = 512 * 1024
	DefaultTimeout     = 30 * time.Second
)

type FileConfig struct {
	RepoPath     string              `json:"repo_path"`
	OutputDir    string              `json:"output_dir"`
	Languages    []string            `json:"languages"`
	SkipPatterns []string            `json:"skip_patterns"`
	MaxWorkers   int                 `json:"max_workers"`
	Incremental  bool                `json:"incremental"`
	Enrichment   *EnrichmentSpec     `json:"enrichment"`
	Hooks        *HookSpec           `json:"hooks"`
}

type EnrichmentSpec struct {
	Enabled          bool              `json:"enabled"`
	Provider         string            `json:"provider"`
	APIKey           string            `json:"api_key"`
	Model            string            `json:"model"`
	LLMBaseURL       string            `json:"llm_base_url"`
	MinScore         int               `json:"min_score"`
	Concurrency      int               `json:"concurrency"`
	TokenBudget      int               `json:"token_budget"`
	PromptTemplate   string            `json:"prompt_template"`
	OutputValidation *OutputValidation `json:"output_validation"`
}

type HookSpec struct {
	PostParse   *HookDefinition       `json:"post_parse"`
	PostBuild   *HookDefinition       `json:"post_build"`
	CustomScore *HookDefinition       `json:"custom_score"`
	Concurrency HookConcurrencyConfig `json:"concurrency"`
}

type HookDefinition struct {
	Type     string        `json:"type"`
	Command  string        `json:"command"`
	Args     []string      `json:"args"`
	Timeout  time.Duration `json:"timeout"`
	TimeoutS int           `json:"timeout_s"`
}

func (h *HookDefinition) TimeoutDuration() time.Duration {
	if h.Timeout > 0 {
		return h.Timeout
	}
	if h.TimeoutS > 0 {
		return time.Duration(h.TimeoutS) * time.Second
	}
	return DefaultTimeout
}

func DefaultFileConfig() *FileConfig {
	return &FileConfig{
		MaxWorkers: 0,
		Incremental: false,
		Enrichment: &EnrichmentSpec{
			Enabled:     false,
			Provider:    "anthropic",
			MinScore:    DefaultMinScore,
			Concurrency: DefaultConcurrency,
			TokenBudget: DefaultTokenBudget,
		},
		Hooks: &HookSpec{
			Concurrency: HookConcurrencyConfig{
				PostParse:   1,
				PostBuild:   1,
				PostEnrich:  DefaultConcurrency,
			},
		},
	}
}

func LoadConfig(path string) (*FileConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	data = []byte(expandEnvVars(string(data)))

	var cfg FileConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	applyDefaults(&cfg)

	return &cfg, nil
}

func applyDefaults(cfg *FileConfig) {
	if cfg.Enrichment != nil {
		if cfg.Enrichment.MinScore == 0 {
			cfg.Enrichment.MinScore = DefaultMinScore
		}
		if cfg.Enrichment.Concurrency == 0 {
			cfg.Enrichment.Concurrency = DefaultConcurrency
		}
		if cfg.Enrichment.TokenBudget == 0 {
			cfg.Enrichment.TokenBudget = DefaultTokenBudget
		}
	}
}

var envVarRegex = regexp.MustCompile(`\$\{([^}]+)\}|\$([A-Za-z_][A-Za-z0-9_]*)`)

func expandEnvVars(s string) string {
	return envVarRegex.ReplaceAllStringFunc(s, func(match string) string {
		var name string
		if strings.HasPrefix(match, "${") {
			name = match[2 : len(match)-1]
		} else {
			name = match[1:]
		}
		return os.Getenv(name)
	})
}

func LoadConfigFromPath(path string) (*FileConfig, error) {
	if path == "" {
		return nil, nil
	}
	return LoadConfig(path)
}

func FindAutoDetectConfig() (*FileConfig, error) {
	execPath, err := os.Executable()
	if err != nil {
		return nil, nil
	}
	execDir := filepath.Dir(execPath)
	configPath := filepath.Join(execDir, "gnom_config.json")

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, nil
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("auto-detected config at %s is invalid: %w", configPath, err)
	}

	return cfg, nil
}

func LoadConfigWithAutoDetect(explicitPath string) (*FileConfig, error) {
	if explicitPath != "" {
		return LoadConfig(explicitPath)
	}

	cfg, err := FindAutoDetectConfig()
	if err != nil {
		return nil, err
	}
	if cfg != nil {
		return cfg, nil
	}

	return DefaultFileConfig(), nil
}
