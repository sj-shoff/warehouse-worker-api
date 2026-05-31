package operationtype_postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"warehouse-worker-api/internal/domain/entity"
	customErr "warehouse-worker-api/internal/domain/errors"
	"warehouse-worker-api/internal/repository/postgresutil"
)

type operationTypeRepo struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *operationTypeRepo {
	return &operationTypeRepo{db: db}
}

func (r *operationTypeRepo) Create(ctx context.Context, item *entity.OperationType) error {
	err := r.db.QueryRow(ctx, `
		INSERT INTO operation_types (name, description, base_payment)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`, item.Name, item.Description, item.BasePayment).Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt)
	return postgresutil.MapErr(err, "create operation type")
}

func (r *operationTypeRepo) GetByID(ctx context.Context, id uuid.UUID) (*entity.OperationType, error) {
	var item entity.OperationType
	err := r.db.QueryRow(ctx, `
		SELECT id, name, description, base_payment, created_at, updated_at
		FROM operation_types
		WHERE id = $1
	`, id).Scan(&item.ID, &item.Name, &item.Description, &item.BasePayment, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, postgresutil.MapErr(err, "get operation type")
	}
	return &item, nil
}

func (r *operationTypeRepo) GetAll(ctx context.Context) ([]entity.OperationType, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, description, base_payment, created_at, updated_at
		FROM operation_types
		ORDER BY name
	`)
	if err != nil {
		return nil, postgresutil.MapErr(err, "list operation types")
	}
	defer rows.Close()

	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[entity.OperationType])
	if err != nil {
		return nil, postgresutil.MapErr(err, "collect operation types")
	}
	if items == nil {
		return []entity.OperationType{}, nil
	}
	return items, nil
}

func (r *operationTypeRepo) Update(ctx context.Context, item *entity.OperationType) error {
	err := r.db.QueryRow(ctx, `
		UPDATE operation_types
		SET name = $2, description = $3, base_payment = $4
		WHERE id = $1
		RETURNING updated_at
	`, item.ID, item.Name, item.Description, item.BasePayment).Scan(&item.UpdatedAt)
	return postgresutil.MapErr(err, "update operation type")
}

func (r *operationTypeRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM operation_types WHERE id = $1`, id)
	if err != nil {
		return postgresutil.MapErr(err, "delete operation type")
	}
	if tag.RowsAffected() == 0 {
		return customErr.ErrNotFound
	}
	return nil
}
