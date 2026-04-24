package gateway

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"lianAPI/internal/config"
	"lianAPI/pkg/model"
)

type Gateway struct {
	config *config.Manager
	client *http.Client
}

func New(cfg *config.Manager) *Gateway {
	return &Gateway{
		config: cfg,
		client: &http.Client{},
	}
}

func (g *Gateway) HandleRequest(req model.APIRequest) (*model.APIResponse, error) {
	provider := g.config.GetProvider(req.Provider)
	if provider == nil {
		return &model.APIResponse{
			Success: false,
			Error: &model.APIError{
				Code:    "PROVIDER_NOT_FOUND",
				Message: fmt.Sprintf("provider '%s' not found", req.Provider),
			},
		}, nil
	}

	baseURL, _ := provider["baseURL"].(string)
	auth, _ := provider["auth"].(map[string]interface{})
	apis, _ := provider["apis"].([]interface{})
	headers, _ := provider["headers"].(map[string]string)

	var apiDef map[string]interface{}
	for _, a := range apis {
		api := a.(map[string]interface{})
		if api["name"] == req.APIName {
			apiDef = api
			break
		}
	}

	if apiDef == nil {
		return &model.APIResponse{
			Success: false,
			Error: &model.APIError{
				Code:    "API_NOT_FOUND",
				Message: fmt.Sprintf("api '%s' not found in provider '%s'", req.APIName, req.Provider),
			},
		}, nil
	}

	path, _ := apiDef["path"].(string)
	method, _ := apiDef["method"].(string)
	fullURL := buildURL(baseURL, path, req.PathParams, req.QueryParams)

	httpReq, err := http.NewRequest(method, fullURL, marshalBody(req.Body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	for k, v := range headers {
		httpReq.Header.Set(k, v)
	}
	for k, v := range req.Headers {
		httpReq.Header.Set(k, v)
	}
	applyAuth(httpReq, auth)

	resp, err := g.client.Do(httpReq)
	if err != nil {
		return &model.APIResponse{
			Success: false,
			Error: &model.APIError{
				Code:    "UPSTREAM_ERROR",
				Message: err.Error(),
			},
		}, nil
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var data interface{}
	json.Unmarshal(body, &data)

	return &model.APIResponse{
		Success: resp.StatusCode < 400,
		Data:    data,
	}, nil
}

func (g *Gateway) Discover() model.DiscoverResponse {
	providers := g.config.ListProviders()
	result := model.DiscoverResponse{
		Providers: make([]model.ProviderInfo, 0, len(providers)),
	}

	for _, p := range providers {
		name, _ := p["name"].(string)
		baseURL, _ := p["baseURL"].(string)
		apis, _ := p["apis"].([]interface{})

		info := model.ProviderInfo{
			Name:        name,
			Description: fmt.Sprintf("Provider: %s (%s)", name, baseURL),
			APIs:        make([]model.APIMeta, 0, len(apis)),
		}

		for _, a := range apis {
			api := a.(map[string]interface{})
			apiName, _ := api["name"].(string)
			apiMethod, _ := api["method"].(string)
			apiPath, _ := api["path"].(string)
			apiDesc, _ := api["description"].(string)

			meta := model.APIMeta{
				Name:        apiName,
				Method:      apiMethod,
				Path:        apiPath,
				Description: apiDesc,
				Args:        extractArgs(api),
			}
			info.APIs = append(info.APIs, meta)
		}
		result.Providers = append(result.Providers, info)
	}
	return result
}

func buildURL(baseURL, path string, pathParams, queryParams map[string]string) string {
	result := strings.TrimSuffix(baseURL, "/") + "/" + strings.TrimPrefix(path, "/")
	for k, v := range pathParams {
		result = strings.Replace(result, "{"+k+"}", v, 1)
	}
	if len(queryParams) > 0 {
		q := make([]string, 0)
		for k, v := range queryParams {
			q = append(q, k+"="+v)
		}
		result += "?" + strings.Join(q, "&")
	}
	return result
}

func marshalBody(body interface{}) io.Reader {
	if body == nil {
		return nil
	}
	data, _ := json.Marshal(body)
	return bytes.NewReader(data)
}

func applyAuth(req *http.Request, auth map[string]interface{}) {
	if auth == nil {
		return
	}
	authType, _ := auth["type"].(string)
	params, _ := auth["params"].(map[string]interface{})

	switch authType {
	case "bearer":
		if token, ok := params["token"].(string); ok {
			req.Header.Set("Authorization", "Bearer "+token)
		}
	case "api_key":
		if key, ok := params["key"].(string); ok {
			req.Header.Set("X-API-Key", key)
		}
		if secret, ok := params["secret"].(string); ok {
			req.Header.Set("X-API-Secret", secret)
		}
		if apiKey, ok := params["api_key"].(string); ok {
			req.Header.Set("X-API-Key", apiKey)
		}
	case "header":
		if header, ok := params["header"].(string); ok {
			if value, ok := params["value"].(string); ok {
				req.Header.Set(header, value)
			}
		}
	case "basic":
		if user, ok := params["username"].(string); ok {
			if pass, ok := params["password"].(string); ok {
				req.SetBasicAuth(user, pass)
			}
		}
	case "oauth":
		if deviceCode, ok := params["device_code"].(string); ok {
			req.Header.Set("Authorization", "Bearer "+deviceCode)
		}
	case "query":
		q := req.URL.Query()
		for k, v := range params {
			if strVal, ok := v.(string); ok {
				q.Set(k, strVal)
			}
		}
		req.URL.RawQuery = q.Encode()
	}
}

func extractArgs(api map[string]interface{}) []model.ArgMeta {
	args := make([]model.ArgMeta, 0)
	if req, ok := api["request"].(map[string]interface{}); ok {
		if pathParams, ok := req["pathParams"].([]interface{}); ok {
			for _, p := range pathParams {
				param := p.(map[string]interface{})
				name, _ := param["name"].(string)
				paramType, _ := param["type"].(string)
				required, _ := param["required"].(bool)
				desc, _ := param["description"].(string)
				example, _ := param["example"].(string)
				args = append(args, model.ArgMeta{Name: name, In: "path", Type: paramType, Required: required, Description: desc, Example: example})
			}
		}
		if queryParams, ok := req["queryParams"].([]interface{}); ok {
			for _, p := range queryParams {
				param := p.(map[string]interface{})
				name, _ := param["name"].(string)
				paramType, _ := param["type"].(string)
				required, _ := param["required"].(bool)
				desc, _ := param["description"].(string)
				example, _ := param["example"].(string)
				args = append(args, model.ArgMeta{Name: name, In: "query", Type: paramType, Required: required, Description: desc, Example: example})
			}
		}
		if bodyParams, ok := req["body"].([]interface{}); ok {
			for _, p := range bodyParams {
				param := p.(map[string]interface{})
				name, _ := param["name"].(string)
				paramType, _ := param["type"].(string)
				required, _ := param["required"].(bool)
				desc, _ := param["description"].(string)
				example, _ := param["example"].(string)
				args = append(args, model.ArgMeta{Name: name, In: "body", Type: paramType, Required: required, Description: desc, Example: example})
			}
		}
	}
	return args
}
