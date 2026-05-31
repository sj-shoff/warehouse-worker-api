package shift_usecase

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"warehouse-worker-api/internal/domain/entity"
	customErr "warehouse-worker-api/internal/domain/errors"
)

type shiftUsecase struct {
	repo ShiftRepository
	log  zerolog.Logger
}

func New(repo ShiftRepository, log zerolog.Logger) *shiftUsecase {
	return &shiftUsecase{repo: repo, log: log}
}

func (uc *shiftUsecase) Create(ctx context.Context, shift *entity.Shift) error {
	if shift.Status == "" {
		shift.Status = "planned"
	}
	if err := validateShift(shift); err != nil {
		uc.log.Warn().Err(err).Msg("shift validation failed")
		return err
	}

	uc.log.Info().
		Str("worker_id", shift.WorkerID.String()).
		Str("zone_id", shift.ZoneID.String()).
		Str("shift_date", shift.ShiftDate).
		Msg("creating shift")
	if err := uc.repo.Create(ctx, shift); err != nil {
		uc.log.Error().Err(err).Msg("failed to create shift")
		return err
	}
	uc.log.Info().Str("shift_id", shift.ID.String()).Msg("shift created")
	return nil
}

func (uc *shiftUsecase) GetByID(ctx context.Context, id uuid.UUID) (*entity.Shift, error) {
	uc.log.Info().Str("shift_id", id.String()).Msg("getting shift")
	shift, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		uc.log.Error().Err(err).Str("shift_id", id.String()).Msg("failed to get shift")
		return nil, err
	}
	return shift, nil
}

func (uc *shiftUsecase) GetAll(ctx context.Context) ([]entity.Shift, error) {
	uc.log.Info().Msg("listing shifts")
	shifts, err := uc.repo.GetAll(ctx)
	if err != nil {
		uc.log.Error().Err(err).Msg("failed to list shifts")
		return nil, err
	}
	uc.log.Info().Int("count", len(shifts)).Msg("shifts listed")
	return shifts, nil
}

func (uc *shiftUsecase) Update(ctx context.Context, shift *entity.Shift) error {
	if err := validateShift(shift); err != nil {
		uc.log.Warn().Err(err).Msg("shift validation failed")
		return err
	}

	uc.log.Info().Str("shift_id", shift.ID.String()).Msg("updating shift")
	if err := uc.repo.Update(ctx, shift); err != nil {
		uc.log.Error().Err(err).Str("shift_id", shift.ID.String()).Msg("failed to update shift")
		return err
	}
	uc.log.Info().Str("shift_id", shift.ID.String()).Msg("shift updated")
	return nil
}

func (uc *shiftUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	uc.log.Info().Str("shift_id", id.String()).Msg("deleting shift")
	if err := uc.repo.Delete(ctx, id); err != nil {
		uc.log.Error().Err(err).Str("shift_id", id.String()).Msg("failed to delete shift")
		return err
	}
	uc.log.Info().Str("shift_id", id.String()).Msg("shift deleted")
	return nil
}

func validateShift(shift *entity.Shift) error {
	if shift == nil {
		return fmt.Errorf("%w: shift is required", customErr.ErrInvalidInput)
	}
	if shift.WorkerID == uuid.Nil {
		return fmt.Errorf("%w: worker_id is required", customErr.ErrInvalidInput)
	}
	if shift.ZoneID == uuid.Nil {
		return fmt.Errorf("%w: zone_id is required", customErr.ErrInvalidInput)
	}
	if _, err := time.Parse("2006-01-02", shift.ShiftDate); err != nil {
		return fmt.Errorf("%w: shift_date must have format YYYY-MM-DD", customErr.ErrInvalidInput)
	}

	start, err := time.Parse("15:04:05", shift.StartTime)
	if err != nil {
		return fmt.Errorf("%w: start_time must have format HH:MM:SS", customErr.ErrInvalidInput)
	}
	end, err := time.Parse("15:04:05", shift.EndTime)
	if err != nil {
		return fmt.Errorf("%w: end_time must have format HH:MM:SS", customErr.ErrInvalidInput)
	}
	if !end.After(start) {
		return fmt.Errorf("%w: end_time must be later than start_time", customErr.ErrInvalidInput)
	}
	if !slices.Contains([]string{"planned", "completed", "cancelled"}, shift.Status) {
		return fmt.Errorf("%w: invalid shift status", customErr.ErrInvalidInput)
	}
	return nil
}
