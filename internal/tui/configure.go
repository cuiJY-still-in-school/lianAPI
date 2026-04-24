package tui

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"lianAPI/internal/config"
	"lianAPI/internal/gateway"
)

const (
	cyan   = "\033[36m"
	green  = "\033[32m"
	red    = "\033[31m"
	yellow = "\033[33m"
	reset  = "\033[0m"
)

func RunConfigure(cfgMgr *config.Manager) {
	clearScreen()
	printHeader()
	fmt.Println()
	fmt.Println("  Configure a new API provider")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)

	fmt.Printf("  [%s1%s] From apiproviders repo %s(recommended)%s\n", green, reset, yellow, reset)
	fmt.Printf("  [%s2%s] Local providers (tavily, brave-search)\n", green, reset)
	fmt.Printf("  [%s3%s] Manual configuration\n", green, reset)
	fmt.Println()
	fmt.Print("  Select: ")

	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(choice)

	if choice == "1" {
		configureFromRepo(cfgMgr, reader)
	} else if choice == "2" {
		configureLocal(cfgMgr, reader)
	} else {
		configureManual(cfgMgr, reader)
	}
}

func configureFromRepo(cfgMgr *config.Manager, reader *bufio.Reader) {
	clearScreen()
	printHeader()
	fmt.Println()
	fmt.Println("  Configure from apiproviders repo")
	fmt.Println()

	fmt.Println("  Fetching available providers...")
	loader := gateway.NewLoader("cuiJY-still-in-school", "apiproviders")
	providers, err := loader.ListProviders()
	if err != nil {
		fmt.Printf("\n  %sERROR%s: Failed to fetch providers: %v\n", red, reset, err)
		fmt.Println("  Make sure you have network access to GitHub.")
		waitForEnter(reader)
		return
	}

	fmt.Println("\n  Available providers:")
	for i, p := range providers {
		fmt.Printf("    %s[%d]%s %s\n", green, i+1, reset, p)
	}

	fmt.Println()
	fmt.Print("  Select provider (number): ")

	choiceStr, _ := reader.ReadString('\n')
	choiceStr = strings.TrimSpace(choiceStr)

	var idx int
	fmt.Sscanf(choiceStr, "%d", &idx)
	if idx < 1 || idx > len(providers) {
		fmt.Printf("  %sERROR%s: Invalid selection\n", red, reset)
		waitForEnter(reader)
		return
	}
	providerName := providers[idx-1]

	clearScreen()
	printHeader()
	fmt.Println()
	fmt.Printf("  Configure: %s%s%s\n", cyan, providerName, reset)
	fmt.Println()

	fmt.Printf("  [%s1%s] Personal Access Token (manual)\n", green, reset)
	fmt.Printf("  [%s2%s] OAuth via gh cli %s(recommended)%s\n", green, reset, yellow, reset)
	fmt.Println()
	fmt.Print("  Select auth method: ")

	authChoice, _ := reader.ReadString('\n')
	authChoice = strings.TrimSpace(authChoice)

	authType := "bearer"
	authParams := make(map[string]string)

	if authChoice == "2" {
		clearScreen()
		printHeader()
		fmt.Println()
		fmt.Println("  OAuth via gh cli")
		fmt.Println()
		fmt.Println("  Getting token from gh cli...")

		token, err := getGHAuthToken()
		if err != nil {
			fmt.Printf("\n  %sERROR%s: %v\n", red, reset, err)
			fmt.Println("  Make sure you are logged in with: gh auth login")
			waitForEnter(reader)
			return
		}
		authParams["token"] = token
		fmt.Printf("  %sGot token from gh!%s\n", green, reset)
	} else {
		fmt.Println()
		fmt.Println("  Enter your GitHub Personal Access Token:")
		fmt.Println("  (Create at: https://github.com/settings/tokens)")
		fmt.Println("  Required scopes: repo, gist, read:org")
		fmt.Println()
		fmt.Print("  Token: ")

		token, _ := reader.ReadString('\n')
		token = strings.TrimSpace(token)
		if token == "" {
			fmt.Printf("  %sERROR%s: Token is required\n", red, reset)
			waitForEnter(reader)
			return
		}
		authParams["token"] = token
	}

	provider, err := loader.FetchProvider(providerName)
	if err != nil {
		fmt.Printf("\n  %sERROR%s: Failed to fetch provider: %v\n", red, reset, err)
		waitForEnter(reader)
		return
	}

	apis := make([]interface{}, len(provider.APIs))
	for i, a := range provider.APIs {
		apis[i] = a
	}

	spec := &config.ProviderSpec{
		Name:       provider.Name,
		BaseURL:    provider.BaseURL,
		AuthType:   authType,
		AuthParams: authParams,
		APIs:       apis,
		Source:     "repo",
		Repo:       "cuiJY-still-in-school/apiproviders",
	}

	if err := cfgMgr.AddProviderFromSpec(spec); err != nil {
		fmt.Printf("\n  %sERROR%s: Failed to save: %v\n", red, reset, err)
		waitForEnter(reader)
		return
	}

	clearScreen()
	printHeader()
	fmt.Println()
	fmt.Printf("  %sConfiguration Complete!%s", green, reset)
	fmt.Println()
	fmt.Printf("  Provider: %s\n", providerName)
	fmt.Printf("  Auth: Bearer Token\n")
	fmt.Printf("  APIs: %d available\n", len(provider.APIs))
	fmt.Println()
	fmt.Println("  Run 'lian start' to start the server.")
	waitForEnter(reader)
}

