package otel

import (
	"context"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
)

type SetupPayload struct {
	ServiceName    string
	ServiceVersion string
}

func SetupOtelSDK(payload SetupPayload) (*trace.TracerProvider, error) {
	ctx := context.Background()

	exporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpoint("localhost:4318"),
		otlptracehttp.WithInsecure(),
	)
	if err != nil {
		return nil, err
	}

	// Use BatchSpanProcessor for better performance
	spanProcessor := trace.NewBatchSpanProcessor(exporter,
		trace.WithBatchTimeout(5*time.Second),
	)

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(payload.ServiceName),
			semconv.ServiceVersion(payload.ServiceVersion),
		),
	)
	if err != nil {
		return nil, err
	}

	tp := trace.NewTracerProvider(
		trace.WithSpanProcessor(spanProcessor),
		trace.WithResource(res),
		trace.WithSampler(trace.AlwaysSample()), // Configure sampling as needed
	)

	otel.SetTracerProvider(tp)

	// Set up propagator for distributed tracing (CRITICAL!)
	// the below code was extra do R&D why it is needed.
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return tp, nil
}
