.PHONY: env-resolver release build build-dev check-minio-installer check-i18n ai-runner ai-runner-auto ai-runner-status run run-dev watch-dev dev watch watch-app watch-be run-infra run-deploy run-service run-all stop stop-infra stop-deploy stop-service stop-local stop-all clean publish republish help bin-build bin-build-cli bin-build-desk bin-release bin-release-cli bin-release-desk bin-publish bin-publish-cli bin-publish-desk bin-install bin-install-cli bin-install-desk bin-reinstall bin-reinstall-cli bin-reinstall-desk bin-uninstall bin-uninstall-cli bin-uninstall-desk bin-clean bin-clean-cli bin-clean-desk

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

## Binaries: the `kxf` command line (alias `kaxf`) and the native KaxaFirme Desk. See scripts/bin-tool.sh.
## bin-build cleans older binaries, then compiles; bin-release publishes them to GitHub (building first if missing);
## bin-publish always builds, then releases; bin-install skips when the current version is installed (bin-reinstall does not).
bin-build:            ; @./scripts/bin-tool.sh build all
bin-build-cli:        ; @./scripts/bin-tool.sh build cli
bin-build-desk:       ; @./scripts/bin-tool.sh build desk
bin-release:          ; @./scripts/bin-tool.sh release all
bin-release-cli:      ; @./scripts/bin-tool.sh release cli
bin-release-desk:     ; @./scripts/bin-tool.sh release desk
bin-publish:          ; @./scripts/bin-tool.sh publish all
bin-publish-cli:      ; @./scripts/bin-tool.sh publish cli
bin-publish-desk:     ; @./scripts/bin-tool.sh publish desk
bin-install:          ; @./scripts/bin-tool.sh install all
bin-install-cli:      ; @./scripts/bin-tool.sh install cli
bin-install-desk:     ; @./scripts/bin-tool.sh install desk
bin-reinstall:        ; @./scripts/bin-tool.sh reinstall all
bin-reinstall-cli:    ; @./scripts/bin-tool.sh reinstall cli
bin-reinstall-desk:   ; @./scripts/bin-tool.sh reinstall desk
bin-uninstall:        ; @./scripts/bin-tool.sh uninstall all
bin-uninstall-cli:    ; @./scripts/bin-tool.sh uninstall cli
bin-uninstall-desk:   ; @./scripts/bin-tool.sh uninstall desk
bin-clean:            ; @./scripts/bin-tool.sh clean all
bin-clean-cli:        ; @./scripts/bin-tool.sh clean cli
bin-clean-desk:       ; @./scripts/bin-tool.sh clean desk

help:
	@echo "Available targets:"
	@echo "  bin-build | bin-release | bin-publish           - kxf CLI + desk binaries (suffix -cli / -desk for one)"
	@echo "  bin-install | bin-reinstall | bin-uninstall     - install on this computer (PATH + bash completion)"
	@echo "  bin-clean                                       - remove built binaries"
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
	@echo "  build        - Build Docker images through bin/promote, then the desk for all platforms (cached)"
	@echo "  publish      - Build + publish: Docker Hub images, desk GitHub release and compose.yml"
	@echo "  release      - Publish the available build (same VERSION); builds what is missing first"
	@echo "  republish    - Republish images through bin/promote"
	@echo "  stop-all     - Stop all compose groups"
