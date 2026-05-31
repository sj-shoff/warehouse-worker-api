package auth_handler

import (
	"context"

	"warehouse-worker-api/internal/domain/entity"
)

type AuthUsecase interface {
	Login(ctx context.Context, username string, password string) (string, *entity.User, error)
}
