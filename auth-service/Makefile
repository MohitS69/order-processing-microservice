BINARY_NAME=auth-service
PHONY: build run clean dev

build:
	@echo "Building $(BINARY_NAME)..."
	@go build -o bin/$(BINARY_NAME) .

run: build
	@echo "Running $(BINARY_NAME)..."
	@./bin/$(BINARY_NAME)

clean:
	@echo "Cleaning up..."
	@go clean
	@rm -f bin/$(BINARY_NAME)
dev:
	@echo "Running $(BINARY_NAME) in development mode..."
	@air
