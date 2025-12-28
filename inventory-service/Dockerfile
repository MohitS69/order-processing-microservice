FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.work .


COPY order-service ./order-service
COPY payment-service ./payment-service
COPY inventory-service ./inventory-service
COPY delivery-service ./delivery-service
COPY shared ./shared

RUN go build -o inventory-service-bin ./inventory-service

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/inventory-service-bin .
EXPOSE 8083
CMD ["./inventory-service-bin"]
