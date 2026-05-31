package entity

import (
	"time"

	"github.com/google/uuid"
)

type Worker struct {
	ID                 uuid.UUID
	FullName           string
	Position           string
	QualificationLevel int
	Phone              string
	HourlyRate         int
	IsActive           bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type Position struct {
	ID          uuid.UUID
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type User struct {
	ID           uuid.UUID
	Username     string
	PasswordHash string
	Role         string
	WorkerID     *uuid.UUID
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type WarehouseZone struct {
	ID          uuid.UUID
	Name        string
	Description string
	ZoneType    string
	Capacity    int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Shift struct {
	ID        uuid.UUID
	WorkerID  uuid.UUID
	ZoneID    uuid.UUID
	ShiftDate string
	StartTime string
	EndTime   string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type OperationType struct {
	ID          uuid.UUID
	Name        string
	Description string
	BasePayment float64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type WarehouseOperation struct {
	ID              uuid.UUID
	WorkerID        uuid.UUID
	ShiftID         uuid.UUID
	OperationTypeID uuid.UUID
	ZoneID          uuid.UUID
	Quantity        int
	PerformedAt     time.Time
	Comment         string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type WorkerStatistics struct {
	WorkerID        uuid.UUID
	FullName        string
	TotalOperations int
	TotalQuantity   int
	TotalSalary     float64
	CompletedShifts int
	PlannedShifts   int
	CancelledShifts int
}

type ZoneStatistics struct {
	ZoneID          uuid.UUID
	ZoneName        string
	TotalOperations int
	TotalQuantity   int
	WorkersCount    int
	ShiftsCount     int
}

type ShiftSummary struct {
	ShiftID         uuid.UUID
	WorkerID        uuid.UUID
	WorkerName      string
	ZoneID          uuid.UUID
	ZoneName        string
	ShiftDate       string
	Status          string
	TotalOperations int
	TotalQuantity   int
	TotalPayment    float64
}
