SHELL := /usr/bin/env bash
.SHELLFLAGS := -eu -o pipefail -c

BIN_DIR ?= $(HOME)/.local/bin

build:
	@go build -o bin/svt ./cmd/svt

test:
	@go test -timeout 60s ./...

nix-build:
	@nix build "path:$(PWD)#svt"

install: build
	@mkdir -p $(BIN_DIR)
	@cp bin/svt $(BIN_DIR)/svt

.PHONY: build test nix-build install
