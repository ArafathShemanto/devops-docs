# `make help` lists the targets.
# APP names the binaries and the Docker image.
APP     ?= starter-api
# VERSION comes from the latest git tag (v1.0.0), or "dev" outside git.
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)
SWAG    := go run github.com/swaggo/swag/cmd/swag@v1.16.6

.PHONY: help run test docs migrate build build-linux build-windows docker clean

help: ## list the targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-14s %s\n", $$1, $$2}'

run: ## run the API (reads .env)
	go run ./cmd/api

test: ## go vet + all tests
	go vet ./...
	go test ./...

docs: ## regenerate the Swagger docs in docs/
	$(SWAG) init -d ./cmd/api -g main.go --pdl 3 --parseInternal -o docs

migrate: ## apply migrations and seed data, then exit
	go run ./cmd/api -migrate

build: build-linux build-windows ## both binaries into dist/

build-linux: ## Linux binary into dist/
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/$(APP)-linux-amd64 ./cmd/api

build-windows: ## Windows binary into dist/
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/$(APP)-windows-amd64.exe ./cmd/api

docker: ## Docker image tagged with VERSION
	docker build --build-arg VERSION=$(VERSION) -t $(APP):$(VERSION) .

clean: ## remove dist/
	rm -rf dist
