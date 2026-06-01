# Warehouse Worker

Веб-приложение для учета сотрудников склада, смен, зон, должностей и выполненных операций. Проект включает Go API, PostgreSQL, React-фронтенд, JWT-авторизацию и ролевую модель доступа для администратора и сотрудника.

## Что Есть

- JWT-вход через отдельную страницу авторизации.
- Роли `admin` и `employee`.
- Автосоздание первого администратора при старте приложения.
- Управление аккаунтами сотрудников администратором.
- CRUD для сотрудников, должностей, зон склада, смен, типов операций и операций.
- Выпадающие списки вместо ручного ввода связанных сущностей.
- Проверка, что операция относится к выбранной смене, сотруднику и зоне.
- Статистика по сотруднику, зоне и смене с проверкой прав доступа.
- PostgreSQL-миграции, seed-данные, функции, процедуры, представления и триггеры.
- React-интерфейс в фиолетово-зеленой палитре.
- Docker Compose для запуска API, БД и фронтенда.

## Технологии

```text
Backend    Go, Gin, pgx, goose, zerolog
Database   PostgreSQL
Frontend   React, Vite, lucide-react
Auth       JWT HS256, bcrypt password hashing
Runtime    Docker Compose
```

## Быстрый Старт

```bash
cp .env.example .env
make start
```

После запуска:

- frontend: `http://localhost:8000`
- API: `http://localhost:7920`
- healthcheck: `http://localhost:7920/_info`

Первый администратор создается автоматически:

```text
login:    admin
password: admin123
```

Для учебного запуска этого достаточно. Для нормального использования поменяйте `JWT_SECRET` и `INITIAL_ADMIN_PASSWORD` в `.env`.

Данные PostgreSQL хранятся в Docker volume `postgres_data`, поэтому обычный перезапуск контейнеров их не стирает:

```bash
make down
make start
```

Полная очистка базы выполняется только отдельной командой:

```bash
make reset
```

## Конфигурация

Основные переменные лежат в `.env.example`:

```env
PORT=7920
ENVIRONMENT=development

POSTGRES_HOST=postgres
POSTGRES_PORT=5432
POSTGRES_USER=warehouse_user
POSTGRES_PASSWORD=warehouse_password
POSTGRES_DB=warehouse_workers

JWT_SECRET=dev-secret-change-me
JWT_TTL=24h
INITIAL_ADMIN_USERNAME=admin
INITIAL_ADMIN_PASSWORD=admin123
```

При запуске через Docker Compose приложение использует `POSTGRES_HOST=postgres`. При локальном запуске Go-приложения без backend-контейнера используйте `POSTGRES_HOST=localhost`.

## Роли И Права

`admin`:

- создает и редактирует аккаунты пользователей;
- управляет сотрудниками, должностями, зонами, сменами, типами операций и операциями;
- видит все данные и всю статистику;
- привязывает аккаунт сотрудника к карточке сотрудника через `worker_id`.

`employee`:

- входит по логину и паролю, выданным администратором;
- видит только свою карточку сотрудника;
- видит только свои смены;
- видит, создает и редактирует только свои операции;
- не может создавать пользователей;
- не может менять справочники, зоны, должности, типы операций и чужие данные.

Дополнительно на уровне базы есть триггер: операция должна совпадать с выбранной сменой по `worker_id` и `zone_id`.

## Архитектура

