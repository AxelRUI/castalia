package cli

import (
	"fmt"
	"strings"

	"github.com/axelrui/castalia/internal/userconfig"
	"github.com/spf13/cobra"
)

func newConfigCmd() *cobra.Command {
	root := &cobra.Command{Use: "config", Short: "Personal settings, stored outside the package"}

	set := &cobra.Command{
		Use:   "set <key> <value...>",
		Short: "Set a value (llm.command and editor take a whole command)",
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return userconfig.Set(args[0], args[1:])
		},
	}
	set.Flags().SetInterspersed(false) // keep flags of the stored command, e.g. -NoProfile

	get := &cobra.Command{
		Use:   "get <key>",
		Short: "Print a value",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			v, err := userconfig.Get(args[0])
			if err == nil {
				fmt.Fprintln(cmd.OutOrStdout(), strings.Join(v, " "))
			}
			return err
		},
	}

	list := &cobra.Command{
		Use:   "list",
		Short: "Print every value that is set",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			for _, k := range userconfig.Keys() {
				if v, _ := userconfig.Get(k); len(v) > 0 {
					fmt.Fprintf(cmd.OutOrStdout(), "%s = %s\n", k, strings.Join(v, " "))
				}
			}
			return nil
		},
	}
	root.AddCommand(set, get, list)
	return root
}
