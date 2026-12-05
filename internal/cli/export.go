package cli

import (
	"fmt"

	"github.com/axelrui/castalia/internal/export"
	"github.com/spf13/cobra"
)

func newExportCmd() *cobra.Command {
	var file string
	agents := &cobra.Command{
		Use:   "agents",
		Short: "Write a short Castalia block into AGENTS.md or CLAUDE.md",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			changed, err := export.WriteBlock(file)
			if err != nil {
				return err
			}
			if changed {
				fmt.Fprintf(cmd.OutOrStdout(), "Updated %s\n", file)
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), "%s is already up to date\n", file)
			}
			return nil
		},
	}
	agents.Flags().StringVar(&file, "file", "AGENTS.md", "file to write (AGENTS.md or CLAUDE.md)")
	root := &cobra.Command{Use: "export", Short: "Export context instructions for other tools"}
	root.AddCommand(agents)
	return root
}
