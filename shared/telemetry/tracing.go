package telemetry

import (
	"context"
	"fmt"
	"net/http"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/baggage"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const instrumentationScope = "shared/telemetry"

func Tracer() trace.Tracer {
	return otel.Tracer(instrumentationScope)
}

func StartHTTPServerSpan(ctx context.Context, method, route, serverAddress string) (context.Context, trace.Span) {
	return Tracer().Start(ctx, method+" "+route,
		trace.WithSpanKind(trace.SpanKindServer),
		trace.WithAttributes(
			attribute.String("http.request.method", method),
			attribute.String("http.route", route),
			attribute.String("server.address", serverAddress),
		),
	)
}

func EndHTTPServerSpan(span trace.Span, statusCode int) {
	span.SetAttributes(attribute.Int("http.response.status_code", statusCode))
	if statusCode >= http.StatusInternalServerError {
		span.AddEvent("exception", trace.WithAttributes(
			attribute.String("exception.type", "http_error"),
			attribute.Int("http.response.status_code", statusCode),
		))
		span.SetStatus(codes.Error, http.StatusText(statusCode))
	}
	span.End()
}

func StartInternalSpan(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	return Tracer().Start(ctx, name,
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(attrs...),
	)
}

func StartClientSpan(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	return Tracer().Start(ctx, name,
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(attrs...),
	)
}

func StartRPCServerSpan(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	return Tracer().Start(ctx, name,
		trace.WithSpanKind(trace.SpanKindServer),
		trace.WithAttributes(attrs...),
	)
}

func StartProducerSpan(ctx context.Context, name, topic, orderID string, extra ...attribute.KeyValue) (context.Context, trace.Span) {
	attrs := []attribute.KeyValue{
		attribute.String("messaging.system", "kafka"),
		attribute.String("messaging.destination.name", topic),
		attribute.String("messaging.operation.type", "publish"),
	}
	if orderID != "" {
		attrs = append(attrs, attribute.String("order.id", orderID))
	}
	attrs = append(attrs, extra...)
	return Tracer().Start(ctx, name,
		trace.WithSpanKind(trace.SpanKindProducer),
		trace.WithAttributes(attrs...),
	)
}

func AddEvent(ctx context.Context, name string, attrs ...attribute.KeyValue) {
	span := trace.SpanFromContext(ctx)
	if span.IsRecording() {
		span.AddEvent(name, trace.WithAttributes(attrs...))
	}
}

func EndSpan(span trace.Span, err error) {
	if err != nil {
		RecordSpanError(span, err)
	}
	span.End()
}

func ErrorType(err error) string {
	if err == nil {
		return ""
	}
	if st, ok := status.FromError(err); ok {
		return st.Code().String()
	}
	return fmt.Sprintf("%T", err)
}

func RecordSpanError(span trace.Span, err error) {
	if err == nil || span == nil {
		return
	}
	span.SetAttributes(attribute.String("error.type", ErrorType(err)))
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
}

func ExtractHTTPContext(ctx context.Context, header http.Header) context.Context {
	return otel.GetTextMapPropagator().Extract(ctx, propagation.HeaderCarrier(header))
}

func ExtractGRPCContext(ctx context.Context) context.Context {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx
	}
	carrier := propagation.MapCarrier{}
	for key, values := range md {
		if len(values) > 0 {
			carrier[key] = values[0]
		}
	}
	return otel.GetTextMapPropagator().Extract(ctx, carrier)
}

func InjectGRPCContext(ctx context.Context) context.Context {
	carrier := propagation.MapCarrier{}
	otel.GetTextMapPropagator().Inject(ctx, carrier)
	md, _ := metadata.FromOutgoingContext(ctx)
	newMD := md.Copy()
	for key, value := range carrier {
		newMD.Set(key, value)
	}
	return metadata.NewOutgoingContext(ctx, newMD)
}

func InjectKafkaHeaders(ctx context.Context) map[string]string {
	carrier := propagation.MapCarrier{}
	otel.GetTextMapPropagator().Inject(ctx, carrier)
	headers := make(map[string]string, len(carrier))
	for key, value := range carrier {
		headers[key] = value
	}
	return headers
}

func ExtractTraceParent(ctx context.Context, traceParent string) context.Context {
	if traceParent == "" {
		return ctx
	}
	carrier := propagation.MapCarrier{"traceparent": traceParent}
	return otel.GetTextMapPropagator().Extract(ctx, carrier)
}

func TraceParent(ctx context.Context) string {
	carrier := propagation.MapCarrier{}
	otel.GetTextMapPropagator().Inject(ctx, carrier)
	return carrier["traceparent"]
}

type orderContextKey struct{}

type OrderInfo struct {
	OrderID   string
	ProductID string
	Quantity  int
	Amount    int
}

func WithOrderContext(ctx context.Context, orderID, productID string, quantity, amount int) context.Context {
	info := OrderInfo{
		OrderID:   orderID,
		ProductID: productID,
		Quantity:  quantity,
		Amount:    amount,
	}
	ctx = context.WithValue(ctx, orderContextKey{}, info)

	bag := baggage.FromContext(ctx)
	members := []struct{ key, value string }{
		{"order.id", orderID},
		{"product.id", productID},
		{"order.quantity", fmt.Sprintf("%d", quantity)},
		{"order.amount", fmt.Sprintf("%d", amount)},
	}
	for _, item := range members {
		if item.value == "" {
			continue
		}
		member, err := baggage.NewMember(item.key, item.value)
		if err != nil {
			continue
		}
		bag, err = bag.SetMember(member)
		if err != nil {
			continue
		}
	}
	return baggage.ContextWithBaggage(ctx, bag)
}

func OrderFromContext(ctx context.Context) OrderInfo {
	if info, ok := ctx.Value(orderContextKey{}).(OrderInfo); ok {
		return info
	}
	bag := baggage.FromContext(ctx)
	return OrderInfo{
		OrderID:   bag.Member("order.id").Value(),
		ProductID: bag.Member("product.id").Value(),
	}
}

type compensationContextKey struct{}

func WithCompensation(ctx context.Context, operation string) context.Context {
	return context.WithValue(ctx, compensationContextKey{}, operation)
}

func CompensationFromContext(ctx context.Context) (string, bool) {
	operation, ok := ctx.Value(compensationContextKey{}).(string)
	return operation, ok && operation != ""
}
