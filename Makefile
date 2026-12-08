BIN ?= build/migrate
VERSION ?= $(shell git describe --tags --always 2>/dev/null || echo dev)
COVERAGE_DIR ?= .coverage

build:
	go build -ldflags "-X main.Version=$(VERSION)" -o $(BIN) ./cmd/migrate

install:
	go install -ldflags "-X main.Version=$(VERSION)" ./cmd/migrate

test:
	go test -race -timeout 20m ./...

lint:
	go vet ./...

html-coverage:
	go test -coverprofile=$(COVERAGE_DIR)/combined.txt ./... && go tool cover -html=$(COVERAGE_DIR)/combined.txt

clean:
	-rm -r $(COVERAGE_DIR) build

.PHONY: build install test lint html-coverage clean

SHELL = /bin/sh
