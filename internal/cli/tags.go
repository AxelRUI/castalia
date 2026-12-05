package cli

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/axelrui/castalia/internal/llm"
	"github.com/axelrui/castalia/internal/tagging"
	"github.com/axelrui/castalia/internal/userconfig"
	"github.com/spf13/cobra"
)

func newTagsCmd() *cobra.Command {
	var apply bool
	suggest := &cobra.Command{
		Use:   "suggest",
		Short: "Suggest tags for entries that have none (uses your LLM provider)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			p, err := openPackage()
			if err != nil {
				return err
			}
			user, err := userconfig.Load()
			if err != nil {
				return err
			}
			prov, err := llm.FromSettings(userconfig.Merge(user, p.Settings.LLM))
			if errors.Is(err, llm.ErrNoProvider) {
				return fmt.Errorf("%w\nExample: castalia config set llm.provider command && castalia config set llm.command <program> <args>", err)
			}
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 2*time.Minute)
			defer cancel()
			sugg, err := tagging.Run(ctx, prov, p, apply)
			if err != nil {
				return err
			}
			if len(sugg) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No suggestions (every entry already has tags, or the model returned none).")
				return nil
			}
			ids := make([]string, 0, len(sugg))
			for id := range sugg {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			for _, id := range ids {
				fmt.Fprintf(cmd.OutOrStdout(), "%s: %s\n", id, strings.Join(sugg[id], ", "))
			}
			if apply {
				fmt.Fprintln(cmd.OutOrStdout(), "Written. Run `castalia save -m ...` to commit them.")
			} else {
				fmt.Fprintln(cmd.OutOrStdout(), "Not written. Add --apply to write these tags.")
			}
			return nil
		},
	}
	suggest.Flags().BoolVar(&apply, "apply", false, "write the tags into the entries")
	root := &cobra.Command{Use: "tags", Short: "Work with entry tags"}
	root.AddCommand(suggest)
	return root
}
