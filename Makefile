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
	$(GO) sh -c "apt-get -qq update >/dev/null && apt-get -qq install -y poppler-utils >/dev/null; go test -p 1 ./... $(ARGS)"

sqlc:
	docker run --rm -v $(PWD)/api:/src -w /src sqlc/sqlc:1.27.0 generate

test-web:
	cd web && npx vitest run

e2e:
	cd web && npx playwright test
