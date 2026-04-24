package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"lianAPI/internal/config"
	"lianAPI/internal/gateway"
	"lianAPI/internal/mcp"
	"lianAPI/internal/plugin"
	"lianAPI/internal/server"
	"lianAPI/internal/tui"
)

const (
	cyan   = "\033[36m"
	green  = "\033[32m"
	yellow = "\033[33m"
	red    = "\033[31m"
	reset  = "\033[0m"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	cfgMgr := config.New()

	switch os.Args[1] {
	case "configure", "config":
		handleConfigure(cfgMgr)
	case "start":
		handleStart(cfgMgr)
	case "list":
		handleList(cfgMgr)
	case "docs":
		handleDocs(cfgMgr)
	case "search":
		handleSearch(cfgMgr)
	case "connect":
		handleConnect()
	case "plugin":
		handlePlugin()
	case "mcp":
		handleMCP()
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Printf("Unknown command: %s\n\n", os.Args[1])
		printUsage()
	}
}

func printUsage() {
	fmt.Println()
	fmt.Printf("  %slianAPI%s - AI-friendly API Gateway", cyan, reset)
	fmt.Println()
	fmt.Println()
	fmt.Println("  Usage:")
	fmt.Println("    lian configure    Configure a provider (interactive TUI)")
	fmt.Println("    lian start        Start the API gateway server (port 1437)")
	fmt.Println("    lian list         List configured providers")
	fmt.Println("    lian docs         Generate documentation for AI agents")
	fmt.Println("    lian search       Search available providers")
	fmt.Println("    lian connect      Connect to AI platforms (OpenClaw, OpenCode)")
	fmt.Println("    lian plugin       Plugin management")
	fmt.Println("    lian help         Show this help message")
	fmt.Println()
	fmt.Println("  Commands:")
	fmt.Printf("    %sconfigure%s    Launch interactive TUI to configure providers\n", green, reset)
	fmt.Printf("    %sstart%s        Start the lianAPI server\n", green, reset)
	fmt.Printf("    %slist%s         Show all configured providers\n", green, reset)
	fmt.Printf("    %sdocs%s         Generate AI-readable API documentation\n", green, reset)
	fmt.Printf("    %ssearch%s       List providers available in apiproviders repo\n", green, reset)
	fmt.Printf("    %sconnect%s       Connect to AI platforms (openclaw, opencode)\n", green, reset)
	fmt.Printf("    %splugin%s       Create and manage local API plugins\n", green, reset)
	fmt.Println()
}

func handleConfigure(cfgMgr *config.Manager) {
	tui.RunConfigure(cfgMgr)
}

func handleStart(cfgMgr *config.Manager) {
	if err := cfgMgr.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	port := cfgMgr.Config.Port
	if port == 0 {
		port = 1437
	}

	handler := server.New(cfgMgr)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	clearScreen()
	printBanner()
	fmt.Println()
	fmt.Printf("  %slianAPI server starting...%s", green, reset)
	fmt.Println()
	fmt.Println("  Endpoints:")
	fmt.Println("    POST /api/call   - Call an API")
	fmt.Println("    GET  /discover   - Discover available APIs")
	fmt.Println("    GET  /providers  - List configured providers")
	fmt.Println("    GET  /health     - Health check")
	fmt.Println()
	fmt.Printf("  Server running on http://localhost:%d\n", port)
	fmt.Println()
	fmt.Println("  Press Ctrl+C to stop")
	fmt.Println()

	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), mux); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}

func handleList(cfgMgr *config.Manager) {
	if err := cfgMgr.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	providers := cfgMgr.ListProviders()
	if len(providers) == 0 {
		fmt.Println("  No providers configured.")
		fmt.Println("  Run 'lian configure' to add one.")
		return
	}

	for _, p := range providers {
		name, _ := p["name"].(string)
		baseURL, _ := p["baseURL"].(string)
		source, _ := p["source"].(string)
		apis, _ := p["apis"].([]interface{})

		fmt.Printf("  %s%s%s (%s)\n", cyan, name, reset, baseURL)
		if source != "" {
			fmt.Printf("    source: %s\n", source)
		}
		for _, a := range apis {
			api := a.(map[string]interface{})
			apiName, _ := api["name"].(string)
			method, _ := api["method"].(string)
			fmt.Printf("    - %s %s\n", method, apiName)
		}
	}
}

