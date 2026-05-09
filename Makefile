.PHONY: build run run-infra run-deploy run-service run-local run-all stop stop-infra stop-deploy stop-service stop-local stop-all publish republish help

.DEFAULT_GOAL := run

build:
	@./bin/promote build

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
	@echo "Available targets: build, run, run-local, run-infra, run-service, run-deploy, run-all, stop, stop-local, publish, republish"
