.PHONY: dev db reset build run build-prod

help:
	@echo "dev            Starts a development environment; running a docker database, frontend, and backend"
	@echo "db             Builds and seeds the docker database for development"	
	@echo "reset          Composes down and removes the docker database"
	@echo "run            Builds and runs the application in a production-like single binary"
	@echo "build          Builds the single binary locally"
	@echo "build-prod     Builds the project for production servers"

# Development commands

dev: db
	@set -a; [ -f .env.dev ] && . ./.env.dev; set +a; \
	@trap 'echo; echo "Stopping app servers..."; kill $$(jobs -p) 2>/dev/null; wait' INT TERM; \
	(cd ./cmd/server && go run -tags dev .) & \
	(cd ./frontend && npm run dev) & \
	wait

backend:
	@set -a; [ -f .env.dev ] && . ./.env.dev; set +a; \
	cd ./cmd/server && go run -tags dev .

db:
	docker compose --env-file .env.dev up -d --wait

reset:
	docker compose --env-file .env.dev down -v

# Test production building commands

run: build
	./bin/terrariadle-test

build:
	@set -a; [ -f .env.dev ] && . ./.env.production; set +a; \
	cd frontend && npm run build
	rm -rf internal/web/build
	cp -r frontend/build internal/web/build
	go build -ldflags "-X main.version=$$(git describe --tags --always --dirty)" -o bin/terrariadle-test .

# Deployment commands

build-prod:
	cd frontend && npm run build
	rm -rf internal/web/build
	cp -r frontend/build internal/web/build
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
		-trimpath \
		-ldflags "-s -w -X main.version=$$(git describe --tags --abbrev=0)" \
		-o bin/terrariadle .
