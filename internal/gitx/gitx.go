// Package gitx is a thin wrapper over the system git executable.
package gitx

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Repo is a directory that is (or will be) a git work tree.
type Repo struct{ Dir string }

// Available returns an error when git is not installed.
func Available() error {
	if _, err := exec.LookPath("git"); err != nil {
		return fmt.Errorf("git is required but was not found in PATH")
	}
	return nil
}

func (r Repo) raw(args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", r.Dir}, args...)...)
	cmd.Env = cleanEnv()
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return out.Bytes(), nil
}

// cleanEnv drops the variables git hooks export, so a call made from a hook of
// the project repo cannot be redirected into it.
func cleanEnv() []string {
	drop := map[string]bool{"GIT_DIR": true, "GIT_WORK_TREE": true, "GIT_INDEX_FILE": true, "GIT_OBJECT_DIRECTORY": true, "GIT_COMMON_DIR": true}
	var env []string
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); !drop[strings.ToUpper(k)] {
			env = append(env, kv)
		}
	}
	return append(env, "GIT_TERMINAL_PROMPT=0")
}

// Run executes git in the repo and returns stdout without trailing newlines.
func (r Repo) Run(args ...string) (string, error) {
	b, err := r.raw(args...)
	return strings.TrimRight(string(b), "\r\n"), err
}

// Init creates the repository (and its directory) with the given branch.
func (r Repo) Init(branch string) error {
	if err := os.MkdirAll(r.Dir, 0o755); err != nil {
		return err
	}
	_, err := r.Run("init", "-b", branch)
	return err
}

// IsRepo reports whether Dir has its own .git (not one inherited from a parent).
func (r Repo) IsRepo() bool {
	_, err := os.Stat(filepath.Join(r.Dir, ".git"))
	return err == nil
}

// Inside reports whether Dir is inside any git work tree.
func (r Repo) Inside() bool {
	out, err := r.Run("rev-parse", "--is-inside-work-tree")
	return err == nil && out == "true"
}

// Commit stages paths (everything when none) and commits. It returns false
// when there was nothing to commit.
func (r Repo) Commit(msg string, paths ...string) (bool, error) {
	add := []string{"add", "-A"}
	if len(paths) > 0 {
		add = append(add, "--")
		add = append(add, paths...)
	}
	if _, err := r.Run(add...); err != nil {
		return false, err
	}
	staged, err := r.Run("diff", "--cached", "--name-only")
	if err != nil || staged == "" {
		return false, err
	}
	args := []string{"commit", "-q", "-m", msg}
	// Fallback identity only when git has none, so real authors are kept.
	if name, _ := r.Run("config", "user.name"); name == "" {
		args = append([]string{"-c", "user.name=castalia"}, args...)
	}
	if email, _ := r.Run("config", "user.email"); email == "" {
		args = append([]string{"-c", "user.email=castalia@localhost"}, args...)
	}
	_, err = r.Run(args...)
	return err == nil, err
}

// CurrentBranch returns the checked-out branch name.
func (r Repo) CurrentBranch() (string, error) { return r.Run("rev-parse", "--abbrev-ref", "HEAD") }

// NewBranch creates and checks out a branch.
func (r Repo) NewBranch(name string) error { _, err := r.Run("checkout", "-q", "-b", name); return err }

// Checkout switches to an existing branch.
func (r Repo) Checkout(name string) error { _, err := r.Run("checkout", "-q", name); return err }

// HasRemote reports whether the named remote exists.
func (r Repo) HasRemote(name string) bool {
	_, err := r.Run("remote", "get-url", name)
	return err == nil
}

// Push pushes a branch and sets its upstream.
func (r Repo) Push(remote, branch string) error {
	_, err := r.Run("push", "-q", "-u", remote, branch)
	return err
}

// Tag creates a lightweight tag at HEAD.
func (r Repo) Tag(name string) error { _, err := r.Run("tag", name); return err }

// LastCommitTime returns the time of the newest commit touching any of paths.
func (r Repo) LastCommitTime(paths []string) (time.Time, bool, error) {
	if len(paths) == 0 {
		return time.Time{}, false, nil
	}
	out, err := r.Run(append([]string{"log", "-1", "--format=%cI", "--"}, paths...)...)
	if err != nil || out == "" {
		return time.Time{}, false, err
	}
	t, err := time.Parse(time.RFC3339, out)
	return t, err == nil, err
}

// LsFiles lists tracked files plus untracked files that are not ignored.
func (r Repo) LsFiles() ([]string, error) {
	b, err := r.raw("ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	return splitNUL(b), nil
}

// Show returns the content of path at ref.
func (r Repo) Show(ref, path string) ([]byte, error) { return r.raw("show", ref+":"+path) }

// ListTree lists the files under dir at ref, as full paths.
func (r Repo) ListTree(ref, dir string) ([]string, error) {
	b, err := r.raw("ls-tree", "-r", "--name-only", "-z", ref, "--", strings.TrimSuffix(dir, "/")+"/")
	if err != nil {
		return nil, err
	}
	return splitNUL(b), nil
}

func splitNUL(b []byte) []string {
	var out []string
	for _, s := range strings.Split(string(b), "\x00") {
		if s != "" {
			out = append(out, filepath.ToSlash(s))
		}
	}
	return out
}
