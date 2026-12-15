# Determine null device depending on OS
ifeq ($(OS),Windows_NT)
	NULL_DEV := NUL
else
	NULL_DEV := /dev/null
endif

lint:
	golangci-lint run --fix

fmt:
	golangci-lint fmt

test:
	go test -race ./...

build:
	go build ./cmd/reearth-cms

check:
	@echo "Checking build errors..."
	@go build -o $(NULL_DEV) ./...
	@echo "Checking test compilation..."
	@go test -run=XXX_NO_MATCH_XXX ./...

run-app:
	go run ./cmd/reearth-cms

run-db:
	docker compose up -d reearth-cms-mongo

run-dex:
	docker compose up -d reearth-cms-dex

gql:
	go generate ./internal/adapter/gql

oapi:
	go generate ./pkg/integrationapi && go generate ./internal/adapter/integration

i18n:
	go tool github.com/reearth/reearthx/tools i18n-extract -l en,ja -o i18n

i18n-ci:
	go tool github.com/reearth/reearthx/tools i18n-extract -l en,ja -o i18n -f

grpc:
	protoc --go_out=./internal/adapter/internalapi/ --go_opt=paths=source_relative \
      --go-grpc_out=./internal/adapter/internalapi/ --go-grpc_opt=paths=source_relative  \
        ./schemas/internalapi/v1/schema.proto

gen-policies: gen-cerbos-policies
	go run ./cmd/policy-generator

.PHONY: lint fmt test build check run-app run-db run-dex gql i18n i18n-ci oapi grpc gen-cerbos-policies gen-policies
