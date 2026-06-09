GOOS   ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

.PHONY: build build-server build-relay build-tui run run-server clean

build: build-server build-relay build-tui

build-server:
	go build -o bin/server ./cmd/server

build-relay:
	go build -o bin/relay ./cmd/relay

build-tui:
	go build -o bin/tui ./cmd/tui

run-server: build-server
	./bin/server

run: build-server
	./bin/server

clean:
	rm -f bin/server bin/relay bin/tui
