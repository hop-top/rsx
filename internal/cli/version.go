package cli

import (
	"github.com/spf13/cobra"

	kitcli "hop.top/kit/go/console/cli"
	"hop.top/rsx/internal/version"
)

type versionInfo struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Built   string `json:"built"`
}

func newVersionCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Long: "Print the rsx version, commit, and build metadata. Hidden " +
			"alias for --version.",
		Hidden: true,
		Args:   cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			info := versionInfo{Version: version.Version, Commit: version.Commit, Built: version.Date}
			return app.emit(cmd, info, func() string { return version.Detailed() })
		},
	}
	kitcli.SetSideEffect(cmd, kitcli.SideEffectRead)
	kitcli.SetIdempotency(cmd, kitcli.IdempotencyYes)
	kitcli.SetTopLevelVerb(cmd)
	return cmd
}
