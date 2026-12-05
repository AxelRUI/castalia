package cli

import (
	"fmt"

	"github.com/axelrui/castalia/internal/check"
	"github.com/spf13/cobra"
)

func newCheckCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check",
		Short: "Validate entries and warn about stale or dangling context",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			p, err := openPackage()
			if err != nil {
				return err
			}
			fs, err := check.Run(p)
			if err != nil {
				return err
			}
			errs := 0
			for _, f := range fs {
				fmt.Fprintf(cmd.OutOrStdout(), "%-5s %s %s\n", f.Level, f.ID, f.Msg)
				if f.Level == check.Error {
					errs++
				}
			}
			if errs > 0 {
				return fmt.Errorf("%d error(s) found", errs)
			}
			return nil
		},
	}
}
