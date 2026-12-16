package telemetry

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/lmittmann/tint"
	"go.opentelemetry.io/contrib/bridges/otelslog"
	logpkg "go.opentelemetry.io/otel/log"
	"go.opentelemetry.io/otel/trace"
)

func newLogger(cfg Config, logProvider logpkg.LoggerProvider) *slog.Logger {
	var stdoutHandler slog.Handler
	if cfg.Environment == "development" {
		label := strings.ReplaceAll(cfg.ServiceName, "-", " ")
		prefix := fmt.Sprintf("%s[%s]\x1b[0m ", serviceColor(cfg.ServiceName), label)
		stdoutHandler = tint.NewHandler(newPrefixWriter(os.Stdout, prefix), &tint.Options{
			AddSource:  true,
			Level:      cfg.LogLevel,
			TimeFormat: time.Kitchen,
		})
	} else {
		stdoutHandler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			AddSource: true,
			Level:     cfg.LogLevel,
		})
	}

	handlers := []slog.Handler{stdoutHandler}
	if logProvider != nil {
		handlers = append(handlers, otelslog.NewHandler(cfg.ServiceName,
			otelslog.WithLoggerProvider(logProvider),
			otelslog.WithSource(true),
		))
	}

	return slog.New(traceContextHandler{
		next: multiHandler{handlers: handlers},
	})
}

func serviceColor(service string) string {
	switch service {
	case "auth-service":
		return "\x1b[36m"
	case "order-service":
		return "\x1b[32m"
	case "payment-service":
		return "\x1b[35m"
	case "inventory-service":
		return "\x1b[34m"
	case "delivery-service":
		return "\x1b[33m"
	}
	palette := []string{
		"\x1b[31m",
		"\x1b[32m",
		"\x1b[33m",
		"\x1b[34m",
		"\x1b[35m",
		"\x1b[36m",
	}
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(service))
	return palette[int(hash.Sum32())%len(palette)]
}

type prefixWriter struct {
	w         io.Writer
	prefix    []byte
	mu        sync.Mutex
	lineStart bool
}

func newPrefixWriter(w io.Writer, prefix string) *prefixWriter {
	return &prefixWriter{
		w:         w,
		prefix:    []byte(prefix),
		lineStart: true,
	}
}

func (p *prefixWriter) Write(data []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	total := 0
	for len(data) > 0 {
		if p.lineStart {
			n, err := p.w.Write(p.prefix)
			total += n
			if err != nil {
				return total, err
			}
			p.lineStart = false
		}
		idx := bytes.IndexByte(data, '\n')
		if idx == -1 {
			n, err := p.w.Write(data)
			total += n
			return total, err
		}
		n, err := p.w.Write(data[:idx+1])
		total += n
		if err != nil {
			return total, err
		}
		data = data[idx+1:]
		p.lineStart = true
	}
	return total, nil
}

type multiHandler struct {
	handlers []slog.Handler
}

func (h multiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, handler := range h.handlers {
		if handler.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

func (h multiHandler) Handle(ctx context.Context, record slog.Record) error {
	var errs []error
	for _, handler := range h.handlers {
		if handler.Enabled(ctx, record.Level) {
			errs = append(errs, handler.Handle(ctx, record))
		}
	}
	return errors.Join(errs...)
}

func (h multiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	handlers := make([]slog.Handler, len(h.handlers))
	for i, handler := range h.handlers {
		handlers[i] = handler.WithAttrs(attrs)
	}
	return multiHandler{handlers: handlers}
}

func (h multiHandler) WithGroup(name string) slog.Handler {
	handlers := make([]slog.Handler, len(h.handlers))
	for i, handler := range h.handlers {
		handlers[i] = handler.WithGroup(name)
	}
	return multiHandler{handlers: handlers}
}

type traceContextHandler struct {
	next slog.Handler
}

func (h traceContextHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h traceContextHandler) Handle(ctx context.Context, record slog.Record) error {
	spanContext := trace.SpanContextFromContext(ctx)
	if spanContext.IsValid() {
		record = record.Clone()
		record.AddAttrs(
			slog.String("trace_id", spanContext.TraceID().String()),
			slog.String("span_id", spanContext.SpanID().String()),
		)
	}
	return h.next.Handle(ctx, record)
}

func (h traceContextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return traceContextHandler{next: h.next.WithAttrs(attrs)}
}

func (h traceContextHandler) WithGroup(name string) slog.Handler {
	return traceContextHandler{next: h.next.WithGroup(name)}
}
