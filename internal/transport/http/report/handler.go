package report

import (
	"encoding/json"
	"github.com/better-timur/userSubscriptions/internal/service"
	httpvalidation "github.com/better-timur/userSubscriptions/internal/transport/http/validation"
	"net/http"
)

type Handler struct {
	reportService *service.ReportService
}

func NewHandler(rs *service.ReportService) *Handler {
	return &Handler{rs}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/reports/revenue", h.revenue)
	mux.HandleFunc("/reports/revenue/", h.revenue)
}

var validate = httpvalidation.Validator

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}
