package user_handler

import (
	"context"

	"github.com/google/uuid"

	"warehouse-worker-api/internal/domain/entity"
)

type UserUsecase interface {
	Create(ctx context.Context, user *entity.User, password string) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	GetAll(ctx context.Context) ([]entity.User, error)
	Update(ctx context.Context, user *entity.User, password *string) error
	Delete(ctx context.Context, id uuid.UUID) error
}
