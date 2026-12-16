package telemetry

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/url"
	"os"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/runtime"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/exporters/stdout/stdoutmetric"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/log"
	"go.opentelemetry.io/otel/log/global"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

type Config struct {
	ServiceName    string
	ServiceVersion string
	Environment    string
	OTLPEndpoint   string
	OTLPInsecure   bool
	Stdout         bool
	LogLevel       slog.Level
}

type Telemetry struct {
	Logger *slog.Logger
	Tracer trace.Tracer
	fns    []func(context.Context) error
}

func Setup(ctx context.Context, cfg Config) (*Telemetry, error) {
	if cfg.ServiceName == "" {
		cfg.ServiceName = "service"
	}
	if cfg.Environment == "" {
		cfg.Environment = "development"
	}

	tel := &Telemetry{}
	shutdown := func(ctx context.Context) error {
		var err error
		for i := len(tel.fns) - 1; i >= 0; i-- {
			err = errors.Join(err, tel.fns[i](ctx))
		}
		tel.fns = nil
		return err
	}
	handleErr := func(err error) (*Telemetry, error) {
		return nil, errors.Join(err, shutdown(ctx))
	}

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	res, err := resource.New(ctx,
		resource.WithFromEnv(),
		resource.WithTelemetrySDK(),
		resource.WithAttributes(
			attribute.String("service.name", cfg.ServiceName),
			attribute.String("service.version", cfg.ServiceVersion),
			attribute.String("deployment.environment", cfg.Environment),
		),
	)
	if err != nil {
		return handleErr(err)
	}

	if cfg.Environment == "test" {
		tracerProvider := sdktrace.NewTracerProvider(sdktrace.WithResource(res))
		tel.fns = append(tel.fns, tracerProvider.Shutdown)
		otel.SetTracerProvider(tracerProvider)
		tel.Tracer = tracerProvider.Tracer(cfg.ServiceName)

		meterProvider := sdkmetric.NewMeterProvider(sdkmetric.WithResource(res))
		tel.fns = append(tel.fns, meterProvider.Shutdown)
		otel.SetMeterProvider(meterProvider)

		discard := slog.New(slog.NewTextHandler(io.Discard, nil))
		slog.SetDefault(discard)
		tel.Logger = discard
		return tel, nil
	}

	tracerProvider, err := newTraceProvider(ctx, res, cfg)
	if err != nil {
		return handleErr(err)
	}
	tel.fns = append(tel.fns, tracerProvider.Shutdown)
	otel.SetTracerProvider(tracerProvider)
	tel.Tracer = tracerProvider.Tracer(cfg.ServiceName)

	meterProvider, err := newMeterProvider(ctx, res, cfg)
	if err != nil {
		return handleErr(err)
	}
	tel.fns = append(tel.fns, meterProvider.Shutdown)
	otel.SetMeterProvider(meterProvider)

	if err := runtime.Start(runtime.WithMeterProvider(meterProvider)); err != nil {
		return handleErr(err)
	}

	var logProvider log.LoggerProvider
	if cfg.OTLPEndpoint != "" {
		logExporter, err := otlploghttp.New(ctx, logExporterOptions(cfg)...)
		if err != nil {
			return handleErr(err)
		}
		provider := sdklog.NewLoggerProvider(
			sdklog.WithProcessor(sdklog.NewBatchProcessor(logExporter)),
			sdklog.WithResource(res),
		)
		logProvider = provider
		tel.fns = append(tel.fns, provider.Shutdown)
		global.SetLoggerProvider(provider)
	}

	logger := newLogger(cfg, logProvider)
	slog.SetDefault(logger)
	tel.Logger = logger

	initInstruments()
	return tel, nil
}

func (t *Telemetry) Shutdown(ctx context.Context) error {
	if t == nil {
		return nil
	}
	var err error
	for i := len(t.fns) - 1; i >= 0; i-- {
		err = errors.Join(err, t.fns[i](ctx))
	}
	t.fns = nil
	return err
}

func newTraceProvider(ctx context.Context, res *resource.Resource, cfg Config) (*sdktrace.TracerProvider, error) {
	options := []sdktrace.TracerProviderOption{
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.AlwaysSample())),
	}

	if cfg.OTLPEndpoint != "" {
		exporter, err := otlptracehttp.New(ctx, traceExporterOptions(cfg)...)
		if err != nil {
			return nil, err
		}
		options = append(options, sdktrace.WithBatcher(exporter))
	}

	if cfg.Stdout {
		exporter, err := stdouttrace.New(stdouttrace.WithWriter(os.Stdout))
		if err != nil {
			return nil, err
		}
		options = append(options, sdktrace.WithBatcher(exporter))
	}

	return sdktrace.NewTracerProvider(options...), nil
}

func newMeterProvider(ctx context.Context, res *resource.Resource, cfg Config) (*sdkmetric.MeterProvider, error) {
	options := []sdkmetric.Option{sdkmetric.WithResource(res)}

	if cfg.OTLPEndpoint != "" {
		exporter, err := otlpmetrichttp.New(ctx, metricExporterOptions(cfg)...)
		if err != nil {
			return nil, err
		}
		options = append(options, sdkmetric.WithReader(
			sdkmetric.NewPeriodicReader(exporter, sdkmetric.WithInterval(5*time.Second)),
		))
	}

	if cfg.Stdout {
		exporter, err := stdoutmetric.New(stdoutmetric.WithWriter(os.Stdout))
		if err != nil {
			return nil, err
		}
		options = append(options, sdkmetric.WithReader(
			sdkmetric.NewPeriodicReader(exporter, sdkmetric.WithInterval(5*time.Second)),
		))
	}

	return sdkmetric.NewMeterProvider(options...), nil
}

func parseOTLPEndpoint(rawURL string) (string, bool) {
	u, err := url.Parse(rawURL)
	if err == nil && u.Host != "" {
		return u.Host, u.Scheme != "https"
	}
	return rawURL, false
}

func traceExporterOptions(cfg Config) []otlptracehttp.Option {
	host, insecure := parseOTLPEndpoint(cfg.OTLPEndpoint)
	options := []otlptracehttp.Option{
		otlptracehttp.WithEndpoint(host),
		otlptracehttp.WithURLPath("/v1/traces"),
	}
	if cfg.OTLPInsecure || insecure {
		options = append(options, otlptracehttp.WithInsecure())
	}
	return options
}

func metricExporterOptions(cfg Config) []otlpmetrichttp.Option {
	host, insecure := parseOTLPEndpoint(cfg.OTLPEndpoint)
	options := []otlpmetrichttp.Option{
		otlpmetrichttp.WithEndpoint(host),
		otlpmetrichttp.WithURLPath("/v1/metrics"),
	}
	if cfg.OTLPInsecure || insecure {
		options = append(options, otlpmetrichttp.WithInsecure())
	}
	return options
}

func logExporterOptions(cfg Config) []otlploghttp.Option {
	host, insecure := parseOTLPEndpoint(cfg.OTLPEndpoint)
	options := []otlploghttp.Option{
		otlploghttp.WithEndpoint(host),
		otlploghttp.WithURLPath("/v1/logs"),
	}
	if cfg.OTLPInsecure || insecure {
		options = append(options, otlploghttp.WithInsecure())
	}
	return options
}
