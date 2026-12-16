package telemetry

import (
	"net/http"
	"time"
)

func HTTPMiddleware(method, route string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := ExtractHTTPContext(r.Context(), r.Header)
		ctx, span := StartHTTPServerSpan(ctx, method, route, r.Host)
		HTTPRequestStarted(ctx)

		start := time.Now()
		writer := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(writer, r.WithContext(ctx))

		statusCode := writer.status
		if statusCode == 0 {
			statusCode = http.StatusOK
		}

		EndHTTPServerSpan(span, statusCode)
		HTTPRequestFinished(ctx)
		RecordHTTPRequest(ctx, method, route, statusCode, time.Since(start), r.ContentLength)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(statusCode int) {
	w.status = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *statusWriter) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(data)
}
