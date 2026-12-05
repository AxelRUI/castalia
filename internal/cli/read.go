package cli

import (
	"fmt"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/axelrui/castalia/internal/index"
	"github.com/axelrui/castalia/internal/scope"
	"github.com/spf13/cobra"
)

// projectPath converts a path typed on the command line (relative to the
// current directory) to a project-relative one; outside the project it
// returns "" so only global entries apply.
func projectPath(root, arg string) string {
	abs, err := filepath.Abs(arg)
	if err != nil {
		return ""
	}
	p, ok := scope.ToProjectPath(root, abs)
	if !ok {
		return ""
	}
	return p
}

func newListCmd() *cobra.Command {
	var path string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List entries (all, or those that apply to --path)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			p, err := openPackage()
			if err != nil {
				return err
			}
			idx, err := loadIndex(cmd, p)
			if err != nil {
				return err
			}
			var rows []index.Summary
			if cmd.Flags().Changed("path") {
				rows = idx.For(projectPath(p.Root, path))
			} else {
				for _, e := range idx.All() {
					rows = append(rows, index.Summary{ID: e.ID, Title: e.Title, Kind: e.Kind, Tags: e.Tags, Scope: e.Scope})
				}
			}
			if isTerminal() && len(rows) > 0 {
				pick := make([][2]string, len(rows))
				for i, r := range rows {
					pick[i] = [2]string{r.ID, "[" + r.Kind + "] " + r.Title}
				}
				return pickAndOpen(cmd, p, pick)
			}
			tw := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
			for _, r := range rows {
				sc := "global"
				if len(r.Scope) > 0 {
					sc = strings.Join(r.Scope, ", ")
				}
				fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", r.ID, r.Kind, r.Title, sc)
			}
			return tw.Flush()
		},
	}
	cmd.Flags().StringVar(&path, "path", "", "only entries that apply to this path")
	return cmd
}

// resolveID accepts an exact id or a unique prefix.
func resolveID(idx *index.Index, q string) (string, error) {
	if _, ok := idx.Get(q); ok {
		return q, nil
	}
	var matches []string
	for _, e := range idx.All() {
		if strings.HasPrefix(e.ID, q) {
			matches = append(matches, e.ID)
		}
	}
	switch len(matches) {
	case 0:
		return "", fmt.Errorf("no entry matches %q", q)
	case 1:
		return matches[0], nil
	}
	return "", fmt.Errorf("%q is ambiguous: %s", q, strings.Join(matches, ", "))
}

func newShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <id>",
		Short: "Print an entry (a unique id prefix is enough)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p, err := openPackage()
			if err != nil {
				return err
			}
			idx, err := loadIndex(cmd, p)
			if err != nil {
				return err
			}
			id, err := resolveID(idx, args[0])
			if err != nil {
				return err
			}
			e, _ := idx.Get(id)
			_, err = cmd.OutOrStdout().Write(e.Marshal())
			return err
		},
	}
}

func newContextCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "context [path]",
		Short: "Print the index an agent gets for a path (default: current directory)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p, err := openPackage()
			if err != nil {
				return err
			}
			idx, err := loadIndex(cmd, p)
			if err != nil {
				return err
			}
			arg := "."
			if len(args) == 1 {
				arg = args[0]
			}
			for _, s := range idx.For(projectPath(p.Root, arg)) {
				fmt.Fprintln(cmd.OutOrStdout(), s.Line())
			}
			return nil
		},
	}
}