func handleDocs(cfgMgr *config.Manager) {
	if err := cfgMgr.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	providers := cfgMgr.ListProviders()

	fmt.Println("# lianAPI Skills")
	fmt.Println()
	fmt.Println("lianAPI is a unified API gateway for AI agents.")
	fmt.Println()
	fmt.Println("## Endpoint")
	fmt.Println()
	fmt.Println("```")
	fmt.Println("POST /api/call")
	fmt.Println("```")
	fmt.Println()
	fmt.Println("## Request Format")
	fmt.Println()
	fmt.Println("```json")
	fmt.Println("{")
	fmt.Println(`  "provider": "provider-name",`)
	fmt.Println(`  "api": "api-name",`)
	fmt.Println(`  "pathParams": {},`)
	fmt.Println(`  "queryParams": {},`)
	fmt.Println(`  "headers": {},`)
	fmt.Println(`  "body": {}`)
	fmt.Println("}")
	fmt.Println("```")
	fmt.Println()
	fmt.Println("## Available Providers")
	fmt.Println()

	for _, p := range providers {
		name, _ := p["name"].(string)
		baseURL, _ := p["baseURL"].(string)
		apis, _ := p["apis"].([]interface{})

		fmt.Printf("### %s\n", name)
		fmt.Printf("Base URL: `%s`\n\n", baseURL)

		for _, a := range apis {
			api := a.(map[string]interface{})
			apiName, _ := api["name"].(string)
			method, _ := api["method"].(string)
			apiPath, _ := api["path"].(string)
			desc, _ := api["description"].(string)

			fmt.Printf("#### %s\n", apiName)
			fmt.Printf("`%s %s`\n\n", method, apiPath)
			fmt.Printf("%s\n\n", desc)
		}
	}
}

func handleSearch(cfgMgr *config.Manager) {
	loader := gateway.NewLoader("", "")
	providers, err := loader.ListLocalProviders()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to list providers: %v\n", err)
		os.Exit(1)
	}

	query := ""
	if len(os.Args) > 2 {
		query = os.Args[2]
	}

	if query == "" {
		fmt.Println("  Available providers:")
		fmt.Println()
		for _, p := range providers {
			fmt.Printf("    %s- %s%s\n", cyan, p, reset)
		}
		fmt.Println()
		fmt.Println("  Usage: lian search <keyword>")
		fmt.Println("  Example: lian search github")
		fmt.Println("           lian search email")
		fmt.Println("           lian search chat")
		return
	}

	fmt.Printf("  Searching providers for: %s%s%s\n", yellow, query, reset)
	fmt.Println()

	matchCount := 0

	for _, providerName := range providers {
		p, err := loader.LoadLocalProvider(providerName)
		if err != nil {
			continue
		}

		nameMatch := containsIgnoreCase(p.Name, query)

		descMatch := containsIgnoreCase(p.Description, query)

		var matchedModels []string
		for _, model := range p.Models {
			if containsIgnoreCase(model, query) {
				matchedModels = append(matchedModels, model)
			}
		}

		var matchedAPIs []map[string]interface{}
		for _, api := range p.APIs {
			if containsIgnoreCase(api["name"].(string), query) || containsIgnoreCase(api["description"].(string), query) {
				matchedAPIs = append(matchedAPIs, api)
			}
		}

		if nameMatch || descMatch || len(matchedModels) > 0 || len(matchedAPIs) > 0 {
			matchCount++
			fmt.Printf("  %s%s%s\n", cyan, p.Name, reset)
			fmt.Printf("    Base URL: %s\n", p.BaseURL)
			if p.Description != "" {
				fmt.Printf("    Description: %s\n", p.Description)
			}

			if len(matchedModels) > 0 {
				fmt.Printf("    %sMatching models:%s\n", yellow, reset)
				for _, m := range matchedModels {
					fmt.Printf("      - %s\n", m)
				}
			}

			if len(matchedAPIs) > 0 {
				fmt.Println("    Matching APIs:")
				for _, api := range matchedAPIs {
					method, _ := api["method"].(string)
					apiName, _ := api["name"].(string)
					desc, _ := api["description"].(string)
					fmt.Printf("      %s %s - %s\n", method, apiName, desc)
				}
			}
			fmt.Println()
		}
	}

	fmt.Printf("  Found %d matching providers\n", matchCount)
	if matchCount == 0 {
		fmt.Println("  No matches found. Try a different keyword.")
	}
}

