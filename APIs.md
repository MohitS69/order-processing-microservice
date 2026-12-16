# Services API Reference

## HTTP APIs

### auth-service
Port: `3002` (config `http_port`)

| Method | Path | Request | Response | Notes |
|--------|------|---------|----------|-------|
| POST | `/register` | `{ "username": string, "email": string, "password": string }` | `{ "user": User }` | `201 Created`; sets `access_token` and `refresh_token` HttpOnly cookies. `409` if user exists. |
| POST | `/login` | `{ "email": string, "password": string }` | `{ "user": User }` | `200 OK`; sets `access_token` and `refresh_token` cookies. `401` on invalid credentials. |
| GET | `/me` | `access_token` cookie | `{ "user": User }` | `200 OK`; `401` if cookie/token invalid, `404` if user not found. |
| GET | `/refresh` | `refresh_token` cookie | No body | `200 OK`; rotates and sets new `access_token` and `refresh_token` cookies. `401` on failure. |
| GET | `/.well-known/jwks.json` | - | JWKS JSON | Public RSA keys used to verify `RS256` access tokens. |

### order-service
Port: `3003` (config `http_port`)

Routes are registered on the root Gin group (`/`). All routes except `/health` require authentication via the `access_token` cookie or `Authorization: Bearer <token>`, verified against auth-service JWKS.

| Method | Path | Request | Response | Notes |
|--------|------|---------|----------|-------|
| GET | `/health` | - | `{ "status": "healthy", "time": RFC3339 }` | Public health check. |
| POST | `/` | `{ "product_id": string, "quantity": int, "amount": int }` | `{ "order_id": string }` | Place order; runs the `place_order_saga` (inventory + payment gRPC calls, Kafka publish). |
| GET | `/` | - | `{ "orders": Order[] }` | List all orders. |
| GET | `/:order_id` | Path param `order_id` | `Order` | Get a single order by ID. |

### delivery-service
Port: `8084` (config `http_port`)

| Method | Path | Request | Response | Notes |
|--------|------|---------|----------|-------|
| GET | `/` | - | Plain text greeting | Hello message from `shared.GetMessage`. |

## gRPC Services

### inventory-service
Listen address: `:6001` (config `grpc_port`). Proto: `shared/proto/inventory/inventory.proto` (service `inventory.InventoryService`).

| RPC | Request | Response |
|-----|---------|----------|
| `ReserveInventory` | `ReserveInventoryRequest { order_id: string, product_id: string, quantity: int32 }` | `ReserveInventoryResponse { inventory_id: string }` |
| `ReleaseInventory` | `ReleaseInventoryRequest { inventory_id: string }` | `ReleaseInventoryResponse { inventory_id: string }` |

### payment-service
Listen address: `:6000` (config `grpc_port`). Proto: `shared/proto/payment/payment.proto` (service `payments.PaymentService`).

| RPC | Request | Response |
|-----|---------|----------|
| `ChargePayment` | `ChargePaymentRequest { order_id: string, amount: int32 }` | `ChargePaymentResponse { payment_id: string }` |
| `RefundPayment` | `RefundPaymentRequest { payment_id: string }` | `RefundPaymentResponse { payment_id: string }` |

## gRPC Clients / Calls

### order-service gRPC clients
Configured in `order-service/pkg/config/config.yaml` under `grpc`:

| Service | Config key | Default target |
|---------|------------|----------------|
| payment-service | `grpc.payment_service` | `localhost:6000` |
| inventory-service | `grpc.inventory_service` | `localhost:6001` |

### Calls made by the place-order saga (`order-service/internal/orders/features/place_order/place_order_saga.go`)

1. **Create Order** — local step.
2. **Reserve Inventory** — calls `Inventory.ReserveInventory(ReserveInventoryRequest{ order_id, product_id, quantity })`; stores returned `inventory_id` as `reservation_id`.
   - Compensation: calls `Inventory.ReleaseInventory(ReleaseInventoryRequest{ inventory_id: reservation_id })`.
3. **Process Payment** — calls `Payment.ChargePayment(ChargePaymentRequest{ order_id, amount })`; stores returned `payment_id` as `transaction_id`.
   - Compensation: calls `Payment.RefundPayment(RefundPaymentRequest{ payment_id: transaction_id })`.
4. **Publish Order Created** — publishes `OrderCreatedEvent` to Kafka topic `order.created`.
   - Compensation: publishes `OrderCreationFailedEvent` to Kafka topic `order.failed`.

## Kafka

| Producer | Topic | Event |
|----------|-------|-------|
| order-service | `order.created` | `OrderCreatedEvent` |
| order-service | `order.failed` | `OrderCreationFailedEvent` |

Reply topic constant: `orders.place_order.reply` (defined in `place_order_saga.go`; not currently produced/consumed in this codebase).
