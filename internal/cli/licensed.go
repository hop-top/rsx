package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	kitcli "hop.top/kit/go/console/cli"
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

// cacheResult is the structured form of `rsx licensed cache`.
type cacheResult struct {
	Path         string `json:"path"`
	Mode         string `json:"mode"`
	Policy       string `json:"policy"`
	Dependencies int    `json:"dependencies"`
	Manifests    int    `json:"manifests"`
}

func newCacheCmd(app *App) *cobra.Command {
	var mode, profile string
	var refresh bool

	cmd := &cobra.Command{
		Use:   "cache [path]",
		Short: "Cache dependency analysis results (supports NuGet obj directory)",
		Long: "Scan dependency manifests under a local path and warm the rsx " +
			"analysis cache for every discovered dependency, mirroring the " +
			"licensed cache workflow.",
		Args: cobra.MaximumNArgs(1),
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
			doc := cacheResult{Path: path, Mode: mode, Policy: profile, Dependencies: len(result.Analyses), Manifests: len(result.Manifests)}
			return app.emit(cmd, doc, func() string {
				return fmt.Sprintf("cached %d dependencies from %d manifests", doc.Dependencies, doc.Manifests)
			})
		},
	}
	kitcli.SetSideEffect(cmd, kitcli.SideEffectWriteLocal)
	kitcli.SetIdempotency(cmd, kitcli.IdempotencyYes)
	cmd.Flags().StringVar(&mode, "mode", app.Config.DefaultMode, "analysis mode")
	cmd.Flags().StringVarP(&profile, "policy-profile", "P", app.Config.DefaultPolicy, "policy profile")
	cmd.Flags().BoolVar(&refresh, "refresh", false, "bypass cache")
	return cmd
}

func newStatusCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status [path]",
		Short: "Check dependency status (alias for audit)",
		Long: "Audit dependency manifests under a local path and report scores " +
			"and policy outcomes. Alias for `rsx audit` matching the licensed " +
			"status workflow.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			auditCmd := newAuditCmd(app)
			return auditCmd.RunE(cmd, args)
		},
	}
	kitcli.SetSideEffect(cmd, kitcli.SideEffectRead)
	kitcli.SetIdempotency(cmd, kitcli.IdempotencyYes)
	return cmd
}
