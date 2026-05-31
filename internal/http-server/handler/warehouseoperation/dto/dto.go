package dto

import (
	"time"

	"github.com/google/uuid"

	"warehouse-worker-api/internal/domain/entity"
)

type WarehouseOperationRequest struct {
	WorkerID        *uuid.UUID `json:"worker_id" binding:"omitempty"`
	ShiftID         *uuid.UUID `json:"shift_id" binding:"omitempty"`
	OperationTypeID *uuid.UUID `json:"operation_type_id" binding:"omitempty"`
	ZoneID          *uuid.UUID `json:"zone_id" binding:"omitempty"`
	Quantity        *int       `json:"quantity" binding:"omitempty,min=1"`
	PerformedAt     *string    `json:"performed_at" binding:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
	Comment         *string    `json:"comment" binding:"omitempty,max=1000"`
}

type WarehouseOperationResponse struct {
	ID              uuid.UUID `json:"id"`
	WorkerID        uuid.UUID `json:"worker_id"`
	ShiftID         uuid.UUID `json:"shift_id"`
	OperationTypeID uuid.UUID `json:"operation_type_id"`
	ZoneID          uuid.UUID `json:"zone_id"`
	Quantity        int       `json:"quantity"`
	PerformedAt     time.Time `json:"performed_at"`
	Comment         string    `json:"comment"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func ToResponse(operation *entity.WarehouseOperation) WarehouseOperationResponse {
	return WarehouseOperationResponse{
		ID:              operation.ID,
		WorkerID:        operation.WorkerID,
		ShiftID:         operation.ShiftID,
		OperationTypeID: operation.OperationTypeID,
		ZoneID:          operation.ZoneID,
		Quantity:        operation.Quantity,
		PerformedAt:     operation.PerformedAt,
		Comment:         operation.Comment,
		CreatedAt:       operation.CreatedAt,
		UpdatedAt:       operation.UpdatedAt,
	}
}

func ToResponses(operations []entity.WarehouseOperation) []WarehouseOperationResponse {
	result := make([]WarehouseOperationResponse, 0, len(operations))
	for i := range operations {
		result = append(result, ToResponse(&operations[i]))
	}
	return result
}
