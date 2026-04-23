package subscription

import (
	"encoding/json"
	"errors"
	httpvalidation "github.com/better-timur/userSubscriptions/internal/transport/http/validation"
	"log/slog"
	"net/http"

	"github.com/better-timur/userSubscriptions/internal/domain"
)

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := subscriptionIDFromPath(r)
	if !ok {
		slog.Warn("subscription update: invalid subscription id", "path", r.URL.Path)
		writeError(w, http.StatusBadRequest, "invalid subscription id")
		return
	}

	var req UpdateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Warn("subscription update: invalid json", "id", id)
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if errs := httpvalidation.ValidationErrors(validate.Struct(req)); len(errs) > 0 {
		slog.Warn("subscription update: validation failed", "id", id, "errors", errs)
		writeJSON(w, http.StatusBadRequest, map[string]any{"errors": errs})
		return
	}

	start, err := httpvalidation.ParseMonthYear(string(req.StartDate))
	if err != nil {
		slog.Warn("subscription update: invalid start_date", "id", id, "error", err)
		writeError(w, http.StatusBadRequest, "invalid start_date")
		return
	}

	end, err := httpvalidation.ParseOptionalMonthYear(req.EndDate)
	if err != nil {
		slog.Warn("subscription update: invalid end_date", "id", id, "error", err)
		writeError(w, http.StatusBadRequest, "invalid end_date")
		return
	}

	updated, err := h.subService.Update(r.Context(), domain.Subscription{
		ID:          id,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserId:      req.UserId,
		StartDate:   start,
		EndDate:     end,
	})
	if err != nil {
		if errors.Is(err, domain.ErrSubNotFound) {
			slog.Warn("subscription update: not found", "id", id)
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		slog.Error("subscription update failed", "id", id, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to update subscription")
		return
	}

	slog.Info("subscription updated", "id", updated.ID, "service_name", updated.ServiceName, "user_id", updated.UserId)

	writeJSON(w, http.StatusOK, toSubscriptionResponse(updated))
}
