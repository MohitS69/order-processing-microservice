package consumer

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"testing"

	"shared/events"

	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/plugin/kotel"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func TestHandleRecordCreatesProcessSpan(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(provider)
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	parentCtx, parentSpan := provider.Tracer("test").Start(context.Background(), "order.created receive")
	parentSpanCtx := parentSpan.SpanContext()

	payload, err := json.Marshal(events.OrderCreatedEvent{OrderId: "order-1", ProductId: "product-1", Quantity: 2, Amount: 100})
	if err != nil {
		t.Fatal(err)
	}
	record := &kgo.Record{
		Topic:   "order.created",
		Value:   payload,
		Context: parentCtx,
	}

	c := &Consumer{
		topic:  "order.created",
		tracer: kotel.NewTracer(kotel.TracerProvider(provider)),
		logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	c.handleRecord(context.Background(), record)
	parentSpan.End()

	var processSpan sdktrace.ReadOnlySpan
	for _, span := range recorder.Ended() {
		if span.Name() == "order.created process" {
			processSpan = span
		}
	}
	if processSpan == nil {
		t.Fatal("expected process span")
	}
	if processSpan.SpanKind() != trace.SpanKindConsumer {
		t.Errorf("got span kind %v, want consumer", processSpan.SpanKind())
	}
	if processSpan.Parent().SpanID() != parentSpanCtx.SpanID() {
		t.Error("process span was not parented to the receive span context")
	}
	attrs := map[string]string{}
	for _, attr := range processSpan.Attributes() {
		attrs[string(attr.Key)] = attr.Value.Emit()
	}
	if attrs["messaging.system"] != "kafka" {
		t.Errorf("got messaging.system %q", attrs["messaging.system"])
	}
}
