set shell := ["bash", "-cu"]

services := "order-service payment-service inventory-service delivery-service"

# Build all services
build-all:
    for service in {{services}}; do \
        echo "Building $service..."; \
        just --justfile "$service/justfile" build; \
    done

# Clean all services
clean-all:
    for service in {{services}}; do \
        echo "Cleaning $service..."; \
        just --justfile "$service/justfile" clean; \
    done

# Build Docker images for all services
docker-build-all:
    for service in {{services}}; do \
        echo "Building Docker image for $service..."; \
        docker build -f "$service/Dockerfile" -t "$service:latest" .; \
    done

# Generate Go protobuf and gRPC code
proto:
    protoc --go_out=. --go_opt=paths=source_relative \
        --go-grpc_out=. --go-grpc_opt=paths=source_relative \
        shared/proto/payment/payment.proto \
        shared/proto/inventory/inventory.proto

# Run order-service integration tests (requires Docker)
test-order-integration:
    cd order-service && go test -v ./tests -timeout 5m

# Run unit tests for all services
test:
    for service in {{services}}; do \
        echo "Testing $service..."; \
        (cd "$service" && go test -short ./...); \
    done

# Run Pact consumer contract tests and generate pacts
test-contract-consumer:
    cd order-service && CGO_ENABLED=1 CGO_LDFLAGS="-L${PACT_GO_LIB_DOWNLOAD_PATH:-$HOME/.pact/lib} -Wl,-rpath,${PACT_GO_LIB_DOWNLOAD_PATH:-$HOME/.pact/lib}" PACT_GO_LIB_DOWNLOAD_PATH="${PACT_GO_LIB_DOWNLOAD_PATH:-$HOME/.pact/lib}" PACT_DO_NOT_TRACK=true go test -tags=consumer ./tests/contract -v -timeout 5m
    cd delivery-service && CGO_ENABLED=1 CGO_LDFLAGS="-L${PACT_GO_LIB_DOWNLOAD_PATH:-$HOME/.pact/lib} -Wl,-rpath,${PACT_GO_LIB_DOWNLOAD_PATH:-$HOME/.pact/lib}" PACT_GO_LIB_DOWNLOAD_PATH="${PACT_GO_LIB_DOWNLOAD_PATH:-$HOME/.pact/lib}" PACT_DO_NOT_TRACK=true go test -tags=consumer ./tests/contract -v -timeout 5m

# Verify pacts against inventory, payment, and delivery providers
test-contract-provider:
    cd inventory-service && CGO_ENABLED=1 CGO_LDFLAGS="-L${PACT_GO_LIB_DOWNLOAD_PATH:-$HOME/.pact/lib} -Wl,-rpath,${PACT_GO_LIB_DOWNLOAD_PATH:-$HOME/.pact/lib}" PACT_GO_LIB_DOWNLOAD_PATH="${PACT_GO_LIB_DOWNLOAD_PATH:-$HOME/.pact/lib}" PACT_DO_NOT_TRACK=true go test -tags=provider ./tests/contract -v -timeout 5m
    cd payment-service && CGO_ENABLED=1 CGO_LDFLAGS="-L${PACT_GO_LIB_DOWNLOAD_PATH:-$HOME/.pact/lib} -Wl,-rpath,${PACT_GO_LIB_DOWNLOAD_PATH:-$HOME/.pact/lib}" PACT_GO_LIB_DOWNLOAD_PATH="${PACT_GO_LIB_DOWNLOAD_PATH:-$HOME/.pact/lib}" PACT_DO_NOT_TRACK=true go test -tags=provider ./tests/contract -v -timeout 5m
    cd delivery-service && CGO_ENABLED=1 CGO_LDFLAGS="-L${PACT_GO_LIB_DOWNLOAD_PATH:-$HOME/.pact/lib} -Wl,-rpath,${PACT_GO_LIB_DOWNLOAD_PATH:-$HOME/.pact/lib}" PACT_GO_LIB_DOWNLOAD_PATH="${PACT_GO_LIB_DOWNLOAD_PATH:-$HOME/.pact/lib}" PACT_DO_NOT_TRACK=true go test -tags=provider ./tests/contract -v -timeout 5m
