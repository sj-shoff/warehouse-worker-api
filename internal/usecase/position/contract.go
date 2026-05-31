package position_usecase

import (
	"context"

	"github.com/google/uuid"

	"warehouse-worker-api/internal/domain/entity"
)

type PositionRepository interface {
	Create(ctx context.Context, position *entity.Position) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Position, error)
	GetAll(ctx context.Context) ([]entity.Position, error)
	Update(ctx context.Context, position *entity.Position) error
	Delete(ctx context.Context, id uuid.UUID) error
}
