package warehouseoperation_postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"warehouse-worker-api/internal/domain/entity"
	customErr "warehouse-worker-api/internal/domain/errors"
	"warehouse-worker-api/internal/repository/postgresutil"
)

type warehouseOperationRepo struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *warehouseOperationRepo {
	return &warehouseOperationRepo{db: db}
}

func (r *warehouseOperationRepo) Create(ctx context.Context, operation *entity.WarehouseOperation) error {
	err := r.db.QueryRow(ctx, `
		INSERT INTO warehouse_operations (worker_id, shift_id, operation_type_id, zone_id, quantity, performed_at, comment)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`, operation.WorkerID, operation.ShiftID, operation.OperationTypeID, operation.ZoneID, operation.Quantity, operation.PerformedAt, operation.Comment).
		Scan(&operation.ID, &operation.CreatedAt, &operation.UpdatedAt)
	return postgresutil.MapErr(err, "create warehouse operation")
}

func (r *warehouseOperationRepo) GetByID(ctx context.Context, id uuid.UUID) (*entity.WarehouseOperation, error) {
	var operation entity.WarehouseOperation
	err := r.db.QueryRow(ctx, `
		SELECT id, worker_id, shift_id, operation_type_id, zone_id, quantity, performed_at, comment, created_at, updated_at
		FROM warehouse_operations
		WHERE id = $1
	`, id).Scan(&operation.ID, &operation.WorkerID, &operation.ShiftID, &operation.OperationTypeID, &operation.ZoneID, &operation.Quantity, &operation.PerformedAt, &operation.Comment, &operation.CreatedAt, &operation.UpdatedAt)
	if err != nil {
		return nil, postgresutil.MapErr(err, "get warehouse operation")
	}
	return &operation, nil
}

func (r *warehouseOperationRepo) GetAll(ctx context.Context) ([]entity.WarehouseOperation, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, worker_id, shift_id, operation_type_id, zone_id, quantity, performed_at, comment, created_at, updated_at
		FROM warehouse_operations
		ORDER BY performed_at DESC
	`)
	if err != nil {
		return nil, postgresutil.MapErr(err, "list warehouse operations")
	}
	defer rows.Close()

	operations, err := pgx.CollectRows(rows, pgx.RowToStructByPos[entity.WarehouseOperation])
	if err != nil {
		return nil, postgresutil.MapErr(err, "collect warehouse operations")
	}
	if operations == nil {
		return []entity.WarehouseOperation{}, nil
	}
	return operations, nil
}

func (r *warehouseOperationRepo) Update(ctx context.Context, operation *entity.WarehouseOperation) error {
	err := r.db.QueryRow(ctx, `
		UPDATE warehouse_operations
		SET worker_id = $2, shift_id = $3, operation_type_id = $4, zone_id = $5, quantity = $6, performed_at = $7, comment = $8
		WHERE id = $1
		RETURNING updated_at
	`, operation.ID, operation.WorkerID, operation.ShiftID, operation.OperationTypeID, operation.ZoneID, operation.Quantity, operation.PerformedAt, operation.Comment).
		Scan(&operation.UpdatedAt)
	return postgresutil.MapErr(err, "update warehouse operation")
}

func (r *warehouseOperationRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM warehouse_operations WHERE id = $1`, id)
	if err != nil {
		return postgresutil.MapErr(err, "delete warehouse operation")
	}
	if tag.RowsAffected() == 0 {
		return customErr.ErrNotFound
	}
	return nil
}
