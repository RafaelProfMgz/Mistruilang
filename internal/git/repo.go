// Package git wraps the local git binary to provide repository operations
// needed by the IDE (status, stage, commit, push/pull, branch).
// It shells out to `git` so it inherits any git config, credentials and hooks
// configured on the user's machine.
package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// StatusCode is a single-character git status indicator (porcelain format).
type StatusCode byte

const (
	StatusUnmodified StatusCode = ' '
	StatusModified   StatusCode = 'M'
	StatusAdded      StatusCode = 'A'
	StatusDeleted    StatusCode = 'D'
	StatusRenamed    StatusCode = 'R'
	StatusCopied     StatusCode = 'C'
	StatusUnmerged   StatusCode = 'U'
	StatusUntracked  StatusCode = '?'
	StatusIgnored    StatusCode = '!'
)

// FileStatus holds the staging-area and worktree status for one file.
type FileStatus struct {
	Path     string     // absolute path
	Staging  StatusCode // index (staging area)
	Worktree StatusCode // working tree
}

// Label returns a short one-character badge suitable for the file tree (M/A/U/D).
func (fs FileStatus) Label() string {
	switch {
	case fs.Staging == StatusAdded:
		return "A"
	case fs.Worktree == StatusUntracked:
		return "U"
	case fs.Staging == StatusModified || fs.Worktree == StatusModified:
		return "M"
	case fs.Staging == StatusDeleted || fs.Worktree == StatusDeleted:
		return "D"
	default:
		return string([]byte{byte(fs.Staging)})
	}
}

// Repo is a handle to a git repository.
type Repo struct {
	root string // absolute path to the repository root (.git parent)
}

// Open returns a Repo whose root is the nearest git repository containing path.
// It walks up the directory tree looking for a .git entry.
func Open(path string) (*Repo, error) {
	root, err := findRoot(path)
	if err != nil {
		return nil, err
	}
	return &Repo{root: root}, nil
}

// Root returns the repository root directory.
func (r *Repo) Root() string { return r.root }

// Branch returns the name of the currently checked-out branch (e.g. "main").
func (r *Repo) Branch() (string, error) {
	return r.run("rev-parse", "--abbrev-ref", "HEAD")
}

// Status returns the list of files with uncommitted changes.
// Untracked files are included.
func (r *Repo) Status() ([]FileStatus, error) {
	out, err := r.run("status", "--porcelain", "-uall")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return nil, nil
	}

	var result []FileStatus
	for _, line := range strings.Split(out, "\n") {
		if len(line) < 4 {
			continue
		}
		staging := StatusCode(line[0])
		worktree := StatusCode(line[1])
		path := strings.TrimSpace(line[3:])
		// Handle rename format: "old -> new"
		if idx := strings.LastIndex(path, " -> "); idx != -1 {
			path = path[idx+4:]
		}
		result = append(result, FileStatus{
			Path:     filepath.Join(r.root, path),
			Staging:  staging,
			Worktree: worktree,
		})
	}
	return result, nil
}

// StageFile stages the given absolute path.
func (r *Repo) StageFile(absPath string) error {
	rel, err := r.relative(absPath)
	if err != nil {
		return err
	}
	_, err = r.run("add", rel)
	return err
}

// UnstageFile removes the given absolute path from the staging area.
func (r *Repo) UnstageFile(absPath string) error {
	rel, err := r.relative(absPath)
	if err != nil {
		return err
	}
	_, err = r.run("restore", "--staged", rel)
	return err
}

// StageAll stages all changes (equivalent to `git add -A`).
func (r *Repo) StageAll() error {
	_, err := r.run("add", "-A")
	return err
}

// Commit creates a commit with msg as the message.
// Returns an error if msg is blank.
func (r *Repo) Commit(msg string) error {
	if strings.TrimSpace(msg) == "" {
		return fmt.Errorf("commit message cannot be empty")
	}
	_, err := r.run("commit", "-m", msg)
	return err
}

// Push pushes the current branch to origin.
// Returns the combined stdout output (useful for progress messages).
func (r *Repo) Push() (string, error) {
	return r.run("push")
}

// Pull fetches and fast-forwards (or merges) from origin.
func (r *Repo) Pull() (string, error) {
	return r.run("pull")
}

// Branches returns the list of local branch names.
func (r *Repo) Branches() ([]string, error) {
	out, err := r.run("branch", "--format=%(refname:short)")
	if err != nil {
		return nil, err
	}
	var branches []string
	for _, b := range strings.Split(out, "\n") {
		if b = strings.TrimSpace(b); b != "" {
			branches = append(branches, b)
		}
	}
	return branches, nil
}

// Checkout switches to the given branch.
func (r *Repo) Checkout(branch string) error {
	_, err := r.run("checkout", branch)
	return err
}

// Init initializes a new git repository at the given directory.
func Init(dir string) error {
	cmd := exec.Command("git", "init", dir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git init: %w\n%s", err, out)
	}
	return nil
}

// run executes git with args inside the repo root and returns trimmed stdout.
// Stderr is captured as part of the error message on failure.
func (r *Repo) run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.root
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("git %s: %w\n%s", args[0], err, exitErr.Stderr)
		}
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

// relative returns absPath relative to the repo root.
func (r *Repo) relative(absPath string) (string, error) {
	rel, err := filepath.Rel(r.root, absPath)
	if err != nil {
		return "", fmt.Errorf("path %q is outside repo %q", absPath, r.root)
	}
	return rel, nil
}

// findRoot walks parent directories of path looking for a .git entry.
func findRoot(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	for {
		if _, statErr := os.Stat(filepath.Join(abs, ".git")); statErr == nil {
			return abs, nil
		}
		parent := filepath.Dir(abs)
		if parent == abs {
			return "", fmt.Errorf("%q is not inside a git repository", path)
		}
		abs = parent
	}
}
