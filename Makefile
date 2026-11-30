.PHONY: run build tidy test up down migrate-up migrate-down

-include .env
export

DB_URL ?= postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

tidy:
	go mod tidy

test:
	go test ./... -race -cover

up:
	docker compose up -d

down:
	docker compose down

# make migrate-create name=create_users_table
migrate-create:
	@test -n "$(name)" || (echo "usage: make migrate-create name=add_orders_table"; exit 1)
	migrate create -ext sql -dir migrations -seq $(name)

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down 1
