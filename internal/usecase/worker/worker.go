package worker_usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"warehouse-worker-api/internal/domain/entity"
	customErr "warehouse-worker-api/internal/domain/errors"
)

type workerUsecase struct {
	repo WorkerRepository
	log  zerolog.Logger
}

func New(repo WorkerRepository, log zerolog.Logger) *workerUsecase {
	return &workerUsecase{repo: repo, log: log}
}

func (uc *workerUsecase) Create(ctx context.Context, worker *entity.Worker) error {
	if err := validateWorker(worker); err != nil {
		uc.log.Warn().Err(err).Msg("worker validation failed")
		return err
	}

	uc.log.Info().Str("full_name", worker.FullName).Msg("creating worker")
	if err := uc.repo.Create(ctx, worker); err != nil {
		uc.log.Error().Err(err).Str("full_name", worker.FullName).Msg("failed to create worker")
		return err
	}

	uc.log.Info().Str("worker_id", worker.ID.String()).Msg("worker created")
	return nil
}

func (uc *workerUsecase) GetByID(ctx context.Context, id uuid.UUID) (*entity.Worker, error) {
	uc.log.Info().Str("worker_id", id.String()).Msg("getting worker")
	worker, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		uc.log.Error().Err(err).Str("worker_id", id.String()).Msg("failed to get worker")
		return nil, err
	}
	return worker, nil
}

func (uc *workerUsecase) GetAll(ctx context.Context) ([]entity.Worker, error) {
	uc.log.Info().Msg("listing workers")
	workers, err := uc.repo.GetAll(ctx)
	if err != nil {
		uc.log.Error().Err(err).Msg("failed to list workers")
		return nil, err
	}
	uc.log.Info().Int("count", len(workers)).Msg("workers listed")
	return workers, nil
}

func (uc *workerUsecase) Update(ctx context.Context, worker *entity.Worker) error {
	if err := validateWorker(worker); err != nil {
		uc.log.Warn().Err(err).Msg("worker validation failed")
		return err
	}

	uc.log.Info().Str("worker_id", worker.ID.String()).Msg("updating worker")
	if err := uc.repo.Update(ctx, worker); err != nil {
		uc.log.Error().Err(err).Str("worker_id", worker.ID.String()).Msg("failed to update worker")
		return err
	}
	uc.log.Info().Str("worker_id", worker.ID.String()).Msg("worker updated")
	return nil
}

func (uc *workerUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	uc.log.Info().Str("worker_id", id.String()).Msg("deleting worker")
	if err := uc.repo.Delete(ctx, id); err != nil {
		uc.log.Error().Err(err).Str("worker_id", id.String()).Msg("failed to delete worker")
		return err
	}
	uc.log.Info().Str("worker_id", id.String()).Msg("worker deleted")
	return nil
}

func validateWorker(worker *entity.Worker) error {
	if worker == nil {
		return fmt.Errorf("%w: worker is required", customErr.ErrInvalidInput)
	}
	if strings.TrimSpace(worker.FullName) == "" {
		return fmt.Errorf("%w: full_name is required", customErr.ErrInvalidInput)
	}
	if strings.TrimSpace(worker.Position) == "" {
		return fmt.Errorf("%w: position is required", customErr.ErrInvalidInput)
	}
	if strings.TrimSpace(worker.Phone) == "" {
		return fmt.Errorf("%w: phone is required", customErr.ErrInvalidInput)
	}
	if worker.QualificationLevel < 1 || worker.QualificationLevel > 10 {
		return fmt.Errorf("%w: qualification_level must be between 1 and 10", customErr.ErrInvalidInput)
	}
	if worker.HourlyRate < 0 {
		return fmt.Errorf("%w: hourly_rate must be non-negative", customErr.ErrInvalidInput)
	}
	return nil
}
