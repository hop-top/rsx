package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	clog "charm.land/log/v2"

	"hop.top/kit/go/console/cli"
	"hop.top/kit/go/console/log"
	"hop.top/kit/go/core/upgrade"
	"hop.top/kit/go/runtime/bus"
	"hop.top/rsx/internal/analyze"
	"hop.top/rsx/internal/cache"
	"hop.top/rsx/internal/config"
)

type App struct {
	Config  config.Config
	Store   *cache.Store
	Service *analyze.Service
	Logger  *clog.Logger
	Bus     bus.Bus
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
		Logger:  log.New(viper.New()),
		Bus:     bus.New(),
	}, nil
}

func newTestRoot(app *App) *cli.Root {
	root := cli.New(cli.Config{
		Name:    "rsx",
		Version: app.Config.Version,
		Short:   "Repo Signal Extraction CLI",
	})

	analyzeFlags := analyzeFlagValues{
		mode:    app.Config.DefaultMode,
		profile: app.Config.DefaultPolicy,
	}

	root.Cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return cmd.Help()
		}
		return runAnalyze(cmd, app, args, analyzeFlags)
	}

	addAnalyzeFlags(root.Cmd, &analyzeFlags)

	root.Cmd.AddCommand(
		newAnalyzeCmd(app),
		newAuditCmd(app),
		newLicensedCmd(app),
		newExplainCmd(app),
		newBrowseCmd(app),
		newCompareCmd(app),
		newPolicyCmd(app),
		newConfigCmd(app),
		newServeCmd(app),
		newVersionCmd(),
	)
	return root
}

func Execute() {
	app, err := NewApp()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	root := cli.New(cli.Config{
		Name:    "rsx",
		Version: app.Config.Version,
		Short:   "Repo Signal Extraction CLI",
	})

	// Re-initialize logger with the root viper instance for flag support
	app.Logger = log.New(root.Viper)

	analyzeFlags := analyzeFlagValues{
		mode:    app.Config.DefaultMode,
		profile: app.Config.DefaultPolicy,
	}

	root.Cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return cmd.Help()
		}
		return runAnalyze(cmd, app, args, analyzeFlags)
	}

	addAnalyzeFlags(root.Cmd, &analyzeFlags)

	root.Cmd.AddCommand(
		newAnalyzeCmd(app),
		newAuditCmd(app),
		newLicensedCmd(app),
		newExplainCmd(app),
		newBrowseCmd(app),
		newCompareCmd(app),
		newPolicyCmd(app),
		newConfigCmd(app),
		newServeCmd(app),
		newVersionCmd(),
	)

	// Run upgrade check if we are not just showing version
	if len(os.Args) > 1 && os.Args[1] != "version" {
		checker := upgrade.New(
			upgrade.WithBinary("rsx", app.Config.Version),
			upgrade.WithGitHub("hop-top/rsx"),
		)
		_ = upgrade.RunCLI(context.Background(), checker, upgrade.CLIOptions{
			Quiet: true,
		})
	}

	if err := root.Execute(context.Background()); err != nil {
		// cli.Root already handles printing errors if they are not silent
		os.Exit(1)
	}
}
