package plugin

import (
	"fmt"
	"os"
	"path/filepath"
	"unicode"
)

type Manager struct {
	pluginsDir string
}

func NewManager() *Manager {
	home, _ := os.UserHomeDir()
	return &Manager{
		pluginsDir: filepath.Join(home, ".lian", "plugins"),
	}
}

func (m *Manager) EnsureDir() error {
	return os.MkdirAll(m.pluginsDir, 0755)
}

func (m *Manager) List() ([]string, error) {
	if err := m.EnsureDir(); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(m.pluginsDir)
	if err != nil {
		return nil, err
	}

	var plugins []string
	for _, e := range entries {
		if e.IsDir() {
			plugins = append(plugins, e.Name())
		}
	}
	return plugins, nil
}

func (m *Manager) Install(srcPath string) error {
	if err := m.EnsureDir(); err != nil {
		return err
	}

	manifest, err := Load(srcPath)
	if err != nil {
		return fmt.Errorf("invalid plugin: %w", err)
	}

	dest := filepath.Join(m.pluginsDir, manifest.Name)
	if _, err := os.Stat(dest); err == nil {
		return fmt.Errorf("plugin '%s' already installed", manifest.Name)
	}

	if err := os.Rename(srcPath, dest); err != nil {
		if err := copyDir(srcPath, dest); err != nil {
			return fmt.Errorf("failed to copy plugin: %w", err)
		}
	}

	return nil
}

func (m *Manager) Remove(name string) error {
	dir := filepath.Join(m.pluginsDir, name)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return fmt.Errorf("plugin '%s' not found", name)
	}
	return os.RemoveAll(dir)
}

func (m *Manager) Get(name string) (*Manifest, error) {
	dir := filepath.Join(m.pluginsDir, name)
	return Load(dir)
}

func (m *Manager) GetAll() ([]*Manifest, error) {
	names, err := m.List()
	if err != nil {
		return nil, err
	}

	var manifests []*Manifest
	for _, name := range names {
		m, err := m.Get(name)
		if err != nil {
			continue
		}
		manifests = append(manifests, m)
	}
	return manifests, nil
}

func (m *Manager) Create(name, description, author string) error {
	if err := m.EnsureDir(); err != nil {
		return err
	}

	dir := filepath.Join(m.pluginsDir, name)
	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("plugin '%s' already exists", name)
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	manifest := &Manifest{
		Name:        name,
		Version:     "1.0.0",
		Description: description,
		Author:      author,
		APIs: []APIDefinition{
			{
				Name:        "Echo",
				Path:        "/" + name + "/echo",
				Method:      "POST",
				Description: "Echo back the input",
				Params: []Param{
					{Name: "message", Type: "string", Required: true},
				},
			},
		},
		Handler:  "handler.py",
		Language: "python",
		Requirements: []string{},
	}

	return manifest.Save(dir)
}

func (m *Manager) GetPluginDir(name string) string {
	return filepath.Join(m.pluginsDir, name)
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		rel, _ := filepath.Rel(src, path)
		dest := filepath.Join(dst, rel)

		if info.IsDir() {
			return os.MkdirAll(dest, info.Mode())
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(dest, data, info.Mode())
	})
}

func IsValidName(name string) bool {
	if len(name) < 2 || len(name) > 32 {
		return false
	}
	for _, c := range name {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) && c != '-' && c != '_' {
			return false
		}
	}
	return true
}
