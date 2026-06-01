package shift_handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"warehouse-worker-api/internal/domain/entity"
	"warehouse-worker-api/internal/http-server/handler/response"
	"warehouse-worker-api/internal/http-server/handler/shift/dto"
	"warehouse-worker-api/internal/http-server/middleware"
)

type Handler struct {
	usecase ShiftUsecase
}

func New(usecase ShiftUsecase) *Handler {
	return &Handler{usecase: usecase}
}

func (h *Handler) GetAll(c *gin.Context) {
	shifts, err := h.usecase.GetAll(c.Request.Context())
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
		filtered := make([]entity.Shift, 0)
		for _, shift := range shifts {
			if shift.WorkerID == workerID {
				filtered = append(filtered, shift)
			}
		}
		shifts = filtered
	}
	c.JSON(http.StatusOK, gin.H{"shifts": dto.ToResponses(shifts)})
}

func (h *Handler) GetByID(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	shift, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	if !middleware.IsAdmin(c) {
		workerID, ok := middleware.WorkerID(c)
		if !ok || shift.WorkerID != workerID {
			c.JSON(http.StatusForbidden, response.Err("FORBIDDEN", "not enough permissions"))
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"shift": dto.ToResponse(shift)})
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.ShiftRequest
	if !response.BindJSON(c, &req) {
		return
	}
	if req.WorkerID == nil || req.ZoneID == nil || req.ShiftDate == nil || req.StartTime == nil || req.EndTime == nil {
		c.JSON(http.StatusBadRequest, response.Err("INVALID_REQUEST", "worker_id, zone_id, shift_date, start_time and end_time are required"))
		return
	}
	if !middleware.IsAdmin(c) {
		workerID, ok := middleware.WorkerID(c)
		if !ok {
			c.JSON(http.StatusForbidden, response.Err("FORBIDDEN", "worker account is not linked"))
			return
		}
		if *req.WorkerID != workerID {
			c.JSON(http.StatusForbidden, response.Err("FORBIDDEN", "employee can create only own shifts"))
			return
		}
	}
	status := "planned"
	if req.Status != nil {
		status = *req.Status
	}
	shift := entity.Shift{WorkerID: *req.WorkerID, ZoneID: *req.ZoneID, ShiftDate: *req.ShiftDate, StartTime: *req.StartTime, EndTime: *req.EndTime, Status: status}
	if err := h.usecase.Create(c.Request.Context(), &shift); err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"shift": dto.ToResponse(&shift)})
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	var req dto.ShiftRequest
	if !response.BindJSON(c, &req) {
		return
	}
	shift, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	if !middleware.IsAdmin(c) {
		workerID, ok := middleware.WorkerID(c)
		if !ok || shift.WorkerID != workerID {
			c.JSON(http.StatusForbidden, response.Err("FORBIDDEN", "not enough permissions"))
			return
		}
		if req.WorkerID != nil || req.ZoneID != nil || req.ShiftDate != nil || req.StartTime != nil || req.EndTime != nil {
			c.JSON(http.StatusForbidden, response.Err("FORBIDDEN", "employee can update only own shift status"))
			return
		}
	}
	if req.WorkerID != nil {
		shift.WorkerID = *req.WorkerID
	}
	if req.ZoneID != nil {
		shift.ZoneID = *req.ZoneID
	}
	if req.ShiftDate != nil {
		shift.ShiftDate = *req.ShiftDate
	}
	if req.StartTime != nil {
		shift.StartTime = *req.StartTime
	}
	if req.EndTime != nil {
		shift.EndTime = *req.EndTime
	}
	if req.Status != nil {
		shift.Status = *req.Status
	}
	if err := h.usecase.Update(c.Request.Context(), shift); err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"shift": dto.ToResponse(shift)})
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
