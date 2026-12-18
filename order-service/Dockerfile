FROM golang:1.26-alpine AS builder

WORKDIR /src
COPY . .

RUN CGO_ENABLED=0 go build -o /out/order-service ./order-service/cmd

FROM alpine:3.20

RUN addgroup -S app -g 10001 && adduser -S app -u 10001 -G app

WORKDIR /app
COPY --from=builder /out/order-service /app/order-service

USER 10001:10001
EXPOSE 3003
ENTRYPOINT ["/app/order-service"]
