package dto

import (
	"time"

	"github.com/google/uuid"

	"warehouse-worker-api/internal/domain/entity"
)

type UserRequest struct {
	Username *string    `json:"username" binding:"omitempty,min=2,max=100"`
	Password *string    `json:"password" binding:"omitempty,min=6,max=100"`
	Role     *string    `json:"role" binding:"omitempty,oneof=admin employee"`
	WorkerID *uuid.UUID `json:"worker_id" binding:"omitempty"`
	IsActive *bool      `json:"is_active"`
}

type UserResponse struct {
	ID        uuid.UUID  `json:"id"`
	Username  string     `json:"username"`
	Role      string     `json:"role"`
	WorkerID  *uuid.UUID `json:"worker_id,omitempty"`
	IsActive  bool       `json:"is_active"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func ToResponse(user *entity.User) UserResponse {
	return UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Role:      user.Role,
		WorkerID:  user.WorkerID,
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func ToResponses(users []entity.User) []UserResponse {
	result := make([]UserResponse, 0, len(users))
	for i := range users {
		result = append(result, ToResponse(&users[i]))
	}
	return result
}
