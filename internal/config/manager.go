package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

var ConfigPath string

type Manager struct {
	Config *Config
}

type Config struct {
	Port      int                   `json:"port"`
	Providers []map[string]interface{} `json:"providers"`
}

func New() *Manager {
	home, _ := os.UserHomeDir()
	defaultPath := filepath.Join(home, ".lian", "config.json")
	if ConfigPath == "" {
		ConfigPath = defaultPath
	}
	return &Manager{Config: &Config{Port: 1437, Providers: []map[string]interface{}{}}}
}

func (m *Manager) Load() error {
	data, err := os.ReadFile(ConfigPath)
	if err != nil {
		if os.IsNotExist(err) {
			m.Config = &Config{Port: 1437, Providers: []map[string]interface{}{}}
			return nil
		}
		return fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("parse config: %w", err)
	}
	m.Config = &cfg
	return nil
}

func (m *Manager) Save() error {
	dir := filepath.Dir(ConfigPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	data, err := json.MarshalIndent(m.Config, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	if err := os.WriteFile(ConfigPath, data, 0644); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

func (m *Manager) AddProviderFromSpec(spec *ProviderSpec) error {
	provider := map[string]interface{}{
		"name":     spec.Name,
		"baseURL":  spec.BaseURL,
		"auth": map[string]interface{}{
			"type":   spec.AuthType,
			"params": spec.AuthParams,
		},
		"apis":    spec.APIs,
		"headers": map[string]string{},
		"source":  spec.Source,
		"repo":    spec.Repo,
	}

	for i, p := range m.Config.Providers {
		if p["name"] == spec.Name {
			m.Config.Providers[i] = provider
			return m.Save()
		}
	}
	m.Config.Providers = append(m.Config.Providers, provider)
	return m.Save()
}

type ProviderSpec struct {
	Name       string
	BaseURL    string
	AuthType   string
	AuthParams map[string]string
	APIs       []interface{}
	Source     string
	Repo       string
}

func (m *Manager) RemoveProvider(name string) error {
	providers := make([]map[string]interface{}, 0)
	for _, p := range m.Config.Providers {
		if p["name"] != name {
			providers = append(providers, p)
		}
	}
	m.Config.Providers = providers
	return m.Save()
}

func (m *Manager) GetProvider(name string) map[string]interface{} {
	for _, p := range m.Config.Providers {
		if p["name"] == name {
			return p
		}
	}
	return nil
}

func (m *Manager) ListProviders() []map[string]interface{} {
	return m.Config.Providers
}
