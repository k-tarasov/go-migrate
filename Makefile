COVERAGE_DIR ?= .coverage

build:
	go build ./...

test:
	go test -race -timeout 20m ./...

lint:
	go vet ./...

html-coverage:
	go test -coverprofile=$(COVERAGE_DIR)/combined.txt ./... && go tool cover -html=$(COVERAGE_DIR)/combined.txt

clean:
	-rm -r $(COVERAGE_DIR)

.PHONY: build test lint html-coverage clean

SHELL = /bin/sh
