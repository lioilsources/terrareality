# TerraReality developer entry points. Run `make help`.
# Docker runs on JODA, not on the Mac (scripts/joda.sh): `make up` starts the dependencies there
# (project terra-dev) and the code runs here against them (DEPS_HOST in .env);
# `make deploy PROFILE=qa|prod` runs a full stack there from infra/nas.
SHELL := /bin/bash
JODA_SH := scripts/joda.sh
PROFILE ?= qa
API := services/api
VISION := services/vision
-include .env
export

.PHONY: help setup up down dev migrate seed gen gen-go gen-clients gen-check gen-check-go test test-go test-web test-site test-mobile test-vision lint e2e build images clean-db deploy deploy-ps deploy-logs

help: ## List targets
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

setup: ## Install all dependencies (npm, Go, Python venv, Flutter)
	@[ -f .env ] || cp .env.example .env
	npm install
	cd $(API) && go mod download
	cd $(VISION) && python3 -m venv .venv && .venv/bin/pip install -q -e '.[dev]'
	cd apps/mobile && flutter pub get && flutter gen-l10n
	cd apps/web && npm run i18n

up: ## Start the dependencies on JODA (terra-dev: db, temporal, centrifugo, s3, imgproxy, mailpit)
	$(JODA_SH) dev up -d --build --wait db centrifugo mailpit
	$(JODA_SH) dev up -d temporal s3 imgproxy

down: ## Stop the dependencies on JODA
	$(JODA_SH) dev down

dev: ## Start everything (deps, api, worker, vision, web, site)
	./scripts/dev.sh

migrate: ## Apply DB migrations (goose + River)
	cd $(API) && go run ./cmd/migrate up

seed: ## Create dev accounts staff@terra.local and owner@terra.local (password terra-dev-password)
	cd $(API) && go run ./cmd/terractl seed-dev

# Generated files checked by gen-check (never edit them by hand, CLAUDE.md).
GEN_GO_PATHS := $(API)/internal/api/gen $(API)/internal/db $(API)/internal/catalog/catalog.json $(API)/internal/leasing/templates
GEN_CLIENT_PATHS := packages/contracts/ts packages/contracts/dart

gen: gen-go gen-clients ## Regenerate code from contracts (Go server, sqlc, TS + Dart clients, l10n, attribute catalog)

gen-go: ## Go side only: attribute catalog, lease templates, oapi-codegen server, sqlc
	cp packages/attributes/catalog.json $(API)/internal/catalog/catalog.json
	rm -rf $(API)/internal/leasing/templates && mkdir -p $(API)/internal/leasing/templates/cz
	cp packages/attributes/templates/cz/*.typ $(API)/internal/leasing/templates/cz/
	cd $(API) && go tool oapi-codegen -config oapi-codegen.yaml ../../packages/contracts/openapi.yaml
	cd $(API) && sqlc generate

gen-clients: ## TS + Dart clients and Flutter l10n
	npm run gen
	cd apps/mobile && flutter gen-l10n

# Fails on modified *and* on new untracked generated files (git diff alone misses the latter).
define check_clean
	@git diff --exit-code -- $(1) && test -z "$$(git status --porcelain --untracked-files=all -- $(1))" \
		|| { git status --short -- $(1); echo "generated code is out of date: run make gen and commit"; exit 1; }
endef

gen-check: gen ## Fail if generated code is out of date
	$(call check_clean,$(GEN_GO_PATHS) $(GEN_CLIENT_PATHS))

gen-check-go: gen-go ## gen-check for the Go side only (CI go job, no Node/Flutter needed)
	$(call check_clean,$(GEN_GO_PATHS))

test: test-go test-web test-site test-mobile test-vision ## Run all unit/integration tests

test-go:
	cd $(API) && go test -race ./...

test-web:
	npm run check -w @terra/contracts
	npm run check -w web
	npm run test -w web

test-site:
	npm run check -w site

test-mobile:
	cd apps/mobile && flutter analyze && flutter test

test-vision:
	cd $(VISION) && .venv/bin/pytest -q

lint: ## Linters (go vet, staticcheck, prettier+eslint, ruff, flutter analyze)
	cd $(API) && go vet ./... && go tool staticcheck ./...
	npm run lint -w web
	cd $(VISION) && .venv/bin/ruff check . && .venv/bin/ruff format --check .
	cd apps/mobile && flutter analyze

e2e: ## Playwright E2E against a running api + worker (make dev in another terminal)
	cd $(API) && go run ./cmd/terractl seed-dev >/dev/null && go run ./cmd/terractl seed-search 500 >/dev/null
	cd apps/web && npx playwright test
	./scripts/check-site.sh

build: ## Build Go binaries and web/site bundles
	cd $(API) && go build -o bin/ ./cmd/...
	npm run build

images: ## Build production container images on JODA
	$(JODA_SH) images

clean-db: ## Drop and recreate the dev database volume on JODA (DESTROYS dev data)
	$(JODA_SH) dev down -v

deploy: ## Full stack on JODA from infra/nas: make deploy PROFILE=qa|prod (.env.<profile> lives on JODA)
	$(JODA_SH) deploy $(PROFILE)

deploy-ps: ## Containers of the $(PROFILE) stack on JODA
	$(JODA_SH) compose $(PROFILE) ps

deploy-check: ## Read-only check of the $(PROFILE) stack on JODA (containers, schema, backups, public hosts)
	$(JODA_SH) check $(PROFILE)

deploy-logs: ## Follow the api and worker logs of the $(PROFILE) stack on JODA
	$(JODA_SH) compose $(PROFILE) logs -f --tail=100 api worker

.PHONY: restore-test
restore-test: ## Backup + point-in-time restore drill with pgBackRest in throwaway containers on JODA (~2-5 min)
	$(JODA_SH) restore-test

.PHONY: smoke
smoke: ## Read-only production smoke E2E: make smoke BASE_URL=https://app.. API_URL=https://api.. SITE_URL=https://..
	@# Targets must be given explicitly (not the dev defaults from .env): never smoke the wrong stack.
	$(foreach v,BASE_URL API_URL SITE_URL,$(if $(filter command line environment,$(origin $(v))),,\
		$(error smoke: pass $(v)=... explicitly, e.g. make smoke BASE_URL=<web> API_URL=<api> SITE_URL=<site>)))
	cd apps/web && BASE_URL="$(BASE_URL)" API_URL="$(API_URL)" SITE_URL="$(SITE_URL)" \
		npx playwright test -c playwright.smoke.config.ts
