// Package pkg is a Castalia package: the .castalia/ folder with its own git repo.
package pkg

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/axelrui/castalia/internal/entry"
	"github.com/axelrui/castalia/internal/gitx"
)

// Layout names.
const (
	DirName      = ".castalia"
	SettingsFile = "castalia.json"
	EntriesDir   = "entries"
)

// Package is an opened package. Root is the project root; Dir is Root/.castalia.
type Package struct {
	Root     string
	Dir      string
	Settings Settings
}

// Init creates the package at root, or completes it. It is idempotent.
func Init(root, name string) (*Package, error) {
	if err := gitx.Available(); err != nil {
		return nil, err
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(root, DirName)
	if err := os.MkdirAll(filepath.Join(dir, EntriesDir), 0o755); err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(dir, SettingsFile)); errors.Is(err, os.ErrNotExist) {
		if name == "" {
			name = filepath.Base(root)
		}
		b, _ := json.MarshalIndent(Settings{Name: name, Governance: GovOff}, "", "  ")
		if err := os.WriteFile(filepath.Join(dir, SettingsFile), append(b, '\n'), 0o644); err != nil {
			return nil, err
		}
	}
	gi := filepath.Join(dir, ".gitignore")
	if _, err := os.Stat(gi); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(gi, []byte("state/\n"), 0o644); err != nil {
			return nil, err
		}
	}
	repo := gitx.Repo{Dir: dir}
	if !repo.IsRepo() {
		if err := repo.Init("main"); err != nil {
			return nil, err
		}
	}
	if _, err := repo.Commit("Initialize Castalia package"); err != nil {
		return nil, err
	}
	return Open(root)
}

// Open loads the package at root.
func Open(root string) (*Package, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(root, DirName)
	b, err := os.ReadFile(filepath.Join(dir, SettingsFile))
	if err != nil {
		return nil, fmt.Errorf("no Castalia package in %s (run `castalia init`): %w", root, err)
	}
	s := Settings{Governance: GovOff}
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, fmt.Errorf("invalid %s: %w", SettingsFile, err)
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return &Package{Root: root, Dir: dir, Settings: s}, nil
}

// FindRoot walks up from start until it finds a folder with a package.
func FindRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, DirName, SettingsFile)); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no Castalia package found from %s upward (run `castalia init`)", start)
		}
		dir = parent
	}
}

// Repo is the package's own git repository.
func (p *Package) Repo() gitx.Repo { return gitx.Repo{Dir: p.Dir} }

// EntryPath is where the entry with this id is stored.
func (p *Package) EntryPath(id string) string {
	return filepath.Join(p.Dir, EntriesDir, id+".md")
}

// AddEntry validates and writes a new entry; it never overwrites.
func (p *Package) AddEntry(e entry.Entry) error {
	if err := e.Validate(); err != nil {
		return err
	}
	path := p.EntryPath(e.ID)
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("entry %q already exists", e.ID)
	}
	return os.WriteFile(path, e.Marshal(), 0o644)
}

// ProjectIgnoresPackage reports whether the project's git repo already ignores
// .castalia/. It is true when the project is not under git (nothing to ignore).
func (p *Package) ProjectIgnoresPackage() bool {
	project := gitx.Repo{Dir: p.Root}
	if !project.Inside() {
		return true
	}
	_, err := project.Run("check-ignore", "-q", DirName)
	return err == nil
}
