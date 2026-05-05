.PHONY: dev-up dev-down dev-logs

dev-up:
	DOCKER_BUILDKIT=1 docker compose up --build app-dev postgres

dev-down:
	docker compose down

dev-logs:
	docker compose logs -f app-dev