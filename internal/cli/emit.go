package cli

import (
	"encoding/json"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	kitcli "hop.top/kit/go/console/cli"
	"hop.top/kit/go/console/output"
)

// useJSONFlag routes the legacy per-command --json flag into --format,
// so every command resolves its output through one switch.
func useJSONFlag(cmd *cobra.Command, asJSON bool) {
	if !asJSON {
		return
	}
	if f := cmd.Flags().Lookup("format"); f != nil && !f.Changed {
		_ = f.Value.Set(output.JSON)
		f.Changed = true
	}
}

// emit renders one result document. The table format prints the human
// view; every other format goes through kit's renderer so stdout is a
// single document.
func (a *App) emit(cmd *cobra.Command, data any, human func() string) error {
	if kitcli.ActiveFormat(cmd, a.Viper) == output.Table {
		if human == nil {
			return nil
		}
		return a.printHuman(cmd, human())
	}
	return output.Dispatch(cmd, a.Viper, plainDoc(cmd, a, data))
}

// printHuman writes styled text, dropping ANSI when colour is off
// (NO_COLOR, non-TTY).
func (a *App) printHuman(cmd *cobra.Command, s string) error {
	_, err := lipgloss.Fprintln(cmd.OutOrStdout(), s)
	return err
}

// plainDoc keeps json field names in every structured format: values
// are normalised through their json form for non-json formats, so
// yaml keys match json keys.
func plainDoc(cmd *cobra.Command, a *App, data any) any {
	if kitcli.ActiveFormat(cmd, a.Viper) == output.JSON {
		return data
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return data
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return data
	}
	return out
}