func containsIgnoreCase(s, substr string) bool {
	s = strings.ToLower(s)
	substr = strings.ToLower(substr)
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func handleConnect() {
	if len(os.Args) < 3 {
		fmt.Println("  Usage: lian connect <target>")
		fmt.Println()
		fmt.Println("  Supported targets:")
		fmt.Println("    openclaw    Connect to OpenClaw")
		fmt.Println("    opencode    Connect to OpenCode (via MCP)")
		return
	}

	target := os.Args[2]

	switch target {
	case "openclaw":
		connectOpenClaw()
	case "opencode":
		connectOpenCode()
	default:
		fmt.Printf("  Unknown target: %s\n", target)
		fmt.Println("  Supported: openclaw, opencode")
	}
}

func connectOpenClaw() {
	openclawDir := os.Getenv("HOME") + "/.openclaw/skills"
	openclawCfg := os.Getenv("HOME") + "/.openclaw/openclaw.json"
	lianSkillDir := os.Getenv("HOME") + "/.lian/skills"
	lianSkillSrc := os.Getenv("HOME") + "/.lian/skills/lian-api"

	if _, err := os.Stat(openclawDir); os.IsNotExist(err) {
		fmt.Printf("  %sERROR%s: OpenClaw not found at %s\n", red, reset, openclawDir)
		fmt.Println("  Make sure OpenClaw is installed.")
		return
	}

	if err := os.MkdirAll(lianSkillDir, 0755); err != nil {
		fmt.Printf("  %sERROR%s: Failed to create lian skills dir: %v\n", red, reset, err)
		return
	}

	lianBin, _ := os.Executable()
	lianDir := filepath.Dir(lianBin)
	projectSkillSrc := lianDir + "/skills/lian-api"

	if _, err := os.Stat(projectSkillSrc); err == nil {
		os.Symlink(projectSkillSrc, lianSkillSrc)
	} else {
		fmt.Printf("  %sWARN%s: Skill source not found at %s\n", yellow, reset, projectSkillSrc)
	}

	targetDir := openclawDir + "/lian-api"
	if err := os.Remove(targetDir); err != nil && !os.IsNotExist(err) {
		fmt.Printf("  %sERROR%s: Failed to remove old link: %v\n", red, reset, err)
	}

	if err := os.Symlink(lianSkillSrc, targetDir); err != nil {
		fmt.Printf("  %sERROR%s: Failed to create symlink: %v\n", red, reset, err)
		return
	}

	var cfg map[string]interface{}
	cfgData, err := os.ReadFile(openclawCfg)
	if err == nil {
		json.Unmarshal(cfgData, &cfg)
	} else {
		cfg = make(map[string]interface{})
	}

	skills, ok := cfg["skills"].(map[string]interface{})
	if !ok {
		skills = make(map[string]interface{})
		cfg["skills"] = skills
	}
	entries, ok := skills["entries"].(map[string]interface{})
	if !ok {
		entries = make(map[string]interface{})
		skills["entries"] = entries
	}
	entries["lian-api"] = map[string]interface{}{"enabled": true}

	newCfgData, _ := json.MarshalIndent(cfg, "", "  ")
	os.WriteFile(openclawCfg, newCfgData, 0644)

	fmt.Printf("  %slianAPI%s connected to OpenClaw!\n", green, reset)
	fmt.Println()
	fmt.Printf("  Skill linked: %s%s%s\n", cyan, targetDir, reset)
	fmt.Println()
	fmt.Println("  Restart OpenClaw to use the skill.")
}

func connectOpenCode() {
	opencodeDir := os.Getenv("HOME") + "/.opencode"

	if _, err := os.Stat(opencodeDir); os.IsNotExist(err) {
		fmt.Printf("  %sERROR%s: OpenCode not found at %s\n", red, reset, opencodeDir)
		fmt.Println("  Make sure OpenCode is installed.")
		return
	}

	lianBin, err := os.Executable()
	if err != nil {
		lianBin = "lian"
	}

	home, _ := os.UserHomeDir()
	configDir := filepath.Join(home, ".config", "opencode")
	configFile := filepath.Join(configDir, "opencode.json")

	mcpConfig := map[string]interface{}{
		"type":        "local",
		"command":     []string{lianBin, "mcp"},
		"environment": map[string]string{},
		"enabled":     true,
	}

	var existingConfig map[string]interface{}
	if data, err := os.ReadFile(configFile); err == nil {
		json.Unmarshal(data, &existingConfig)
	}

	if existingConfig == nil {
		existingConfig = map[string]interface{}{}
	}

	existingConfig["mcp"] = map[string]interface{}{
		"lian": mcpConfig,
	}

	if err := os.MkdirAll(configDir, 0755); err != nil {
		fmt.Printf("  %sERROR%s: Failed to create config dir: %v\n", red, reset, err)
		return
	}

	data, _ := json.MarshalIndent(existingConfig, "", "  ")
	if err := os.WriteFile(configFile, data, 0644); err != nil {
		fmt.Printf("  %sERROR%s: Failed to write config: %v\n", red, reset, err)
		return
	}

	fmt.Printf("  %slianAPI%s connected to OpenCode!\n", green, reset)
	fmt.Println()
	fmt.Printf("  MCP server configured at: %s%s%s\n", cyan, configFile, reset)
	fmt.Println()
	fmt.Println("  Run 'opencode mcp list' to verify.")
	fmt.Println()
	fmt.Println("  Tools available:")
	fmt.Println("    - quicksudo.Execute  (run sudo commands)")
	fmt.Println("    - quicksudo.VerifyKey")
	fmt.Println("    - quicksudo.Config")
	fmt.Println("    - my-weather.Echo")
}

func handleMCP() {
	server := mcp.NewServer()
	if err := server.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "MCP server error: %v\n", err)
		os.Exit(1)
	}
}

