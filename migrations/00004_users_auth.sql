-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS users (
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

CREATE INDEX IF NOT EXISTS idx_users_worker_id ON users(worker_id);

DROP TRIGGER IF EXISTS trg_users_updated_at ON users;
CREATE TRIGGER trg_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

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

DROP TRIGGER IF EXISTS trg_operations_match_shift ON warehouse_operations;
CREATE TRIGGER trg_operations_match_shift
BEFORE INSERT OR UPDATE ON warehouse_operations
FOR EACH ROW EXECUTE FUNCTION check_operation_matches_shift();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS trg_operations_match_shift ON warehouse_operations;
DROP FUNCTION IF EXISTS check_operation_matches_shift();
DROP TRIGGER IF EXISTS trg_users_updated_at ON users;
DROP TABLE IF EXISTS users;
-- +goose StatementEnd
