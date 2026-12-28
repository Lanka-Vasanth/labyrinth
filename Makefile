APP := labyrinth
BUILD_DIR := bin
WEB_DIR := $(BUILD_DIR)/web

.PHONY: run build test fmt vet tidy clean run-server build-server run-online build-web run-web build-prod

run:
	go run ./cmd/client

build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP) ./cmd/client

run-server:
	go run ./cmd/server

build-server:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP)-server ./cmd/server

run-online:
	go run ./cmd/client -server ws://localhost:8080/ws

build-web:
	mkdir -p $(WEB_DIR)
	GOOS=js GOARCH=wasm go build -o $(WEB_DIR)/$(APP).wasm ./cmd/client
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" $(WEB_DIR)/
	cp web/index.html $(WEB_DIR)/
	mkdir -p $(WEB_DIR)/fonts
	cp internal/client/assets/fonts/* $(WEB_DIR)/fonts/
	mkdir -p $(WEB_DIR)/assets
	cp internal/client/assets/menu_background.png $(WEB_DIR)/assets/
	cp internal/client/assets/logo.png $(WEB_DIR)/assets/

build-prod: build-web
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
		-trimpath \
		-ldflags="-s -w" \
		-o $(BUILD_DIR)/$(APP)-server-linux-amd64 \
		./cmd/server

run-web: build-web
	go run ./cmd/server

test:
	go test -v ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

tidy:
	go mod tidy

clean:
	rm -rf $(BUILD_DIR)
