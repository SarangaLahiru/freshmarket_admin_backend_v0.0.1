SHELL := /bin/sh

APP_NAME := freshmarket-admin-backend
MAIN_PKG := ./cmd/api
GO_FILES := $(shell go list ./...)
PORT ?= 8080

.PHONY: help
help:
	@echo "Common targets:"
	@echo "  make tidy        - Download deps and tidy mod files"
	@echo "  make build       - Build all packages"
	@echo "  make run         - Run the API locally"
	@echo "  make vet         - Run go vet"
	@echo "  make test        - Run tests"
	@echo "  make docker-build- Build docker image"
	@echo "  make docker-run  - Run docker container"

.PHONY: tidy
tidy:
	go mod tidy
	go mod download

.PHONY: build
build:
	go build ./...

.PHONY: run
run:
	PORT=$(PORT) go run $(MAIN_PKG)

.PHONY: vet
vet:
	go vet ./...

.PHONY: test
test:
	go test ./...

.PHONY: docker-build
docker-build:
	docker build -t $(APP_NAME):latest .

.PHONY: docker-run
docker-run:
	docker run --rm -p $(PORT):8080 \
		-e PORT=8080 \
		-e DB_HOST=$${DB_HOST:-host.docker.internal} \
		-e DB_PORT=$${DB_PORT:-3306} \
		-e DB_USER=$${DB_USER:-root} \
		-e DB_PASSWORD=$${DB_PASSWORD:-} \
		-e DB_NAME=$${DB_NAME:-grocery_store} \
		$(APP_NAME):latest


