package place_order

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "order-service/internal/orders/features/place_order/dtos"
    "order-service/internal/orders/models"
    "order-service/internal/shared/sec"
    "order-service/pkg/grpc"
    "order-service/pkg/kafka"
    "shared/events"
    "shared/proto/inventory"
    "shared/proto/payment"
)

const PlaceOrderReplyTopic = "orders.place_order.reply"

// Update your Saga interface to accept context
// Assuming your sec.Saga needs context support - you might need to modify it

func NewPlaceOrderSaga(
    producer *kafka.Producer,
    grpcClients *grpc.Clients,
) sec.Saga[*dtos.PlaceOrderSagaData] {
    saga := sec.NewSaga[*dtos.PlaceOrderSagaData]("place_order_saga", PlaceOrderReplyTopic)

    // Step 1: Create Order (Local)
    saga.AddStep().
        SetName("Create Order").
        Action(func(data *dtos.PlaceOrderSagaData) error {
            log.Printf("Step 1: Creating order %s", data.OrderId)
            data.Status = "Created"
            return nil
        }).
        Compensation(func(data *dtos.PlaceOrderSagaData) error {
            log.Printf("Compensating Step 1: Rejecting order %s", data.OrderId)
            data.Status = "Rejected"
            return nil
        })

    // Step 2: Reserve Inventory (gRPC call)
    saga.AddStep().
        SetName("Reserve Inventory").
        Action(func(data *dtos.PlaceOrderSagaData) error {
            ctx := context.Background() // Get proper context from saga if supported

            log.Printf("Step 2: Reserving inventory for product %s", data.ProductId)

            req := &inventory.ReserveInventoryRequest{
                ProductId: data.ProductId,
                Quantity:  int32(data.Quantity),
                OrderId:   data.OrderId,
            }

            resp, err := grpcClients.Inventory.ReserveInventory(ctx, req)
            if err != nil {
                return fmt.Errorf("failed to reserve inventory: %w", err)
            }

            data.ReservationId = resp.InventoryId
            log.Printf("Inventory reserved with ID: %s", resp.InventoryId)
            return nil
        }).
        Compensation(func(data *dtos.PlaceOrderSagaData) error {
            ctx := context.Background()

            log.Printf("Compensating Step 2: Releasing inventory reservation %s", data.ReservationId)

            req := &inventory.ReleaseInventoryRequest{
                InventoryId: data.ReservationId,
            }

            _, err := grpcClients.Inventory.ReleaseInventory(ctx, req)
            if err != nil {
                log.Printf("WARNING: Failed to release inventory: %v", err)
            }
            return nil
        })

    // Step 3: Process Payment (gRPC call)
    saga.AddStep().
        SetName("Process Payment").
        Action(func(data *dtos.PlaceOrderSagaData) error {
            ctx := context.Background()

            log.Printf("Step 3: Processing payment for amount %d", data.Amount)

            req := &payment.ChargePaymentRequest{
                OrderId: data.OrderId,
                Amount:  int32(data.Amount),
            }

            resp, err := grpcClients.Payment.ChargePayment(ctx, req)
            if err != nil {
                return fmt.Errorf("failed to process payment: %w", err)
            }

            data.TransactionId = resp.PaymentId
            log.Printf("Payment processed with transaction ID: %s", resp.PaymentId)
            return nil
        }).
        Compensation(func(data *dtos.PlaceOrderSagaData) error {
            ctx := context.Background()

            log.Printf("Compensating Step 3: Refunding payment %s", data.TransactionId)

            req := &payment.RefundPaymentRequest{
                PaymentId: data.TransactionId,
            }

            _, err := grpcClients.Payment.RefundPayment(ctx, req)
            if err != nil {
                log.Printf("WARNING: Failed to refund payment: %v", err)
            }
            return nil
        })

    // Step 4: Publish Order Created Event to Kafka
    saga.AddStep().
        SetName("Publish Order Created").
        Action(func(data *dtos.PlaceOrderSagaData) error {
            ctx := context.Background()

            log.Printf("Step 4: Publishing OrderCreated event for order %s", data.OrderId)

            event := events.OrderCreatedEvent{
                OrderId:       data.OrderId,
                ProductId:     data.ProductId,
                Quantity:      int32(data.Quantity),
                Amount:        int32(data.Amount),
                Status:        string(models.OrderStatusCreated),
                ReservationId: data.ReservationId,
                TransactionId: data.TransactionId,
            }

            payload, err := json.Marshal(event)
            if err != nil {
                return fmt.Errorf("failed to marshal event: %w", err)
            }

            err = producer.Publish(ctx, "order.created", []byte(data.OrderId), payload)
            if err != nil {
                fmt.Println("error while producing", err)
            }
            return err
        }).
        Compensation(func(data *dtos.PlaceOrderSagaData) error {
            ctx := context.Background()

            log.Printf("Compensating Step 4: Publishing OrderFailed event for order %s", data.OrderId)

            event := events.OrderCreationFailedEvent{
                OrderId:       data.OrderId,
                FailureReason: "Failed to create order",
            }

            payload, err := json.Marshal(event)
            if err != nil {
                log.Printf("WARNING: Failed to marshal compensation event: %v", err)
                return nil
            }

            _ = producer.Publish(ctx, "order.failed", []byte(data.OrderId), payload)
            return nil
        })

    return saga
}