func clearScreen() {
	cmd := exec.Command("clear")
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func printBanner() {
	fmt.Printf("  %slianAPI%s - AI-friendly API Gateway", cyan, reset)
}

func handlePlugin() {
	pluginMgr := plugin.NewManager()

	subcmd := ""
	if len(os.Args) > 2 {
		subcmd = os.Args[2]
	}

	switch subcmd {
	case "", "list":
		handlePluginList(pluginMgr)
	case "create":
		handlePluginCreate(pluginMgr)
	case "install":
		handlePluginInstall(pluginMgr)
	case "remove", "rm", "uninstall":
		handlePluginRemove(pluginMgr)
	case "info":
		handlePluginInfo(pluginMgr)
	case "help":
		printPluginUsage()
	default:
		if strings.HasPrefix(subcmd, "-") {
			printPluginUsage()
		} else {
			fmt.Printf("Unknown plugin command: %s\n", subcmd)
			printPluginUsage()
		}
	}
}

func printPluginUsage() {
	fmt.Println()
	fmt.Println("  lian plugin - Plugin management")
	fmt.Println()
	fmt.Println("  Usage:")
	fmt.Println("    lian plugin list          List installed plugins")
	fmt.Println("    lian plugin create <name> Create a new plugin")
	fmt.Println("    lian plugin install <path> Install a plugin from path")
	fmt.Println("    lian plugin remove <name>  Remove a plugin")
	fmt.Println("    lian plugin info <name>    Show plugin details")
	fmt.Println()
	fmt.Println("  Examples:")
	fmt.Println("    lian plugin create my-api")
	fmt.Println("    lian plugin install ./my-weather-plugin")
	fmt.Println("    lian plugin remove my-api")
	fmt.Println()
}

func handlePluginList(m *plugin.Manager) {
	manifests, err := m.GetAll()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to list plugins: %v\n", err)
		return
	}

	if len(manifests) == 0 {
		fmt.Println("  No plugins installed.")
		fmt.Println("  Run 'lian plugin create <name>' to create one.")
		fmt.Println("  Or 'lian plugin install <path>' to install from a directory.")
		return
	}

	fmt.Println("  Installed plugins:")
	fmt.Println()
	for _, p := range manifests {
		fmt.Printf("  %s%s%s %s(v%s)\n", cyan, p.Name, reset, yellow, p.Version)
		fmt.Printf("    %s\n", p.Description)
		fmt.Printf("    APIs: ")
		for i, api := range p.APIs {
			if i > 0 {
				fmt.Print(", ")
			}
			fmt.Printf("%s %s", api.Method, api.Name)
		}
		fmt.Println()
		fmt.Println()
	}
}

