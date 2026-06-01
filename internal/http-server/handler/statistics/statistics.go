package statistics_handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"warehouse-worker-api/internal/http-server/handler/response"
	"warehouse-worker-api/internal/http-server/handler/statistics/dto"
	"warehouse-worker-api/internal/http-server/middleware"
)

type Handler struct {
	usecase StatisticsUsecase
}

func New(usecase StatisticsUsecase) *Handler {
	return &Handler{usecase: usecase}
}

func (h *Handler) WorkerStatistics(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	if !middleware.IsAdmin(c) {
		workerID, ok := middleware.WorkerID(c)
		if !ok || workerID != id {
			c.JSON(http.StatusForbidden, response.Err("FORBIDDEN", "not enough permissions"))
			return
		}
	}
	stats, err := h.usecase.WorkerStatistics(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"statistics": dto.ToWorkerStatisticsResponse(stats)})
}

func (h *Handler) ZoneStatistics(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	stats, err := h.usecase.ZoneStatistics(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"statistics": dto.ToZoneStatisticsResponse(stats)})
}

func (h *Handler) ShiftSummary(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	summary, err := h.usecase.ShiftSummary(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	if !middleware.IsAdmin(c) {
		workerID, ok := middleware.WorkerID(c)
		if !ok || summary.WorkerID != workerID {
			c.JSON(http.StatusForbidden, response.Err("FORBIDDEN", "not enough permissions"))
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"summary": dto.ToShiftSummaryResponse(summary)})
}
