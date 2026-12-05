package cli

import (
	"fmt"
	"os"

	"github.com/axelrui/castalia/internal/index"
	"github.com/axelrui/castalia/internal/pkg"
	"github.com/spf13/cobra"
)

// openPackage finds the package from the current directory upward.
func openPackage() (*pkg.Package, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	root, err := pkg.FindRoot(wd)
	if err != nil {
		return nil, err
	}
	return pkg.Open(root)
}

// loadIndex loads the work tree and prints skipped entries as warnings.
func loadIndex(cmd *cobra.Command, p *pkg.Package) (*index.Index, error) {
	idx, problems, err := index.Load(index.WorkTree(p.Dir))
	if err != nil {
		return nil, err
	}
	for _, pr := range problems {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: skipped %s: %v\n", pr.File, pr.Err)
	}
	return idx, nil
}
