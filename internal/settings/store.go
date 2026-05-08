package settings

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"mini-ide/internal/ai"
)

type Data struct {
	ThemeID       string      `json:"themeId,omitempty"`
	WorkspaceRoot string      `json:"workspaceRoot,omitempty"`
	AI            ai.Settings `json:"ai,omitempty"`
}

type Store struct {
	path string
}

func NewStore(path string) *Store {
	return &Store{path: filepath.Clean(path)}
}

func (s *Store) Path() string {
	return s.path
}

func (s *Store) Load() (Data, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return Data{}, nil
	}
	if err != nil {
		return Data{}, err
	}

	var current Data
	if err := json.Unmarshal(data, &current); err != nil {
		return Data{}, err
	}

	return current, nil
}

func (s *Store) Save(data Data) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}

	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.path, encoded, 0o644)
}
