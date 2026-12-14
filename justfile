set shell := ["bash", "-cu"]

services := ["order-service", "payment-service", "inventory-service", "delivery-service"]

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
