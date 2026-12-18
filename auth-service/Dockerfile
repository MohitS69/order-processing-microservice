FROM golang:1.26-alpine AS builder

WORKDIR /src
COPY . .

RUN CGO_ENABLED=0 go build -o /out/auth-service ./auth-service/cmd

FROM alpine:3.20

RUN addgroup -S app -g 10001 && adduser -S app -u 10001 -G app

WORKDIR /app

COPY --from=builder /out/auth-service /app/auth-service
COPY --from=builder /src/auth-service/config /app/config
COPY --from=builder /src/auth-service/certs /app/certs
RUN chown -R 10001:10001 /app

USER 10001:10001
EXPOSE 3002
ENTRYPOINT ["/app/auth-service"]
