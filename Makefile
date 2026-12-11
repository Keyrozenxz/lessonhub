.PHONY: run build db-up db-down migrate-up migrate-down migrate-status migrate-create

run:
	go run ./cmd/api

build:
	go build -o bin/api.exe ./cmd/api

db-up:
	docker compose up -d

db-down:
	docker compose stop

migrate-up:
	goose up

migrate-down:
	goose down

migrate-status:
	goose status

migrate-create:
	$(if $(name),,$(error name is required: make migrate-create name=create_something))
	goose -s create $(name) sql


