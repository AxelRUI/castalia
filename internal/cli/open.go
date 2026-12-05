package cli

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/axelrui/castalia/internal/editor"
	"github.com/axelrui/castalia/internal/pkg"
	"github.com/axelrui/castalia/internal/userconfig"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func isTerminal() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

// openEntry opens an entry's file in the user's editor (system default when
// none is set).
func openEntry(cmd *cobra.Command, p *pkg.Package, id string) error {
	argv := []string{editor.System}
	if f, err := userconfig.LoadFile(); err != nil {
		return err
	} else if len(f.Editor) > 0 {
		argv = f.Editor
	}
	if err := editor.Open(argv, p.EntryPath(id)); err != nil {
		return fmt.Errorf("could not open %s with %s: %w", id, editor.Name(argv), err)
	}
	return nil
}

func newOpenCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "open <id>",
		Short: "Open an entry in your editor (a unique id prefix is enough)",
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
			return openEntry(cmd, p, id)
		},
	}
}

func newEditorCmd() *cobra.Command {
	set := &cobra.Command{
		Use:   "set [command...]",
		Short: "Choose the editor used by `open` and `list` (interactive without arguments)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				if !isTerminal() {
					return fmt.Errorf("pass the editor command, e.g. `castalia editor set code --wait`")
				}
				cands := editor.Detect()
				labels := make([]string, len(cands))
				for i, c := range cands {
					labels[i] = c.Label
				}
				i, err := selectItem(os.Stdin, os.Stdout, "Choose your editor", labels, 10)
				if err != nil {
					return err
				}
				args = cands[i].Argv
			}
			if err := userconfig.Set("editor", args); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Editor set to: %s\n", editor.Name(args))
			return nil
		},
	}
	set.Flags().SetInterspersed(false)
	root := &cobra.Command{Use: "editor", Short: "Choose your editor"}
	root.AddCommand(set)
	return root
}

// pickAndOpen is the interactive `list`: choose an entry, open it.
func pickAndOpen(cmd *cobra.Command, p *pkg.Package, rows [][2]string) error {
	if len(rows) == 0 {
		return nil
	}
	items := make([]string, len(rows))
	w := 0
	for _, r := range rows {
		w = max(w, len(r[0]))
	}
	for i, r := range rows {
		items[i] = fmt.Sprintf("%-"+strconv.Itoa(w)+"s  %s", r[0], strings.TrimSpace(r[1]))
	}
	i, err := selectItem(os.Stdin, os.Stdout, "Entries", items, 10)
	if err != nil {
		if err == errCancelled {
			return nil
		}
		return err
	}
	return openEntry(cmd, p, rows[i][0])
}
