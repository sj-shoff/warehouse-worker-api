package dto

import userdto "warehouse-worker-api/internal/http-server/handler/user/dto"

type LoginRequest struct {
	Username string `json:"username" binding:"required,min=2,max=100"`
	Password string `json:"password" binding:"required,min=1,max=100"`
}

type LoginResponse struct {
	Token string               `json:"token"`
	User  userdto.UserResponse `json:"user"`
}
