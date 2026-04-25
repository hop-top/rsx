package config

import (
	"os"
	"path/filepath"
	"time"

	"hop.top/kit/go/core/config"
	"hop.top/kit/go/core/xdg"
	"hop.top/rsx/internal/version"
	"gopkg.in/yaml.v3"
)

type AIConfig struct {
	Enabled        bool `yaml:"enabled"`
	Summary        bool `yaml:"summary"`
	Recommendation bool `yaml:"recommendation"`
	FAQ            bool `yaml:"faq"`
}

type CacheConfig struct {
	Path string        `yaml:"path"`
	TTL  time.Duration `yaml:"ttl"`
}

type Config struct {
	Version       string             `yaml:"-"`
	GitHubToken   string             `yaml:"github_token"`
	OpenAIKey     string             `yaml:"openai_key"`
	DefaultMode   string             `yaml:"default_mode"`
	DefaultPolicy string             `yaml:"default_policy"`
	AI            AIConfig           `yaml:"ai"`
	Cache         CacheConfig        `yaml:"cache"`
	Checks        map[string]bool    `yaml:"checks"`
	Multipliers   map[string]float64 `yaml:"multipliers"`
}

func Default() Config {
	cacheDir := cacheBaseDir()
	return Config{
		Version:       version.Short(),
		DefaultMode:   "quick",
		DefaultPolicy: "balanced",
		AI: AIConfig{
			Enabled:        false,
			Summary:        true,
			Recommendation: true,
			FAQ:            true,
		},
		Cache: CacheConfig{
			Path: filepath.Join(cacheDir, "rsx", "cache.db"),
			TTL:  24 * time.Hour,
		},
		Checks: map[string]bool{},
		Multipliers: map[string]float64{
			"security": 1,
		},
	}
}

func configOptions() config.Options {
	userPath, _ := xdg.ConfigDir("rsx")
	return config.Options{
		UserConfigPath: filepath.Join(userPath, "config.yaml"),
		EnvOverride: func(v any) {
			cfg := v.(*Config)
			if tok := os.Getenv("GITHUB_TOKEN"); tok != "" {
				cfg.GitHubToken = tok
			}
			if key := os.Getenv("OPENAI_API_KEY"); key != "" {
				cfg.OpenAIKey = key
				cfg.AI.Enabled = true
			}
			if path := os.Getenv("RSX_CACHE_PATH"); path != "" {
				cfg.Cache.Path = path
			}
		},
	}
}

func Load() (Config, error) {
	cfg := Default()
	err := config.Load(&cfg, configOptions())
	return cfg, err
}

func Save(cfg Config) (string, error) {
	opts := configOptions()
	path := opts.UserConfigPath

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}

	// For saving the whole struct, we still use yaml.Marshal for now
	// as kit/config.Set is for dotted keys.
	// We use kit/config to Load, which is the important part for layering.
	// But let's try to use kit/config.Set for SetKey below.
	
	// Implementation note: kit/config doesn't have a SaveFullStruct yet,
	// so we use a simple write for the user config file.
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func SetKey(key, value string) error {
	return config.Set(key, value, config.ScopeUser, configOptions())
}

func cacheBaseDir() string {
	if v := os.Getenv("XDG_CACHE_HOME"); v != "" {
		return v
	}
	dir, _ := xdg.CacheDir("rsx")
	return filepath.Dir(dir)
}
