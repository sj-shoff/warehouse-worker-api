package warehouseoperation_handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"warehouse-worker-api/internal/domain/entity"
	"warehouse-worker-api/internal/http-server/handler/response"
	"warehouse-worker-api/internal/http-server/handler/warehouseoperation/dto"
	"warehouse-worker-api/internal/http-server/middleware"
)

type Handler struct {
	usecase WarehouseOperationUsecase
}

func New(usecase WarehouseOperationUsecase) *Handler {
	return &Handler{usecase: usecase}
}

func parseTime(value *string) (time.Time, error) {
	if value == nil || *value == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339, *value)
}

func (h *Handler) GetAll(c *gin.Context) {
	operations, err := h.usecase.GetAll(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	if !middleware.IsAdmin(c) {
		workerID, ok := middleware.WorkerID(c)
		if !ok {
			c.JSON(http.StatusForbidden, response.Err("FORBIDDEN", "worker account is not linked"))
			return
		}
		filtered := make([]entity.WarehouseOperation, 0)
		for _, operation := range operations {
			if operation.WorkerID == workerID {
				filtered = append(filtered, operation)
			}
		}
		operations = filtered
	}
	c.JSON(http.StatusOK, gin.H{"warehouse_operations": dto.ToResponses(operations)})
}

func (h *Handler) GetByID(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	operation, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	if !middleware.IsAdmin(c) {
		workerID, ok := middleware.WorkerID(c)
		if !ok || operation.WorkerID != workerID {
			c.JSON(http.StatusForbidden, response.Err("FORBIDDEN", "not enough permissions"))
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"warehouse_operation": dto.ToResponse(operation)})
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.WarehouseOperationRequest
	if !response.BindJSON(c, &req) {
		return
	}
	if req.WorkerID == nil || req.ShiftID == nil || req.OperationTypeID == nil || req.ZoneID == nil || req.Quantity == nil {
		c.JSON(http.StatusBadRequest, response.Err("INVALID_REQUEST", "worker_id, shift_id, operation_type_id, zone_id and quantity are required"))
		return
	}
	if !middleware.IsAdmin(c) {
		workerID, ok := middleware.WorkerID(c)
		if !ok {
			c.JSON(http.StatusForbidden, response.Err("FORBIDDEN", "worker account is not linked"))
			return
		}
		if *req.WorkerID != workerID {
			c.JSON(http.StatusForbidden, response.Err("FORBIDDEN", "employee can create only own operations"))
			return
		}
	}
	performedAt, err := parseTime(req.PerformedAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.Err("INVALID_REQUEST", "performed_at must be RFC3339"))
		return
	}
	comment := ""
	if req.Comment != nil {
		comment = *req.Comment
	}
	operation := entity.WarehouseOperation{
		WorkerID:        *req.WorkerID,
		ShiftID:         *req.ShiftID,
		OperationTypeID: *req.OperationTypeID,
		ZoneID:          *req.ZoneID,
		Quantity:        *req.Quantity,
		PerformedAt:     performedAt,
		Comment:         comment,
	}
	if err := h.usecase.Create(c.Request.Context(), &operation); err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"warehouse_operation": dto.ToResponse(&operation)})
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	var req dto.WarehouseOperationRequest
	if !response.BindJSON(c, &req) {
		return
	}
	operation, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	if !middleware.IsAdmin(c) {
		workerID, ok := middleware.WorkerID(c)
		if !ok || operation.WorkerID != workerID {
			c.JSON(http.StatusForbidden, response.Err("FORBIDDEN", "not enough permissions"))
			return
		}
		if req.WorkerID != nil && *req.WorkerID != workerID {
			c.JSON(http.StatusForbidden, response.Err("FORBIDDEN", "employee cannot change operation owner"))
			return
		}
	}
	if req.WorkerID != nil {
		operation.WorkerID = *req.WorkerID
	}
	if req.ShiftID != nil {
		operation.ShiftID = *req.ShiftID
	}
	if req.OperationTypeID != nil {
		operation.OperationTypeID = *req.OperationTypeID
	}
	if req.ZoneID != nil {
		operation.ZoneID = *req.ZoneID
	}
	if req.Quantity != nil {
		operation.Quantity = *req.Quantity
	}
	if req.PerformedAt != nil {
		performedAt, err := parseTime(req.PerformedAt)
		if err != nil {
			c.JSON(http.StatusBadRequest, response.Err("INVALID_REQUEST", "performed_at must be RFC3339"))
			return
		}
		operation.PerformedAt = performedAt
	}
	if req.Comment != nil {
		operation.Comment = *req.Comment
	}
	if err := h.usecase.Update(c.Request.Context(), operation); err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"warehouse_operation": dto.ToResponse(operation)})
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
