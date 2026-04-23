package report

import "github.com/better-timur/userSubscriptions/internal/transport/http/validation"

type RevenueRequest struct {
	From        validation.MonthYear `validate:"required,monthyear,monthyearltefield=To"`
	To          validation.MonthYear `validate:"required,monthyear"`
	UserID      string               `validate:"omitempty,uuid"`
	ServiceName string               `validate:"omitempty"`
}
