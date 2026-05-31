package warehousezone_postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"warehouse-worker-api/internal/domain/entity"
	customErr "warehouse-worker-api/internal/domain/errors"
	"warehouse-worker-api/internal/repository/postgresutil"
)

type warehouseZoneRepo struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *warehouseZoneRepo {
	return &warehouseZoneRepo{db: db}
}

func (r *warehouseZoneRepo) Create(ctx context.Context, zone *entity.WarehouseZone) error {
	err := r.db.QueryRow(ctx, `
		INSERT INTO warehouse_zones (name, description, zone_type, capacity)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`, zone.Name, zone.Description, zone.ZoneType, zone.Capacity).
		Scan(&zone.ID, &zone.CreatedAt, &zone.UpdatedAt)
	return postgresutil.MapErr(err, "create warehouse zone")
}

func (r *warehouseZoneRepo) GetByID(ctx context.Context, id uuid.UUID) (*entity.WarehouseZone, error) {
	var zone entity.WarehouseZone
	err := r.db.QueryRow(ctx, `
		SELECT id, name, description, zone_type, capacity, created_at, updated_at
		FROM warehouse_zones
		WHERE id = $1
	`, id).Scan(&zone.ID, &zone.Name, &zone.Description, &zone.ZoneType, &zone.Capacity, &zone.CreatedAt, &zone.UpdatedAt)
	if err != nil {
		return nil, postgresutil.MapErr(err, "get warehouse zone")
	}
	return &zone, nil
}

func (r *warehouseZoneRepo) GetAll(ctx context.Context) ([]entity.WarehouseZone, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, description, zone_type, capacity, created_at, updated_at
		FROM warehouse_zones
		ORDER BY name
	`)
	if err != nil {
		return nil, postgresutil.MapErr(err, "list warehouse zones")
	}
	defer rows.Close()

	zones, err := pgx.CollectRows(rows, pgx.RowToStructByPos[entity.WarehouseZone])
	if err != nil {
		return nil, postgresutil.MapErr(err, "collect warehouse zones")
	}
	if zones == nil {
		return []entity.WarehouseZone{}, nil
	}
	return zones, nil
}

func (r *warehouseZoneRepo) Update(ctx context.Context, zone *entity.WarehouseZone) error {
	err := r.db.QueryRow(ctx, `
		UPDATE warehouse_zones
		SET name = $2, description = $3, zone_type = $4, capacity = $5
		WHERE id = $1
		RETURNING updated_at
	`, zone.ID, zone.Name, zone.Description, zone.ZoneType, zone.Capacity).Scan(&zone.UpdatedAt)
	return postgresutil.MapErr(err, "update warehouse zone")
}

func (r *warehouseZoneRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM warehouse_zones WHERE id = $1`, id)
	if err != nil {
		return postgresutil.MapErr(err, "delete warehouse zone")
	}
	if tag.RowsAffected() == 0 {
		return customErr.ErrNotFound
	}
	return nil
}
