package dto

import (
	"time"

	"github.com/google/uuid"

	"warehouse-worker-api/internal/domain/entity"
)

type WorkerRequest struct {
	FullName           *string `json:"full_name" binding:"omitempty,min=2,max=255"`
	Position           *string `json:"position" binding:"omitempty,min=2,max=100"`
	QualificationLevel *int    `json:"qualification_level" binding:"omitempty,min=1,max=10"`
	Phone              *string `json:"phone" binding:"omitempty,min=5,max=30"`
	HourlyRate         *int    `json:"hourly_rate" binding:"omitempty,min=0"`
	IsActive           *bool   `json:"is_active"`
}

type WorkerResponse struct {
	ID                 uuid.UUID `json:"id"`
	FullName           string    `json:"full_name"`
	Position           string    `json:"position"`
	QualificationLevel int       `json:"qualification_level"`
	Phone              string    `json:"phone"`
	HourlyRate         int       `json:"hourly_rate"`
	IsActive           bool      `json:"is_active"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func ToResponse(worker *entity.Worker) WorkerResponse {
	return WorkerResponse{
		ID:                 worker.ID,
		FullName:           worker.FullName,
		Position:           worker.Position,
		QualificationLevel: worker.QualificationLevel,
		Phone:              worker.Phone,
		HourlyRate:         worker.HourlyRate,
		IsActive:           worker.IsActive,
		CreatedAt:          worker.CreatedAt,
		UpdatedAt:          worker.UpdatedAt,
	}
}

func ToResponses(workers []entity.Worker) []WorkerResponse {
	result := make([]WorkerResponse, 0, len(workers))
	for i := range workers {
		result = append(result, ToResponse(&workers[i]))
	}
	return result
}
