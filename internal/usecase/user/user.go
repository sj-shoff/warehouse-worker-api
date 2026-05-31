package user_usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"

	"warehouse-worker-api/internal/domain/entity"
	customErr "warehouse-worker-api/internal/domain/errors"
	jwtpkg "warehouse-worker-api/pkg/jwt"
)

type userUsecase struct {
	repo UserRepository
	jwt  *jwtpkg.Manager
	log  zerolog.Logger
}

func New(repo UserRepository, jwt *jwtpkg.Manager, log zerolog.Logger) *userUsecase {
	return &userUsecase{repo: repo, jwt: jwt, log: log}
}

func (uc *userUsecase) Login(ctx context.Context, username string, password string) (string, *entity.User, error) {
	user, err := uc.repo.GetByUsername(ctx, username)
	if err != nil {
		return "", nil, err
	}
	if !user.IsActive {
		return "", nil, fmt.Errorf("%w: user is inactive", customErr.ErrInvalidInput)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", nil, customErr.ErrInvalidInput
	}

	token, err := uc.jwt.Generate(jwtpkg.Claims{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
		WorkerID: user.WorkerID,
	})
	if err != nil {
		return "", nil, err
	}
	return token, user, nil
}

func (uc *userUsecase) Create(ctx context.Context, user *entity.User, password string) error {
	if err := validateUser(user); err != nil {
		return err
	}
	if strings.TrimSpace(password) == "" {
		return fmt.Errorf("%w: password is required", customErr.ErrInvalidInput)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.PasswordHash = string(hash)
	return uc.repo.Create(ctx, user)
}

func (uc *userUsecase) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *userUsecase) GetAll(ctx context.Context) ([]entity.User, error) {
	return uc.repo.GetAll(ctx)
}

func (uc *userUsecase) Update(ctx context.Context, user *entity.User, password *string) error {
	if err := validateUser(user); err != nil {
		return err
	}
	if password != nil && strings.TrimSpace(*password) != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(*password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		user.PasswordHash = string(hash)
	}
	return uc.repo.Update(ctx, user)
}

func (uc *userUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.repo.Delete(ctx, id)
}

func (uc *userUsecase) EnsureAdmin(ctx context.Context, username string, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return uc.repo.EnsureAdmin(ctx, username, string(hash))
}

func validateUser(user *entity.User) error {
	if user == nil {
		return fmt.Errorf("%w: user is required", customErr.ErrInvalidInput)
	}
	if strings.TrimSpace(user.Username) == "" {
		return fmt.Errorf("%w: username is required", customErr.ErrInvalidInput)
	}
	if user.Role != "admin" && user.Role != "employee" {
		return fmt.Errorf("%w: role must be admin or employee", customErr.ErrInvalidInput)
	}
	if user.Role == "employee" && user.WorkerID == nil {
		return fmt.Errorf("%w: employee user must be linked to worker", customErr.ErrInvalidInput)
	}
	return nil
}
