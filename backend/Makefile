include .env
export

.PHONY: run migrate-up migrate-down migrate-version

run:
	go run ./cmd/api

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL_DIRECT)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL_DIRECT)" down 1

migrate-version:
	migrate -path migrations -database "$(DATABASE_URL_DIRECT)" version