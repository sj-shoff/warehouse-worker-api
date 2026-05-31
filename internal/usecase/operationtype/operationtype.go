package operationtype_usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"warehouse-worker-api/internal/domain/entity"
	customErr "warehouse-worker-api/internal/domain/errors"
)

type operationTypeUsecase struct {
	repo OperationTypeRepository
	log  zerolog.Logger
}

func New(repo OperationTypeRepository, log zerolog.Logger) *operationTypeUsecase {
	return &operationTypeUsecase{repo: repo, log: log}
}

func (uc *operationTypeUsecase) Create(ctx context.Context, item *entity.OperationType) error {
	if err := validateOperationType(item); err != nil {
		uc.log.Warn().Err(err).Msg("operation type validation failed")
		return err
	}

	uc.log.Info().Str("name", item.Name).Msg("creating operation type")
	if err := uc.repo.Create(ctx, item); err != nil {
		uc.log.Error().Err(err).Str("name", item.Name).Msg("failed to create operation type")
		return err
	}
	uc.log.Info().Str("operation_type_id", item.ID.String()).Msg("operation type created")
	return nil
}

func (uc *operationTypeUsecase) GetByID(ctx context.Context, id uuid.UUID) (*entity.OperationType, error) {
	uc.log.Info().Str("operation_type_id", id.String()).Msg("getting operation type")
	item, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		uc.log.Error().Err(err).Str("operation_type_id", id.String()).Msg("failed to get operation type")
		return nil, err
	}
	return item, nil
}

func (uc *operationTypeUsecase) GetAll(ctx context.Context) ([]entity.OperationType, error) {
	uc.log.Info().Msg("listing operation types")
	items, err := uc.repo.GetAll(ctx)
	if err != nil {
		uc.log.Error().Err(err).Msg("failed to list operation types")
		return nil, err
	}
	uc.log.Info().Int("count", len(items)).Msg("operation types listed")
	return items, nil
}

func (uc *operationTypeUsecase) Update(ctx context.Context, item *entity.OperationType) error {
	if err := validateOperationType(item); err != nil {
		uc.log.Warn().Err(err).Msg("operation type validation failed")
		return err
	}

	uc.log.Info().Str("operation_type_id", item.ID.String()).Msg("updating operation type")
	if err := uc.repo.Update(ctx, item); err != nil {
		uc.log.Error().Err(err).Str("operation_type_id", item.ID.String()).Msg("failed to update operation type")
		return err
	}
	uc.log.Info().Str("operation_type_id", item.ID.String()).Msg("operation type updated")
	return nil
}

func (uc *operationTypeUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	uc.log.Info().Str("operation_type_id", id.String()).Msg("deleting operation type")
	if err := uc.repo.Delete(ctx, id); err != nil {
		uc.log.Error().Err(err).Str("operation_type_id", id.String()).Msg("failed to delete operation type")
		return err
	}
	uc.log.Info().Str("operation_type_id", id.String()).Msg("operation type deleted")
	return nil
}

func validateOperationType(item *entity.OperationType) error {
	if item == nil {
		return fmt.Errorf("%w: operation type is required", customErr.ErrInvalidInput)
	}
	if strings.TrimSpace(item.Name) == "" {
		return fmt.Errorf("%w: name is required", customErr.ErrInvalidInput)
	}
	if item.BasePayment < 0 {
		return fmt.Errorf("%w: base_payment must be non-negative", customErr.ErrInvalidInput)
	}
	return nil
}
