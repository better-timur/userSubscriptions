package subscription

import "net/http"

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	subs, err := h.subService.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list subscriptions")
		return
	}

	writeJSON(w, http.StatusOK, toSubscriptionResponses(subs))
}
