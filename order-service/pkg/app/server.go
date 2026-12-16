package app

import (
	"log/slog"
	"net/http"
	"shared/telemetry"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/trace"
)

func NewGinEngine(logger *slog.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(TelemetryMiddleware(logger))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	return router
}

func TelemetryMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		method := c.Request.Method
		route := c.FullPath()
		if route == "" {
			route = c.Request.URL.Path
		}

		ctx := telemetry.ExtractHTTPContext(c.Request.Context(), c.Request.Header)
		var span trace.Span
		if method == http.MethodPost && route == "/" {
			ctx, span = telemetry.StartHTTPServerSpan(ctx, method, route, c.Request.Host)
		}
		c.Request = c.Request.WithContext(ctx)
		telemetry.HTTPRequestStarted(ctx)

		c.Next()

		status := c.Writer.Status()
		duration := time.Since(start)
		if span != nil {
			telemetry.EndHTTPServerSpan(span, status)
		}
		telemetry.RecordHTTPRequest(ctx, method, route, status, duration, c.Request.ContentLength)
		telemetry.HTTPRequestFinished(ctx)

		logger.InfoContext(ctx, "HTTP Request",
			"method", method,
			"route", route,
			"status", status,
			"latency", duration,
			"ip", c.ClientIP(),
		)
	}
}
