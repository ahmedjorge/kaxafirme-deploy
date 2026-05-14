.PHONY: build build-dev run run-dev watch-dev run-infra run-deploy run-service run-local run-all stop stop-infra stop-deploy stop-service stop-local stop-all publish republish help

.DEFAULT_GOAL := run

ENV_FILE ?= $(shell test -f .env.main && echo .env.main || echo .env)
COMPOSE_PROJECT_NAME ?= $(notdir $(CURDIR))
DEV_COMPOSE_FILES := -f docker-compose.yml -f docker-compose.assets.dev.yml -f docker-compose.assets.ports.yml

build:
	@./bin/promote build

build-dev:
	@./bin/promote build --dev

run-dev:
	@./bin/promote run +assets.ports --no-logs --dev
	@DOCKERFILE=dev.dockerfile docker compose -p $(COMPOSE_PROJECT_NAME) --env-file $(ENV_FILE) $(DEV_COMPOSE_FILES) watch --no-up

watch-dev:
	@$(MAKE) run-dev

run:
	@./bin/promote run

run-infra:
	@./bin/promote run infra

run-deploy:
	@./bin/promote run deploy

run-service:
	@./bin/promote run service

run-local:
	@./bin/promote run service +assets.ports

run-all:
	@./bin/promote run *

stop:
	@./bin/promote stop

stop-infra:
	@./bin/promote stop infra

stop-deploy:
	@./bin/promote stop deploy

stop-service:
	@./bin/promote stop service

stop-local:
	@./bin/promote stop service

stop-all:
	@./bin/promote stop *

publish:
	@./bin/promote publish

republish:
	@./bin/promote republish

help:
	@echo "Available targets:"
	@echo "  run-dev      - Build dev images, start dev stack and run docker compose watch"
	@echo "  watch-dev    - Alias for run-dev"
	@echo "  build-dev    - Build images using dev.dockerfile"
	@echo "  run-local    - Run services with exposed local ports"
	@echo "  run-infra    - Run PostgreSQL, Redis and MinIO"
	@echo "  run-service  - Run frontend and backend services"
	@echo "  run-deploy   - Run deploy compose group"
	@echo "  run-all      - Run all compose groups"
	@echo "  build        - Build Docker images through bin/promote"
	@echo "  publish      - Publish images through bin/promote"
	@echo "  republish    - Republish images through bin/promote"
	@echo "  stop-all     - Stop all compose groups"
	@echo ""
	@echo "Variables:"
	@echo "  ENV_FILE=$(ENV_FILE)"
	@echo "  COMPOSE_PROJECT_NAME=$(COMPOSE_PROJECT_NAME)"