func handlePluginCreate(m *plugin.Manager) {
	if len(os.Args) < 4 {
		fmt.Println("  Usage: lian plugin create <name> [description]")
		fmt.Println()
		fmt.Println("  Example: lian plugin create my-weather 'Weather API plugin'")
		return
	}

	name := os.Args[3]
	if !plugin.IsValidName(name) {
		fmt.Printf("  %sERROR%s: Invalid plugin name. Use only letters, numbers, - and _\n", red, reset)
		return
	}

	description := "My custom API plugin"
	if len(os.Args) > 4 {
		description = strings.Join(os.Args[4:], " ")
	}

	author := os.Getenv("USER")
	if author == "" {
		author = "anonymous"
	}

	if err := m.Create(name, description, author); err != nil {
		fmt.Fprintf(os.Stderr, "  %sERROR%s: %v\n", red, reset, err)
		return
	}

	pluginDir := m.GetPluginDir(name)
	lang := "python"
	if err := plugin.CreateSampleFiles(pluginDir, lang); err != nil {
		fmt.Fprintf(os.Stderr, "  Warning: Failed to create sample files: %v\n", err)
	}

	fmt.Printf("  %sPlugin '%s' created successfully!%s\n", green, name, reset)
	fmt.Println()
	fmt.Printf("  Location: %s%s%s\n", cyan, pluginDir, reset)
	fmt.Println()
	fmt.Println("  Next steps:")
	fmt.Printf("    1. Edit %s/plugin.json%s to define your APIs\n", yellow, reset)
	fmt.Printf("    2. Implement your handler in %s/handler.py%s\n", yellow, reset)
	fmt.Printf("    3. Test with %slian plugin info %s%s\n", yellow, name, reset)
}

func handlePluginInstall(m *plugin.Manager) {
	if len(os.Args) < 4 {
		fmt.Println("  Usage: lian plugin install <path>")
		fmt.Println()
		fmt.Println("  Example: lian plugin install ./my-weather-plugin")
		return
	}

	path := os.Args[3]
	if err := m.Install(path); err != nil {
		fmt.Fprintf(os.Stderr, "  %sERROR%s: %v\n", red, reset, err)
		return
	}

	fmt.Printf("  %sPlugin installed successfully!%s\n", green, reset)
	fmt.Println()
	fmt.Println("  Run 'lian plugin list' to see all plugins.")
}

func handlePluginRemove(m *plugin.Manager) {
	if len(os.Args) < 4 {
		fmt.Println("  Usage: lian plugin remove <name>")
		fmt.Println()
		fmt.Println("  Example: lian plugin remove my-weather")
		return
	}

	name := os.Args[3]
	if err := m.Remove(name); err != nil {
		fmt.Fprintf(os.Stderr, "  %sERROR%s: %v\n", red, reset, err)
		return
	}

	fmt.Printf("  %sPlugin '%s' removed successfully!%s\n", green, name, reset)
}

func handlePluginInfo(m *plugin.Manager) {
	if len(os.Args) < 4 {
		fmt.Println("  Usage: lian plugin info <name>")
		fmt.Println()
		fmt.Println("  Example: lian plugin info my-weather")
		return
	}

	name := os.Args[3]
	manifest, err := m.Get(name)
	if err != nil {
		fmt.Fprintf(os.Stderr, "  %sERROR%s: Plugin '%s' not found\n", red, reset, name)
		return
	}

	fmt.Println()
	fmt.Printf("  %s%s%s v%s\n", cyan, manifest.Name, reset, manifest.Version)
	fmt.Printf("  %s\n", manifest.Description)
	fmt.Println()
	fmt.Printf("  Author: %s\n", manifest.Author)
	fmt.Printf("  Language: %s\n", manifest.Language)
	fmt.Printf("  Handler: %s\n", manifest.Handler)
	fmt.Println()
	fmt.Println("  APIs:")
	for _, api := range manifest.APIs {
		fmt.Printf("    %s %s - %s\n", cyan, api.Method, api.Name)
		fmt.Printf("      Path: %s\n", api.Path)
		if len(api.Params) > 0 {
			fmt.Printf("      Params:")
			for _, p := range api.Params {
				req := ""
				if p.Required {
					req = " (required)"
				}
				fmt.Printf(" %s%s%s", p.Name, req, reset)
			}
			fmt.Println()
		}
	}
	fmt.Println()
	fmt.Printf("  Location: %s%s%s\n", cyan, m.GetPluginDir(name), reset)
}
