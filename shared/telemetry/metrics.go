package telemetry

import (
	"context"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type instruments struct {
	httpRequestDuration metric.Float64Histogram
	httpRequestActive   metric.Int64UpDownCounter
	httpRequestBodySize metric.Int64Histogram

	ordersCreated    metric.Int64Counter
	ordersFailed     metric.Int64Counter
	sagaDuration     metric.Float64Histogram
	sagaActive       metric.Int64UpDownCounter
	sagaCompensation metric.Int64Counter

	inventoryReservationDuration metric.Float64Histogram
	inventoryReservation         metric.Int64Counter
	inventoryRelease             metric.Int64Counter

	paymentChargeDuration metric.Float64Histogram
	paymentCharge         metric.Int64Counter
	paymentRefund         metric.Int64Counter

	messagingPublishDuration metric.Float64Histogram
	messagingPublish         metric.Int64Counter
}

var (
	metricState struct {
		once sync.Once
		inst instruments
	}
)

func initInstruments() {
	metricState.once.Do(func() {
		meter := otel.Meter("shared/telemetry")
		inst := &metricState.inst

		inst.httpRequestDuration, _ = meter.Float64Histogram("http.server.request.duration",
			metric.WithUnit("s"),
		)
		inst.httpRequestActive, _ = meter.Int64UpDownCounter("http.server.request.active",
			metric.WithUnit("{request}"),
		)
		inst.httpRequestBodySize, _ = meter.Int64Histogram("http.server.request.body.size",
			metric.WithUnit("By"),
		)

		inst.ordersCreated, _ = meter.Int64Counter("orders.created")
		inst.ordersFailed, _ = meter.Int64Counter("orders.failed")
		inst.sagaDuration, _ = meter.Float64Histogram("saga.duration", metric.WithUnit("s"))
		inst.sagaActive, _ = meter.Int64UpDownCounter("saga.active")
		inst.sagaCompensation, _ = meter.Int64Counter("saga.compensation")

		inst.inventoryReservationDuration, _ = meter.Float64Histogram(
			"inventory.reservation.duration", metric.WithUnit("s"),
		)
		inst.inventoryReservation, _ = meter.Int64Counter("inventory.reservation")
		inst.inventoryRelease, _ = meter.Int64Counter("inventory.release")

		inst.paymentChargeDuration, _ = meter.Float64Histogram(
			"payment.charge.duration", metric.WithUnit("s"),
		)
		inst.paymentCharge, _ = meter.Int64Counter("payment.charge")
		inst.paymentRefund, _ = meter.Int64Counter("payment.refund")

		inst.messagingPublishDuration, _ = meter.Float64Histogram(
			"messaging.publish.duration", metric.WithUnit("s"),
		)
		inst.messagingPublish, _ = meter.Int64Counter("messaging.publish")
	})
}

func outcome(success bool) string {
	if success {
		return "success"
	}
	return "failure"
}

func HTTPRequestStarted(ctx context.Context) {
	initInstruments()
	if metricState.inst.httpRequestActive != nil {
		metricState.inst.httpRequestActive.Add(ctx, 1)
	}
}

func HTTPRequestFinished(ctx context.Context) {
	initInstruments()
	if metricState.inst.httpRequestActive != nil {
		metricState.inst.httpRequestActive.Add(ctx, -1)
	}
}

func RecordHTTPRequest(ctx context.Context, method, route string, statusCode int, duration time.Duration, bodySize int64) {
	initInstruments()
	attrs := metric.WithAttributes(
		attribute.String("http.request.method", method),
		attribute.String("http.route", route),
		attribute.Int("http.response.status_code", statusCode),
	)
	if metricState.inst.httpRequestDuration != nil {
		metricState.inst.httpRequestDuration.Record(ctx, duration.Seconds(), attrs)
	}
	if bodySize >= 0 && metricState.inst.httpRequestBodySize != nil {
		metricState.inst.httpRequestBodySize.Record(ctx, bodySize, metric.WithAttributes(
			attribute.String("http.request.method", method),
			attribute.String("http.route", route),
		))
	}
}

func RecordOrderCreated(ctx context.Context) {
	initInstruments()
	if metricState.inst.ordersCreated != nil {
		metricState.inst.ordersCreated.Add(ctx, 1)
	}
}

func RecordOrderFailed(ctx context.Context) {
	initInstruments()
	if metricState.inst.ordersFailed != nil {
		metricState.inst.ordersFailed.Add(ctx, 1)
	}
}

func RecordSagaDuration(ctx context.Context, duration time.Duration) {
	initInstruments()
	if metricState.inst.sagaDuration != nil {
		metricState.inst.sagaDuration.Record(ctx, duration.Seconds())
	}
}

func SagaStarted(ctx context.Context) {
	initInstruments()
	if metricState.inst.sagaActive != nil {
		metricState.inst.sagaActive.Add(ctx, 1)
	}
}

func SagaFinished(ctx context.Context) {
	initInstruments()
	if metricState.inst.sagaActive != nil {
		metricState.inst.sagaActive.Add(ctx, -1)
	}
}

func RecordSagaCompensation(ctx context.Context, operation string, success bool) {
	initInstruments()
	if metricState.inst.sagaCompensation != nil {
		metricState.inst.sagaCompensation.Add(ctx, 1, metric.WithAttributes(
			attribute.String("saga.name", "place_order_saga"),
			attribute.String("operation", operation),
			attribute.String("outcome", outcome(success)),
		))
	}
}

func RecordInventoryReservation(ctx context.Context, duration time.Duration, success bool) {
	initInstruments()
	attrs := metric.WithAttributes(attribute.String("outcome", outcome(success)))
	if metricState.inst.inventoryReservationDuration != nil {
		metricState.inst.inventoryReservationDuration.Record(ctx, duration.Seconds(), attrs)
	}
	if metricState.inst.inventoryReservation != nil {
		metricState.inst.inventoryReservation.Add(ctx, 1, attrs)
	}
}

func RecordInventoryRelease(ctx context.Context, success bool) {
	initInstruments()
	if metricState.inst.inventoryRelease != nil {
		metricState.inst.inventoryRelease.Add(ctx, 1, metric.WithAttributes(
			attribute.String("outcome", outcome(success)),
		))
	}
}

func RecordPaymentCharge(ctx context.Context, duration time.Duration, success bool) {
	initInstruments()
	attrs := metric.WithAttributes(attribute.String("outcome", outcome(success)))
	if metricState.inst.paymentChargeDuration != nil {
		metricState.inst.paymentChargeDuration.Record(ctx, duration.Seconds(), attrs)
	}
	if metricState.inst.paymentCharge != nil {
		metricState.inst.paymentCharge.Add(ctx, 1, attrs)
	}
}

func RecordPaymentRefund(ctx context.Context, success bool) {
	initInstruments()
	if metricState.inst.paymentRefund != nil {
		metricState.inst.paymentRefund.Add(ctx, 1, metric.WithAttributes(
			attribute.String("outcome", outcome(success)),
		))
	}
}

func RecordKafkaPublish(ctx context.Context, topic string, duration time.Duration, success bool) {
	initInstruments()
	attrs := metric.WithAttributes(
		attribute.String("messaging.destination.name", topic),
		attribute.String("outcome", outcome(success)),
	)
	if metricState.inst.messagingPublishDuration != nil {
		metricState.inst.messagingPublishDuration.Record(ctx, duration.Seconds(), attrs)
	}
	if metricState.inst.messagingPublish != nil {
		metricState.inst.messagingPublish.Add(ctx, 1, attrs)
	}
}
