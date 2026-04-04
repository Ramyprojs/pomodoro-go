GO ?= go
BUILD_CGO_ENABLED ?= 0
BINARY := pomo
BIN_DIR := bin

ifeq ($(OS),Windows_NT)
CURRENT_BINARY := $(BIN_DIR)/$(BINARY).exe
MKDIR_BIN = powershell -NoProfile -Command "New-Item -ItemType Directory -Force '$(BIN_DIR)' | Out-Null"
CLEAN_BIN = powershell -NoProfile -Command "if (Test-Path '$(BIN_DIR)') { Remove-Item -Recurse -Force '$(BIN_DIR)' }"
else
CURRENT_BINARY := $(BIN_DIR)/$(BINARY)
MKDIR_BIN = mkdir -p $(BIN_DIR)
CLEAN_BIN = rm -rf $(BIN_DIR)
endif

.PHONY: build build-all build-linux-amd64 build-linux-arm64 build-darwin-amd64 build-darwin-arm64 build-windows-amd64 test clean install prepare-bin

prepare-bin:
	$(MKDIR_BIN)

build: export CGO_ENABLED=$(BUILD_CGO_ENABLED)
build: prepare-bin
	$(GO) build -o $(CURRENT_BINARY) .

build-all: clean build-linux-amd64 build-linux-arm64 build-darwin-amd64 build-darwin-arm64 build-windows-amd64

build-linux-amd64: export CGO_ENABLED=$(BUILD_CGO_ENABLED)
build-linux-amd64: export GOOS=linux
build-linux-amd64: export GOARCH=amd64
build-linux-amd64: prepare-bin
	$(GO) build -o $(BIN_DIR)/$(BINARY)-linux-amd64 .

build-linux-arm64: export CGO_ENABLED=$(BUILD_CGO_ENABLED)
build-linux-arm64: export GOOS=linux
build-linux-arm64: export GOARCH=arm64
build-linux-arm64: prepare-bin
	$(GO) build -o $(BIN_DIR)/$(BINARY)-linux-arm64 .

build-darwin-amd64: export CGO_ENABLED=$(BUILD_CGO_ENABLED)
build-darwin-amd64: export GOOS=darwin
build-darwin-amd64: export GOARCH=amd64
build-darwin-amd64: prepare-bin
	$(GO) build -o $(BIN_DIR)/$(BINARY)-darwin-amd64 .

build-darwin-arm64: export CGO_ENABLED=$(BUILD_CGO_ENABLED)
build-darwin-arm64: export GOOS=darwin
build-darwin-arm64: export GOARCH=arm64
build-darwin-arm64: prepare-bin
	$(GO) build -o $(BIN_DIR)/$(BINARY)-darwin-arm64 .

build-windows-amd64: export CGO_ENABLED=$(BUILD_CGO_ENABLED)
build-windows-amd64: export GOOS=windows
build-windows-amd64: export GOARCH=amd64
build-windows-amd64: prepare-bin
	$(GO) build -o $(BIN_DIR)/$(BINARY)-windows-amd64.exe .

test: export CGO_ENABLED=$(BUILD_CGO_ENABLED)
test:
	$(GO) test ./...

clean:
	$(CLEAN_BIN)

install: build
ifeq ($(OS),Windows_NT)
	@echo "Add $(CURDIR)\\$(BIN_DIR) to your PATH, or copy $(CURDIR)\\$(CURRENT_BINARY) to a directory already on PATH."
else
	install -d /usr/local/bin
	install -m 0755 $(CURRENT_BINARY) /usr/local/bin/$(BINARY)
endif
