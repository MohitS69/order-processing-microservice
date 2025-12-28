FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy the workspace definition
COPY go.work .


# Copy the specific service and shared library
COPY order-service ./order-service
COPY shared ./shared
# We also need to copy other modules if go.work references them, 
# otherwise `go work sync` or build might complain if paths are missing.
# For simplicity in this workspace setup, we'll copy all service definitions 
# or just ignore the missing ones if go.work is loose. 
# However, `go build` inside a workspace usually requires all modules in go.work to be present.
# So let's copy everything.
COPY payment-service ./payment-service
COPY inventory-service ./inventory-service
COPY delivery-service ./delivery-service

# Build the service
RUN go build -o order-service-bin ./order-service

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/order-service-bin .
EXPOSE 8081
CMD ["./order-service-bin"]
