package dto

import (
	"time"

	"github.com/google/uuid"

	"warehouse-worker-api/internal/domain/entity"
)

type OperationTypeRequest struct {
	Name        *string  `json:"name" binding:"omitempty,min=2,max=150"`
	Description *string  `json:"description" binding:"omitempty,max=1000"`
	BasePayment *float64 `json:"base_payment" binding:"omitempty,min=0"`
}

type OperationTypeResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	BasePayment float64   `json:"base_payment"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func ToResponse(item *entity.OperationType) OperationTypeResponse {
	return OperationTypeResponse{
		ID:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		BasePayment: item.BasePayment,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}

func ToResponses(items []entity.OperationType) []OperationTypeResponse {
	result := make([]OperationTypeResponse, 0, len(items))
	for i := range items {
		result = append(result, ToResponse(&items[i]))
	}
	return result
}
