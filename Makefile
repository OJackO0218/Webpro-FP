ifneq (,$(wildcard ./.env))
	include .env
	export
endif

DB_HOST ?= 127.0.0.1
DB_PORT ?= 3306
DB_USER ?= coderush
DB_PASSWORD ?= change_me_db_password
DB_NAME ?= coderush

MYSQL_CMD = docker compose exec -T mysql mysql -u$(DB_USER) -p$(DB_PASSWORD) $(DB_NAME)

.PHONY: run build test vet fmt db-up db-down migrate-up migrate-down seed

run:
	go run ./cmd/server

build:
	go build -o bin/coderush-server ./cmd/server

test:
	go test -v ./...

vet:
	go vet ./...

fmt:
	gofmt -s -w .

db-up:
	docker compose up -d

db-down:
	docker compose down

migrate-up:
	$(MYSQL_CMD) < migrations/000001_init.up.sql

migrate-down:
	$(MYSQL_CMD) < migrations/000001_init.down.sql

seed:
	$(MYSQL_CMD) < migrations/seed.sql
