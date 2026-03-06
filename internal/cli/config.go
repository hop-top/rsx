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

	initCmd := &cobra.Command{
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
	cmd.AddCommand(initCmd)
	return cmd
}
