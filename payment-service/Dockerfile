FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.work .


COPY order-service ./order-service
COPY payment-service ./payment-service
COPY inventory-service ./inventory-service
COPY delivery-service ./delivery-service
COPY shared ./shared

RUN go build -o payment-service-bin ./payment-service

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/payment-service-bin .
EXPOSE 8082
CMD ["./payment-service-bin"]
