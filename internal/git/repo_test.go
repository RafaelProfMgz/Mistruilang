package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// initTestRepo creates a temp directory with `git init` and a minimal identity.
func initTestRepo(t *testing.T) (*Repo, string) {
	t.Helper()
	dir := t.TempDir()

	mustGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	mustGit("init")
	mustGit("config", "user.email", "test@mini-ide.local")
	mustGit("config", "user.name", "Mini IDE Test")

	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open(%q): %v", dir, err)
	}
	return repo, dir
}

func TestOpen_NotARepo(t *testing.T) {
	_, err := Open(t.TempDir())
	if err == nil {
		t.Fatal("expected error for non-git directory, got nil")
	}
}

func TestOpen_FindsRoot(t *testing.T) {
	repo, dir := initTestRepo(t)
	if repo.Root() != dir {
		t.Errorf("Root() = %q, want %q", repo.Root(), dir)
	}
}

func TestOpen_WalksUp(t *testing.T) {
	repo, dir := initTestRepo(t)

	sub := filepath.Join(dir, "a", "b", "c")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	r2, err := Open(sub)
	if err != nil {
		t.Fatalf("Open(subdir): %v", err)
	}
	if r2.Root() != repo.Root() {
		t.Errorf("Root() = %q, want %q", r2.Root(), repo.Root())
	}
}

func TestBranch(t *testing.T) {
	repo, dir := initTestRepo(t)
	commitFile(t, repo, dir, "init.txt", "hello")

	branch, err := repo.Branch()
	if err != nil {
		t.Fatalf("Branch(): %v", err)
	}
	if branch == "" {
		t.Fatal("Branch() returned empty string")
	}
}

func TestStatus_Untracked(t *testing.T) {
	repo, dir := initTestRepo(t)

	path := filepath.Join(dir, "hello.go")
	writeTestFile(t, path, "package main")

	statuses, err := repo.Status()
	if err != nil {
		t.Fatalf("Status(): %v", err)
	}

	found := false
	for _, s := range statuses {
		if s.Path == path {
			found = true
			if s.Worktree != StatusUntracked {
				t.Errorf("Worktree = %c, want %c (Untracked)", s.Worktree, StatusUntracked)
			}
		}
	}
	if !found {
		t.Errorf("file %q not found in status output", path)
	}
}

func TestStageAll_AndCommit(t *testing.T) {
	repo, dir := initTestRepo(t)

	writeTestFile(t, filepath.Join(dir, "main.go"), "package main")

	if err := repo.StageAll(); err != nil {
		t.Fatalf("StageAll(): %v", err)
	}
	if err := repo.Commit("first commit"); err != nil {
		t.Fatalf("Commit(): %v", err)
	}

	statuses, err := repo.Status()
	if err != nil {
		t.Fatalf("Status() after commit: %v", err)
	}
	if len(statuses) != 0 {
		t.Errorf("expected clean working tree after commit, got %d file(s)", len(statuses))
	}
}

func TestStageFile(t *testing.T) {
	repo, dir := initTestRepo(t)

	path := filepath.Join(dir, "staged.go")
	writeTestFile(t, path, "package main")

	if err := repo.StageFile(path); err != nil {
		t.Fatalf("StageFile(): %v", err)
	}

	statuses, err := repo.Status()
	if err != nil {
		t.Fatalf("Status(): %v", err)
	}

	found := false
	for _, s := range statuses {
		if s.Path == path {
			found = true
			if s.Staging != StatusAdded {
				t.Errorf("Staging = %c, want %c (Added)", s.Staging, StatusAdded)
			}
		}
	}
	if !found {
		t.Errorf("staged file %q not found in status", path)
	}
}

func TestCommit_EmptyMessage(t *testing.T) {
	repo, dir := initTestRepo(t)
	writeTestFile(t, filepath.Join(dir, "f.go"), "package main")
	_ = repo.StageAll()

	if err := repo.Commit(""); err == nil {
		t.Fatal("expected error for empty commit message, got nil")
	}
	if err := repo.Commit("   "); err == nil {
		t.Fatal("expected error for whitespace-only message, got nil")
	}
}

func TestBranches(t *testing.T) {
	repo, dir := initTestRepo(t)
	commitFile(t, repo, dir, "f.go", "package main")

	branches, err := repo.Branches()
	if err != nil {
		t.Fatalf("Branches(): %v", err)
	}
	if len(branches) == 0 {
		t.Fatal("expected at least one branch")
	}
}

func TestInit(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "newrepo")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := Init(sub); err != nil {
		t.Fatalf("Init(): %v", err)
	}

	if _, err := Open(sub); err != nil {
		t.Fatalf("Open() after Init(): %v", err)
	}
}

func TestFileStatus_Label(t *testing.T) {
	tests := []struct {
		name     string
		fs       FileStatus
		want     string
	}{
		{"staged added", FileStatus{Staging: StatusAdded}, "A"},
		{"untracked", FileStatus{Staging: StatusUntracked, Worktree: StatusUntracked}, "U"},
		{"staging modified", FileStatus{Staging: StatusModified}, "M"},
		{"worktree modified", FileStatus{Worktree: StatusModified}, "M"},
		{"staging deleted", FileStatus{Staging: StatusDeleted}, "D"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.fs.Label(); got != tc.want {
				t.Errorf("Label() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFindRoot_NotRepo(t *testing.T) {
	_, err := findRoot(t.TempDir())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ── helpers ─────────────────────────────────────────────────────────────────

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func commitFile(t *testing.T, repo *Repo, dir, name, content string) {
	t.Helper()
	writeTestFile(t, filepath.Join(dir, name), content)
	if err := repo.StageAll(); err != nil {
		t.Fatalf("StageAll: %v", err)
	}
	if err := repo.Commit("add " + name); err != nil {
		t.Fatalf("Commit: %v", err)
	}
}
