package warehouseoperation_usecase

import (
	"context"

	"github.com/google/uuid"

	"warehouse-worker-api/internal/domain/entity"
)

type WarehouseOperationRepository interface {
	Create(ctx context.Context, operation *entity.WarehouseOperation) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.WarehouseOperation, error)
	GetAll(ctx context.Context) ([]entity.WarehouseOperation, error)
	Update(ctx context.Context, operation *entity.WarehouseOperation) error
	Delete(ctx context.Context, id uuid.UUID) error
}
