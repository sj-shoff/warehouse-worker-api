package statistics_usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"warehouse-worker-api/internal/domain/entity"
)

type statisticsUsecase struct {
	repo StatisticsRepository
	log  zerolog.Logger
}

func New(repo StatisticsRepository, log zerolog.Logger) *statisticsUsecase {
	return &statisticsUsecase{repo: repo, log: log}
}

func (uc *statisticsUsecase) WorkerStatistics(ctx context.Context, id uuid.UUID) (*entity.WorkerStatistics, error) {
	uc.log.Info().Str("worker_id", id.String()).Msg("getting worker statistics")
	stats, err := uc.repo.WorkerStatistics(ctx, id)
	if err != nil {
		uc.log.Error().Err(err).Str("worker_id", id.String()).Msg("failed to get worker statistics")
		return nil, err
	}
	return stats, nil
}

func (uc *statisticsUsecase) ZoneStatistics(ctx context.Context, id uuid.UUID) (*entity.ZoneStatistics, error) {
	uc.log.Info().Str("zone_id", id.String()).Msg("getting zone statistics")
	stats, err := uc.repo.ZoneStatistics(ctx, id)
	if err != nil {
		uc.log.Error().Err(err).Str("zone_id", id.String()).Msg("failed to get zone statistics")
		return nil, err
	}
	return stats, nil
}

func (uc *statisticsUsecase) ShiftSummary(ctx context.Context, id uuid.UUID) (*entity.ShiftSummary, error) {
	uc.log.Info().Str("shift_id", id.String()).Msg("getting shift summary")
	summary, err := uc.repo.ShiftSummary(ctx, id)
	if err != nil {
		uc.log.Error().Err(err).Str("shift_id", id.String()).Msg("failed to get shift summary")
		return nil, err
	}
	return summary, nil
}
