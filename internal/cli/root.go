package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/seedpilot/seedpilot/internal/config"
	"github.com/seedpilot/seedpilot/internal/version"
)

func NewRootCmd() *cobra.Command {
	var cfgPath string

	root := &cobra.Command{
		Use:   "seedpilot",
		Short: "decentralized PT auto-reseeding tool",
	}
	root.PersistentFlags().StringVar(&cfgPath, "config", "config.yaml", "path to config file")

	root.AddCommand(newVersionCmd())

	configCmd := &cobra.Command{Use: "config", Short: "configuration utilities"}
	validateCmd := &cobra.Command{
		Use:   "validate",
		Short: "validate the configuration file",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cfgPath)
			if err != nil {
				return err
			}
			if err := cfg.Validate(); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "config ok")
			return nil
		},
	}
	configCmd.AddCommand(validateCmd)
	root.AddCommand(configCmd)

	var noNetwork bool
	runCmd := &cobra.Command{
		Use:   "run",
		Short: "one-shot reseed pass",
		RunE: func(cmd *cobra.Command, args []string) error {
			app, cleanup, err := buildApp(cfgPath, cmd.OutOrStdout())
			if err != nil {
				return err
			}
			defer cleanup()
			return app.RunOnce(context.Background(), noNetwork)
		},
	}
	runCmd.Flags().BoolVar(&noNetwork, "no-network", false, "skip network matching, local backfill only")
	root.AddCommand(runCmd)

	serveCmd := &cobra.Command{
		Use:   "serve",
		Short: "run as resident daemon (scheduler ships in plan 5)",
		RunE: func(cmd *cobra.Command, args []string) error {
			app, cleanup, err := buildApp(cfgPath, cmd.OutOrStdout())
			if err != nil {
				return err
			}
			defer cleanup()
			return app.Serve(context.Background())
		},
	}
	root.AddCommand(serveCmd)

	return root
}

func buildApp(cfgPath string, out io.Writer) (*App, func(), error) {
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, nil, fmt.Errorf("load config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, nil, fmt.Errorf("invalid config: %w", err)
	}
	app, err := NewApp(cfg)
	if err != nil {
		return nil, nil, err
	}
	app.out = out
	return app, func() { _ = app.Close() }, nil
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "print version information",
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "seedpilot %s (%s)\n", version.Version, version.Commit)
			return err
		},
	}
}
