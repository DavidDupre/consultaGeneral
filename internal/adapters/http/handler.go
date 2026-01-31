package httpadapter

import (
	"encoding/json"
	"net/http"
	"strconv"

	"ms-consultaGeneral/internal/config"
	"ms-consultaGeneral/internal/ports"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

type Handler struct {
	service ports.RadicadoService
	cfg     config.HTTPConfig
}

// RadicadosFilterRequest es la estructura para recibir filtros por JSON en el body
type RadicadosFilterRequest struct {
	Filters map[string]string `json:"filters"`
}

func NewHandler(service ports.RadicadoService, cfg config.HTTPConfig) *Handler {
	return &Handler{service: service, cfg: cfg}
}

func (h *Handler) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)

	r.Get("/health", h.health)
	r.Post("/radicados", h.getRadicados)
	r.Get("/radicados/{id}", h.getRadicadoByID)
	r.Get("/departamentos", h.getDepartments)
	r.Get("/radicados/{id}/trazabilidad", h.getRadicadoTraceability)

	return r
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "OK"})
}

func (h *Handler) getRadicados(w http.ResponseWriter, r *http.Request) {
	page := 1
	size := h.cfg.DefaultSize

	// Obtener page y size de query parameters
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	if s := r.URL.Query().Get("size"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil && parsed > 0 && parsed <= h.cfg.MaxSize {
			size = parsed
		}
	}

	// Obtener filtros del body JSON
	var req RadicadosFilterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// Si no hay body, usar filtros vacíos (permitir llamadas sin body)
		req.Filters = make(map[string]string)
	}

	if req.Filters == nil {
		req.Filters = make(map[string]string)
	}

	result, err := h.service.GetRadicados(page, size, req.Filters)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) getRadicadoByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing radicado id")
		return
	}

	radicado, err := h.service.GetRadicadoByID(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if radicado == nil {
		writeError(w, http.StatusNotFound, "radicado not found")
		return
	}

	writeJSON(w, http.StatusOK, radicado)
}

func (h *Handler) getDepartments(w http.ResponseWriter, r *http.Request) {
	departments, err := h.service.GetDepartments()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, departments)
}

func (h *Handler) getRadicadoTraceability(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing radicado id")
		return
	}

	traceability, err := h.service.GetRadicadoTraceability(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, traceability)
}

func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
