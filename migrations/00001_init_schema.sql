-- +goose Up
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE positions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE workers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name VARCHAR(255) NOT NULL,
    position VARCHAR(100) NOT NULL REFERENCES positions(name) ON UPDATE CASCADE,
    qualification_level INT NOT NULL CHECK (qualification_level BETWEEN 1 AND 10),
    phone VARCHAR(30) NOT NULL UNIQUE,
    hourly_rate INT NOT NULL CHECK (hourly_rate >= 0),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(100) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('admin', 'employee')),
    worker_id UUID REFERENCES workers(id) ON DELETE SET NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT users_employee_worker_required CHECK (role <> 'employee' OR worker_id IS NOT NULL)
);

CREATE TABLE warehouse_zones (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(150) NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    zone_type VARCHAR(50) NOT NULL CHECK (zone_type IN ('storage', 'receiving', 'shipping', 'picking', 'packing')),
    capacity INT NOT NULL CHECK (capacity > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE shifts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    worker_id UUID NOT NULL REFERENCES workers(id),
    zone_id UUID NOT NULL REFERENCES warehouse_zones(id),
    shift_date DATE NOT NULL,
    start_time TIME NOT NULL,
    end_time TIME NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'planned' CHECK (status IN ('planned', 'completed', 'cancelled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE operation_types (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(150) NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    base_payment INT NOT NULL CHECK (base_payment >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE warehouse_operations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    worker_id UUID NOT NULL REFERENCES workers(id),
    shift_id UUID NOT NULL REFERENCES shifts(id) ON DELETE CASCADE,
    operation_type_id UUID NOT NULL REFERENCES operation_types(id),
    zone_id UUID NOT NULL REFERENCES warehouse_zones(id),
    quantity INT NOT NULL CHECK (quantity > 0),
    performed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    comment TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_worker_id ON users(worker_id);
CREATE INDEX idx_shifts_worker_id ON shifts(worker_id);
CREATE INDEX idx_shifts_zone_id ON shifts(zone_id);
CREATE INDEX idx_operations_worker_id ON warehouse_operations(worker_id);
CREATE INDEX idx_operations_shift_id ON warehouse_operations(shift_id);
CREATE INDEX idx_operations_zone_id ON warehouse_operations(zone_id);
CREATE INDEX idx_operations_type_id ON warehouse_operations(operation_type_id);

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION check_shift_time()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.end_time <= NEW.start_time THEN
        RAISE EXCEPTION 'end_time must be later than start_time'
            USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION prevent_worker_delete_with_refs()
RETURNS TRIGGER AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM shifts WHERE worker_id = OLD.id)
       OR EXISTS (SELECT 1 FROM warehouse_operations WHERE worker_id = OLD.id) THEN
        RAISE EXCEPTION 'cannot_delete_worker_with_references'
            USING ERRCODE = 'P0001';
    END IF;
    RETURN OLD;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION check_operation_matches_shift()
RETURNS TRIGGER AS $$
DECLARE
    shift_worker UUID;
    shift_zone UUID;
BEGIN
    SELECT worker_id, zone_id INTO shift_worker, shift_zone
    FROM shifts
    WHERE id = NEW.shift_id;

    IF shift_worker IS NULL THEN
        RAISE EXCEPTION 'shift_not_found'
            USING ERRCODE = '23503';
    END IF;

    IF NEW.worker_id <> shift_worker OR NEW.zone_id <> shift_zone THEN
        RAISE EXCEPTION 'operation_worker_zone_must_match_shift'
            USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_positions_updated_at
BEFORE UPDATE ON positions
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_workers_updated_at
BEFORE UPDATE ON workers
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_warehouse_zones_updated_at
BEFORE UPDATE ON warehouse_zones
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_shifts_updated_at
BEFORE UPDATE ON shifts
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_operation_types_updated_at
BEFORE UPDATE ON operation_types
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_warehouse_operations_updated_at
BEFORE UPDATE ON warehouse_operations
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_shifts_check_time
BEFORE INSERT OR UPDATE ON shifts
FOR EACH ROW EXECUTE FUNCTION check_shift_time();

CREATE TRIGGER trg_prevent_worker_delete
BEFORE DELETE ON workers
FOR EACH ROW EXECUTE FUNCTION prevent_worker_delete_with_refs();

CREATE TRIGGER trg_operations_match_shift
BEFORE INSERT OR UPDATE ON warehouse_operations
FOR EACH ROW EXECUTE FUNCTION check_operation_matches_shift();

CREATE OR REPLACE VIEW worker_operations_summary AS
SELECT
    w.id AS worker_id,
    w.full_name,
    w.position,
    COUNT(wo.id)::INT AS total_operations,
    COALESCE(SUM(wo.quantity), 0)::INT AS total_quantity,
    COALESCE(SUM(wo.quantity * ot.base_payment), 0)::NUMERIC(12, 2) AS operations_payment
FROM workers w
LEFT JOIN warehouse_operations wo ON wo.worker_id = w.id
LEFT JOIN operation_types ot ON ot.id = wo.operation_type_id
GROUP BY w.id, w.full_name, w.position;

CREATE OR REPLACE VIEW shift_workload_view AS
SELECT
    s.id AS shift_id,
    s.shift_date,
    s.status,
    w.full_name AS worker_name,
    z.name AS zone_name,
    COUNT(wo.id)::INT AS operations_count,
    COALESCE(SUM(wo.quantity), 0)::INT AS total_quantity
FROM shifts s
JOIN workers w ON w.id = s.worker_id
JOIN warehouse_zones z ON z.id = s.zone_id
LEFT JOIN warehouse_operations wo ON wo.shift_id = s.id
GROUP BY s.id, s.shift_date, s.status, w.full_name, z.name;

CREATE OR REPLACE VIEW zone_productivity_view AS
SELECT
    z.id AS zone_id,
    z.name AS zone_name,
    z.zone_type,
    COUNT(wo.id)::INT AS total_operations,
    COALESCE(SUM(wo.quantity), 0)::INT AS total_quantity,
    COUNT(DISTINCT wo.worker_id)::INT AS workers_count
FROM warehouse_zones z
LEFT JOIN warehouse_operations wo ON wo.zone_id = z.id
GROUP BY z.id, z.name, z.zone_type;

CREATE OR REPLACE FUNCTION calculate_worker_salary(p_worker_id UUID)
RETURNS NUMERIC(12, 2) AS $$
DECLARE
    operation_payment NUMERIC(12, 2);
    shift_payment NUMERIC(12, 2);
BEGIN
    SELECT COALESCE(SUM(wo.quantity * ot.base_payment), 0)
    INTO operation_payment
    FROM warehouse_operations wo
    JOIN operation_types ot ON ot.id = wo.operation_type_id
    WHERE wo.worker_id = p_worker_id;

    SELECT COALESCE(SUM(EXTRACT(EPOCH FROM (s.end_time - s.start_time)) / 3600 * w.hourly_rate), 0)
    INTO shift_payment
    FROM shifts s
    JOIN workers w ON w.id = s.worker_id
    WHERE s.worker_id = p_worker_id
      AND s.status = 'completed';

    RETURN COALESCE(operation_payment, 0) + COALESCE(shift_payment, 0);
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION get_worker_total_operations(p_worker_id UUID)
RETURNS INT AS $$
BEGIN
    RETURN (
        SELECT COUNT(*)::INT
        FROM warehouse_operations
        WHERE worker_id = p_worker_id
    );
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION get_zone_total_quantity(p_zone_id UUID)
RETURNS INT AS $$
BEGIN
    RETURN (
        SELECT COALESCE(SUM(quantity), 0)::INT
        FROM warehouse_operations
        WHERE zone_id = p_zone_id
    );
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE PROCEDURE assign_worker_to_shift(
    p_worker_id UUID,
    p_zone_id UUID,
    p_shift_date DATE,
    p_start_time TIME,
    p_end_time TIME,
    p_status VARCHAR DEFAULT 'planned'
)
LANGUAGE plpgsql
AS $$
BEGIN
    INSERT INTO shifts (worker_id, zone_id, shift_date, start_time, end_time, status)
    VALUES (p_worker_id, p_zone_id, p_shift_date, p_start_time, p_end_time, p_status);
END;
$$;

CREATE OR REPLACE PROCEDURE register_warehouse_operation(
    p_worker_id UUID,
    p_shift_id UUID,
    p_operation_type_id UUID,
    p_zone_id UUID,
    p_quantity INT,
    p_performed_at TIMESTAMPTZ DEFAULT NOW(),
    p_comment TEXT DEFAULT ''
)
LANGUAGE plpgsql
AS $$
BEGIN
    INSERT INTO warehouse_operations (worker_id, shift_id, operation_type_id, zone_id, quantity, performed_at, comment)
    VALUES (p_worker_id, p_shift_id, p_operation_type_id, p_zone_id, p_quantity, p_performed_at, p_comment);
END;
$$;

CREATE OR REPLACE PROCEDURE deactivate_worker(p_worker_id UUID)
LANGUAGE plpgsql
AS $$
BEGIN
    UPDATE workers
    SET is_active = FALSE
    WHERE id = p_worker_id;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP PROCEDURE IF EXISTS deactivate_worker(UUID);
DROP PROCEDURE IF EXISTS register_warehouse_operation(UUID, UUID, UUID, UUID, INT, TIMESTAMPTZ, TEXT);
DROP PROCEDURE IF EXISTS assign_worker_to_shift(UUID, UUID, DATE, TIME, TIME, VARCHAR);

DROP FUNCTION IF EXISTS get_zone_total_quantity(UUID);
DROP FUNCTION IF EXISTS get_worker_total_operations(UUID);
DROP FUNCTION IF EXISTS calculate_worker_salary(UUID);

DROP VIEW IF EXISTS zone_productivity_view;
DROP VIEW IF EXISTS shift_workload_view;
DROP VIEW IF EXISTS worker_operations_summary;

DROP FUNCTION IF EXISTS check_operation_matches_shift();
DROP FUNCTION IF EXISTS prevent_worker_delete_with_refs();
DROP FUNCTION IF EXISTS check_shift_time();
DROP FUNCTION IF EXISTS set_updated_at();

DROP TABLE IF EXISTS warehouse_operations;
DROP TABLE IF EXISTS operation_types;
DROP TABLE IF EXISTS shifts;
DROP TABLE IF EXISTS warehouse_zones;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS workers;
DROP TABLE IF EXISTS positions;
-- +goose StatementEnd
