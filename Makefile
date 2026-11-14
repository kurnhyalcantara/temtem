MODULE        := github.com/kurnhyalcantara/temtem
BINARY        := temtem
IMAGE_TAG     ?= latest
COMPOSE_FILE  := deployments/docker-compose.yml
COMPOSE       := docker compose --project-directory . -f $(COMPOSE_FILE)

VERSION       ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT        ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE          ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS       := -s -w \
  -X main.buildVersion=$(VERSION) \
  -X main.buildCommit=$(COMMIT) \
  -X main.buildDate=$(DATE)

.PHONY: build run test test-integration lint vet proto-update \
        migrate-up migrate-down migrate-create docker-build compose-up compose-down compose-migrate tidy tools

build:
	go build -trimpath -ldflags="$(LDFLAGS)" -o bin/$(BINARY) ./cmd/server

run:
	go run ./cmd/server serve

test:
	go test -race -cover ./...

test-integration:
	go test -race -tags=integration ./test/integration/...

vet:
	go vet ./...

lint:
	golangci-lint run ./...

# Protos live in the centralized contract repo (github.com/kurnhyalcantara/probopass).
# This pulls the latest generated stubs; edit the contracts in that repo, not here.
proto-update:
	go get github.com/kurnhyalcantara/probopass@latest
	go mod tidy

MIGRATE := go run ./cmd/server migrate --config config.yaml

migrate-up:
	$(MIGRATE) up

# Rolls back one migration; for more use: go run ./cmd/server migrate down N
migrate-down:
	$(MIGRATE) down 1

# Usage: make migrate-create NAME=create_foo
migrate-create:
	go run ./cmd/server migrate create $(NAME)

docker-build:
	docker build -f deployments/Dockerfile \
	  --build-arg VERSION=$(VERSION) --build-arg COMMIT=$(COMMIT) --build-arg DATE=$(DATE) \
	  -t $(BINARY):$(IMAGE_TAG) .

compose-up:
	$(COMPOSE) --profile app up -d

compose-down:
	$(COMPOSE) --profile app down

compose-migrate:
	$(COMPOSE) --profile app run --rm app migrate --config /etc/temtem/config.yaml up

tidy:
	go mod tidy

tools:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
