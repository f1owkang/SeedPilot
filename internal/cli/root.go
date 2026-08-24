package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/seedpilot/seedpilot/internal/version"
)

func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "seedpilot",
		Short: "decentralized PT auto-reseeding tool",
	}
	root.AddCommand(newVersionCmd())
	return root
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
