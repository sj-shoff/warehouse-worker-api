package statistics_postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"warehouse-worker-api/internal/domain/entity"
	"warehouse-worker-api/internal/repository/postgresutil"
)

type statisticsRepo struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *statisticsRepo {
	return &statisticsRepo{db: db}
}

func (r *statisticsRepo) WorkerStatistics(ctx context.Context, id uuid.UUID) (*entity.WorkerStatistics, error) {
	var stats entity.WorkerStatistics
	err := r.db.QueryRow(ctx, `
		SELECT
			w.id,
			w.full_name,
			(SELECT COUNT(*)::int FROM warehouse_operations wo WHERE wo.worker_id = w.id),
			(SELECT COALESCE(SUM(quantity), 0)::int FROM warehouse_operations wo WHERE wo.worker_id = w.id),
			calculate_worker_salary(w.id)::numeric,
			(SELECT COUNT(*)::int FROM shifts s WHERE s.worker_id = w.id AND s.status = 'completed'),
			(SELECT COUNT(*)::int FROM shifts s WHERE s.worker_id = w.id AND s.status = 'planned'),
			(SELECT COUNT(*)::int FROM shifts s WHERE s.worker_id = w.id AND s.status = 'cancelled')
		FROM workers w
		WHERE w.id = $1
	`, id).Scan(&stats.WorkerID, &stats.FullName, &stats.TotalOperations, &stats.TotalQuantity, &stats.TotalSalary, &stats.CompletedShifts, &stats.PlannedShifts, &stats.CancelledShifts)
	if err != nil {
		return nil, postgresutil.MapErr(err, "worker statistics")
	}
	return &stats, nil
}

func (r *statisticsRepo) ZoneStatistics(ctx context.Context, id uuid.UUID) (*entity.ZoneStatistics, error) {
	var stats entity.ZoneStatistics
	err := r.db.QueryRow(ctx, `
		SELECT
			z.id,
			z.name,
			COUNT(wo.id)::int,
			COALESCE(SUM(wo.quantity), 0)::int,
			COUNT(DISTINCT wo.worker_id)::int,
			COUNT(DISTINCT s.id)::int
		FROM warehouse_zones z
		LEFT JOIN warehouse_operations wo ON wo.zone_id = z.id
		LEFT JOIN shifts s ON s.zone_id = z.id
		WHERE z.id = $1
		GROUP BY z.id, z.name
	`, id).Scan(&stats.ZoneID, &stats.ZoneName, &stats.TotalOperations, &stats.TotalQuantity, &stats.WorkersCount, &stats.ShiftsCount)
	if err != nil {
		return nil, postgresutil.MapErr(err, "zone statistics")
	}
	return &stats, nil
}

func (r *statisticsRepo) ShiftSummary(ctx context.Context, id uuid.UUID) (*entity.ShiftSummary, error) {
	var summary entity.ShiftSummary
	err := r.db.QueryRow(ctx, `
		SELECT
			s.id,
			w.id,
			w.full_name,
			z.id,
			z.name,
			s.shift_date::text,
			s.status,
			COUNT(wo.id)::int,
			COALESCE(SUM(wo.quantity), 0)::int,
			COALESCE(SUM(wo.quantity * ot.base_payment), 0)::numeric
		FROM shifts s
		JOIN workers w ON w.id = s.worker_id
		JOIN warehouse_zones z ON z.id = s.zone_id
		LEFT JOIN warehouse_operations wo ON wo.shift_id = s.id
		LEFT JOIN operation_types ot ON ot.id = wo.operation_type_id
		WHERE s.id = $1
		GROUP BY s.id, w.id, w.full_name, z.id, z.name, s.shift_date, s.status
	`, id).Scan(&summary.ShiftID, &summary.WorkerID, &summary.WorkerName, &summary.ZoneID, &summary.ZoneName, &summary.ShiftDate, &summary.Status, &summary.TotalOperations, &summary.TotalQuantity, &summary.TotalPayment)
	if err != nil {
		return nil, postgresutil.MapErr(err, "shift summary")
	}
	return &summary, nil
}
