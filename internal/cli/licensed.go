package cli

import (
	"github.com/spf13/cobra"
)

func newLicensedCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "licensed",
		Short: "Commands for compatibility with licensed-style workflows",
	}

	cmd.AddCommand(
		newCacheCmd(app),
		newStatusCmd(app),
	)

	return cmd
}

func newCacheCmd(app *App) *cobra.Command {
	var mode, profile string
	var refresh bool

	cmd := &cobra.Command{
		Use:   "cache [path]",
		Short: "Cache dependency analysis results (supports NuGet obj directory)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "."
			if len(args) == 1 {
				path = args[0]
			}
			app.Logger.Info("caching dependencies", "path", path, "mode", mode, "policy", profile)
			result, err := app.Service.Scan(cmd.Context(), path, mode, profile, refresh)
			if err != nil {
				return err
			}
			app.Logger.Info("successfully cached dependencies", "count", len(result.Analyses), "manifests", len(result.Manifests))
			return nil
		},
	}
	cmd.Flags().StringVar(&mode, "mode", app.Config.DefaultMode, "analysis mode")
	cmd.Flags().StringVar(&profile, "policy", app.Config.DefaultPolicy, "policy profile")
	cmd.Flags().BoolVar(&refresh, "refresh", false, "bypass cache")
	return cmd
}

func newStatusCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "status [path]",
		Short: "Check dependency status (alias for audit)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			auditCmd := newAuditCmd(app)
			return auditCmd.RunE(cmd, args)
		},
	}
}
