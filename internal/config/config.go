package config

import (
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
	"hop.top/kit/go/core/config"
	"hop.top/kit/go/core/xdg"
	"hop.top/kit/go/storage/secret"
	_ "hop.top/kit/go/storage/secret/env"
	"hop.top/rsx/internal/version"
)

type AIConfig struct {
	Enabled        bool   `yaml:"enabled"`
	LLM            string `yaml:"llm"` // kit URI e.g. openai://gpt-4o
	Summary        bool   `yaml:"summary"`
	Recommendation bool   `yaml:"recommendation"`
	FAQ            bool   `yaml:"faq"`
}

const (
	ModeQuick = "quick"
	ModeDeep  = "deep"
)

type CacheConfig struct {
	Path string        `yaml:"path"`
	TTL  time.Duration `yaml:"ttl"`
}

type Config struct {
	Version          string             `yaml:"-"`
	DefaultMode      string             `yaml:"default_mode"`
	DefaultPolicy    string             `yaml:"default_policy"`
	ScorecardTimeout time.Duration      `yaml:"scorecard_timeout"`
	AI               AIConfig           `yaml:"ai"`
	Cache            CacheConfig        `yaml:"cache"`
	Secrets          secret.Config      `yaml:"secrets"`
	Checks           map[string]bool    `yaml:"checks"`
	Multipliers      map[string]float64 `yaml:"multipliers"`
}

func Default() Config {
	cacheDir := cacheBaseDir()
	return Config{
		Version:          version.Short(),
		DefaultMode:      ModeQuick,
		DefaultPolicy:    "balanced",
		ScorecardTimeout: 30 * time.Second,
		AI: AIConfig{
			Enabled:        false,
			LLM:            "openai://gpt-4o",
			Summary:        true,
			Recommendation: true,
			FAQ:            true,
		},
		Cache: CacheConfig{
			Path: filepath.Join(cacheDir, "rsx", "cache.db"),
			TTL:  24 * time.Hour,
		},
		Secrets: secret.Config{
			Backend: "env",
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

// ResolvedPaths returns the config resolution chain Load actually
// consults, highest-precedence first. The chain is derived from the
// same Options Load uses, so `rsx config path`/`paths` can never
// drift from what Load reads: only slots configOptions populates
// appear, and empty slots are skipped exactly as Load skips them.
func ResolvedPaths() []config.ResolvedPath {
	opts := configOptions()
	rungs := []struct {
		path   string
		source string
	}{
		{opts.ProjectConfigPath, "project"},
		{opts.UserConfigPath, "user"},
		{opts.SystemConfigPath, "system"},
	}
	out := make([]config.ResolvedPath, 0, len(rungs))
	for _, r := range rungs {
		if r.path == "" {
			continue
		}
		out = append(out, config.ResolvedPath{
			Path:   r.path,
			Source: r.source,
			Exists: fileExists(r.path),
		})
	}
	return out
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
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
