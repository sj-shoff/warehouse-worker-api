package statistics_handler

import (
	"context"

	"github.com/google/uuid"

	"warehouse-worker-api/internal/domain/entity"
)

type StatisticsUsecase interface {
	WorkerStatistics(ctx context.Context, id uuid.UUID) (*entity.WorkerStatistics, error)
	ZoneStatistics(ctx context.Context, id uuid.UUID) (*entity.ZoneStatistics, error)
	ShiftSummary(ctx context.Context, id uuid.UUID) (*entity.ShiftSummary, error)
}
