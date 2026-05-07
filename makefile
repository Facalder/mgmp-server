.PHONY: dev-up dev-down dev-logs prod-up prod-down prod-logs lint lint-fix

dev-up:
	DOCKER_BUILDKIT=1 docker compose up --build app-dev postgres

dev-down:
	docker compose down

dev-logs:
	docker compose logs -f app-dev

prod-up:
	DOCKER_BUILDKIT=1 docker compose up -d --build app-prod postgres

prod-down:
	docker compose down

prod-logs:
	docker compose logs -f app-prod

lint:
	golangci-lint run ./...

lint-fix:
	golangci-lint run ./... --fix