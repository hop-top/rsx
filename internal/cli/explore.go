package cli

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"hop.top/rsx/internal/tui"
)

func newBrowseCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "browse",
		Short: "Browse cached analyses in a TUI",
		RunE: func(cmd *cobra.Command, args []string) error {
			items, err := app.Store.List(cmd.Context())
			if err != nil {
				return err
			}
			_, err = tea.NewProgram(tui.New(items), tea.WithAltScreen()).Run()
			return err
		},
	}
}
