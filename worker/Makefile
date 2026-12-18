lint:
	golangci-lint run --fix

fmt:
	golangci-lint fmt

test:
	go test -race -v ./...

build:
	go build ./cmd/reearth-cms-worker

run-app:
	go run ./cmd/reearth-cms-worker

.PHONY: lint fmt test build run-app
