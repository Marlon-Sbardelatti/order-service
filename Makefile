-include .env
export DATABASE_URL

.PHONY: run migrate-up migrate-down migrate-version

run:
	go run cmd/api/main.go

migrate-up:
	migrate -path db/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path db/migrations -database "$(DATABASE_URL)" down 1

migrate-version:
	migrate -path db/migrations -database "$(DATABASE_URL)" version
