package dto

import (
	"time"

	"github.com/google/uuid"

	"warehouse-worker-api/internal/domain/entity"
)

type WarehouseZoneRequest struct {
	Name        *string `json:"name" binding:"omitempty,min=2,max=150"`
	Description *string `json:"description" binding:"omitempty,max=1000"`
	ZoneType    *string `json:"zone_type" binding:"omitempty,oneof=storage receiving shipping picking packing"`
	Capacity    *int    `json:"capacity" binding:"omitempty,min=1"`
}

type WarehouseZoneResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	ZoneType    string    `json:"zone_type"`
	Capacity    int       `json:"capacity"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func ToResponse(zone *entity.WarehouseZone) WarehouseZoneResponse {
	return WarehouseZoneResponse{
		ID:          zone.ID,
		Name:        zone.Name,
		Description: zone.Description,
		ZoneType:    zone.ZoneType,
		Capacity:    zone.Capacity,
		CreatedAt:   zone.CreatedAt,
		UpdatedAt:   zone.UpdatedAt,
	}
}

func ToResponses(zones []entity.WarehouseZone) []WarehouseZoneResponse {
	result := make([]WarehouseZoneResponse, 0, len(zones))
	for i := range zones {
		result = append(result, ToResponse(&zones[i]))
	}
	return result
}
