package cli

import (
	"fmt"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	"hop.top/rsx/internal/config"
)

func newConfigCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage local configuration",
	}

	cmd.AddCommand(
		newConfigInitCmd(app),
		newConfigSetCmd(app),
		newConfigShowCmd(app),
	)
	return cmd
}

func newConfigInitCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Interactive configuration setup",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := app.Config
			form := huh.NewForm(
				huh.NewGroup(
					huh.NewInput().Title("GitHub token").Value(&cfg.GitHubToken),
					huh.NewInput().Title("OpenAI API key").Value(&cfg.OpenAIKey),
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
			if err := form.Run(); err != nil {
				return err
			}
			path, err := config.Save(cfg)
			if err != nil {
				return err
			}
			fmt.Printf("saved config to %s\n", path)
			return nil
		},
	}
}

func newConfigSetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Set a configuration value",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key, value := args[0], args[1]
			if err := config.SetKey(key, value); err != nil {
				return err
			}
			fmt.Printf("Configured %s = %s\n", key, value)
			return nil
		},
	}
}

func newConfigShowCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show current configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			fmt.Printf("GitHub Token: %s\n", mask(cfg.GitHubToken))
			fmt.Printf("OpenAI Key:   %s\n", mask(cfg.OpenAIKey))
			fmt.Printf("Default Mode: %s\n", cfg.DefaultMode)
			fmt.Printf("Default Policy: %s\n", cfg.DefaultPolicy)
			fmt.Printf("AI Enabled:   %v\n", cfg.AI.Enabled)
			return nil
		},
	}
}

func mask(s string) string {
	if len(s) <= 8 {
		return "****"
	}
	return s[:4] + "****" + s[len(s)-4:]
}
