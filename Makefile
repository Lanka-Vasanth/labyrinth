APP := labyrinth
BUILD_DIR := bin

.PHONY: run build test fmt vet tidy clean run-server build-server run-online

run:
	go run ./cmd/client

build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP) ./cmd/client

run-server:
	go run ./cmd/server

build-server:
	mkdir -p $(BUILD_DIR)
	go build -o (BUILD_DIR)/$(APP)-server ./cmd/server

run-online:
	go run ./cmd/client -server ws://localhost:8080/ws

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
