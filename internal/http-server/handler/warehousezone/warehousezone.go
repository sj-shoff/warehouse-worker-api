package warehousezone_handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"warehouse-worker-api/internal/domain/entity"
	"warehouse-worker-api/internal/http-server/handler/response"
	"warehouse-worker-api/internal/http-server/handler/warehousezone/dto"
)

type Handler struct {
	usecase WarehouseZoneUsecase
}

func New(usecase WarehouseZoneUsecase) *Handler {
	return &Handler{usecase: usecase}
}

func (h *Handler) GetAll(c *gin.Context) {
	zones, err := h.usecase.GetAll(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"warehouse_zones": dto.ToResponses(zones)})
}

func (h *Handler) GetByID(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	zone, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"warehouse_zone": dto.ToResponse(zone)})
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.WarehouseZoneRequest
	if !response.BindJSON(c, &req) {
		return
	}
	if req.Name == nil || req.ZoneType == nil || req.Capacity == nil {
		c.JSON(http.StatusBadRequest, response.Err("INVALID_REQUEST", "name, zone_type and capacity are required"))
		return
	}
	description := ""
	if req.Description != nil {
		description = *req.Description
	}
	zone := entity.WarehouseZone{Name: *req.Name, Description: description, ZoneType: *req.ZoneType, Capacity: *req.Capacity}
	if err := h.usecase.Create(c.Request.Context(), &zone); err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"warehouse_zone": dto.ToResponse(&zone)})
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := response.ParseUUID(c, "id")
	if !ok {
		return
	}
	var req dto.WarehouseZoneRequest
	if !response.BindJSON(c, &req) {
		return
	}
	zone, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	if req.Name != nil {
		zone.Name = *req.Name
	}
	if req.Description != nil {
		zone.Description = *req.Description
	}
	if req.ZoneType != nil {
		zone.ZoneType = *req.ZoneType
	}
	if req.Capacity != nil {
		zone.Capacity = *req.Capacity
	}
	if err := h.usecase.Update(c.Request.Context(), zone); err != nil {
		response.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"warehouse_zone": dto.ToResponse(zone)})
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
