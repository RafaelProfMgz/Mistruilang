package workspace

import (
	"os"
	"path/filepath"
	"strings"
)

type Session struct {
	baseTitle     string
	workspaceRoot string
	currentFile   string
}

func NewSession(baseTitle, workspaceRoot string) *Session {
	return &Session{
		baseTitle:     baseTitle,
		workspaceRoot: filepath.Clean(workspaceRoot),
	}
}

func (s *Session) Reset() {
	s.currentFile = ""
}

func (s *Session) SetWorkspaceRoot(root string) {
	s.workspaceRoot = filepath.Clean(root)
	if s.currentFile != "" && !s.Contains(s.currentFile) {
		s.currentFile = ""
	}
}

func (s *Session) WorkspaceRoot() string {
	return s.workspaceRoot
}

func (s *Session) Open(path string) {
	s.currentFile = path
}

func (s *Session) Save(content string) error {
	return os.WriteFile(s.currentFile, []byte(content), 0o644)
}

func (s *Session) CurrentFile() string {
	return s.currentFile
}

func (s *Session) Contains(path string) bool {
	if s.workspaceRoot == "" {
		return false
	}

	relativePath, err := filepath.Rel(s.workspaceRoot, path)
	if err != nil {
		return false
	}

	return relativePath == "." || (relativePath != ".." && !strings.HasPrefix(relativePath, ".."+string(os.PathSeparator)))
}

func (s *Session) WindowTitle() string {
	if s.currentFile == "" {
		return s.baseTitle
	}

	return s.baseTitle + " - " + filepath.Base(s.currentFile)
}
