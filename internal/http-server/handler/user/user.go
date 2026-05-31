package user_handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"warehouse-worker-api/internal/domain/entity"
	"warehouse-worker-api/internal/http-server/handler/response"
	"warehouse-worker-api/internal/http-server/handler/user/dto"
)

type Handler struct {
	usecase UserUsecase
}

func New(usecase UserUsecase) *Handler {
	return &Handler{usecase: usecase}
}

func (h *Handler) GetAll(c *gin.Context) {
	users, err := h.usecase.GetAll(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": dto.ToResponses(users)})
}

func (h *Handler) GetByID(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	user, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": dto.ToResponse(user)})
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.UserRequest
	if !response.BindJSON(c, &req) {
		return
	}
	if req.Username == nil || req.Password == nil || req.Role == nil {
		c.JSON(http.StatusBadRequest, response.Err("INVALID_REQUEST", "username, password and role are required"))
		return
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	user := entity.User{Username: *req.Username, Role: *req.Role, WorkerID: req.WorkerID, IsActive: isActive}
	if err := h.usecase.Create(c.Request.Context(), &user, *req.Password); err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": dto.ToResponse(&user)})
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	var req dto.UserRequest
	if !response.BindJSON(c, &req) {
		return
	}
	user, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	if req.Username != nil {
		user.Username = *req.Username
	}
	if req.Role != nil {
		user.Role = *req.Role
	}
	if req.WorkerID != nil || (req.Role != nil && *req.Role == "admin") {
		user.WorkerID = req.WorkerID
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}
	if err := h.usecase.Update(c.Request.Context(), user, req.Password); err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": dto.ToResponse(user)})
}

func (h *Handler) Delete(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	if err := h.usecase.Delete(c.Request.Context(), id); err != nil {
		response.HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
