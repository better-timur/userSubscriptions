package subscription

import (
	"encoding/json"
	"github.com/better-timur/userSubscriptions/internal/domain"
	httpvalidation "github.com/better-timur/userSubscriptions/internal/transport/http/validation"
	"log/slog"
	"net/http"
)

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req CreateSubscriptionRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Warn("subscription create: invalid json")
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if errs := httpvalidation.ValidationErrors(validate.Struct(req)); len(errs) > 0 {
		slog.Warn("subscription create: validation failed", "errors", errs)
		writeJSON(w, http.StatusBadRequest, map[string]any{"errors": errs})
		return
	}

	sub, err := subscriptionFromCreateRequest(req)
	if err != nil {
		slog.Warn("subscription create: invalid request payload", "error", err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	created, err := h.subService.Create(r.Context(), sub)
	if err != nil {
		slog.Error("subscription create failed", "service_name", sub.ServiceName, "user_id", sub.UserId, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to create subscription")
		return
	}

	slog.Info("subscription created", "id", created.ID, "service_name", created.ServiceName, "user_id", created.UserId)

	writeJSON(w, http.StatusCreated, toSubscriptionResponse(created))
}

func subscriptionFromCreateRequest(req CreateSubscriptionRequest) (domain.Subscription, error) {
	start, err := httpvalidation.ParseMonthYear(string(req.StartDate))
	if err != nil {
		return domain.Subscription{}, err
	}

	end, err := httpvalidation.ParseOptionalMonthYear(req.EndDate)
	if err != nil {
		return domain.Subscription{}, err
	}

	return domain.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserId:      req.UserId,
		StartDate:   start,
		EndDate:     end,
	}, nil
}
