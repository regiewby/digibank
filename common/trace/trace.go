package trace

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"strings"

	"github.com/regiewby/digibank/common/slog"
)

const (
	HeaderRequestID = "X-Request-ID"
	HeaderTraceID   = "X-Trace-ID"
)

type requestIDKey struct{}
type traceIDKey struct{}

// NewID generates a random UUID v4 identifier.
func NewID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "00000000-0000-4000-8000-000000000000"
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16],
	)
}

// WithRequestID stores requestID in ctx.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, requestIDKey{}, requestID)
}

// RequestIDFromContext returns the request ID stored in ctx, or "" if absent.
func RequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if id, ok := ctx.Value(requestIDKey{}).(string); ok {
		return id
	}
	return ""
}

// WithTraceID stores traceID in ctx.
func WithTraceID(ctx context.Context, traceID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, traceIDKey{}, traceID)
}

// TraceIDFromContext returns the trace ID stored in ctx, or "" if absent.
func TraceIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if id, ok := ctx.Value(traceIDKey{}).(string); ok {
		return id
	}
	return ""
}

// EnrichContext ensures both requestID and traceID are populated (generating
// UUID v4 values when empty), stores them in ctx, and attaches them to the
// context's common/slog logger so all downstream logs include them automatically.
func EnrichContext(ctx context.Context, requestID, traceID string) (context.Context, string, string) {
	if ctx == nil {
		ctx = context.Background()
	}
	requestID = strings.TrimSpace(requestID)
	if requestID == "" {
		requestID = NewID()
	}
	traceID = strings.TrimSpace(traceID)
	if traceID == "" {
		traceID = requestID
	}

	ctx = WithRequestID(ctx, requestID)
	ctx = WithTraceID(ctx, traceID)
	ctx = slog.WithFields(ctx,
		slog.TagRequestID, requestID,
		slog.TagTraceID, traceID,
	)
	return ctx, requestID, traceID
}

// FromHTTPRequest extracts or generates X-Request-ID and X-Trace-ID from req,
// echoes them on w (if non-nil), enriches req.Context() with both IDs and
// common/slog fields, and returns the updated *http.Request.
//
// In Gin middleware:
//
//	func RequestTrace() gin.HandlerFunc {
//		return func(c *gin.Context) {
//			c.Request = trace.FromHTTPRequest(c.Request, c.Writer)
//			c.Next()
//		}
//	}
func FromHTTPRequest(req *http.Request, w http.ResponseWriter) *http.Request {
	reqID := req.Header.Get(HeaderRequestID)
	traceID := req.Header.Get(HeaderTraceID)

	ctx, reqID, traceID := EnrichContext(req.Context(), reqID, traceID)
	if w != nil {
		w.Header().Set(HeaderRequestID, reqID)
		w.Header().Set(HeaderTraceID, traceID)
	}
	return req.WithContext(ctx)
}

// HTTPMiddleware is a standard net/http middleware that attaches request_id
// and trace_id to every incoming request context and response headers.
func HTTPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, FromHTTPRequest(r, w))
	})
}

// InjectHTTPHeaders copies trace_id (and request_id if present) from ctx onto
// outgoing HTTP request headers for cross-service propagation.
func InjectHTTPHeaders(ctx context.Context, h http.Header) {
	if h == nil {
		return
	}
	if traceID := TraceIDFromContext(ctx); traceID != "" {
		h.Set(HeaderTraceID, traceID)
	}
	if reqID := RequestIDFromContext(ctx); reqID != "" {
		h.Set(HeaderRequestID, reqID)
	}
}
