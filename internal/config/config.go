package config

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/spf13/viper"
)

const defaultConfigBody = `version: 1
project: marcus-code

provider:
  default: mock
  fallback: ollama

providers:
  anthropic-go:
    type: anthropic
    model: claude-sonnet-latest
    api_key_env: ANTHROPIC_API_KEY

  openai:
    type: openai_compatible
    base_url: https://api.openai.com/v1
    api_key_env: OPENAI_API_KEY
    model: gpt-4.1-mini
    mode: chat_completions

  ollama:
    type: ollama
    base_url: http://localhost:11434
    model: llama3.1
    mode: chat

permissions:
  default_write_policy: ask
  default_shell_policy: ask

tracing:
  enabled: true
  store: sqlite
`

type Config struct {
	Version     int                            `mapstructure:"version"`
	Project     string                         `mapstructure:"project"`
	Provider    ProviderDefaults               `mapstructure:"provider"`
	Providers   map[string]NamedProviderConfig `mapstructure:"providers"`
	Permissions PermissionConfig               `mapstructure:"permissions"`
	Tracing     TracingConfig                  `mapstructure:"tracing"`
	ConfigPath  string                         `mapstructure:"-"`
	ProjectRoot string                         `mapstructure:"-"`
}

type ProviderDefaults struct {
	Default  string `mapstructure:"default"`
	Fallback string `mapstructure:"fallback"`
}

type NamedProviderConfig struct {
	Type      string `mapstructure:"type"`
	BaseURL   string `mapstructure:"base_url"`
	APIKeyEnv string `mapstructure:"api_key_env"`
	Model     string `mapstructure:"model"`
	Mode      string `mapstructure:"mode"`
}

type PermissionConfig struct {
	DefaultWritePolicy string   `mapstructure:"default_write_policy"`
	DefaultShellPolicy string   `mapstructure:"default_shell_policy"`
	AllowReadPaths     []string `mapstructure:"allow_read_paths"`
	DenyReadPaths      []string `mapstructure:"deny_read_paths"`
	DenyCommands       []string `mapstructure:"deny_commands"`
}

type TracingConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Store   string `mapstructure:"store"`
}

func Load(_ context.Context) (*Config, error) {
	projectRoot, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	cfgPath := filepath.Join(projectRoot, ".marcus", "marcus.yaml")
	if _, err := os.Stat(cfgPath); errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(cfgPath, []byte(defaultConfigBody), 0o644); err != nil {
			return nil, err
		}
	}

	v := viper.New()
	v.SetConfigFile(cfgPath)
	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	cfg.ConfigPath = cfgPath
	cfg.ProjectRoot = projectRoot
	if cfg.Provider.Default == "" {
		cfg.Provider.Default = "mock"
	}
	return &cfg, nil
}

func InitProjectConfig() (string, error) {
	projectRoot, err := os.Getwd()
	if err != nil {
		return "", err
	}
	cfgPath := filepath.Join(projectRoot, ".marcus", "marcus.yaml")
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		return "", err
	}
	if _, err := os.Stat(cfgPath); err == nil {
		return cfgPath, nil
	}
	if err := os.WriteFile(cfgPath, []byte(defaultConfigBody), 0o644); err != nil {
		return "", err
	}
	return cfgPath, nil
}

func GlobalConfigDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".marcus"
	}
	if runtime.GOOS == "windows" {
		return filepath.Join(home, ".marcus")
	}
	return filepath.Join(home, ".marcus")
}

func (c *Config) DatabasePath() string {
	return filepath.Join(c.ProjectRoot, ".marcus", "marcus.db")
}

func (c *Config) ProviderConfig(name string) (NamedProviderConfig, error) {
	p, ok := c.Providers[name]
	if !ok {
		return NamedProviderConfig{}, fmt.Errorf("provider %q not configured", name)
	}
	return p, nil
}
