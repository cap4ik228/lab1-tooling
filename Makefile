.PHONY: fmt lint test build all

fmt:
	go fmt ./...

lint:
	golangci-lint run ./...

test:
	go test -v -race ./...

build:
	go build -o bin/app ./cmd/app/main.go

all: fmt lint test build