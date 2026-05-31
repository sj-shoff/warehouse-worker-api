package warehousezone_handler

import (
	"context"

	"github.com/google/uuid"

	"warehouse-worker-api/internal/domain/entity"
)

type WarehouseZoneUsecase interface {
	Create(ctx context.Context, zone *entity.WarehouseZone) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.WarehouseZone, error)
	GetAll(ctx context.Context) ([]entity.WarehouseZone, error)
	Update(ctx context.Context, zone *entity.WarehouseZone) error
	Delete(ctx context.Context, id uuid.UUID) error
}
