package operationtype_usecase

import (
	"context"

	"github.com/google/uuid"

	"warehouse-worker-api/internal/domain/entity"
)

type OperationTypeRepository interface {
	Create(ctx context.Context, item *entity.OperationType) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.OperationType, error)
	GetAll(ctx context.Context) ([]entity.OperationType, error)
	Update(ctx context.Context, item *entity.OperationType) error
	Delete(ctx context.Context, id uuid.UUID) error
}
