package middleware

import (
	"context"
	"net/http"
	"time"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/litegate/lite-gate/internal/logger"
)

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func wrapResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{ResponseWriter: w, status: http.StatusOK}
}

func (rw *responseWriter) WriteHeader(code int) {
	if rw.wroteHeader {
		return
	}
	rw.status = code
	rw.wroteHeader = true
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.wroteHeader {
		rw.WriteHeader(http.StatusOK)
	}
	return rw.ResponseWriter.Write(b)
}

// RequestLogger is a middleware that logs HTTP requests with structured logging
func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrapped := wrapResponseWriter(w)

		// Get request ID from chi middleware
		requestID := chimiddleware.GetReqID(r.Context())

		// Add request ID to context for downstream logging
		ctx := r.Context()
		if requestID != "" {
			ctx = withRequestID(ctx, requestID)
		}

		// Process request
		next.ServeHTTP(wrapped, r.WithContext(ctx))

		// Log after request completes
		duration := time.Since(start)

		// Build log attributes
		attrs := []any{
			"method", r.Method,
			"path", r.URL.Path,
			"status", wrapped.status,
			"duration_ms", duration.Milliseconds(),
			"ip", r.RemoteAddr,
		}

		if requestID != "" {
			attrs = append(attrs, "requestID", requestID)
		}

		if userID, ok := GetUserID(ctx); ok {
			attrs = append(attrs, "userID", userID.String())
		}

		// Log at appropriate level based on status
		if wrapped.status >= 500 {
			logger.Error("HTTP request", attrs...)
		} else if wrapped.status >= 400 {
			logger.Warn("HTTP request", attrs...)
		} else {
			logger.Info("HTTP request", attrs...)
		}
	})
}

// withRequestID adds request ID to context
func withRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, logger.RequestIDKey, requestID)
}
