APP := labyrinth
BUILD_DIR := bin

.PHONY: run build test fmt vet tidy clean

run:
	go run ./cmd/client

build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP) ./cmd/client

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
