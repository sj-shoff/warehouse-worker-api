package position_usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"warehouse-worker-api/internal/domain/entity"
	customErr "warehouse-worker-api/internal/domain/errors"
)

type positionUsecase struct {
	repo PositionRepository
	log  zerolog.Logger
}

func New(repo PositionRepository, log zerolog.Logger) *positionUsecase {
	return &positionUsecase{repo: repo, log: log}
}

func (uc *positionUsecase) Create(ctx context.Context, position *entity.Position) error {
	if err := validatePosition(position); err != nil {
		uc.log.Warn().Err(err).Msg("position validation failed")
		return err
	}

	uc.log.Info().Str("name", position.Name).Msg("creating position")
	if err := uc.repo.Create(ctx, position); err != nil {
		uc.log.Error().Err(err).Str("name", position.Name).Msg("failed to create position")
		return err
	}
	uc.log.Info().Str("position_id", position.ID.String()).Msg("position created")
	return nil
}

func (uc *positionUsecase) GetByID(ctx context.Context, id uuid.UUID) (*entity.Position, error) {
	uc.log.Info().Str("position_id", id.String()).Msg("getting position")
	position, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		uc.log.Error().Err(err).Str("position_id", id.String()).Msg("failed to get position")
		return nil, err
	}
	return position, nil
}

func (uc *positionUsecase) GetAll(ctx context.Context) ([]entity.Position, error) {
	uc.log.Info().Msg("listing positions")
	positions, err := uc.repo.GetAll(ctx)
	if err != nil {
		uc.log.Error().Err(err).Msg("failed to list positions")
		return nil, err
	}
	uc.log.Info().Int("count", len(positions)).Msg("positions listed")
	return positions, nil
}

func (uc *positionUsecase) Update(ctx context.Context, position *entity.Position) error {
	if err := validatePosition(position); err != nil {
		uc.log.Warn().Err(err).Msg("position validation failed")
		return err
	}

	uc.log.Info().Str("position_id", position.ID.String()).Msg("updating position")
	if err := uc.repo.Update(ctx, position); err != nil {
		uc.log.Error().Err(err).Str("position_id", position.ID.String()).Msg("failed to update position")
		return err
	}
	uc.log.Info().Str("position_id", position.ID.String()).Msg("position updated")
	return nil
}

func (uc *positionUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	uc.log.Info().Str("position_id", id.String()).Msg("deleting position")
	if err := uc.repo.Delete(ctx, id); err != nil {
		uc.log.Error().Err(err).Str("position_id", id.String()).Msg("failed to delete position")
		return err
	}
	uc.log.Info().Str("position_id", id.String()).Msg("position deleted")
	return nil
}

func validatePosition(position *entity.Position) error {
	if position == nil {
		return fmt.Errorf("%w: position is required", customErr.ErrInvalidInput)
	}
	if strings.TrimSpace(position.Name) == "" {
		return fmt.Errorf("%w: name is required", customErr.ErrInvalidInput)
	}
	return nil
}
