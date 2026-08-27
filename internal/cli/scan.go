package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	kitcli "hop.top/kit/go/console/cli"
	"hop.top/rsx/internal/output"
)

func newAuditCmd(app *App) *cobra.Command {
	var mode, profile string
	var refresh, asJSON bool

	cmd := &cobra.Command{
		Use:   "audit [path]",
		Short: "Audit local manifests and analyze dependency repos",
		Long: "Discover dependency manifests under a local path (default: the " +
			"current directory), analyze each dependency's upstream repository, " +
			"and report scores and policy outcomes.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "."
			if len(args) == 1 {
				path = args[0]
			}
			result, err := app.Service.Scan(cmd.Context(), path, mode, profile, refresh)
			if err != nil {
				return err
			}
			if asJSON {
				rendered, err := output.JSON(result)
				if err != nil {
					return err
				}
				fmt.Println(rendered)
				return nil
			}
			fmt.Println(output.ScanPretty(result, app.Styles))
			return nil
		},
	}
	kitcli.SetSideEffect(cmd, kitcli.SideEffectRead)
	kitcli.SetIdempotency(cmd, kitcli.IdempotencyYes)
	kitcli.SetTopLevelVerb(cmd)
	cmd.Flags().StringVar(&mode, "mode", app.Config.DefaultMode, "analysis mode")
	cmd.Flags().StringVarP(&profile, "policy-profile", "P", app.Config.DefaultPolicy, "policy profile")
	cmd.Flags().BoolVar(&refresh, "refresh", false, "bypass cache")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON")
	return cmd
}
