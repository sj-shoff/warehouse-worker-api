package warehousezone_usecase

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"warehouse-worker-api/internal/domain/entity"
	customErr "warehouse-worker-api/internal/domain/errors"
)

type warehouseZoneUsecase struct {
	repo WarehouseZoneRepository
	log  zerolog.Logger
}

func New(repo WarehouseZoneRepository, log zerolog.Logger) *warehouseZoneUsecase {
	return &warehouseZoneUsecase{repo: repo, log: log}
}

func (uc *warehouseZoneUsecase) Create(ctx context.Context, zone *entity.WarehouseZone) error {
	if err := validateZone(zone); err != nil {
		uc.log.Warn().Err(err).Msg("warehouse zone validation failed")
		return err
	}

	uc.log.Info().Str("name", zone.Name).Msg("creating warehouse zone")
	if err := uc.repo.Create(ctx, zone); err != nil {
		uc.log.Error().Err(err).Str("name", zone.Name).Msg("failed to create warehouse zone")
		return err
	}
	uc.log.Info().Str("zone_id", zone.ID.String()).Msg("warehouse zone created")
	return nil
}

func (uc *warehouseZoneUsecase) GetByID(ctx context.Context, id uuid.UUID) (*entity.WarehouseZone, error) {
	uc.log.Info().Str("zone_id", id.String()).Msg("getting warehouse zone")
	zone, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		uc.log.Error().Err(err).Str("zone_id", id.String()).Msg("failed to get warehouse zone")
		return nil, err
	}
	return zone, nil
}

func (uc *warehouseZoneUsecase) GetAll(ctx context.Context) ([]entity.WarehouseZone, error) {
	uc.log.Info().Msg("listing warehouse zones")
	zones, err := uc.repo.GetAll(ctx)
	if err != nil {
		uc.log.Error().Err(err).Msg("failed to list warehouse zones")
		return nil, err
	}
	uc.log.Info().Int("count", len(zones)).Msg("warehouse zones listed")
	return zones, nil
}

func (uc *warehouseZoneUsecase) Update(ctx context.Context, zone *entity.WarehouseZone) error {
	if err := validateZone(zone); err != nil {
		uc.log.Warn().Err(err).Msg("warehouse zone validation failed")
		return err
	}

	uc.log.Info().Str("zone_id", zone.ID.String()).Msg("updating warehouse zone")
	if err := uc.repo.Update(ctx, zone); err != nil {
		uc.log.Error().Err(err).Str("zone_id", zone.ID.String()).Msg("failed to update warehouse zone")
		return err
	}
	uc.log.Info().Str("zone_id", zone.ID.String()).Msg("warehouse zone updated")
	return nil
}

func (uc *warehouseZoneUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	uc.log.Info().Str("zone_id", id.String()).Msg("deleting warehouse zone")
	if err := uc.repo.Delete(ctx, id); err != nil {
		uc.log.Error().Err(err).Str("zone_id", id.String()).Msg("failed to delete warehouse zone")
		return err
	}
	uc.log.Info().Str("zone_id", id.String()).Msg("warehouse zone deleted")
	return nil
}

func validateZone(zone *entity.WarehouseZone) error {
	if zone == nil {
		return fmt.Errorf("%w: warehouse zone is required", customErr.ErrInvalidInput)
	}
	if strings.TrimSpace(zone.Name) == "" {
		return fmt.Errorf("%w: name is required", customErr.ErrInvalidInput)
	}
	if !slices.Contains([]string{"storage", "receiving", "shipping", "picking", "packing"}, zone.ZoneType) {
		return fmt.Errorf("%w: invalid zone_type", customErr.ErrInvalidInput)
	}
	if zone.Capacity <= 0 {
		return fmt.Errorf("%w: capacity must be positive", customErr.ErrInvalidInput)
	}
	return nil
}
