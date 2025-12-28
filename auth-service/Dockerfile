FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY . .

RUN go build -o auth-service-bin .

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/auth-service-bin .
EXPOSE 8084
CMD ["./auth-service-bin"]
