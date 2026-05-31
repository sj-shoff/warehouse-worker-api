package shift_usecase

import (
	"context"

	"github.com/google/uuid"

	"warehouse-worker-api/internal/domain/entity"
)

type ShiftRepository interface {
	Create(ctx context.Context, shift *entity.Shift) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Shift, error)
	GetAll(ctx context.Context) ([]entity.Shift, error)
	Update(ctx context.Context, shift *entity.Shift) error
	Delete(ctx context.Context, id uuid.UUID) error
}
