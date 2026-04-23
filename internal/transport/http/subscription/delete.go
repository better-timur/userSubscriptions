package subscription

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/better-timur/userSubscriptions/internal/domain"
)

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := subscriptionIDFromPath(r)
	if !ok {
		slog.Warn("subscription delete: invalid subscription id", "path", r.URL.Path)
		writeError(w, http.StatusBadRequest, "invalid subscription id")
		return
	}

	if err := h.subService.Delete(r.Context(), id); err != nil {
		if errors.Is(err, domain.ErrSubNotFound) {
			slog.Warn("subscription delete: not found", "id", id)
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		slog.Error("subscription delete failed", "id", id, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to delete subscription")
		return
	}

	slog.Info("subscription deleted", "id", id)

	w.WriteHeader(http.StatusNoContent)
}
