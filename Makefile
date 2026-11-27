SHELL := /bin/bash
COMPOSE ?= docker compose
PROD_COMPOSE ?= docker compose -f docker-compose.prod.yml

# Миграции: DATABASE_URL берётся из .env (если есть), иначе — dev-по умолчанию (host-порт 5433).
-include .env
DATABASE_URL ?= postgres://gabbro:gabbro@localhost:5433/gabbro?sslmode=disable
MIGRATIONS_DIR ?= $(CURDIR)/migrations
export DATABASE_URL MIGRATIONS_DIR

.PHONY: help up down logs up-prod down-prod logs-prod build-backend build-frontend fmt-check backend-check frontend-check docs-check plan-check security-check security-tools security-audit image-scan dast sqlmap hooks e2e ci migrate-up migrate-down migrate-down-all migrate-version seed verify

e2e: ## E2E главный сценарий §39 (Playwright в WSL; поднимает dev-стек сам)
	bash e2e/scripts/run-e2e.sh

ci: ## Единый CI-прогон: make verify → make e2e, с таймингами (TASK-294, D-056; вне verify)
	bash scripts/ci/ci.sh

help: ## Список целей
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

up: ## Поднять dev-стек (postgres + backend + frontend)
	$(COMPOSE) up -d --build

down: ## Остановить dev-стек
	$(COMPOSE) down

logs: ## Логи dev-стека
	$(COMPOSE) logs -f --tail=100

up-prod: ## Поднять prod-стек (postgres + backend со статикой)
	$(PROD_COMPOSE) up -d --build

down-prod: ## Остановить prod-стек
	$(PROD_COMPOSE) down

logs-prod: ## Логи prod-стека
	$(PROD_COMPOSE) logs -f --tail=100

build-backend: ## Сборка backend
	cd backend && go build ./...

build-frontend: ## Сборка frontend (npm ci + build)
	cd frontend && npm ci && npm run build

verify: docs-check plan-check security-check fmt-check backend-check frontend-check ## Полный прогон проверок (§2.4)
	$(COMPOSE) config -q
	@echo "VERIFY: PASS"
	@git rev-parse HEAD > "$$(git rev-parse --git-dir)/gabbro-verify-ok"
	@echo "verify-stamp: $$(git rev-parse --short HEAD) (deploy.sh требует этот штамп)"

docs-check: ## Консистентность TASKS/DEVELOPMENT_PLAN/CHANGELOG (автопроверка закрытия этапа, D-011)
	bash scripts/docs-check.sh

plan-check: ## Консистентность планирования: брифы/статусы/решения/этапы (D-026)
	bash scripts/plan-check.sh

hooks: ## Включить git-хуки (обязательно один раз после клона; D-027)
	bash scripts/install-hooks.sh

security-check: ## Повторяемая проверка обязательного списка §27 (scripts/security-check.sh)
	bash scripts/security-check.sh

security-tools: ## Установить инструменты security-аудита (govulncheck, gitleaks, trivy, nmap, nikto; идемпотентно, D-056)
	bash scripts/security/install-tools.sh

security-audit: ## SCA зависимостей (govulncheck/npm audit) и скан секретов (gitleaks, дерево+история) — вне verify (D-056)
	bash scripts/security/security-audit.sh

image-scan: ## Скан образов контейнеров (postgres/nginx/backend) через trivy; non-zero при CRITICAL/HIGH — вне verify (D-056)
	bash scripts/security/image-scan.sh

dast: ## DAST: OWASP ZAP baseline + nmap + nikto, read-only (цель — DAST_TARGET, дефолт прод) — вне verify (D-056)
	bash scripts/security/dast.sh

sqlmap: ## SQL-инъекции: read-only sqlmap (--risk=1 --level=1) по публичным GET и форме логина — вне verify (D-056)
	bash scripts/security/sqlmap.sh

fmt-check: ## Проверка форматирования Go (gofmt)
	@out=$$(gofmt -l backend/cmd backend/internal); \
	if [ -n "$$out" ]; then echo "gofmt: не отформатировано:"; echo "$$out"; exit 1; \
	else echo "gofmt: OK"; fi

backend-check: ## go vet + go test
	cd backend && go vet ./... && go test ./...

frontend-check: ## lint + typecheck + test + build (npm ci — только при смене package.json/package-lock.json; D-028)
	@cd frontend && \
	if [ -d node_modules ] && [ -f node_modules/.gabbro-npm-stamp ] && \
	   [ "$$(cat node_modules/.gabbro-npm-stamp)" = "$$(cat package.json package-lock.json | sha256sum | cut -d' ' -f1)" ]; then \
		echo "frontend-check: npm ci пропущен (манифесты не менялись)"; \
	else \
		echo "frontend-check: npm ci (нет node_modules или изменились манифесты)"; \
		npm ci && cat package.json package-lock.json | sha256sum | cut -d' ' -f1 > node_modules/.gabbro-npm-stamp; \
	fi && \
	npm run lint && npm run typecheck && npm test -- --run && npm run build

seed: ## Наполнить БД (идемпотентно; пароль админа — ADMIN_INITIAL_PASSWORD из .env/env)
	cd backend && go run ./cmd/seed

migrate-up: ## Применить все миграции
	cd backend && MIGRATIONS_DIR=$(MIGRATIONS_DIR) go run ./cmd/migrate up

migrate-down: ## Откатить последнюю миграцию
	cd backend && MIGRATIONS_DIR=$(MIGRATIONS_DIR) go run ./cmd/migrate down

migrate-down-all: ## Откатить все миграции
	cd backend && MIGRATIONS_DIR=$(MIGRATIONS_DIR) go run ./cmd/migrate down-all

migrate-version: ## Текущая версия миграций
	cd backend && MIGRATIONS_DIR=$(MIGRATIONS_DIR) go run ./cmd/migrate version
