package handler

import (
	"github.com/effective-mobile/subscriptions/internal/domain"
	"github.com/google/uuid"
)

type createSubscriptionRequest struct {
	ServiceName string            `json:"service_name" example:"Yandex Plus"`
	Price       int               `json:"price" example:"400"`
	UserID      uuid.UUID         `json:"user_id" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   domain.MonthYear  `json:"start_date" swaggertype:"string" example:"07-2025"`
	EndDate     *domain.MonthYear `json:"end_date,omitempty" swaggertype:"string" example:"12-2025"`
}

type updateSubscriptionRequest = createSubscriptionRequest

type totalResponse struct {
	Total int64 `json:"total" example:"1200"`
}

type errorResponse struct {
	Error string `json:"error" example:"invalid input: service_name is required"`
}
