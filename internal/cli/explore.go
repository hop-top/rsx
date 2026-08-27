package cli

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	kitcli "hop.top/kit/go/console/cli"
	"hop.top/rsx/internal/tui"
)

func newBrowseCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "browse",
		Short: "Browse cached analyses in a TUI",
		Long: "Open an interactive terminal UI listing every analysis stored in " +
			"the local cache, with drill-down into individual results.",
		RunE: func(cmd *cobra.Command, args []string) error {
			items, err := app.Store.List(cmd.Context())
			if err != nil {
				return err
			}
			_, err = tea.NewProgram(tui.New(items), tea.WithAltScreen()).Run()
			return err
		},
	}
	kitcli.SetSideEffect(cmd, kitcli.SideEffectInteractive)
	kitcli.SetIdempotency(cmd, kitcli.IdempotencyYes)
	kitcli.SetTopLevelVerb(cmd)
	return cmd
}
