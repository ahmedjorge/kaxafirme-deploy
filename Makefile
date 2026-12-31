.PHONY: env-resolver build build-dev check-minio-installer check-i18n ai-runner ai-runner-auto ai-runner-status run run-dev watch-dev dev watch watch-app watch-be run-infra run-deploy run-service run-all stop stop-infra stop-deploy stop-service stop-local stop-all republish reinstall-cli bin-reinstall-cli help

.DEFAULT_GOAL := run

build:
	@./bin/promote build

build-dev:
	@./bin/promote build --dev

check-minio-installer:
	@bash -n services/app/public/install-minio.sh
	@! grep -q -- '--retry-all-errors' services/app/public/install-minio.sh
	@cd services/app && npm exec -- eslint src/components/MinioInstallDialog.tsx src/pages/Storage.tsx
	@echo "MinIO installer and UI checks passed"

check-i18n:
	@cd services/app && npm run i18n:check

# Window of `kxf env resolve`: the template form of services/app, embedded in cli/internal/envui/ui.
env-resolver:
	@cd services/app && npm run build:env-resolver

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

run dev run-service run-all: ai-runner-auto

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

republish:
	@./bin/promote republish

## Compile and (re)install the kxf CLI (alias kaxf) on this computer. Calls the script directly, so it also works before
## kxf is installed; the other binary commands are in `kaxf bin`.
reinstall-cli bin-reinstall-cli:
	@./scripts/bin-tool.sh reinstall cli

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
	@echo "  env-resolver - Rebuild the kxf env resolve window from the frontend form"
	@echo "  ai-runner    - Install/start the host AI runner (codex/claude) used by Resolve with AI"
	@echo "  run-infra    - Run PostgreSQL, Redis and Silo"
	@echo "  run-service  - Run frontend and backend services"
	@echo "  run-deploy   - Run deploy compose group"
	@echo "  run-all      - Run all compose groups"
	@echo "  build        - Build Docker images through bin/promote (binaries and Desk: kaxf bin build cli desk)"
	@echo "  republish    - Republish images through bin/promote"
	@echo "  reinstall-cli - Compile and (re)install the kxf CLI (alias kaxf) on this computer; needs Go"
	@echo "  stop-all     - Stop all compose groups"
