package subscription

import (
	"encoding/json"
	"net/http"

	"github.com/better-timur/userSubscriptions/internal/domain"
	httpvalidation "github.com/better-timur/userSubscriptions/internal/transport/http/validation"
)

type errorResponse struct {
	Error string `json:"error"`
}

type subscriptionResponse struct {
	ID          string  `json:"id"`
	ServiceName string  `json:"service_name"`
	Price       uint    `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}

func toSubscriptionResponse(sub domain.Subscription) subscriptionResponse {
	response := subscriptionResponse{
		ID:          sub.ID,
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserId,
		StartDate:   sub.StartDate.Format(httpvalidation.MonthYearLayout),
	}

	if !sub.EndDate.IsZero() {
		endDate := sub.EndDate.Format(httpvalidation.MonthYearLayout)
		response.EndDate = &endDate
	}

	return response
}

func toSubscriptionResponses(subs []domain.Subscription) []subscriptionResponse {
	resp := make([]subscriptionResponse, 0, len(subs))
	for _, sub := range subs {
		resp = append(resp, toSubscriptionResponse(sub))
	}
	return resp
}
