package position_handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"warehouse-worker-api/internal/domain/entity"
	"warehouse-worker-api/internal/http-server/handler/position/dto"
	"warehouse-worker-api/internal/http-server/handler/response"
)

type Handler struct {
	usecase PositionUsecase
}

func New(usecase PositionUsecase) *Handler {
	return &Handler{usecase: usecase}
}

func (h *Handler) GetAll(c *gin.Context) {
	positions, err := h.usecase.GetAll(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"positions": dto.ToResponses(positions)})
}

func (h *Handler) GetByID(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	position, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"position": dto.ToResponse(position)})
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.PositionRequest
	if !response.BindJSON(c, &req) {
		return
	}
	if req.Name == nil {
		c.JSON(http.StatusBadRequest, response.Err("INVALID_REQUEST", "name is required"))
		return
	}
	description := ""
	if req.Description != nil {
		description = *req.Description
	}
	position := entity.Position{Name: *req.Name, Description: description}
	if err := h.usecase.Create(c.Request.Context(), &position); err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"position": dto.ToResponse(&position)})
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	var req dto.PositionRequest
	if !response.BindJSON(c, &req) {
		return
	}
	position, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	if req.Name != nil {
		position.Name = *req.Name
	}
	if req.Description != nil {
		position.Description = *req.Description
	}
	if err := h.usecase.Update(c.Request.Context(), position); err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"position": dto.ToResponse(position)})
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
