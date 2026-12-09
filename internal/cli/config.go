package cli

import (
	"context"
	"fmt"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	kitcli "hop.top/kit/go/console/cli"
	kitcliconfig "hop.top/kit/go/console/cli/config"
	"hop.top/kit/go/console/output"
	"hop.top/kit/go/storage/secret"
	"hop.top/rsx/internal/config"
)

func newConfigCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage local configuration",
	}

	kitcliconfig.RegisterPathSubcommands(cmd, "rsx",
		kitcliconfig.WithResolver(configPathResolver))

	cmd.AddCommand(
		newConfigInitCmd(app),
		newConfigSetCmd(app),
		newConfigShowCmd(app),
	)
	return cmd
}

// configPathResolver adapts config.ResolvedPaths to the kit cli shape
// so `rsx config path`/`paths` report exactly the chain config.Load
// consults. rsx's chain has no cwd-dependent rungs, so the cwd
// argument is unused.
func configPathResolver(_ string) []kitcliconfig.ResolvedPath {
	raw := config.ResolvedPaths()
	out := make([]kitcliconfig.ResolvedPath, len(raw))
	for i, r := range raw {
		out[i] = kitcliconfig.ResolvedPath(r)
	}
	return out
}

// persistInitSecrets stores the tokens collected by `config init`.
// Write failures are hard errors: exiting 0 while a token was dropped
// is exactly the silent failure this guards against.
func persistInitSecrets(ctx context.Context, store secret.MutableStore, ghToken, openAIKey string) error {
	if ghToken != "" {
		if err := store.Set(ctx, "GITHUB_TOKEN", []byte(ghToken)); err != nil {
			return newSecretWriteError("GitHub token", err)
		}
	}
	if openAIKey != "" {
		if err := store.Set(ctx, "OPENAI_API_KEY", []byte(openAIKey)); err != nil {
			return newSecretWriteError("OpenAI API key", err)
		}
	}
	return nil
}

func newConfigInitCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Interactive configuration setup",
		Long: "Walk through an interactive form to set the GitHub token, OpenAI " +
			"key, default mode, and default policy, then save the result to the " +
			"rsx config file and secret store.",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			cfg := app.Config
			var ghToken, openAIKey string

			if s, err := app.Secrets.Get(ctx, "GITHUB_TOKEN"); err == nil {
				ghToken = string(s.Value)
			}
			if s, err := app.Secrets.Get(ctx, "OPENAI_API_KEY"); err == nil {
				openAIKey = string(s.Value)
			}

			form := huh.NewForm(
				huh.NewGroup(
					huh.NewInput().Title("GitHub token").Value(&ghToken),
					huh.NewInput().Title("OpenAI API key").Value(&openAIKey),
					huh.NewSelect[string]().Title("Default mode").Options(
						huh.NewOption("quick", "quick"),
						huh.NewOption("deep", "deep"),
					).Value(&cfg.DefaultMode),
					huh.NewSelect[string]().Title("Default policy").Options(
						huh.NewOption("balanced", "balanced"),
						huh.NewOption("commercial", "commercial"),
						huh.NewOption("strict-security", "strict-security"),
					).Value(&cfg.DefaultPolicy),
					huh.NewConfirm().Title("Enable AI post-processing").Value(&cfg.AI.Enabled),
				),
			)
			if kitcli.ActiveFormat(cmd, app.Viper) != output.Table {
				// keep stdout a single document: draw the form on stderr
				form = form.WithOutput(cmd.ErrOrStderr())
			}
			if err := form.Run(); err != nil {
				return err
			}

			if err := persistInitSecrets(ctx, app.Secrets, ghToken, openAIKey); err != nil {
				return err
			}

			path, err := config.Save(cfg)
			if err != nil {
				return err
			}
			return app.emit(cmd, configSaved{Path: path}, func() string {
				return fmt.Sprintf("saved config to %s", path)
			})
		},
	}
	kitcli.SetSideEffect(cmd, kitcli.SideEffectWriteLocal)
	kitcli.SetIdempotency(cmd, kitcli.IdempotencyYes)
	return cmd
}

func newConfigSetCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Set a configuration value",
		Long: "Set a single configuration key. Token keys (github_token, " +
			"openai_key) are written to the secret store; everything else goes " +
			"to the rsx config file.",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			key, value := args[0], args[1]

			switch key {
			case "github_token", "GITHUB_TOKEN":
				if err := app.Secrets.Set(ctx, "GITHUB_TOKEN", []byte(value)); err != nil {
					return newSecretWriteError("github_token", err)
				}
			case "openai_key", "OPENAI_API_KEY":
				if err := app.Secrets.Set(ctx, "OPENAI_API_KEY", []byte(value)); err != nil {
					return newSecretWriteError("openai_key", err)
				}
			default:
				if err := config.SetKey(key, value); err != nil {
					return err
				}
			}
			shown := value
			if isSecretKey(key) {
				shown = mask(value)
			}
			return app.emit(cmd, configChange{Key: key, Value: shown}, func() string {
				return fmt.Sprintf("Configured %s = %s", key, shown)
			})
		},
	}
	kitcli.SetSideEffect(cmd, kitcli.SideEffectWriteLocal)
	kitcli.SetIdempotency(cmd, kitcli.IdempotencyYes)
	return cmd
}

func newConfigShowCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show",
		Short: "Show current configuration",
		Long: "Print the effective rsx configuration, with stored secrets " +
			"masked.",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			ghToken := ""
			if s, err := app.Secrets.Get(ctx, "GITHUB_TOKEN"); err == nil {
				ghToken = string(s.Value)
			}
			openAIKey := ""
			if s, err := app.Secrets.Get(ctx, "OPENAI_API_KEY"); err == nil {
				openAIKey = string(s.Value)
			}

			doc := configView{
				GitHubToken:   mask(ghToken),
				OpenAIKey:     mask(openAIKey),
				DefaultMode:   cfg.DefaultMode,
				DefaultPolicy: cfg.DefaultPolicy,
				AIEnabled:     cfg.AI.Enabled,
			}
			return app.emit(cmd, doc, func() string {
				return fmt.Sprintf("GitHub Token: %s\nOpenAI Key:   %s\nDefault Mode: %s\nDefault Policy: %s\nAI Enabled:   %v",
					doc.GitHubToken, doc.OpenAIKey, doc.DefaultMode, doc.DefaultPolicy, doc.AIEnabled)
			})
		},
	}
	kitcli.SetSideEffect(cmd, kitcli.SideEffectRead)
	kitcli.SetIdempotency(cmd, kitcli.IdempotencyYes)
	return cmd
}

type configSaved struct {
	Path string `json:"path"`
}

type configChange struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type configView struct {
	GitHubToken   string `json:"github_token"`
	OpenAIKey     string `json:"openai_key"`
	DefaultMode   string `json:"default_mode"`
	DefaultPolicy string `json:"default_policy"`
	AIEnabled     bool   `json:"ai_enabled"`
}

func isSecretKey(key string) bool {
	switch key {
	case "github_token", "GITHUB_TOKEN", "openai_key", "OPENAI_API_KEY":
		return true
	}
	return false
}

func mask(s string) string {
	if len(s) <= 8 {
		return "****"
	}
	return s[:4] + "****" + s[len(s)-4:]
}
