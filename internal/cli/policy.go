package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"hop.top/rsx/internal/model"
	"hop.top/rsx/internal/output"
)

func newPolicyCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "policy",
		Short: "Run policy-oriented checks",
	}

	var mode, profile string
	var refresh, asJSON bool
	testCmd := &cobra.Command{
		Use:   "test <owner/repo|github-url|path>",
		Short: "Run scoring and policy gates",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := args[0]
			info, statErr := os.Stat(target)
			if statErr == nil && info.IsDir() {
				result, err := app.Service.Scan(cmd.Context(), target, mode, profile, refresh)
				if err != nil {
					return err
				}
				if err := emitPolicyResult(result, asJSON); err != nil {
					return err
				}
				if len(result.PolicyFailures) > 0 {
					os.Exit(3)
				}
				return nil
			}
			result, err := app.Service.Analyze(cmd.Context(), target, mode, profile, refresh)
			if err != nil {
				return err
			}
			if err := emitPolicyResult(result, asJSON); err != nil {
				return err
			}
			if !result.Policy.Passed {
				os.Exit(result.Policy.ExitCode)
			}
			return nil
		},
	}
	testCmd.Flags().StringVar(&mode, "mode", app.Config.DefaultMode, "analysis mode")
	testCmd.Flags().StringVar(&profile, "policy", app.Config.DefaultPolicy, "policy profile")
	testCmd.Flags().BoolVar(&refresh, "refresh", false, "bypass cache")
	testCmd.Flags().BoolVar(&asJSON, "json", false, "print JSON")
	cmd.AddCommand(testCmd)
	return cmd
}

func emitPolicyResult(result any, asJSON bool) error {
	if asJSON {
		rendered, err := output.JSON(result)
		if err != nil {
			return err
		}
		fmt.Println(rendered)
		return nil
	}
	switch typed := result.(type) {
	case model.AnalysisResult:
		fmt.Println(output.AnalysisPretty(typed))
	case model.ScanResult:
		fmt.Println(output.ScanPretty(typed))
	default:
		rendered, err := output.JSON(result)
		if err != nil {
			return err
		}
		fmt.Println(rendered)
	}
	return nil
}
