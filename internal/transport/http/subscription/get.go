package subscription

import (
	"errors"
	"net/http"

	"github.com/better-timur/userSubscriptions/internal/domain"
)

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := subscriptionIDFromPath(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid subscription id")
		return
	}

	sub, err := h.subService.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrSubNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get subscription")
		return
	}

	writeJSON(w, http.StatusOK, toSubscriptionResponse(sub))
}
