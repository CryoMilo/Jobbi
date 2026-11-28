GO = docker compose run --rm godev

.PHONY: up down tidy test-api test-web sqlc e2e

up:
	docker compose up -d --build

down:
	docker compose down

tidy:
	$(GO) go mod tidy

test-api:
	docker compose up -d --wait mysql-test chrome
	$(GO) go test -p 1 ./... $(ARGS)

sqlc:
	docker run --rm -v $(PWD)/api:/src -w /src sqlc/sqlc:1.27.0 generate

test-web:
	cd web && npx vitest run

e2e:
	JOBBI_AI=fake docker compose up -d --build --wait mysql chrome api web
	printf 'e2e-password-1\n' | docker compose exec -T api jobbi-admin create-user --email e2e@example.com || true
	cd web && npx playwright test
