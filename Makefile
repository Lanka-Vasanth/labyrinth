APP := labyrinth
BUILD_DIR := bin

.PHONY: run build test fmt vet tidy clean run-server build-server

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
