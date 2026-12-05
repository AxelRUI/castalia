package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/axelrui/castalia/internal/entry"
	"github.com/axelrui/castalia/internal/pkg"
	"github.com/spf13/cobra"
)

func newInitCmd() *cobra.Command {
	var name string
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create a Castalia package in the current directory",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			wd, err := os.Getwd()
			if err != nil {
				return err
			}
			p, err := pkg.Init(wd, name)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Castalia package ready in %s\n", p.Dir)
			if !p.ProjectIgnoresPackage() {
				fmt.Fprintf(out, "Add %s/ to your project's .gitignore so the project repo does not track it.\n", pkg.DirName)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "package name (default: folder name)")
	return cmd
}

func newNewCmd() *cobra.Command {
	var title, kind string
	var scope, tags []string
	cmd := &cobra.Command{
		Use:   "new <id>",
		Short: "Create an entry",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p, err := openPackage()
			if err != nil {
				return err
			}
			e := entry.Entry{
				ID: args[0], Title: title, Kind: kind, Scope: scope, Tags: tags,
				Reviewed: time.Now().Format("2006-01-02"),
			}
			if err := p.AddEntry(e); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), p.EntryPath(e.ID))
			return nil
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "entry title (required)")
	cmd.Flags().StringVar(&kind, "kind", "rule", "rule, decision, architecture or convention")
	cmd.Flags().StringSliceVar(&scope, "scope", nil, "path globs the entry applies to (default: global)")
	cmd.Flags().StringSliceVar(&tags, "tags", nil, "keywords")
	cmd.MarkFlagRequired("title")
	return cmd
}
