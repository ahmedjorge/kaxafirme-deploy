.PHONY: release build build-dev check-minio-installer check-i18n ai-runner ai-runner-auto ai-runner-status run run-dev watch-dev dev watch watch-app watch-be run-infra run-deploy run-service run-local run-all stop stop-infra stop-deploy stop-service stop-local stop-all clean publish republish help

.DEFAULT_GOAL := run

build:
	@./bin/promote build
	@./desk/scripts/desk-build.sh ensure

build-dev:
	@./bin/promote build --dev

check-minio-installer:
	@bash -n services/app/public/install-minio.sh
	@! grep -q -- '--retry-all-errors' services/app/public/install-minio.sh
	@cd services/app && npm exec -- eslint src/components/MinioInstallDialog.tsx src/pages/Storage.tsx
	@echo "MinIO installer and UI checks passed"

check-i18n:
	@cd services/app && npm run i18n:check

# Host AI runner for "Resolve with AI" (Codex / Claude Code CLIs of this machine): a
# systemd --user service of the user signed in to the CLIs, bound to docker0 and
# token-protected; it writes runner.json to runtime/ai-runner, which the backend mounts.
AI_RUNNER := node services/server/ai-runner/kaxafirme-ai-runner.mjs

ai-runner:
	@$(AI_RUNNER) install --discovery-dir "$(CURDIR)/runtime/ai-runner"

ai-runner-status:
	@$(AI_RUNNER) status

# Started with the stack; a host without node/systemd only loses the local AI agent.
ai-runner-auto:
	@$(AI_RUNNER) install --discovery-dir "$(CURDIR)/runtime/ai-runner" || echo "warning: the local AI runner was not started (make ai-runner)" >&2

run dev run-service run-local run-all: ai-runner-auto

run-dev: dev

dev:
	@./bin/promote dev

watch:
	@./bin/promote watch

watch-app:
	@./bin/promote watch frontend

watch-be:
	@./bin/promote watch backend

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

increment incremente:
	@:

# Atalhos: sobem a VERSION (+1 no último número) e publicam. O make recusa opções como --incremente.
publish-increment:
	@$(MAKE) --no-print-directory publish INCREMENT=1

release-increment:
	@$(MAKE) --no-print-directory release INCREMENT=1

## Remove the desk build artifacts (dist/); also runs automatically after a successful publish/release
clean:
	@./desk/scripts/desk-build.sh clean

publish:
	@./desk/scripts/desk-build.sh publish $(if $(or $(INCREMENT),$(filter increment incremente,$(MAKECMDGOALS))),--increment)

release:
	@./desk/scripts/desk-build.sh release $(if $(or $(INCREMENT),$(filter increment incremente,$(MAKECMDGOALS))),--increment)

republish:
	@./bin/promote republish

help:
	@echo "Available targets:"
	@echo "  dev          - Start dev stack with fast named-volume mode"
	@echo "  watch        - Watch all services (exec on file changes)"
	@echo "  watch-app    - Watch frontend service only"
	@echo "  watch-be     - Watch backend service only"
	@echo "  run-dev      - Alias for dev"
	@echo "  build-dev    - Build images using dev.dockerfile"
	@echo "  check-minio-installer - Validate MinIO installer and UI"
	@echo "  check-i18n   - Require bilingual text for changed frontend and API source"
	@echo "  ai-runner    - Install/start the host AI runner (codex/claude) used by Resolve with AI"
	@echo "  run-local    - Run services with exposed local ports"
	@echo "  run-infra    - Run PostgreSQL, Redis and Silo"
	@echo "  run-service  - Run frontend and backend services"
	@echo "  run-deploy   - Run deploy compose group"
	@echo "  run-all      - Run all compose groups"
	@echo "  build        - Build Docker images through bin/promote, then the desk for all platforms (cached)"
	@echo "  publish      - Build + publish: Docker Hub images, desk GitHub release and compose.yml"
	@echo "  release      - Publish the available build (same VERSION); builds what is missing first"
	@echo "  republish    - Republish images through bin/promote"
	@echo "  stop-all     - Stop all compose groups"
