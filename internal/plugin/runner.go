package plugin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type Runner struct {
	manager *Manager
}

func NewRunner(m *Manager) *Runner {
	return &Runner{manager: m}
}

type Request struct {
	Method  string                 `json:"method"`
	Path    string                 `json:"path"`
	Params  map[string]interface{} `json:"params"`
	Headers map[string]string      `json:"headers"`
	Body    interface{}            `json:"body"`
}

type Response struct {
	Status  int                    `json:"status"`
	Headers map[string]string      `json:"headers"`
	Body    interface{}            `json:"body"`
	Error   string                 `json:"error,omitempty"`
}

func (r *Runner) Run(pluginName string, apiName string, req *Request) (*Response, error) {
	manifest, err := r.manager.Get(pluginName)
	if err != nil {
		return nil, fmt.Errorf("plugin not found: %w", err)
	}

	var apiDef *APIDefinition
	for i := range manifest.APIs {
		if manifest.APIs[i].Name == apiName {
			apiDef = &manifest.APIs[i]
			break
		}
	}
	if apiDef == nil {
		return nil, fmt.Errorf("API '%s' not found in plugin '%s'", apiName, pluginName)
	}

	pluginDir := r.manager.GetPluginDir(pluginName)
	return r.executeHandler(manifest, pluginDir, apiDef.Path, req)
}

func (r *Runner) executeHandler(m *Manifest, pluginDir string, apiPath string, req *Request) (*Response, error) {
	switch m.Language {
	case "python":
		return r.runPython(pluginDir, m.Handler, apiPath, req)
	case "javascript", "node":
		return r.runNode(pluginDir, m.Handler, apiPath, req)
	case "shell":
		return r.runShell(pluginDir, m.Handler, apiPath, req)
	case "go":
		return r.runGo(pluginDir, m.Handler, apiPath, req)
	default:
		return nil, fmt.Errorf("unsupported language: %s", m.Language)
	}
}

func (r *Runner) runPython(dir, handler, apiPath string, req *Request) (*Response, error) {
	script := filepath.Join(dir, handler)
	if _, err := os.Stat(script); os.IsNotExist(err) {
		return nil, fmt.Errorf("handler not found: %s", script)
	}

	input := map[string]interface{}{
		"api":     apiPath,
		"method":  req.Method,
		"path":    req.Path,
		"params":  req.Params,
		"headers": req.Headers,
		"body":    req.Body,
	}

	data, _ := json.Marshal(input)
	cmd := exec.Command("python3", script)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(data)
	cmd.Stdout = &bytes.Buffer{}
	cmd.Stderr = &bytes.Buffer{}
	cmd.Run()

	var resp Response
	json.Unmarshal(cmd.Stdout.(*bytes.Buffer).Bytes(), &resp)
	return &resp, nil
}

func (r *Runner) runNode(dir, handler, apiPath string, req *Request) (*Response, error) {
	script := filepath.Join(dir, handler)
	if _, err := os.Stat(script); os.IsNotExist(err) {
		return nil, fmt.Errorf("handler not found: %s", script)
	}

	input := map[string]interface{}{
		"api":     apiPath,
		"method":  req.Method,
		"path":    req.Path,
		"params":  req.Params,
		"headers": req.Headers,
		"body":    req.Body,
	}

	data, _ := json.Marshal(input)
	cmd := exec.Command("node", script)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(data)
	cmd.Stdout = &bytes.Buffer{}
	cmd.Stderr = &bytes.Buffer{}
	cmd.Run()

	var resp Response
	json.Unmarshal(cmd.Stdout.(*bytes.Buffer).Bytes(), &resp)
	return &resp, nil
}

func (r *Runner) runShell(dir, handler, apiPath string, req *Request) (*Response, error) {
	script := filepath.Join(dir, handler)
	if _, err := os.Stat(script); os.IsNotExist(err) {
		return nil, fmt.Errorf("handler not found: %s", script)
	}

	env := os.Environ()
	env = append(env,
		"LIAN_API="+apiPath,
		"LIAN_METHOD="+req.Method,
		"LIAN_PATH="+req.Path,
	)

	data, _ := json.Marshal(req.Body)
	env = append(env, "LIAN_BODY="+string(data))

	cmd := exec.Command("bash", script)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdout = &bytes.Buffer{}
	cmd.Stderr = &bytes.Buffer{}
	cmd.Run()

	var resp Response
	resp.Status = 200
	resp.Body = cmd.Stdout.(*bytes.Buffer).String()
	return &resp, nil
}

func (r *Runner) runGo(dir, handler, apiPath string, req *Request) (*Response, error) {
	script := filepath.Join(dir, handler)
	if _, err := os.Stat(script); os.IsNotExist(err) {
		return nil, fmt.Errorf("handler not found: %s", script)
	}

	input := map[string]interface{}{
		"api":     apiPath,
		"method":  req.Method,
		"path":    req.Path,
		"params":  req.Params,
		"headers": req.Headers,
		"body":    req.Body,
	}

	data, _ := json.Marshal(input)
	cmd := exec.Command("go", "run", script)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(data)
	cmd.Stdout = &bytes.Buffer{}
	cmd.Stderr = &bytes.Buffer{}
	cmd.Run()

	var resp Response
	json.Unmarshal(cmd.Stdout.(*bytes.Buffer).Bytes(), &resp)
	return &resp, nil
}

func GetExampleHandler(lang string) string {
	switch lang {
	case "python":
		return `#!/usr/bin/env python3
import sys, json

data = json.load(sys.stdin)
print(json.dumps({
    "status": 200,
    "body": {"echo": data.get("body", {}), "from": "my-plugin"}
}))`
	case "javascript":
		return `#!/usr/bin/env node
const data = JSON.parse(require('fs').readFileSync(0));
console.log(JSON.stringify({
    status: 200,
    body: { echo: data.body, from: 'my-plugin' }
}));`
	case "shell":
		return `#!/bin/bash
echo "{\"status\": 200, \"body\": {\"echo\": \"$LIAN_BODY\", \"from\": \"my-plugin\"}}"`
	default:
		return ""
	}
}

func CreateSampleFiles(dir, lang string) error {
	handler := GetExampleHandler(lang)
	ext := map[string]string{"python": ".py", "javascript": ".js", "shell": ".sh", "go": ".go"}[lang]

	if lang == "shell" {
		return os.WriteFile(filepath.Join(dir, "handler"+ext), []byte(handler), 0755)
	}
	return os.WriteFile(filepath.Join(dir, "handler"+ext), []byte(handler), 0644)
}
