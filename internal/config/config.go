package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type AIConfig struct {
	Enabled        bool `json:"enabled"`
	Summary        bool `json:"summary"`
	Recommendation bool `json:"recommendation"`
	FAQ            bool `json:"faq"`
}

type CacheConfig struct {
	Path string        `json:"path"`
	TTL  time.Duration `json:"ttl"`
}

type Config struct {
	GitHubToken   string             `json:"github_token"`
	OpenAIKey     string             `json:"openai_key"`
	DefaultMode   string             `json:"default_mode"`
	DefaultPolicy string             `json:"default_policy"`
	AI            AIConfig           `json:"ai"`
	Cache         CacheConfig        `json:"cache"`
	Checks        map[string]bool    `json:"checks"`
	Multipliers   map[string]float64 `json:"multipliers"`
}

func Default() Config {
	cacheDir := cacheBaseDir()
	return Config{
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

func configPath() string {
	if v := os.Getenv("RSX_CONFIG_PATH"); v != "" {
		return v
	}
	configDir := configBaseDir()
	return filepath.Join(configDir, "rsx", "config.json")
}

func Load() (Config, error) {
	cfg := Default()
	path := configPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			applyEnv(&cfg)
			return cfg, nil
		}
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	applyEnv(&cfg)
	return cfg, nil
}

func Save(cfg Config) (string, error) {
	path := configPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func applyEnv(cfg *Config) {
	if v := os.Getenv("GITHUB_TOKEN"); v != "" {
		cfg.GitHubToken = v
	}
	if v := os.Getenv("OPENAI_API_KEY"); v != "" {
		cfg.OpenAIKey = v
		cfg.AI.Enabled = true
	}
	if v := os.Getenv("RSX_CACHE_PATH"); v != "" {
		cfg.Cache.Path = v
	}
}

func cacheBaseDir() string {
	if v := os.Getenv("XDG_CACHE_HOME"); v != "" {
		return v
	}
	cacheDir, _ := os.UserCacheDir()
	return cacheDir
}

func configBaseDir() string {
	if v := os.Getenv("XDG_CONFIG_HOME"); v != "" {
		return v
	}
	configDir, _ := os.UserConfigDir()
	return configDir
}
