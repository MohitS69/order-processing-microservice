package place_order

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"order-service/internal/orders/features/place_order/dtos"
	"order-service/internal/orders/models"
	"order-service/internal/shared/sec"
	"order-service/pkg/grpc"
	"order-service/pkg/kafka"
	"shared/events"
	"shared/proto/inventory"
	"shared/proto/payment"
	"shared/telemetry"

	"go.opentelemetry.io/otel/attribute"
)

const PlaceOrderReplyTopic = "orders.place_order.reply"

func NewPlaceOrderSaga(
	producer *kafka.Producer,
	grpcClients *grpc.Clients,
) sec.Saga[*dtos.PlaceOrderSagaData] {
	saga := sec.NewSaga[*dtos.PlaceOrderSagaData]("place_order_saga", PlaceOrderReplyTopic)

	saga.AddStep().
		SetName("Create Order").
		Action(func(ctx context.Context, data *dtos.PlaceOrderSagaData) error {
			slog.InfoContext(ctx, "Creating order", "order_id", data.OrderId)
			ctx, span := telemetry.StartInternalSpan(ctx, "Create Order",
				attribute.String("order.id", data.OrderId),
				attribute.String("product.id", data.ProductId),
				attribute.Int("order.quantity", data.Quantity),
				attribute.Int("order.amount", data.Amount),
			)
			defer span.End()

			data.Status = string(models.OrderStatusCreated)
			telemetry.AddEvent(ctx, "order.created")
			return nil
		}).
		Compensation(func(ctx context.Context, data *dtos.PlaceOrderSagaData) error {
			slog.InfoContext(ctx, "Compensating step 1: rejecting order", "order_id", data.OrderId)
			data.Status = string(models.OrderStatusRejected)
			return nil
		})

	saga.AddStep().
		SetName("Reserve Inventory").
		Action(func(ctx context.Context, data *dtos.PlaceOrderSagaData) error {
			slog.InfoContext(ctx, "Reserving inventory", "order_id", data.OrderId, "product_id", data.ProductId)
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
			slog.InfoContext(ctx, "Inventory reserved", "order_id", data.OrderId, "inventory_id", resp.InventoryId)
			return nil
		}).
		Compensation(func(ctx context.Context, data *dtos.PlaceOrderSagaData) error {
			slog.InfoContext(ctx, "Compensating step 2: releasing inventory reservation",
				"order_id", data.OrderId, "inventory_id", data.ReservationId)
			ctx = telemetry.WithCompensation(ctx, "release_inventory")
			req := &inventory.ReleaseInventoryRequest{InventoryId: data.ReservationId}
			if _, err := grpcClients.Inventory.ReleaseInventory(ctx, req); err != nil {
				slog.WarnContext(ctx, "Failed to release inventory", "order_id", data.OrderId, "error", err)
			}
			return nil
		})

	saga.AddStep().
		SetName("Process Payment").
		Action(func(ctx context.Context, data *dtos.PlaceOrderSagaData) error {
			slog.InfoContext(ctx, "Processing payment", "order_id", data.OrderId, "amount", data.Amount)
			req := &payment.ChargePaymentRequest{
				OrderId: data.OrderId,
				Amount:  int32(data.Amount),
			}
			resp, err := grpcClients.Payment.ChargePayment(ctx, req)
			if err != nil {
				return fmt.Errorf("failed to process payment: %w", err)
			}
			data.TransactionId = resp.PaymentId
			slog.InfoContext(ctx, "Payment processed", "order_id", data.OrderId, "payment_id", resp.PaymentId)
			return nil
		}).
		Compensation(func(ctx context.Context, data *dtos.PlaceOrderSagaData) error {
			slog.InfoContext(ctx, "Compensating step 3: refunding payment",
				"order_id", data.OrderId, "payment_id", data.TransactionId)
			ctx = telemetry.WithCompensation(ctx, "refund_payment")
			req := &payment.RefundPaymentRequest{PaymentId: data.TransactionId}
			if _, err := grpcClients.Payment.RefundPayment(ctx, req); err != nil {
				slog.WarnContext(ctx, "Failed to refund payment", "order_id", data.OrderId, "error", err)
			}
			return nil
		})

	saga.AddStep().
		SetName("Publish Order Created").
		Action(func(ctx context.Context, data *dtos.PlaceOrderSagaData) error {
			slog.InfoContext(ctx, "Publishing OrderCreated event", "order_id", data.OrderId)
			ctx, span := telemetry.StartProducerSpan(ctx, "Publish OrderCreated", OrderCreatedTopic, data.OrderId)
			defer span.End()

			event := events.OrderCreatedEvent{
				OrderId:       data.OrderId,
				ProductId:     data.ProductId,
				Quantity:      int32(data.Quantity),
				Amount:        int32(data.Amount),
				Status:        data.Status,
				ReservationId: data.ReservationId,
				TransactionId: data.TransactionId,
			}
			payload, err := json.Marshal(event)
			if err != nil {
				telemetry.RecordSpanError(span, err)
				return fmt.Errorf("failed to marshal event: %w", err)
			}
			err = producer.Publish(ctx, OrderCreatedTopic, []byte(data.OrderId), payload)
			if err != nil {
				telemetry.RecordSpanError(span, err)
				return err
			}
			return nil
		})

	saga.SetFailureCompensation(func(ctx context.Context, data *dtos.PlaceOrderSagaData, cause error) error {
		slog.WarnContext(ctx, "Publishing OrderCreationFailed event", "order_id", data.OrderId, "error", cause)
		ctx = telemetry.WithCompensation(ctx, "publish_order_failed")
		ctx, span := telemetry.StartProducerSpan(ctx, "Publish OrderCreationFailed", OrderFailedTopic, data.OrderId,
			attribute.Bool("saga.compensation", true),
			attribute.String("compensation.operation", "publish_order_failed"),
			attribute.String("error.type", telemetry.ErrorType(cause)),
		)
		defer span.End()
		telemetry.AddEvent(ctx, "saga.compensation.started")

		event := events.OrderCreationFailedEvent{
			OrderId:       data.OrderId,
			FailureReason: cause.Error(),
		}
		payload, err := json.Marshal(event)
		if err != nil {
			telemetry.RecordSpanError(span, err)
			telemetry.RecordSagaCompensation(ctx, "publish_order_failed", false)
			return err
		}
		err = producer.Publish(ctx, OrderFailedTopic, []byte(data.OrderId), payload)
		if err != nil {
			telemetry.RecordSpanError(span, err)
			telemetry.RecordSagaCompensation(ctx, "publish_order_failed", false)
			return err
		}
		telemetry.AddEvent(ctx, "saga.compensation.completed")
		telemetry.RecordSagaCompensation(ctx, "publish_order_failed", true)
		return nil
	})

	return saga
}
