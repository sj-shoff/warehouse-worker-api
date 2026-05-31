package shift_postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"warehouse-worker-api/internal/domain/entity"
	customErr "warehouse-worker-api/internal/domain/errors"
	"warehouse-worker-api/internal/repository/postgresutil"
)

type shiftRepo struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *shiftRepo {
	return &shiftRepo{db: db}
}

func (r *shiftRepo) Create(ctx context.Context, shift *entity.Shift) error {
	err := r.db.QueryRow(ctx, `
		INSERT INTO shifts (worker_id, zone_id, shift_date, start_time, end_time, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`, shift.WorkerID, shift.ZoneID, shift.ShiftDate, shift.StartTime, shift.EndTime, shift.Status).
		Scan(&shift.ID, &shift.CreatedAt, &shift.UpdatedAt)
	return postgresutil.MapErr(err, "create shift")
}

func (r *shiftRepo) GetByID(ctx context.Context, id uuid.UUID) (*entity.Shift, error) {
	var shift entity.Shift
	err := r.db.QueryRow(ctx, `
		SELECT id, worker_id, zone_id, shift_date::text, start_time::text, end_time::text, status, created_at, updated_at
		FROM shifts
		WHERE id = $1
	`, id).Scan(&shift.ID, &shift.WorkerID, &shift.ZoneID, &shift.ShiftDate, &shift.StartTime, &shift.EndTime, &shift.Status, &shift.CreatedAt, &shift.UpdatedAt)
	if err != nil {
		return nil, postgresutil.MapErr(err, "get shift")
	}
	return &shift, nil
}

func (r *shiftRepo) GetAll(ctx context.Context) ([]entity.Shift, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, worker_id, zone_id, shift_date::text, start_time::text, end_time::text, status, created_at, updated_at
		FROM shifts
		ORDER BY shift_date DESC, start_time DESC
	`)
	if err != nil {
		return nil, postgresutil.MapErr(err, "list shifts")
	}
	defer rows.Close()

	shifts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[entity.Shift])
	if err != nil {
		return nil, postgresutil.MapErr(err, "collect shifts")
	}
	if shifts == nil {
		return []entity.Shift{}, nil
	}
	return shifts, nil
}

func (r *shiftRepo) Update(ctx context.Context, shift *entity.Shift) error {
	err := r.db.QueryRow(ctx, `
		UPDATE shifts
		SET worker_id = $2, zone_id = $3, shift_date = $4, start_time = $5, end_time = $6, status = $7
		WHERE id = $1
		RETURNING updated_at
	`, shift.ID, shift.WorkerID, shift.ZoneID, shift.ShiftDate, shift.StartTime, shift.EndTime, shift.Status).Scan(&shift.UpdatedAt)
	return postgresutil.MapErr(err, "update shift")
}

func (r *shiftRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM shifts WHERE id = $1`, id)
	if err != nil {
		return postgresutil.MapErr(err, "delete shift")
	}
	if tag.RowsAffected() == 0 {
		return customErr.ErrNotFound
	}
	return nil
}
