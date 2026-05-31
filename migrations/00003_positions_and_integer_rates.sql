-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS positions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO positions (name, description)
SELECT DISTINCT position, ''
FROM workers
WHERE position IS NOT NULL AND trim(position) <> ''
ON CONFLICT (name) DO NOTHING;

INSERT INTO positions (name, description) VALUES
('Кладовщик', 'Приемка, хранение и учет товаров'),
('Комплектовщик', 'Сборка заказов и подготовка к отгрузке'),
('Оператор погрузчика', 'Перемещение грузов и паллет'),
('Старший смены', 'Координация сотрудников на смене')
ON CONFLICT (name) DO NOTHING;

ALTER TABLE workers
    ALTER COLUMN hourly_rate TYPE INT USING ROUND(hourly_rate)::INT,
    ADD CONSTRAINT workers_hourly_rate_int_check CHECK (hourly_rate >= 0);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'workers_position_fk'
    ) THEN
        ALTER TABLE workers
            ADD CONSTRAINT workers_position_fk
            FOREIGN KEY (position) REFERENCES positions(name)
            ON UPDATE CASCADE;
    END IF;
END;
$$;

DROP TRIGGER IF EXISTS trg_positions_updated_at ON positions;
CREATE TRIGGER trg_positions_updated_at
BEFORE UPDATE ON positions
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE workers DROP CONSTRAINT IF EXISTS workers_position_fk;
ALTER TABLE workers DROP CONSTRAINT IF EXISTS workers_hourly_rate_int_check;
ALTER TABLE workers ALTER COLUMN hourly_rate TYPE NUMERIC(10, 2) USING hourly_rate::NUMERIC(10, 2);
DROP TRIGGER IF EXISTS trg_positions_updated_at ON positions;
DROP TABLE IF EXISTS positions;
-- +goose StatementEnd
