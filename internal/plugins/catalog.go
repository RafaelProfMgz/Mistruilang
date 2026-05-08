package plugins

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
)

type Descriptor struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Author      string   `json:"author"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Status      string   `json:"status"`
	Path        string   `json:"-"`
}

type Catalog struct {
	dir string
}

func NewCatalog(dir string) *Catalog {
	return &Catalog{dir: dir}
}

func (c *Catalog) List() ([]Descriptor, error) {
	entries, err := os.ReadDir(c.dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var descriptors []Descriptor
	var loadErrors []error
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		descriptor, err := c.load(entry.Name())
		if err != nil {
			loadErrors = append(loadErrors, err)
			continue
		}
		descriptors = append(descriptors, descriptor)
	}

	sort.Slice(descriptors, func(i, j int) bool {
		return descriptors[i].Name < descriptors[j].Name
	})
	return descriptors, errors.Join(loadErrors...)
}

func (c *Catalog) load(name string) (Descriptor, error) {
	dir := filepath.Join(c.dir, name)
	data, err := os.ReadFile(filepath.Join(dir, "plugin.json"))
	if err != nil {
		return Descriptor{}, err
	}

	var descriptor Descriptor
	if err := json.Unmarshal(data, &descriptor); err != nil {
		return Descriptor{}, err
	}
	if descriptor.ID == "" {
		descriptor.ID = name
	}
	if descriptor.Name == "" {
		descriptor.Name = descriptor.ID
	}
	descriptor.Path = dir
	return descriptor, nil
}
