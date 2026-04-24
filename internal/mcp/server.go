package mcp

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"lianAPI/internal/plugin"
)

type Server struct {
	pluginMgr *plugin.Manager
	stdin    io.Reader
	stdout   io.Writer
}

type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string         `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
	ID     interface{}     `json:"id,omitempty"`
}

type JSONRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	Result  interface{} `json:"result,omitempty"`
	Error  *RPCError    `json:"error,omitempty"`
	ID     interface{}  `json:"id,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type MCPError struct {
	Code    int
	Message string
}

func (e *MCPError) Error() string {
	return e.Message
}

func NewServer() *Server {
	return &Server{
		pluginMgr: plugin.NewManager(),
		stdin:    os.Stdin,
		stdout:   os.Stdout,
	}
}

func (s *Server) SetStreams(stdin io.Reader, stdout io.Writer) {
	s.stdin = stdin
	s.stdout = stdout
}

func (s *Server) Run() error {
	decoder := json.NewDecoder(s.stdin)
	encoder := json.NewEncoder(s.stdout)

	for {
		var req JSONRPCRequest
		if err := decoder.Decode(&req); err != nil {
			if err == io.EOF {
				return nil
			}
			continue
		}

		resp := s.handleRequest(&req)
		if err := encoder.Encode(resp); err != nil {
			return err
		}
	}
}

func (s *Server) handleRequest(req *JSONRPCRequest) *JSONRPCResponse {
	method := strings.Split(req.Method, "_")
	if len(method) < 2 {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			Error: &RPCError{
				Code:    -32601,
				Message: "Method not found",
			},
			ID: req.ID,
		}
	}

	resource := method[0]
	action := method[1]

	switch resource {
	case "plugin":
		return s.handlePlugin(action, req.Params, req.ID)
	case "tools":
		return s.handleTools(action, req.Params, req.ID)
	default:
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			Error: &RPCError{
				Code:    -32601,
				Message: fmt.Sprintf("Unknown resource: %s", resource),
			},
			ID: req.ID,
		}
	}
}

func (s *Server) handlePlugin(action string, params json.RawMessage, id interface{}) *JSONRPCResponse {
	switch action {
	case "list":
		manifests, err := s.pluginMgr.GetAll()
		if err != nil {
			return errorResp(-32603, err.Error(), id)
		}

		var plugins []map[string]interface{}
		for _, m := range manifests {
			plugins = append(plugins, map[string]interface{}{
				"name":        m.Name,
				"version":     m.Version,
				"description": m.Description,
				"author":      m.Author,
				"apis":        len(m.APIs),
			})
		}

		return &JSONRPCResponse{
			JSONRPC: "2.0",
			Result:  map[string]interface{}{"plugins": plugins},
			ID:      id,
		}

	case "info":
		var p struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return errorResp(-32602, "Invalid params", id)
		}

		m, err := s.pluginMgr.Get(p.Name)
		if err != nil {
			return errorResp(-32602, err.Error(), id)
		}

		return &JSONRPCResponse{
			JSONRPC: "2.0",
			Result:  m,
			ID:      id,
		}

	default:
		return errorResp(-32601, "Unknown action: "+action, id)
	}
}

func (s *Server) handleTools(action string, params json.RawMessage, id interface{}) *JSONRPCResponse {
	switch action {
	case "call":
		var p struct {
			Plugin string                 `json:"plugin"`
			API    string                 `json:"api"`
			Params map[string]interface{} `json:"params"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return errorResp(-32602, "Invalid params", id)
		}

		runner := plugin.NewRunner(s.pluginMgr)
		req := &plugin.Request{
			Method:  "POST",
			Path:    p.API,
			Params:  p.Params,
			Headers: make(map[string]string),
			Body:    p.Params,
		}

		resp, err := runner.Run(p.Plugin, p.API, req)
		if err != nil {
			return errorResp(-32602, err.Error(), id)
		}

		return &JSONRPCResponse{
			JSONRPC: "2.0",
			Result:  resp,
			ID:      id,
		}

	case "list":
		manifests, err := s.pluginMgr.GetAll()
		if err != nil {
			return errorResp(-32603, err.Error(), id)
		}

		var tools []map[string]interface{}
		for _, m := range manifests {
			for _, api := range m.APIs {
				tools = append(tools, map[string]interface{}{
					"name":        fmt.Sprintf("%s.%s", m.Name, api.Name),
					"description": api.Description,
					"plugin":      m.Name,
					"api":         api.Name,
					"method":      api.Method,
					"path":        api.Path,
				})
			}
		}

		return &JSONRPCResponse{
			JSONRPC: "2.0",
			Result:  map[string]interface{}{"tools": tools},
			ID:      id,
		}

	default:
		return errorResp(-32601, "Unknown action: "+action, id)
	}
}

func errorResp(code int, msg string, id interface{}) *JSONRPCResponse {
	return &JSONRPCResponse{
		JSONRPC: "2.0",
		Error: &RPCError{
			Code:    code,
			Message: msg,
		},
		ID: id,
	}
}

func GetMCPServerCommand(pluginName string) string {
	home, _ := os.UserHomeDir()
	lianPath, _ := os.Executable()
	configDir := filepath.Join(home, ".lian")
	return fmt.Sprintf("%s mcp %s --config %s", lianPath, pluginName, configDir)
}