func configureLocal(cfgMgr *config.Manager, reader *bufio.Reader) {
	clearScreen()
	printHeader()
	fmt.Println()
	fmt.Println("  Configure local provider")
	fmt.Println()

	localProviders := []string{"tavily", "brave-search"}

	fmt.Println("  Available local providers:")
	for i, p := range localProviders {
		fmt.Printf("    %s[%d]%s %s\n", green, i+1, reset, p)
	}

	fmt.Println()
	fmt.Print("  Select provider (number): ")

	choiceStr, _ := reader.ReadString('\n')
	choiceStr = strings.TrimSpace(choiceStr)

	var idx int
	fmt.Sscanf(choiceStr, "%d", &idx)
	if idx < 1 || idx > len(localProviders) {
		fmt.Printf("  %sERROR%s: Invalid selection\n", red, reset)
		waitForEnter(reader)
		return
	}
	providerName := localProviders[idx-1]

	clearScreen()
	printHeader()
	fmt.Println()
	fmt.Printf("  Configure: %s%s%s\n", cyan, providerName, reset)
	fmt.Println()

	fmt.Println("  Enter your API Key:")
	fmt.Println()

	if providerName == "tavily" {
		fmt.Println("  Get your API key from: https://app.tavily.com")
		fmt.Println("  Tavily offers free tier with 1000 searches/month")
	} else if providerName == "brave-search" {
		fmt.Println("  Get your API key from: https://api.search.brave.com")
		fmt.Println("  Brave Search offers free tier with 500 searches/month")
	}
	fmt.Println()
	fmt.Print("  API Key: ")

	apiKey, _ := reader.ReadString('\n')
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		fmt.Printf("  %sERROR%s: API Key is required\n", red, reset)
		waitForEnter(reader)
		return
	}

	loader := gateway.NewLoader("", "")
	provider, err := loader.LoadLocalProvider(providerName)
	if err != nil {
		fmt.Printf("\n  %sERROR%s: Failed to load provider: %v\n", red, reset, err)
		waitForEnter(reader)
		return
	}

	authType := "api_key"
	authParams := make(map[string]string)
	if providerName == "tavily" {
		authParams["api_key"] = apiKey
	} else if providerName == "brave-search" {
		authParams["header"] = "X-Subscription-Token"
		authParams["value"] = apiKey
	}

	apis := make([]interface{}, len(provider.APIs))
	for i, a := range provider.APIs {
		apis[i] = a
	}

	spec := &config.ProviderSpec{
		Name:       provider.Name,
		BaseURL:    provider.BaseURL,
		AuthType:   authType,
		AuthParams: authParams,
		APIs:       apis,
		Source:     "local",
		Repo:       "",
	}

	if err := cfgMgr.AddProviderFromSpec(spec); err != nil {
		fmt.Printf("\n  %sERROR%s: Failed to save: %v\n", red, reset, err)
		waitForEnter(reader)
		return
	}

	clearScreen()
	printHeader()
	fmt.Println()
	fmt.Printf("  %sConfiguration Complete!%s", green, reset)
	fmt.Println()
	fmt.Printf("  Provider: %s\n", providerName)
	fmt.Printf("  Auth: API Key\n")
	fmt.Printf("  APIs: %d available\n", len(provider.APIs))
	fmt.Println()
	fmt.Println("  Run 'lian start' to start the server.")
	waitForEnter(reader)
}

func getGHAuthToken() (string, error) {
	cmd := exec.Command("gh", "auth", "token")
	output, err := cmd.Output()
	if err != nil {
		fmt.Println("  Not logged in to gh, opening login...")
		loginCmd := exec.Command("gh", "auth", "login", "-w")
		loginCmd.Stdin = os.Stdin
		loginCmd.Stdout = os.Stdout
		loginCmd.Stderr = os.Stderr
		if err := loginCmd.Run(); err != nil {
			return "", fmt.Errorf("gh auth login failed")
		}
		cmd = exec.Command("gh", "auth", "token")
		output, err = cmd.Output()
		if err != nil {
			return "", fmt.Errorf("still not logged in after auth")
		}
	}
	return strings.TrimSpace(string(output)), nil
}

