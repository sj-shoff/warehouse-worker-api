package operationtype_handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"warehouse-worker-api/internal/domain/entity"
	"warehouse-worker-api/internal/http-server/handler/operationtype/dto"
	"warehouse-worker-api/internal/http-server/handler/response"
)

type Handler struct {
	usecase OperationTypeUsecase
}

func New(usecase OperationTypeUsecase) *Handler {
	return &Handler{usecase: usecase}
}

func (h *Handler) GetAll(c *gin.Context) {
	items, err := h.usecase.GetAll(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"operation_types": dto.ToResponses(items)})
}

func (h *Handler) GetByID(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	item, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"operation_type": dto.ToResponse(item)})
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.OperationTypeRequest
	if !response.BindJSON(c, &req) {
		return
	}
	if req.Name == nil || req.BasePayment == nil {
		c.JSON(http.StatusBadRequest, response.Err("INVALID_REQUEST", "name and base_payment are required"))
		return
	}
	description := ""
	if req.Description != nil {
		description = *req.Description
	}
	item := entity.OperationType{Name: *req.Name, Description: description, BasePayment: *req.BasePayment}
	if err := h.usecase.Create(c.Request.Context(), &item); err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"operation_type": dto.ToResponse(&item)})
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	var req dto.OperationTypeRequest
	if !response.BindJSON(c, &req) {
		return
	}
	item, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	if req.Name != nil {
		item.Name = *req.Name
	}
	if req.Description != nil {
		item.Description = *req.Description
	}
	if req.BasePayment != nil {
		item.BasePayment = *req.BasePayment
	}
	if err := h.usecase.Update(c.Request.Context(), item); err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"operation_type": dto.ToResponse(item)})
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
