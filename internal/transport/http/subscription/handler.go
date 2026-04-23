package subscription

import (
	"github.com/better-timur/userSubscriptions/internal/service"
	httpvalidation "github.com/better-timur/userSubscriptions/internal/transport/http/validation"
	"github.com/google/uuid"
	"net/http"
	"strings"
)

var validate = httpvalidation.Validator

type Handler struct {
	subService *service.SubscriptionService
}

func NewHandler(ss *service.SubscriptionService) *Handler {
	return &Handler{subService: ss}
}

type methodHandler map[string]http.HandlerFunc

func (m methodHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h, ok := m[r.Method]; ok {
		h(w, r)
		return
	}
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("/subs", methodHandler{
		http.MethodGet:  h.list,
		http.MethodPost: h.create,
	})

	mux.Handle("/subs/", methodHandler{
		http.MethodGet:    h.get,
		http.MethodPut:    h.update,
		http.MethodDelete: h.delete,
	})
}

func subscriptionIDFromPath(r *http.Request) (string, bool) {
	id := strings.TrimPrefix(r.URL.Path, "/subs/")
	if id == "" || strings.Contains(id, "/") {
		return "", false
	}
	if _, err := uuid.Parse(id); err != nil {
		return "", false
	}
	return id, true
}
