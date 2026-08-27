package cli

import (
	"fmt"
	"os"
	"sort"

	"github.com/spf13/cobra"

	kitcli "hop.top/kit/go/console/cli"
	"hop.top/kit/go/console/markdown"
	"hop.top/rsx/internal/model"
	"hop.top/rsx/internal/output"
)

type analyzeFlagValues struct {
	mode       string
	profile    string
	refresh    bool
	asJSON     bool
	asMarkdown bool
	details    bool
}

func newAnalyzeCmd(app *App) *cobra.Command {
	flags := analyzeFlagValues{
		mode:    app.Config.DefaultMode,
		profile: app.Config.DefaultPolicy,
	}

	cmd := &cobra.Command{
		Use:   "analyze <owner/repo|github-url> [more repos...]",
		Short: "Analyze one or more GitHub repositories",
		Long: "Fetch signals for one or more GitHub repositories, score them, and " +
			"apply the active policy profile. Results are cached locally; use " +
			"--refresh to bypass the cache. Exits 3 when any repo fails policy.",
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAnalyze(cmd, app, args, flags)
		},
	}
	kitcli.SetSideEffect(cmd, kitcli.SideEffectRead)
	kitcli.SetIdempotency(cmd, kitcli.IdempotencyYes)
	kitcli.SetTopLevelVerb(cmd)
	addAnalyzeFlags(cmd, &flags)
	return cmd
}

func newExplainCmd(app *App) *cobra.Command {
	var mode, profile string

	cmd := &cobra.Command{
		Use:   "explain <owner/repo|github-url>",
		Short: "Explain why a repo passed, failed, or is risky",
		Long: "Analyze a repository and print the primary explanation for its " +
			"policy outcome: the vetoes and threshold breaches that drove the " +
			"pass/fail decision.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := app.Service.Analyze(cmd.Context(), args[0], mode, profile, false)
			if err != nil {
				return err
			}
			fmt.Println(output.AnalysisPretty(result, app.Styles))
			if len(result.Policy.Vetoes) == 0 && len(result.Policy.Thresholds) == 0 {
				fmt.Println("\nPrimary explanation")
				fmt.Printf("  - %s\n", result.Summary.Deterministic)
				return nil
			}
			fmt.Println("\nPrimary explanation")
			for _, veto := range result.Policy.Vetoes {
				fmt.Printf("  - veto: %s\n", veto)
			}
			for _, threshold := range result.Policy.Thresholds {
				fmt.Printf("  - threshold: %s\n", threshold)
			}
			return nil
		},
	}
	kitcli.SetSideEffect(cmd, kitcli.SideEffectRead)
	kitcli.SetIdempotency(cmd, kitcli.IdempotencyYes)
	kitcli.SetTopLevelVerb(cmd)
	cmd.Flags().StringVar(&mode, "mode", app.Config.DefaultMode, "analysis mode")
	cmd.Flags().StringVarP(&profile, "policy-profile", "P", app.Config.DefaultPolicy, "policy profile")
	return cmd
}

func addAnalyzeFlags(cmd *cobra.Command, flags *analyzeFlagValues) {
	cmd.Flags().StringVar(&flags.mode, "mode", flags.mode, "analysis mode: quick or deep")
	cmd.Flags().StringVarP(&flags.profile, "policy-profile", "P", flags.profile, "policy profile")
	cmd.Flags().BoolVar(&flags.refresh, "refresh", false, "bypass cache")
	cmd.Flags().BoolVar(&flags.asJSON, "json", false, "print JSON")
	cmd.Flags().BoolVar(&flags.asMarkdown, "markdown", false, "print Markdown")
	cmd.Flags().BoolVar(&flags.details, "details", false, "print full per-repo reports after a multi-repo summary")
}

func runAnalyze(cmd *cobra.Command, app *App, args []string, flags analyzeFlagValues) error {
	if len(args) == 1 {
		result, err := app.Service.Analyze(cmd.Context(), args[0], flags.mode, flags.profile, flags.refresh)
		if err != nil {
			return err
		}
		if err := printAnalysis(app, result, flags.asJSON, flags.asMarkdown); err != nil {
			return err
		}
		if !result.Policy.Passed {
			os.Exit(3)
		}
		return nil
	}

	results, err := app.Service.AnalyzeMany(cmd.Context(), args, flags.mode, flags.profile, flags.refresh)
	if err != nil {
		return err
	}
	if flags.asJSON {
		rendered, err := output.JSON(results)
		if err != nil {
			return err
		}
		fmt.Println(rendered)
	} else {
		fmt.Println(output.MultiAnalysisPretty(results, app.Styles))
		if flags.details {
			sort.SliceStable(results, func(i, j int) bool { return argsIndex(results[i], args) < argsIndex(results[j], args) })
			for _, result := range results {
				fmt.Println()
				fmt.Println(output.AnalysisPretty(result, app.Styles))
			}
		}
	}
	for _, result := range results {
		if !result.Policy.Passed {
			os.Exit(3)
		}
	}
	return nil
}

func argsIndex(result model.AnalysisResult, inputs []string) int {
	target := result.Repo.Owner + "/" + result.Repo.Name
	for i, input := range inputs {
		if input == target {
			return i
		}
	}
	return len(inputs)
}

func printAnalysis(app *App, result any, asJSON, asMarkdown bool) error {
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
		if asMarkdown {
			rendered, _ := markdown.Render(output.AnalysisMarkdown(typed), false)
			fmt.Print(rendered)
			return nil
		}
		fmt.Println(output.AnalysisPretty(typed, app.Styles))
	case model.ScanResult:
		if asMarkdown {
			rendered, err := output.JSON(typed)
			if err != nil {
				return err
			}
			fmt.Println("```json")
			fmt.Println(rendered)
			fmt.Println("```")
			return nil
		}
		fmt.Println(output.ScanPretty(typed, app.Styles))
	default:
		fmt.Printf("%+v\n", result)
	}
	return nil
}

func newCompareCmd(app *App) *cobra.Command {
	var mode, profile string
	var refresh, asJSON bool

	cmd := &cobra.Command{
		Use:   "compare <owner/repo> <owner/repo> [more repos...]",
		Short: "Compare repositories side by side",
		Long: "Analyze two or more repositories and render their scores and " +
			"policy outcomes in a side-by-side comparison table.",
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := app.Service.Compare(cmd.Context(), args, mode, profile, refresh)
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
			fmt.Println(output.ComparePretty(result, app.Styles))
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
