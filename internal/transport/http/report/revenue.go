package report

import (
	"log/slog"
	"net/http"

	"github.com/better-timur/userSubscriptions/internal/service"
	"github.com/better-timur/userSubscriptions/internal/transport/http/validation"
)

type revenueResponse struct {
	Total uint `json:"total"`
}

func (h *Handler) revenue(w http.ResponseWriter, r *http.Request) {
	req := RevenueRequest{
		From:        validation.MonthYear(r.URL.Query().Get("from")),
		To:          validation.MonthYear(r.URL.Query().Get("to")),
		UserID:      r.URL.Query().Get("user_id"),
		ServiceName: r.URL.Query().Get("service_name"),
	}

	if errs := validateRevenueRequest(req); len(errs) > 0 {
		slog.Warn("revenue report: validation failed", "errors", errs)
		writeJSON(w, http.StatusBadRequest, map[string]any{"errors": errs})
		return
	}

	filter, err := revenueFilterFromRequest(req)
	if err != nil {
		slog.Warn("revenue report: invalid report period", "error", err)
		writeError(w, http.StatusBadRequest, "invalid report period")
		return
	}

	rev, err := h.reportService.GetRevenue(r.Context(), filter)
	if err != nil {
		slog.Error("revenue report failed", "from", filter.From.Format(validation.MonthYearLayout), "to", filter.To.Format(validation.MonthYearLayout), "error", err)
		writeError(w, http.StatusInternalServerError, "failed to build revenue report")
		return
	}

	attrs := []any{
		"from", filter.From.Format(validation.MonthYearLayout),
		"to", filter.To.Format(validation.MonthYearLayout),
		"total", rev,
	}
	if filter.UserID != nil {
		attrs = append(attrs, "user_id", *filter.UserID)
	}
	if filter.SubName != nil {
		attrs = append(attrs, "service_name", *filter.SubName)
	}
	slog.Info("revenue report built", attrs...)

	writeJSON(w, http.StatusOK, revenueResponse{Total: rev})
}

func validateRevenueRequest(req RevenueRequest) map[string]string {
	return validation.ValidationErrors(validate.Struct(req))
}

func revenueFilterFromRequest(req RevenueRequest) (service.RevenueFilter, error) {
	from, err := validation.ParseMonthYear(string(req.From))
	if err != nil {
		return service.RevenueFilter{}, err
	}

	to, err := validation.ParseMonthYear(string(req.To))
	if err != nil {
		return service.RevenueFilter{}, err
	}

	filter := service.RevenueFilter{
		From: from,
		To:   to,
	}

	if req.UserID != "" {
		filter.UserID = &req.UserID
	}

	if req.ServiceName != "" {
		filter.SubName = &req.ServiceName
	}

	return filter, nil
}
