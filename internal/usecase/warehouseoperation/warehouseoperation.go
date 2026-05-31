package warehouseoperation_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"warehouse-worker-api/internal/domain/entity"
	customErr "warehouse-worker-api/internal/domain/errors"
)

type warehouseOperationUsecase struct {
	repo WarehouseOperationRepository
	log  zerolog.Logger
}

func New(repo WarehouseOperationRepository, log zerolog.Logger) *warehouseOperationUsecase {
	return &warehouseOperationUsecase{repo: repo, log: log}
}

func (uc *warehouseOperationUsecase) Create(ctx context.Context, operation *entity.WarehouseOperation) error {
	if operation.PerformedAt.IsZero() {
		operation.PerformedAt = time.Now().UTC()
	}
	if err := validateOperation(operation); err != nil {
		uc.log.Warn().Err(err).Msg("warehouse operation validation failed")
		return err
	}

	uc.log.Info().
		Str("worker_id", operation.WorkerID.String()).
		Str("shift_id", operation.ShiftID.String()).
		Int("quantity", operation.Quantity).
		Msg("creating warehouse operation")
	if err := uc.repo.Create(ctx, operation); err != nil {
		uc.log.Error().Err(err).Msg("failed to create warehouse operation")
		return err
	}
	uc.log.Info().Str("operation_id", operation.ID.String()).Msg("warehouse operation created")
	return nil
}

func (uc *warehouseOperationUsecase) GetByID(ctx context.Context, id uuid.UUID) (*entity.WarehouseOperation, error) {
	uc.log.Info().Str("operation_id", id.String()).Msg("getting warehouse operation")
	operation, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		uc.log.Error().Err(err).Str("operation_id", id.String()).Msg("failed to get warehouse operation")
		return nil, err
	}
	return operation, nil
}

func (uc *warehouseOperationUsecase) GetAll(ctx context.Context) ([]entity.WarehouseOperation, error) {
	uc.log.Info().Msg("listing warehouse operations")
	operations, err := uc.repo.GetAll(ctx)
	if err != nil {
		uc.log.Error().Err(err).Msg("failed to list warehouse operations")
		return nil, err
	}
	uc.log.Info().Int("count", len(operations)).Msg("warehouse operations listed")
	return operations, nil
}

func (uc *warehouseOperationUsecase) Update(ctx context.Context, operation *entity.WarehouseOperation) error {
	if err := validateOperation(operation); err != nil {
		uc.log.Warn().Err(err).Msg("warehouse operation validation failed")
		return err
	}

	uc.log.Info().Str("operation_id", operation.ID.String()).Msg("updating warehouse operation")
	if err := uc.repo.Update(ctx, operation); err != nil {
		uc.log.Error().Err(err).Str("operation_id", operation.ID.String()).Msg("failed to update warehouse operation")
		return err
	}
	uc.log.Info().Str("operation_id", operation.ID.String()).Msg("warehouse operation updated")
	return nil
}

func (uc *warehouseOperationUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	uc.log.Info().Str("operation_id", id.String()).Msg("deleting warehouse operation")
	if err := uc.repo.Delete(ctx, id); err != nil {
		uc.log.Error().Err(err).Str("operation_id", id.String()).Msg("failed to delete warehouse operation")
		return err
	}
	uc.log.Info().Str("operation_id", id.String()).Msg("warehouse operation deleted")
	return nil
}

func validateOperation(operation *entity.WarehouseOperation) error {
	if operation == nil {
		return fmt.Errorf("%w: warehouse operation is required", customErr.ErrInvalidInput)
	}
	if operation.WorkerID == uuid.Nil {
		return fmt.Errorf("%w: worker_id is required", customErr.ErrInvalidInput)
	}
	if operation.ShiftID == uuid.Nil {
		return fmt.Errorf("%w: shift_id is required", customErr.ErrInvalidInput)
	}
	if operation.OperationTypeID == uuid.Nil {
		return fmt.Errorf("%w: operation_type_id is required", customErr.ErrInvalidInput)
	}
	if operation.ZoneID == uuid.Nil {
		return fmt.Errorf("%w: zone_id is required", customErr.ErrInvalidInput)
	}
	if operation.Quantity <= 0 {
		return fmt.Errorf("%w: quantity must be positive", customErr.ErrInvalidInput)
	}
	return nil
}