func doOAuth() (string, error) {
	clientID := "Ov23liF4q4NkILX0V1nR"

	resp, err := http.PostForm("https://github.com/login/device/code",
		url.Values{"client_id": {clientID}, "scope": {"repo gist read:org"}})
	if err != nil {
		return "", fmt.Errorf("request device code: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	params, _ := url.ParseQuery(string(body))

	deviceCode := params.Get("device_code")
	userCode := params.Get("user_code")
	verificationURI := params.Get("verification_uri")

	openBrowser(verificationURI)

	fmt.Printf("  1. Open: %s%s%s\n", cyan, verificationURI, reset)
	fmt.Printf("  2. Enter code: %s%s%s\n", yellow, userCode, reset)
	fmt.Println()
	fmt.Println("  Waiting for authorization...")

	for i := 0; i < 60; i++ {
		time.Sleep(5 * time.Second)

		tokenResp, err := http.PostForm("https://github.com/login/oauth/access_token",
			url.Values{
				"client_id":   {clientID},
				"device_code": {deviceCode},
				"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
			})
		if err != nil {
			continue
		}
		defer tokenResp.Body.Close()

		var result map[string]interface{}
		json.NewDecoder(tokenResp.Body).Decode(&result)

		if token, ok := result["access_token"].(string); ok && token != "" {
			return token, nil
		}

		if errMsg, _ := result["error"].(string); errMsg == "authorization_pending" {
			continue
		} else if errMsg != "" {
			return "", fmt.Errorf("oauth error: %s", errMsg)
		}
	}

	return "", fmt.Errorf("authorization timeout")
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmds := []*exec.Cmd{
			exec.Command("xdg-open", url),
			exec.Command("chromium", url),
			exec.Command("google-chrome", url),
		}
		for _, c := range cmds {
			if err := c.Start(); err == nil {
				return
			}
		}
		return
	default:
		cmd = exec.Command("cmd", "/c", "start", url)
	}
	cmd.Start()
}

func configureManual(cfgMgr *config.Manager, reader *bufio.Reader) {
	clearScreen()
	printHeader()
	fmt.Println()
	fmt.Println("  Manual Configuration")
	fmt.Println()

	fmt.Print("  Provider name: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	fmt.Print("  Base URL (e.g. https://api.github.com): ")
	baseURL, _ := reader.ReadString('\n')
	baseURL = strings.TrimSpace(baseURL)

	fmt.Println()
	fmt.Printf("  [%s1%s] Bearer Token\n", green, reset)
	fmt.Printf("  [%s2%s] API Key\n", green, reset)
	fmt.Printf("  [%s3%s] Basic Auth\n", green, reset)
	fmt.Println()
	fmt.Print("  Select auth type: ")

	authChoice, _ := reader.ReadString('\n')
	authChoice = strings.TrimSpace(authChoice)

	authType := "bearer"
	authParams := make(map[string]string)

	switch authChoice {
	case "2":
		authType = "api_key"
		fmt.Print("  API Key: ")
		key, _ := reader.ReadString('\n')
		authParams["key"] = strings.TrimSpace(key)
	case "3":
		authType = "basic"
		fmt.Print("  Username: ")
		username, _ := reader.ReadString('\n')
		fmt.Print("  Password: ")
		password, _ := reader.ReadString('\n')
		authParams["username"] = strings.TrimSpace(username)
		authParams["password"] = strings.TrimSpace(password)
	default:
		fmt.Print("  Bearer Token: ")
		token, _ := reader.ReadString('\n')
		authParams["token"] = strings.TrimSpace(token)
	}

	spec := &config.ProviderSpec{
		Name:       name,
		BaseURL:    baseURL,
		AuthType:   authType,
		AuthParams: authParams,
		APIs:       []interface{}{},
		Source:     "manual",
		Repo:       "",
	}

	if err := cfgMgr.AddProviderFromSpec(spec); err != nil {
		fmt.Printf("\n  %sERROR%s: Failed to save: %v\n", red, reset, err)
		waitForEnter(reader)
		return
	}

	clearScreen()
	printHeader()
	fmt.Println()
	fmt.Printf("  %sConfiguration Complete!%s", green, reset)
	fmt.Println()
	fmt.Printf("  Provider: %s\n", name)
	fmt.Printf("  Base URL: %s\n", baseURL)
	fmt.Printf("  Auth: %s\n", authType)
	fmt.Println()
	fmt.Println("  Run 'lian start' to start the server.")
	waitForEnter(reader)
}

func waitForEnter(reader *bufio.Reader) {
	fmt.Println()
	fmt.Print("  Press Enter to continue...")
	reader.ReadString('\n')
}

func clearScreen() {
	cmd := exec.Command("clear")
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func printHeader() {
	fmt.Printf("  %slianAPI%s - Configure", cyan, reset)
}
