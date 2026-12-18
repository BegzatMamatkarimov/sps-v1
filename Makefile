.DEFAULT_GOAL := help
STAGE ?=
RUN := .run
TARGETS := up down deploy e2e seed ml-train build-web stack-up stack-down smoke shots check setup dev-web gen db-up migrate dev-api test lint

.PHONY: help $(TARGETS)

BACKEND_ENV = DATABASE_URL=$${DATABASE_URL:-postgres://sps:sps@localhost:5432/sps?sslmode=disable} JWT_SECRET=$${JWT_SECRET:-dev-secret-not-for-production}

help:
	@echo "Targets:"
	@for t in $(TARGETS); do echo "  make $$t"; done

SQLC_VERSION := v1.31.1

gen:
	cd backend && go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION) generate

check: lint test

setup:
	cd backend && go mod download
	cd frontend && npm ci

dev-web:
	cd frontend && npm run dev

up:
	@test -f .env || { cp .env.example .env; echo "created .env from .env.example"; }
	docker compose up -d --build --wait
	scripts/seed-once.sh
	@echo "SPS is running: http://localhost:3000 (demo accounts: see README.md)"

down:
	docker compose down

PROD := docker compose -f docker-compose.yml -f docker-compose.prod.yml

# Public deployment (docs/deploy.md): builds, starts behind Caddy with HTTPS, adds the missing reference data.
deploy:
	@test -f .env || { echo ".env is missing: see docs/deploy.md"; exit 1; }
	$(PROD) up -d --build --wait
	$(PROD) exec -T api api seed --reference
	@echo "deployed: see SPS_DOMAIN in .env"

e2e: stack-up
	@scripts/e2e.sh; status=$$?; $(MAKE) --no-print-directory stack-down; exit $$status

db-up:
	docker compose up -d --wait db

migrate:
	cd backend && $(BACKEND_ENV) go run ./cmd/api migrate

dev-api:
	cd backend && $(BACKEND_ENV) go run ./cmd/api serve

test:
	cd backend && TEST_DATABASE_URL=$${TEST_DATABASE_URL:-postgres://sps:sps@localhost:5432/sps_test?sslmode=disable} go test ./...
	cd frontend && npm test

lint:
	cd backend && go vet ./...
	cd frontend && npm run lint && npm run typecheck

seed: migrate
	cd backend && $(BACKEND_ENV) go run ./cmd/api seed

ml-train:
	cd backend && $(BACKEND_ENV) go run ./cmd/api ml-train $(if $(DEMO),--demo,)

build-web:
	cd frontend && npm run build

stack-up: stack-down build-web
	@mkdir -p $(RUN)
	cd backend && go build -o ../$(RUN)/api ./cmd/api
	$(BACKEND_ENV) $(RUN)/api migrate
	$(BACKEND_ENV) $(RUN)/api seed
	@$(BACKEND_ENV) setsid nohup $(RUN)/api serve > $(RUN)/api.log 2>&1 & echo $$! > $(RUN)/api.pid
	@cd frontend && setsid nohup npx vite preview --port 4173 --strictPort > ../$(RUN)/web.log 2>&1 & echo $$! > $(RUN)/web.pid
	@for i in $$(seq 1 30); do \
	  if curl -fs http://localhost:8080/api/v1/health >/dev/null 2>&1 && curl -fs http://localhost:4173/api/v1/health >/dev/null 2>&1; then echo "stack is up (API :8080, SPA :4173)"; exit 0; fi; \
	  sleep 1; \
	done; echo "stack did not become healthy in 30 s, see $(RUN)/*.log"; exit 1

# Stops the processes recorded in .run/*.pid (a PID file is emptied, not deleted).
stack-down:
	@for n in api web; do \
	  if [ -s $(RUN)/$$n.pid ]; then kill -- -$$(cat $(RUN)/$$n.pid) 2>/dev/null || kill $$(cat $(RUN)/$$n.pid) 2>/dev/null || true; : > $(RUN)/$$n.pid; fi; \
	done; echo "stack is down"

smoke:
	scripts/smoke.sh

shots:
	scripts/shots.sh $(STAGE)
