package model

type APIRequest struct {
	Provider    string                 `json:"provider"`
	APIName     string                 `json:"api"`
	PathParams  map[string]string      `json:"pathParams,omitempty"`
	QueryParams map[string]string      `json:"queryParams,omitempty"`
	Headers     map[string]string      `json:"headers,omitempty"`
	Body        interface{}            `json:"body,omitempty"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type DiscoverResponse struct {
	Providers []ProviderInfo `json:"providers"`
}

type ProviderInfo struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	APIs        []APIMeta `json:"apis"`
}

type APIMeta struct {
	Name        string    `json:"name"`
	Method      string    `json:"method"`
	Path        string    `json:"path"`
	Description string    `json:"description"`
	Args        []ArgMeta `json:"args"`
}

type ArgMeta struct {
	Name        string `json:"name"`
	In          string `json:"in"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
	Description string `json:"description"`
	Example     string `json:"example"`
}
