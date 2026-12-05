package cli

import (
	"fmt"

	"github.com/axelrui/castalia/internal/governance"
	"github.com/spf13/cobra"
)

func newSaveCmd() *cobra.Command {
	var msg string
	cmd := &cobra.Command{
		Use:   "save",
		Short: "Save pending changes (commit, or branch and push in review mode)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			p, err := openPackage()
			if err != nil {
				return err
			}
			res, err := governance.Save(p, msg)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			switch {
			case !res.Committed:
				fmt.Fprintln(out, "Nothing to save.")
			case p.Settings.Governance == "review":
				fmt.Fprintf(out, "Saved on branch %s.\n", res.Branch)
				if res.Pushed {
					fmt.Fprintln(out, "Pushed. Open a pull request to merge it into main.")
				} else {
					fmt.Fprintln(out, "No remote named origin: add one and push the branch to open a pull request.")
				}
			default:
				fmt.Fprintln(out, "Saved.")
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&msg, "message", "m", "", "commit message (required)")
	cmd.MarkFlagRequired("message")
	return cmd
}

func newReleaseCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "release <tag>",
		Short: "Tag the saved package (vMAJOR.MINOR.PATCH) so agents can pin it",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p, err := openPackage()
			if err != nil {
				return err
			}
			if err := governance.Release(p, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Tagged %s. Serve it with `castalia mcp --at %s`.\n", args[0], args[0])
			return nil
		},
	}
}
