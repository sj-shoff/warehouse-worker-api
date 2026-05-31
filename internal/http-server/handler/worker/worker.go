package worker_handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"warehouse-worker-api/internal/domain/entity"
	"warehouse-worker-api/internal/http-server/handler/response"
	"warehouse-worker-api/internal/http-server/handler/worker/dto"
	"warehouse-worker-api/internal/http-server/middleware"
)

type Handler struct {
	usecase WorkerUsecase
}

func New(usecase WorkerUsecase) *Handler {
	return &Handler{usecase: usecase}
}

func (h *Handler) GetAll(c *gin.Context) {
	workers, err := h.usecase.GetAll(c.Request.Context())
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
		filtered := make([]entity.Worker, 0, 1)
		for _, worker := range workers {
			if worker.ID == workerID {
				filtered = append(filtered, worker)
				break
			}
		}
		workers = filtered
	}
	c.JSON(http.StatusOK, gin.H{"workers": dto.ToResponses(workers)})
}

func (h *Handler) GetByID(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	worker, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	if !middleware.IsAdmin(c) {
		workerID, ok := middleware.WorkerID(c)
		if !ok || worker.ID != workerID {
			c.JSON(http.StatusForbidden, response.Err("FORBIDDEN", "not enough permissions"))
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"worker": dto.ToResponse(worker)})
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.WorkerRequest
	if !response.BindJSON(c, &req) {
		return
	}
	if req.FullName == nil || req.Position == nil || req.QualificationLevel == nil || req.Phone == nil || req.HourlyRate == nil {
		c.JSON(http.StatusBadRequest, response.Err("INVALID_REQUEST", "full_name, position, qualification_level, phone and hourly_rate are required"))
		return
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	worker := entity.Worker{
		FullName:           *req.FullName,
		Position:           *req.Position,
		QualificationLevel: *req.QualificationLevel,
		Phone:              *req.Phone,
		HourlyRate:         *req.HourlyRate,
		IsActive:           isActive,
	}
	if err := h.usecase.Create(c.Request.Context(), &worker); err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"worker": dto.ToResponse(&worker)})
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	var req dto.WorkerRequest
	if !response.BindJSON(c, &req) {
		return
	}
	worker, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	if req.FullName != nil {
		worker.FullName = *req.FullName
	}
	if req.Position != nil {
		worker.Position = *req.Position
	}
	if req.QualificationLevel != nil {
		worker.QualificationLevel = *req.QualificationLevel
	}
	if req.Phone != nil {
		worker.Phone = *req.Phone
	}
	if req.HourlyRate != nil {
		worker.HourlyRate = *req.HourlyRate
	}
	if req.IsActive != nil {
		worker.IsActive = *req.IsActive
	}
	if err := h.usecase.Update(c.Request.Context(), worker); err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"worker": dto.ToResponse(worker)})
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
