.PHONY: up down restart logs ps migrate-up migrate-down migrate-status migrate-version swagger run

up:
	docker compose up -d --build db api

down:
	docker compose down

restart: down up

logs:
	docker compose logs -f

ps:
	docker compose ps

migrate-up:
	docker compose run --rm migrate up

migrate-down:
	docker compose run --rm migrate down

migrate-status:
	docker compose run --rm migrate status

migrate-version:
	docker compose run --rm migrate version

swagger-ui:
	docker compose up -d swagger-ui

run:
	go run ./cmd/api
