package subscription

import "github.com/better-timur/userSubscriptions/internal/transport/http/validation"

type CreateSubscriptionRequest struct {
	ServiceName string                `json:"service_name" validate:"required"`
	Price       uint                  `json:"price" validate:"required,gte=0,lte=100000"`
	UserId      string                `json:"user_id" validate:"required,uuid"`
	StartDate   validation.MonthYear  `json:"start_date" validate:"required,monthyear,monthyearltefield=EndDate"`
	EndDate     *validation.MonthYear `json:"end_date" validate:"omitempty,monthyear"`
}

type UpdateSubscriptionRequest struct {
	ServiceName string                `json:"service_name" validate:"required"`
	Price       uint                  `json:"price" validate:"required,gte=0,lte=100000"`
	UserId      string                `json:"user_id" validate:"required,uuid"`
	StartDate   validation.MonthYear  `json:"start_date" validate:"required,monthyear,monthyearltefield=EndDate"`
	EndDate     *validation.MonthYear `json:"end_date" validate:"omitempty,monthyear"`
}
