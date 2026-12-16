package telemetry

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestSetupTestEnvironment(t *testing.T) {
	tel, err := Setup(context.Background(), Config{
		ServiceName: "test-service",
		Environment: "test",
	})
	if err != nil {
		t.Fatalf("Setup returned error: %v", err)
	}
	if tel.Logger == nil || tel.Tracer == nil {
		t.Fatal("expected logger and tracer")
	}
	if err := tel.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown returned error: %v", err)
	}
}

func TestHTTPMiddlewareCreatesServerSpan(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(provider)
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	handler := HTTPMiddleware(http.MethodPost, "/orders", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))

	req := httptest.NewRequest(http.MethodPost, "/orders", nil)
	req.Host = "order-service:8080"
	handler.ServeHTTP(httptest.NewRecorder(), req)

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("got %d spans, want 1", len(spans))
	}
	span := spans[0]
	if span.Name() != "POST /orders" {
		t.Errorf("got span name %q, want %q", span.Name(), "POST /orders")
	}
	attrs := map[string]string{}
	for _, attr := range span.Attributes() {
		attrs[string(attr.Key)] = attr.Value.Emit()
	}
	if attrs["http.request.method"] != "POST" {
		t.Errorf("got method %q", attrs["http.request.method"])
	}
	if attrs["http.route"] != "/orders" {
		t.Errorf("got route %q", attrs["http.route"])
	}
	if attrs["http.response.status_code"] != "201" {
		t.Errorf("got status %q", attrs["http.response.status_code"])
	}
	if attrs["server.address"] != "order-service:8080" {
		t.Errorf("got server address %q", attrs["server.address"])
	}
}

func TestGRPCAndKafkaPropagationHelpers(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(provider)
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	ctx, span := StartClientSpan(context.Background(), "Reserve Inventory")
	defer span.End()

	grpcCtx := InjectGRPCContext(ctx)
	extracted := ExtractGRPCContext(grpcCtx)
	if traceParent := TraceParent(extracted); traceParent == "" {
		t.Fatal("expected traceparent to propagate through gRPC metadata")
	}

	headers := InjectKafkaHeaders(ctx)
	if headers["traceparent"] == "" {
		t.Fatal("expected traceparent in Kafka headers")
	}

	orderCtx := WithOrderContext(ctx, "order-1", "product-1", 2, 100)
	if got := OrderFromContext(orderCtx).OrderID; got != "order-1" {
		t.Errorf("got order id %q, want order-1", got)
	}
}
