.PHONY: build-all docker-build-all clean-all proto

SERVICES := order-service payment-service inventory-service delivery-service

build-all:
	@for service in $(SERVICES); do \
		echo "Building $$service..."; \
		$(MAKE) -C $$service build; \
	done

clean-all:
	@for service in $(SERVICES); do \
		echo "Cleaning $$service..."; \
		$(MAKE) -C $$service clean; \
	done

docker-build-all:
	@for service in $(SERVICES); do \
		echo "Building Docker image for $$service..."; \
		docker build -f $$service/Dockerfile -t $$service:latest .; \
	done

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		shared/proto/payment/payment.proto shared/proto/inventory/inventory.proto
