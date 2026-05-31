package dto

import (
	"time"

	"github.com/google/uuid"

	"warehouse-worker-api/internal/domain/entity"
)

type PositionRequest struct {
	Name        *string `json:"name" binding:"omitempty,min=2,max=100"`
	Description *string `json:"description" binding:"omitempty,max=1000"`
}

type PositionResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func ToResponse(position *entity.Position) PositionResponse {
	return PositionResponse{
		ID:          position.ID,
		Name:        position.Name,
		Description: position.Description,
		CreatedAt:   position.CreatedAt,
		UpdatedAt:   position.UpdatedAt,
	}
}

func ToResponses(positions []entity.Position) []PositionResponse {
	result := make([]PositionResponse, 0, len(positions))
	for i := range positions {
		result = append(result, ToResponse(&positions[i]))
	}
	return result
}
