-- +goose Up
-- +goose StatementBegin
INSERT INTO positions (id, name, description) VALUES
('99999999-1111-1111-1111-999999999999', 'Кладовщик', 'Приемка, хранение и учет товаров'),
('99999999-2222-2222-2222-999999999999', 'Комплектовщик', 'Сборка заказов и подготовка к отгрузке'),
('99999999-3333-3333-3333-999999999999', 'Оператор погрузчика', 'Перемещение грузов и паллет'),
('99999999-4444-4444-4444-999999999999', 'Старший смены', 'Координация сотрудников на смене');

INSERT INTO workers (id, full_name, position, qualification_level, phone, hourly_rate, is_active) VALUES
('11111111-1111-1111-1111-111111111111', 'Иванов Иван Петрович', 'Кладовщик', 4, '+79990000001', 420, TRUE),
('22222222-2222-2222-2222-222222222222', 'Смирнова Анна Сергеевна', 'Комплектовщик', 5, '+79990000002', 460, TRUE),
('33333333-3333-3333-3333-333333333333', 'Петров Алексей Игоревич', 'Оператор погрузчика', 6, '+79990000003', 520, TRUE);

INSERT INTO warehouse_zones (id, name, description, zone_type, capacity) VALUES
('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 'Зона приемки A', 'Приемка товара от поставщиков', 'receiving', 1200),
('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', 'Зона хранения B', 'Основное стеллажное хранение', 'storage', 5000),
('cccccccc-cccc-cccc-cccc-cccccccccccc', 'Зона отгрузки C', 'Подготовка и отгрузка заказов', 'shipping', 900);

INSERT INTO operation_types (id, name, description, base_payment) VALUES
('aaaaaaaa-1111-1111-1111-aaaaaaaaaaaa', 'Приемка товара', 'Проверка и регистрация поступившего товара', 13),
('bbbbbbbb-2222-2222-2222-bbbbbbbbbbbb', 'Комплектация заказа', 'Сбор товара по заказу клиента', 18),
('cccccccc-3333-3333-3333-cccccccccccc', 'Отгрузка товара', 'Передача товара в транспортную службу', 15);

INSERT INTO shifts (id, worker_id, zone_id, shift_date, start_time, end_time, status) VALUES
('dddddddd-1111-1111-1111-dddddddddddd', '11111111-1111-1111-1111-111111111111', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '2026-05-25', '08:00:00', '16:00:00', 'completed'),
('dddddddd-2222-2222-2222-dddddddddddd', '22222222-2222-2222-2222-222222222222', 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', '2026-05-25', '09:00:00', '17:00:00', 'completed'),
('dddddddd-3333-3333-3333-dddddddddddd', '33333333-3333-3333-3333-333333333333', 'cccccccc-cccc-cccc-cccc-cccccccccccc', '2026-05-26', '08:00:00', '16:00:00', 'planned');

INSERT INTO warehouse_operations (id, worker_id, shift_id, operation_type_id, zone_id, quantity, performed_at, comment) VALUES
('eeeeeeee-1111-1111-1111-eeeeeeeeeeee', '11111111-1111-1111-1111-111111111111', 'dddddddd-1111-1111-1111-dddddddddddd', 'aaaaaaaa-1111-1111-1111-aaaaaaaaaaaa', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 80, '2026-05-25T10:30:00Z', 'Партия принята без расхождений'),
('eeeeeeee-2222-2222-2222-eeeeeeeeeeee', '22222222-2222-2222-2222-222222222222', 'dddddddd-2222-2222-2222-dddddddddddd', 'bbbbbbbb-2222-2222-2222-bbbbbbbbbbbb', 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', 45, '2026-05-25T12:15:00Z', 'Собраны интернет-заказы'),
('eeeeeeee-3333-3333-3333-eeeeeeeeeeee', '11111111-1111-1111-1111-111111111111', 'dddddddd-1111-1111-1111-dddddddddddd', 'aaaaaaaa-1111-1111-1111-aaaaaaaaaaaa', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 60, '2026-05-25T14:00:00Z', 'Повторная приемка паллет');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM warehouse_operations WHERE id IN (
    'eeeeeeee-1111-1111-1111-eeeeeeeeeeee',
    'eeeeeeee-2222-2222-2222-eeeeeeeeeeee',
    'eeeeeeee-3333-3333-3333-eeeeeeeeeeee'
);
DELETE FROM shifts WHERE id IN (
    'dddddddd-1111-1111-1111-dddddddddddd',
    'dddddddd-2222-2222-2222-dddddddddddd',
    'dddddddd-3333-3333-3333-dddddddddddd'
);
DELETE FROM operation_types WHERE id IN (
    'aaaaaaaa-1111-1111-1111-aaaaaaaaaaaa',
    'bbbbbbbb-2222-2222-2222-bbbbbbbbbbbb',
    'cccccccc-3333-3333-3333-cccccccccccc'
);
DELETE FROM warehouse_zones WHERE id IN (
    'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa',
    'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb',
    'cccccccc-cccc-cccc-cccc-cccccccccccc'
);
DELETE FROM workers WHERE id IN (
    '11111111-1111-1111-1111-111111111111',
    '22222222-2222-2222-2222-222222222222',
    '33333333-3333-3333-3333-333333333333'
);
DELETE FROM positions WHERE id IN (
    '99999999-1111-1111-1111-999999999999',
    '99999999-2222-2222-2222-999999999999',
    '99999999-3333-3333-3333-999999999999',
    '99999999-4444-4444-4444-999999999999'
);
-- +goose StatementEnd
