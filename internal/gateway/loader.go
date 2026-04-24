package gateway

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"lianAPI/pkg/model"
)

type Loader struct {
	owner string
	repo  string
}

func NewLoader(owner, repo string) *Loader {
	return &Loader{owner: owner, repo: repo}
}

func (l *Loader) LoadLocalProvider(name string) (*model.Provider, error) {
	localPath := filepath.Join("providers", name+".json")
	data, err := os.ReadFile(localPath)
	if err != nil {
		return nil, fmt.Errorf("local provider not found: %w", err)
	}

	var p model.Provider
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("parse provider: %w", err)
	}

	return &p, nil
}

func (l *Loader) FetchProvider(providerName string) (*model.Provider, error) {
	fileURL := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/main/%s.json",
		l.owner, l.repo, providerName)

	resp, err := http.Get(fileURL)
	if err != nil {
		return nil, fmt.Errorf("fetch provider: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("provider '%s' not found in %s/%s", providerName, l.owner, l.repo)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("failed to fetch: status %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var p model.Provider
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("parse provider: %w", err)
	}

	return &p, nil
}

func (l *Loader) ListProviders() ([]string, error) {
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/", l.owner, l.repo)

	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("list providers: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("repo %s/%s not found", l.owner, l.repo)
	}

	var contents []struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&contents); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	var providers []string
	for _, c := range contents {
		if c.Type == "file" && strings.HasSuffix(c.Name, ".json") {
			providers = append(providers, strings.TrimSuffix(c.Name, ".json"))
		}
	}

	return providers, nil
}

func (l *Loader) ListLocalProviders() ([]string, error) {
	localPath := "providers"
	entries, err := os.ReadDir(localPath)
	if err != nil {
		return nil, fmt.Errorf("read providers dir: %w", err)
	}

	var providers []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			name := strings.TrimSuffix(e.Name(), ".json")
			providers = append(providers, name)
		}
	}
	return providers, nil
}
