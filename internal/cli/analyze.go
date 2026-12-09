package cli

import (
	"fmt"
	"os"
	"sort"
	"strings"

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
			doc := explainDoc{
				Analysis:    result,
				Vetoes:      nonNil(result.Policy.Vetoes),
				Thresholds:  nonNil(result.Policy.Thresholds),
				Explanation: result.Summary.Deterministic,
			}
			return app.emit(cmd, doc, func() string {
				return explainHuman(app, result)
			})
		},
	}
	kitcli.SetSideEffect(cmd, kitcli.SideEffectRead)
	kitcli.SetIdempotency(cmd, kitcli.IdempotencyYes)
	kitcli.SetTopLevelVerb(cmd)
	cmd.Flags().StringVar(&mode, "mode", app.Config.DefaultMode, "analysis mode")
	cmd.Flags().StringVarP(&profile, "policy-profile", "P", app.Config.DefaultPolicy, "policy profile")
	return cmd
}

// explainDoc is the structured form of `rsx explain`.
type explainDoc struct {
	Analysis    model.AnalysisResult `json:"analysis"`
	Vetoes      []string             `json:"vetoes"`
	Thresholds  []string             `json:"thresholds"`
	Explanation string               `json:"explanation"`
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func explainHuman(app *App, result model.AnalysisResult) string {
	var b strings.Builder
	b.WriteString(output.AnalysisPretty(result, app.Styles))
	b.WriteString("\n")
	b.WriteString(explainScoreDrivers(result))
	b.WriteString(explainEvidence(result))
	b.WriteString("\nPrimary explanation\n")
	if len(result.Policy.Vetoes) == 0 && len(result.Policy.Thresholds) == 0 {
		fmt.Fprintf(&b, "  - %s", result.Summary.Deterministic)
		return b.String()
	}
	for _, veto := range result.Policy.Vetoes {
		fmt.Fprintf(&b, "  - veto: %s\n", veto)
	}
	for _, threshold := range result.Policy.Thresholds {
		fmt.Fprintf(&b, "  - threshold: %s\n", threshold)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// explainScoreDrivers renders each category's weighted contribution
// to the overall score with the metrics behind it, largest
// contribution first, so the pretty path answers "why this score"
// without --json.
func explainScoreDrivers(result model.AnalysisResult) string {
	if len(result.Scores.Categories) == 0 {
		return ""
	}
	categories := make([]model.CategoryScore, 0, len(result.Scores.Categories))
	for _, category := range result.Scores.Categories {
		categories = append(categories, category)
	}
	sort.Slice(categories, func(i, j int) bool {
		ci, cj := categories[i].Score*categories[i].Weight, categories[j].Score*categories[j].Weight
		if ci != cj {
			return ci > cj
		}
		return categories[i].ID < categories[j].ID
	})

	var b strings.Builder
	b.WriteString("\nScore drivers\n")
	for _, category := range categories {
		fmt.Fprintf(&b, "  %-16s %4.1f × %.2f = %.2f", category.Label, category.Score, category.Weight, category.Score*category.Weight)
		if len(category.Metrics) > 0 {
			keys := make([]string, 0, len(category.Metrics))
			for key := range category.Metrics {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			parts := make([]string, 0, len(keys))
			for _, key := range keys {
				parts = append(parts, fmt.Sprintf("%s=%g", key, category.Metrics[key]))
			}
			fmt.Fprintf(&b, "  [%s]", strings.Join(parts, " "))
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// explainEvidence renders the provenance behind the signals: source,
// confidence, sample window, and the derivation for proxy values.
func explainEvidence(result model.AnalysisResult) string {
	if len(result.Evidence) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\nEvidence\n")
	for _, ev := range result.Evidence {
		detail := fmt.Sprintf("%s, conf %.2f", ev.Source, ev.Confidence)
		if ev.SampleWindow != "" {
			detail += ", " + ev.SampleWindow
		}
		if ev.Proxy {
			detail += ", proxy: " + ev.Method
		}
		fmt.Fprintf(&b, "  %s = %s  (%s)\n", ev.Key, ev.Value, detail)
	}
	return b.String()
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
		if err := printAnalysis(cmd, app, result, flags.asJSON, flags.asMarkdown); err != nil {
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
	useJSONFlag(cmd, flags.asJSON)
	if err := app.emit(cmd, results, func() string {
		var b strings.Builder
		b.WriteString(output.MultiAnalysisPretty(results, app.Styles))
		if flags.details {
			sort.SliceStable(results, func(i, j int) bool { return argsIndex(results[i], args) < argsIndex(results[j], args) })
			for _, result := range results {
				b.WriteString("\n\n")
				b.WriteString(output.AnalysisPretty(result, app.Styles))
			}
		}
		return b.String()
	}); err != nil {
		return err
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

func printAnalysis(cmd *cobra.Command, app *App, result any, asJSON, asMarkdown bool) error {
	useJSONFlag(cmd, asJSON)
	if asMarkdown && kitcli.ActiveFormat(cmd, app.Viper) == "table" {
		switch typed := result.(type) {
		case model.AnalysisResult:
			rendered, _ := markdown.Render(output.AnalysisMarkdown(typed), false)
			fmt.Fprint(cmd.OutOrStdout(), rendered)
			return nil
		case model.ScanResult:
			rendered, err := output.JSON(typed)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "```json")
			fmt.Fprintln(cmd.OutOrStdout(), rendered)
			fmt.Fprintln(cmd.OutOrStdout(), "```")
			return nil
		}
	}
	return app.emit(cmd, result, func() string {
		switch typed := result.(type) {
		case model.AnalysisResult:
			return output.AnalysisPretty(typed, app.Styles)
		case model.ScanResult:
			return output.ScanPretty(typed, app.Styles)
		}
		return fmt.Sprintf("%+v", result)
	})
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
			useJSONFlag(cmd, asJSON)
			return app.emit(cmd, result, func() string { return output.ComparePretty(result, app.Styles) })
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
