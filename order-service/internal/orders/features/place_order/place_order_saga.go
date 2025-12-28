package place_order

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"order-service/internal/orders/features/place_order/dtos"
	"order-service/internal/shared/sec"
	"order-service/pkg/kafka"
)

const PlaceOrderReplyTopic = "orders.place_order.reply"

func NewPlaceOrderSaga(producer *kafka.Producer) sec.Saga[*dtos.PlaceOrderSagaData] {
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

	// Step 2: Reserve Inventory
	saga.AddStep().
		SetName("Reserve Inventory").
		Action(func(data *dtos.PlaceOrderSagaData) error {
			log.Printf("Step 2: Reserving inventory for product %s", data.ProductId)
			// Simulate inventory reservation
			return nil
		}).
		Compensation(func(data *dtos.PlaceOrderSagaData) error {
			log.Printf("Compensating Step 2: Releasing inventory for product %s", data.ProductId)
			return nil
		})

	// Step 3: Process Payment
	saga.AddStep().
		SetName("Process Payment").
		Action(func(data *dtos.PlaceOrderSagaData) error {
			log.Printf("Step 3: Processing payment for amount %d", data.Amount)
			// Simulate payment processing
			return nil
		})

	// Step 4: Publish Order Created Event to Kafka
	saga.AddStep().
		SetName("Publish Order Created").
		Action(func(data *dtos.PlaceOrderSagaData) error {
			log.Printf("Step 4: Publishing OrderCreated event to Kafka for order %s", data.OrderId)

			event := map[string]any{
				"order_id":   data.OrderId,
				"product_id": data.ProductId,
				"quantity":   data.Quantity,
				"amount":     data.Amount,
				"status":     "Created",
			}

			payload, err := json.Marshal(event)
			if err != nil {
				return fmt.Errorf("failed to marshal event: %w", err)
			}

			return producer.Publish(context.Background(), "order-created", []byte(data.OrderId), payload)
		})

	return saga
}
