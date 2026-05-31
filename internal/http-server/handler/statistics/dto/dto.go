package dto

import (
	"github.com/google/uuid"

	"warehouse-worker-api/internal/domain/entity"
)

type WorkerStatisticsResponse struct {
	WorkerID        uuid.UUID `json:"worker_id"`
	FullName        string    `json:"full_name"`
	TotalOperations int       `json:"total_operations"`
	TotalQuantity   int       `json:"total_quantity"`
	TotalSalary     float64   `json:"total_salary"`
	CompletedShifts int       `json:"completed_shifts"`
	PlannedShifts   int       `json:"planned_shifts"`
	CancelledShifts int       `json:"cancelled_shifts"`
}

type ZoneStatisticsResponse struct {
	ZoneID          uuid.UUID `json:"zone_id"`
	ZoneName        string    `json:"zone_name"`
	TotalOperations int       `json:"total_operations"`
	TotalQuantity   int       `json:"total_quantity"`
	WorkersCount    int       `json:"workers_count"`
	ShiftsCount     int       `json:"shifts_count"`
}

type ShiftSummaryResponse struct {
	ShiftID         uuid.UUID `json:"shift_id"`
	WorkerID        uuid.UUID `json:"worker_id"`
	WorkerName      string    `json:"worker_name"`
	ZoneID          uuid.UUID `json:"zone_id"`
	ZoneName        string    `json:"zone_name"`
	ShiftDate       string    `json:"shift_date"`
	Status          string    `json:"status"`
	TotalOperations int       `json:"total_operations"`
	TotalQuantity   int       `json:"total_quantity"`
	TotalPayment    float64   `json:"total_payment"`
}

func ToWorkerStatisticsResponse(stats *entity.WorkerStatistics) WorkerStatisticsResponse {
	return WorkerStatisticsResponse{
		WorkerID:        stats.WorkerID,
		FullName:        stats.FullName,
		TotalOperations: stats.TotalOperations,
		TotalQuantity:   stats.TotalQuantity,
		TotalSalary:     stats.TotalSalary,
		CompletedShifts: stats.CompletedShifts,
		PlannedShifts:   stats.PlannedShifts,
		CancelledShifts: stats.CancelledShifts,
	}
}

func ToZoneStatisticsResponse(stats *entity.ZoneStatistics) ZoneStatisticsResponse {
	return ZoneStatisticsResponse{
		ZoneID:          stats.ZoneID,
		ZoneName:        stats.ZoneName,
		TotalOperations: stats.TotalOperations,
		TotalQuantity:   stats.TotalQuantity,
		WorkersCount:    stats.WorkersCount,
		ShiftsCount:     stats.ShiftsCount,
	}
}

func ToShiftSummaryResponse(summary *entity.ShiftSummary) ShiftSummaryResponse {
	return ShiftSummaryResponse{
		ShiftID:         summary.ShiftID,
		WorkerID:        summary.WorkerID,
		WorkerName:      summary.WorkerName,
		ZoneID:          summary.ZoneID,
		ZoneName:        summary.ZoneName,
		ShiftDate:       summary.ShiftDate,
		Status:          summary.Status,
		TotalOperations: summary.TotalOperations,
		TotalQuantity:   summary.TotalQuantity,
		TotalPayment:    summary.TotalPayment,
	}
}
