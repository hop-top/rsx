package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	clog "charm.land/log/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"hop.top/kit/go/ai/llm"
	_ "hop.top/kit/go/ai/llm/openai"
	"hop.top/kit/go/console/alias"
	"hop.top/kit/go/console/cli"
	"hop.top/kit/go/console/log"
	"hop.top/kit/go/console/tui/styles"
	"hop.top/kit/go/core/upgrade"
	"hop.top/kit/go/core/xdg"
	"hop.top/kit/go/runtime/bus"
	"hop.top/kit/go/storage/secret"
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
	Secrets secret.MutableStore
	Aliases *alias.Store
	Styles  styles.Styles
	LLM     *llm.Client
}

func NewApp(v *viper.Viper) (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	store, err := cache.Open(cfg.Cache.Path, cfg.Cache.TTL)
	if err != nil {
		return nil, err
	}
	secrets, err := secret.Open(cfg.Secrets)
	if err != nil {
		return nil, err
	}

	aliasPath, _ := xdg.ConfigDir("rsx")
	aliases := alias.NewStore(filepath.Join(aliasPath, "aliases.yaml"))

	ctx := context.Background()
	ghToken := ""
	if s, err := secrets.Get(ctx, "GITHUB_TOKEN"); err == nil {
		ghToken = string(s.Value)
	}

	if v == nil {
		v = viper.New()
	}
	busInstance := bus.New()
	var llmClient *llm.Client
	if cfg.AI.Enabled && cfg.AI.LLM != "" {
		// Resolve the primary provider
		provider, err := llm.Resolve(cfg.AI.LLM)
		if err == nil {
			llmClient = llm.NewClient(provider, llm.WithBus(busInstance))
		}
	}

	return &App{
		Config:  cfg,
		Store:   store,
		Service: analyze.New(cfg, store, busInstance, llmClient, ghToken),
		Logger:  log.New(v),
		Bus:     busInstance,
		Secrets: secrets,
		Aliases: aliases,
		Styles:  styles.NewStyles(cli.Theme{}), // temporary theme
		LLM:     llmClient,
	}, nil
}

var commandGroups = map[string]string{
	"analyze":  "knowledge",
	"audit":    "knowledge",
	"licensed": "knowledge",
	"explain":  "knowledge",
	"browse":   "interact",
	"compare":  "knowledge",
	"policy":   "organize",
	"config":   "management",
	"alias":    "management",
	"serve":    "lifecycle",
	"version":  "management",
}

func applyCommandGroups(root *cli.Root) {
	for _, c := range root.Cmd.Commands() {
		if g, ok := commandGroups[c.Name()]; ok {
			c.GroupID = g
		}
	}
}

func newRoot(app *App) *cli.Root {
	root := cli.New(cli.Config{
		Name:    "rsx",
		Version: app.Config.Version,
		Short:   "Repo Signal Extraction CLI",
		Help: cli.HelpConfig{
			Groups: []cli.GroupConfig{
				{ID: "knowledge", Title: "KNOWLEDGE"},
				{ID: "interact", Title: "INTERACT"},
				{ID: "organize", Title: "ORGANIZE"},
				{ID: "lifecycle", Title: "LIFECYCLE"},
				{ID: "management", Title: "MANAGEMENT"},
			},
		},
		Globals: []cli.Flag{
			{Name: "offline", Usage: "Disable all network", BoolVar: new(bool)},
		},
	}, cli.WithStatus(cli.StatusConfig{}))

	// Re-initialize logger with the root viper instance for flag support
	app.Logger = log.New(root.Viper)
	app.Styles = styles.NewStyles(root.Theme)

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
		root.AliasCmd(app.Aliases),
		newServeCmd(app),
		newVersionCmd(),
	)

	applyCommandGroups(root)
	return root
}

func newTestRoot(app *App) *cli.Root {
	return newRoot(app)
}

func Execute() {
	// Initialize with a dummy viper first; will re-init with root.Viper below
	app, err := NewApp(nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	root := newRoot(app)

	root.WrapRunE()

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
		// cli.Root already handles printing errors if they are not silent.
		// The rendered envelope carries the coded exit (UNAUTHORIZED=5,
		// USAGE=2, ...); surface it instead of collapsing everything to 1.
		os.Exit(exitCode(err))
	}
}