```text
warehouse-worker-api
├── cmd
│   └── warehouse-worker-api
│       └── main.go                      # Точка входа backend-приложения
│
├── internal
│   ├── app
│   │   └── app.go                       # Сборка зависимостей, БД, миграции, initial admin
│   │
│   ├── config
│   │   └── config.go                    # Чтение .env и настройка приложения
│   │
│   ├── domain
│   │   ├── entity                       # Чистые доменные модели без json-тегов
│   │   └── errors                       # Доменные ошибки
│   │
│   ├── http-server
│   │   ├── router                       # HTTP-маршруты
│   │   ├── middleware                   # CORS, request id, logger, JWT-cookie auth, роли
│   │   └── handler
│   │       ├── auth                     # Авторизация: login / logout / me
│   │       ├── user                     # Аккаунты пользователей
│   │       ├── worker                   # Сотрудники склада
│   │       ├── position                 # Должности
│   │       ├── warehousezone            # Зоны склада
│   │       ├── shift                    # Смены
│   │       ├── operationtype            # Типы операций
│   │       ├── warehouseoperation       # Выполненные складские операции
│   │       ├── statistics               # Статистика и сводки
│   │       ├── */contract.go            # Интерфейсы usecase для handlers
│   │       └── */dto/dto.go             # Request / response DTO
│   │
│   ├── usecase
│   │   ├── worker | shift | ...         # Бизнес-логика, проверки, логирование
│   │   └── */contract.go                # Интерфейсы repository для usecase
│   │
│   └── repository
│       ├── worker | shift | .../postgres # PostgreSQL-репозитории
│       └── postgresutil                 # Общая обработка PostgreSQL-ошибок
│
├── migrations
│   ├── 00001_init_schema.sql            # Таблицы, связи, views, functions, procedures, triggers
│   ├── 00002_seed.sql                   # Тестовые данные
│   ├── 00003_positions.sql              # Справочник должностей
│   └── 00004_users_auth.sql             # Пользователи, роли, ограничения операций
│
├── pkg
│   ├── jwt                              # Генерация и проверка JWT
│   └── logger                           # Настройка zerolog
│
├── web
│   ├── src                              # React-интерфейс
│   └── Dockerfile                       # Сборка frontend
│
├── docker-compose.yml                   # PostgreSQL, backend, frontend
└── Makefile                             # Команды запуска и разработки
```

Интерфейсы находятся рядом с потребителем зависимости:

- `handler/*/contract.go` описывает нужный handler-у usecase;
- `usecase/*/contract.go` описывает нужный usecase-у repository;
- `app.go` связывает реализации через dependency injection.

## Фронтенд

Интерфейс находится в `web`.

Возможности:

- отдельная страница входа;
- хранение JWT в `HttpOnly` cookie;
- скрытие админских разделов для сотрудника;
- справочники и связанные сущности выбираются через выпадающие списки;
- зона операции подтягивается из выбранной смены;
- статистика отображается таблицей, а не сырым JSON.

Локальный запуск фронтенда:

```bash
cd web
npm install
npm run dev
```

По умолчанию Vite слушает `http://localhost:8000`.

## Локальный Запуск API Без Backend-Контейнера

Поднимите PostgreSQL:

```bash
docker compose up -d postgres
```

Запустите API локально:

```bash
POSTGRES_HOST=localhost go run ./cmd/warehouse-worker-api
```

Миграции применяются автоматически при старте приложения.

## Auth API

Логин:

```bash
curl -X POST http://localhost:7920/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "admin123"
  }'
```

Ответ устанавливает `HttpOnly` cookie `access_token` и возвращает данные пользователя:

```json
{
  "user": {
    "username": "admin",
    "role": "admin"
  }
}
```

В браузере cookie отправляется автоматически. В `curl` можно сохранить и передать cookie так:

```bash
curl -c cookies.txt -X POST http://localhost:7920/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}'

curl -b cookies.txt http://localhost:7920/api/workers
```

Без cookie защищенные `/api/*` endpoints вернут `401 Unauthorized`.

## Основные Endpoints

Публичные:

```text
GET  /_info
POST /api/auth/login
```

Текущий пользователь:

```text
GET /api/me
```

Аккаунты, только `admin`:

```text
GET    /api/users
GET    /api/users/{id}
POST   /api/users
PATCH  /api/users/{id}
DELETE /api/users/{id}
```

Сотрудники:

```text
GET    /api/workers
GET    /api/workers/{id}
POST   /api/workers                 admin
PATCH  /api/workers/{id}            admin
DELETE /api/workers/{id}            admin
GET    /api/workers/{id}/statistics admin или свой сотрудник
```

Должности:

```text
GET    /api/positions
GET    /api/positions/{id}
POST   /api/positions               admin
PATCH  /api/positions/{id}          admin
DELETE /api/positions/{id}          admin
```

Зоны склада:

```text
GET    /api/warehouse-zones
GET    /api/warehouse-zones/{id}
POST   /api/warehouse-zones         admin
PATCH  /api/warehouse-zones/{id}    admin
DELETE /api/warehouse-zones/{id}    admin
GET    /api/warehouse-zones/{id}/statistics admin
```

Смены:

