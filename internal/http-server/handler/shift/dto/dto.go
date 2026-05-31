package dto

import (
	"time"

	"github.com/google/uuid"

	"warehouse-worker-api/internal/domain/entity"
)

type ShiftRequest struct {
	WorkerID  *uuid.UUID `json:"worker_id" binding:"omitempty"`
	ZoneID    *uuid.UUID `json:"zone_id" binding:"omitempty"`
	ShiftDate *string    `json:"shift_date" binding:"omitempty,datetime=2006-01-02"`
	StartTime *string    `json:"start_time" binding:"omitempty,datetime=15:04:05"`
	EndTime   *string    `json:"end_time" binding:"omitempty,datetime=15:04:05"`
	Status    *string    `json:"status" binding:"omitempty,oneof=planned completed cancelled"`
}

type ShiftResponse struct {
	ID        uuid.UUID `json:"id"`
	WorkerID  uuid.UUID `json:"worker_id"`
	ZoneID    uuid.UUID `json:"zone_id"`
	ShiftDate string    `json:"shift_date"`
	StartTime string    `json:"start_time"`
	EndTime   string    `json:"end_time"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ToResponse(shift *entity.Shift) ShiftResponse {
	return ShiftResponse{
		ID:        shift.ID,
		WorkerID:  shift.WorkerID,
		ZoneID:    shift.ZoneID,
		ShiftDate: shift.ShiftDate,
		StartTime: shift.StartTime,
		EndTime:   shift.EndTime,
		Status:    shift.Status,
		CreatedAt: shift.CreatedAt,
		UpdatedAt: shift.UpdatedAt,
	}
}

func ToResponses(shifts []entity.Shift) []ShiftResponse {
	result := make([]ShiftResponse, 0, len(shifts))
	for i := range shifts {
		result = append(result, ToResponse(&shifts[i]))
	}
	return result
}
