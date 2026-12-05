// Package cli wires the castalia commands.
package cli

import (
	"fmt"
	"os"

	"github.com/axelrui/castalia/internal/version"
	"github.com/spf13/cobra"
)

// NewRootCmd builds the command tree. The name is fixed so `castl` shows the
// same help as `castalia`.
func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "castalia",
		Short:         "Versioned project context, served to AI agents by path",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "castalia %s\n", version.String())
		},
	})
	root.AddCommand(
		newInitCmd(), newNewCmd(), newListCmd(), newShowCmd(),
		newContextCmd(), newCheckCmd(), newSaveCmd(), newReleaseCmd(),
		newMCPCmd(), newExportCmd(), newConfigCmd(), newTagsCmd(),
		newOpenCmd(), newEditorCmd(),
	)
	return root
}

// Execute runs the CLI and returns the process exit code.
func Execute() int {
	if err := NewRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	return 0
}
