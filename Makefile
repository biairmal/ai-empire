# AI Empire. `make help` lists targets. Each folder keeps its own Makefile or
# package scripts; these forward to them.

COMPOSE := docker compose -f deploy/compose.yaml

.DEFAULT_GOAL := help
.PHONY: help up down logs check check-server check-web

help: ## Show targets
	@grep -E "^[a-z-]+:.*## " Makefile | sed -e "s/:.*## /\t/"

up: ## Start the whole stack (writes deploy/.env once); then open https://localhost
	bash deploy/init-env.sh
	$(COMPOSE) up -d --build --wait
	@echo "up: sign in at https://localhost with OWNER_EMAIL and OWNER_PASSWORD from deploy/.env"

down: ## Stop the stack (data stays in its volumes)
	$(COMPOSE) down

logs: ## Follow the stack's logs
	$(COMPOSE) logs -f

check: check-server check-web ## Both folders' checks (the CI gate)

check-server: ## server: make check (format, lint, unit and architecture tests, coverage, vulncheck)
	$(MAKE) -C server check

check-web: ## web: bun run check (lint, typecheck, format, API types, i18n, tests)
	cd web && bun run check