```text
GET    /api/shifts
GET    /api/shifts/{id}
POST   /api/shifts                  admin
PATCH  /api/shifts/{id}
DELETE /api/shifts/{id}             admin
GET    /api/shifts/{id}/summary
```

Типы операций:

```text
GET    /api/operation-types
GET    /api/operation-types/{id}
POST   /api/operation-types         admin
PATCH  /api/operation-types/{id}    admin
DELETE /api/operation-types/{id}    admin
```

Операции:

```text
GET    /api/warehouse-operations
GET    /api/warehouse-operations/{id}
POST   /api/warehouse-operations
PATCH  /api/warehouse-operations/{id}
DELETE /api/warehouse-operations/{id} admin
```

## Примеры Curl

Войти под администратором и сохранить cookie:

```bash
curl -c cookies.txt -X POST http://localhost:7920/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}'
```

Создать должность:

```bash
curl -X POST http://localhost:7920/api/positions \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Оператор конвейера",
    "description": "Работа на линии сортировки"
  }'
```

Создать сотрудника:

```bash
curl -X POST http://localhost:7920/api/workers \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{
    "full_name": "Кузнецов Павел Андреевич",
    "position": "Кладовщик",
    "qualification_level": 3,
    "phone": "+79990000010",
    "hourly_rate": 390,
    "is_active": true
  }'
```

Создать аккаунт сотруднику:

```bash
curl -X POST http://localhost:7920/api/users \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{
    "username": "worker1",
    "password": "worker123",
    "role": "employee",
    "worker_id": "11111111-1111-1111-1111-111111111111",
    "is_active": true
  }'
```

Создать смену:

```bash
curl -X POST http://localhost:7920/api/shifts \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{
    "worker_id": "11111111-1111-1111-1111-111111111111",
    "zone_id": "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
    "shift_date": "2026-06-01",
    "start_time": "08:00:00",
    "end_time": "16:00:00",
    "status": "planned"
  }'
```

Создать операцию:

```bash
curl -X POST http://localhost:7920/api/warehouse-operations \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{
    "worker_id": "11111111-1111-1111-1111-111111111111",
    "shift_id": "dddddddd-1111-1111-1111-dddddddddddd",
    "operation_type_id": "aaaaaaaa-1111-1111-1111-aaaaaaaaaaaa",
    "zone_id": "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
    "quantity": 25,
    "performed_at": "2026-05-25T15:20:00Z",
    "comment": "Дополнительная приемка товара"
  }'
```

## SQL-Часть

Миграции:

- `00001_init_schema.sql`: базовые таблицы, связи, индексы, функции, процедуры, представления и триггеры.
- `00002_seed.sql`: стартовые сотрудники, зоны, типы операций, смены и операции.
- `00003_positions_and_integer_rates.sql`: справочник должностей и целочисленная ставка сотрудника.
- `00004_users_auth.sql`: пользователи, роли, связь аккаунта с сотрудником и проверка операции относительно смены.

В базе есть:

- таблицы: `workers`, `positions`, `users`, `warehouse_zones`, `shifts`, `operation_types`, `warehouse_operations`;
- представления: `worker_operations_summary`, `shift_workload_view`, `zone_productivity_view`;
- функции: `calculate_worker_salary`, `get_worker_total_operations`, `get_zone_total_quantity`;
- процедуры: `assign_worker_to_shift`, `register_warehouse_operation`, `deactivate_worker`;
- триггеры: автообновление `updated_at`, проверка времени смены, запрет удаления сотрудника со связями, проверка операции относительно смены.

## Команды

```bash
make start         # поднять PostgreSQL, API и frontend
make up            # то же самое
make down          # остановить контейнеры, данные PostgreSQL сохраняются
make reset         # остановить контейнеры и удалить volume с базой
make run           # локальный запуск Go API
make build         # собрать Go-бинарник
make test          # go test ./...
make tidy          # go mod tidy && go mod verify
make migrate-up    # применить миграции вручную
make migrate-down  # откатить одну миграцию
make web-install   # npm install в web
make web-dev       # запустить React frontend
make web-build     # собрать React frontend
```

## Проверка

```bash
env GOCACHE=/tmp/go-build-cache go test ./...
cd web && npm run build
```

Если Docker Hub временно недоступен и `docker compose up --build` не может получить metadata базовых образов, код все равно можно проверить локальным запуском API против PostgreSQL-контейнера.
