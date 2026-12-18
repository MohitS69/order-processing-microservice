FROM golang:1.26-alpine AS builder

WORKDIR /src
COPY . .

RUN CGO_ENABLED=0 go build -o /out/payment-service ./payment-service

FROM alpine:3.20

RUN addgroup -S app -g 10001 && adduser -S app -u 10001 -G app

WORKDIR /app
COPY --from=builder /out/payment-service /app/payment-service

USER 10001:10001
EXPOSE 6000
ENTRYPOINT ["/app/payment-service"]
