// Package governance implements how changes to the package are saved.
package governance

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/axelrui/castalia/internal/check"
	"github.com/axelrui/castalia/internal/pkg"
)

// Result describes what Save did.
type Result struct {
	Committed bool
	Branch    string // branch the change was committed on
	Pushed    bool
}

var (
	tagRe  = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)
	slugRe = regexp.MustCompile(`[^a-z0-9]+`)
)

// ErrNotImplemented is returned for the reserved "strict" level.
var ErrNotImplemented = errors.New(`governance "strict" is not implemented in v0`)

func slug(msg string) string {
	s := strings.Trim(slugRe.ReplaceAllString(strings.ToLower(msg), "-"), "-")
	if len(s) > 40 {
		s = strings.Trim(s[:40], "-")
	}
	if s == "" {
		return "changes"
	}
	return s
}

// Save commits the package's pending changes according to its governance
// level. It refuses to save while `check` reports errors.
func Save(p *pkg.Package, msg string) (Result, error) {
	if p.Settings.Governance == pkg.GovStrict {
		return Result{}, ErrNotImplemented
	}
	findings, err := check.Run(p)
	if err != nil {
		return Result{}, err
	}
	if check.HasErrors(findings) {
		var b strings.Builder
		for _, f := range findings {
			if f.Level == check.Error {
				fmt.Fprintf(&b, "\n  %s: %s", f.ID, f.Msg)
			}
		}
		return Result{}, fmt.Errorf("fix these errors before saving:%s", b.String())
	}

	repo := p.Repo()
	branch, err := repo.CurrentBranch()
	if err != nil {
		return Result{}, err
	}
	if branch != "main" {
		return Result{}, fmt.Errorf("the package is on branch %q; switch to main first", branch)
	}
	if status, err := repo.Run("status", "--porcelain"); err != nil || status == "" {
		return Result{Branch: branch}, err
	}

	if p.Settings.Governance == pkg.GovOff {
		ok, err := repo.Commit(msg)
		return Result{Committed: ok, Branch: "main"}, err
	}

	// review: commit on a branch, push it, and go back to main. Approval
	// happens on the git host (pull request, CODEOWNERS).
	name := fmt.Sprintf("castalia/%s-%s", slug(msg), time.Now().Format("20060102"))
	if err := repo.NewBranch(name); err != nil {
		return Result{}, err
	}
	res := Result{Branch: name}
	if res.Committed, err = repo.Commit(msg); err != nil {
		return res, err
	}
	if repo.HasRemote("origin") {
		if err := repo.Push("origin", name); err != nil {
			repo.Checkout("main")
			return res, err
		}
		res.Pushed = true
	}
	return res, repo.Checkout("main")
}

// Release tags the package's current commit (e.g. v1.2.0) so agents can pin it.
func Release(p *pkg.Package, tag string) error {
	if !tagRe.MatchString(tag) {
		return fmt.Errorf("invalid tag %q: use vMAJOR.MINOR.PATCH, e.g. v1.0.0", tag)
	}
	if status, err := p.Repo().Run("status", "--porcelain"); err != nil {
		return err
	} else if status != "" {
		return errors.New("there are unsaved changes: run `castalia save` before releasing")
	}
	return p.Repo().Tag(tag)
}
