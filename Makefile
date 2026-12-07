.PHONY: up down run

# The containers and the service read their configuration from .env.
.env:
	@echo "Missing .env. Create it with: cp .env.example .env" >&2
	@exit 1

## up: start Postgres and the local S3, and wait until both are healthy (the bucket included)
up: .env
	docker compose up -d --wait

## down: stop the containers and keep their data (docker compose down -v also removes it)
down:
	docker compose down

## run: start the service with the variables from .env
run: .env
	set -a && . ./.env && set +a && go run .
