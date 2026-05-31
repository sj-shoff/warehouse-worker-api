package auth_handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"warehouse-worker-api/internal/http-server/handler/auth/dto"
	"warehouse-worker-api/internal/http-server/handler/response"
	userdto "warehouse-worker-api/internal/http-server/handler/user/dto"
	"warehouse-worker-api/internal/http-server/middleware"
)

type Handler struct {
	usecase AuthUsecase
}

func New(usecase AuthUsecase) *Handler {
	return &Handler{usecase: usecase}
}

func (h *Handler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if !response.BindJSON(c, &req) {
		return
	}
	token, user, err := h.usecase.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, response.Err("UNAUTHORIZED", "invalid username or password"))
		return
	}
	c.JSON(http.StatusOK, dto.LoginResponse{Token: token, User: userdto.ToResponse(user)})
}

func (h *Handler) Me(c *gin.Context) {
	claims, ok := middleware.Claims(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, response.Err("UNAUTHORIZED", "authorization token is required"))
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": claims})
}
