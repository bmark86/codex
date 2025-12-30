package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"codex/internal/service"
)

// Handler wires HTTP endpoints to services.
type Handler struct {
	lottoService   *service.LottoService
	frontendOrigin string
}

// NewHandler builds a handler instance.
func NewHandler(lotto *service.LottoService, frontendOrigin string) *Handler {
	return &Handler{lottoService: lotto, frontendOrigin: frontendOrigin}
}

// Register routes on the provided mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/years", h.withCORS(h.handleYears))
	mux.HandleFunc("/api/draws", h.withCORS(h.handleDraws))
}

func (h *Handler) handleYears(w http.ResponseWriter, r *http.Request) {
	force := r.URL.Query().Get("force") == "true"
	years, err := h.lottoService.Years(r.Context(), force)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.writeJSON(w, years)
}

func (h *Handler) handleDraws(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	yearStr := query.Get("year")
	if yearStr == "" {
		http.Error(w, "missing year", http.StatusBadRequest)
		return
	}
	year, err := strconv.Atoi(yearStr)
	if err != nil {
		http.Error(w, "invalid year", http.StatusBadRequest)
		return
	}

	top := 10
	if topStr := query.Get("top"); topStr != "" {
		if val, err := strconv.Atoi(topStr); err == nil && val > 0 {
			top = val
		}
	}
	force := query.Get("force") == "true"

	resp, err := h.lottoService.Draws(r.Context(), year, top, force)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	h.writeJSON(w, resp)
}

func (h *Handler) writeJSON(w http.ResponseWriter, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(payload)
}

func (h *Handler) withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", h.frontendOrigin)
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}
