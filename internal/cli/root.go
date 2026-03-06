package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"hop.top/rsx/internal/analyze"
	"hop.top/rsx/internal/cache"
	"hop.top/rsx/internal/config"
)

type App struct {
	Config  config.Config
	Store   *cache.Store
	Service *analyze.Service
}

func NewApp() (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	store, err := cache.Open(cfg.Cache.Path, cfg.Cache.TTL)
	if err != nil {
		return nil, err
	}
	return &App{
		Config:  cfg,
		Store:   store,
		Service: analyze.New(cfg, store),
	}, nil
}

func NewRootCmd() (*cobra.Command, error) {
	app, err := NewApp()
	if err != nil {
		return nil, err
	}
	return newRootCmdWithApp(app), nil
}

func newRootCmdWithApp(app *App) *cobra.Command {
	analyzeFlags := analyzeFlagValues{
		mode:    app.Config.DefaultMode,
		profile: app.Config.DefaultPolicy,
	}

	root := &cobra.Command{
		Use:           "rsx",
		Short:         "Repo Signal Extraction CLI",
		Long:          "Extract trust signals from repositories before you adopt them.",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			return runAnalyze(cmd, app, args, analyzeFlags)
		},
	}

	addAnalyzeFlags(root, &analyzeFlags)

	root.AddCommand(
		newAnalyzeCmd(app),
		newAuditCmd(app),
		newExplainCmd(app),
		newBrowseCmd(app),
		newCompareCmd(app),
		newPolicyCmd(app),
		newConfigCmd(app),
	)
	return root
}

func Execute() {
	cmd, err := NewRootCmd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
