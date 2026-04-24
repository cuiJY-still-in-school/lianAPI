package server

import (
	"encoding/json"
	"net/http"

	"lianAPI/internal/config"
	"lianAPI/internal/gateway"
	"lianAPI/pkg/model"
)

type Handler struct {
	gw  *gateway.Gateway
	cfg *config.Manager
}

func New(cfg *config.Manager) *Handler {
	return &Handler{
		gw:  gateway.New(cfg),
		cfg: cfg,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/call", h.handleCall)
	mux.HandleFunc("GET /discover", h.handleDiscover)
	mux.HandleFunc("GET /providers", h.handleListProviders)
	mux.HandleFunc("GET /health", h.handleHealth)
}

func (h *Handler) handleCall(w http.ResponseWriter, r *http.Request) {
	var req model.APIRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, "INVALID_REQUEST", "failed to parse request body")
		return
	}

	resp, err := h.gw.HandleRequest(req)
	if err != nil {
		writeError(w, "INTERNAL_ERROR", err.Error())
		return
	}

	writeJSON(w, resp)
}

func (h *Handler) handleDiscover(w http.ResponseWriter, r *http.Request) {
	result := h.gw.Discover()
	writeJSON(w, result)
}

func (h *Handler) handleListProviders(w http.ResponseWriter, r *http.Request) {
	providers := h.cfg.ListProviders()
	writeJSON(w, providers)
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code, message string) {
	writeJSON(w, model.APIResponse{
		Success: false,
		Error:   &model.APIError{Code: code, Message: message},
	})
}
