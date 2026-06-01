.PHONY: start run build up down reset migrate-up migrate-down test tidy web-install web-dev web-build

include .env.example
-include .env
export

APP=warehouse-worker-api
DB_URL=postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@localhost:${POSTGRES_PORT}/${POSTGRES_DB}?sslmode=disable

start:
	docker compose up -d --build

run:
	POSTGRES_HOST=localhost go run ./cmd/warehouse-worker-api

build:
	go build -o bin/$(APP) ./cmd/warehouse-worker-api

up:
	docker compose up -d --build

down:
	docker compose down

reset:
	docker compose down -v

migrate-up:
	goose -dir migrations postgres "$(DB_URL)" up

migrate-down:
	goose -dir migrations postgres "$(DB_URL)" down

test:
	go test ./...

tidy:
	go mod tidy
	go mod verify

web-install:
	cd web && npm install

web-dev:
	cd web && npm run dev

web-build:
	cd web && npm run build
