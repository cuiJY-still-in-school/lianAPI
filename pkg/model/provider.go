package model

type Provider struct {
	Name        string                  `json:"name"`
	Description string                  `json:"description"`
	BaseURL     string                  `json:"baseURL"`
	DocsURL     string                  `json:"docsURL"`
	Auth        AuthConfig              `json:"auth"`
	Headers     map[string]string       `json:"headers"`
	Models      []string                `json:"models"`
	APIs        []map[string]interface{} `json:"apis"`
}

type AuthConfig struct {
	Type   string            `json:"type"`
	Params map[string]string `json:"params"`
}
