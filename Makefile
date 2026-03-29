.PHONY: dev test seed lint dev-no-bot

dev:
	docker compose up --build

dev-no-bot:
	docker compose up --build postgres redis api web

test:
	cd api && go test ./... -v
	cd bot && go test ./... -v
	cd web && npm test -- --watchAll=false --passWithNoTests

seed:
	docker compose run --rm api ./api seed

lint:
	cd api && go vet ./...
	cd bot && go vet ./...
