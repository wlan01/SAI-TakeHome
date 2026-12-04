.PHONY: up down logs test check

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f

test:
	docker run --rm -v "$$PWD":/app -w /app golang:1.22-alpine go test -v ./...

check:
	@curl -sf http://localhost:8080/health && echo ""
	@curl -sf "http://localhost:8080/greet?name=reviewer" && echo ""
