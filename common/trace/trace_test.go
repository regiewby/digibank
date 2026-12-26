package trace_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/regiewby/digibank/common/slog"
	"github.com/regiewby/digibank/common/trace"
)

func TestEnrichContextAndSlogIntegration(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.Config{
		ServiceName: "identity-service",
		LogLevel:    2,
		LogFormat:   "cglsdebug",
		Output:      &buf,
	})

	ctx := slog.NewContext(context.Background(), logger)
	ctx, reqID, traceID := trace.EnrichContext(ctx, "", "")

	if reqID == "" || traceID == "" {
		t.Fatalf("expected generated IDs, got reqID=%q traceID=%q", reqID, traceID)
	}
	if reqID != traceID {
		t.Fatalf("expected traceID to default to reqID, got reqID=%q traceID=%q", reqID, traceID)
	}
	if trace.RequestIDFromContext(ctx) != reqID || trace.TraceIDFromContext(ctx) != traceID {
		t.Fatalf("context getters mismatch")
	}

	slog.FromContext(ctx).Info("handlers.signup", "request received")
	out := buf.String()
	if !strings.Contains(out, "request_id="+reqID) || !strings.Contains(out, "trace_id="+traceID) {
		t.Fatalf("expected log to contain request_id and trace_id, got:\n%s", out)
	}
}

func TestNilAndEmptyContextGuards(t *testing.T) {
	if trace.RequestIDFromContext(nil) != "" { //nolint:staticcheck // intentionally testing nil context guard
		t.Fatalf("expected empty request id for nil ctx")
	}
	if trace.TraceIDFromContext(nil) != "" { //nolint:staticcheck // intentionally testing nil context guard
		t.Fatalf("expected empty trace id for nil ctx")
	}
	if trace.RequestIDFromContext(context.Background()) != "" || trace.TraceIDFromContext(context.Background()) != "" {
		t.Fatalf("expected empty ids for plain background ctx")
	}

	ctx := trace.WithRequestID(nil, "r1") //nolint:staticcheck // intentionally testing nil context guard
	if trace.RequestIDFromContext(ctx) != "r1" {
		t.Fatalf("expected r1")
	}
	ctx = trace.WithTraceID(nil, "t1") //nolint:staticcheck // intentionally testing nil context guard
	if trace.TraceIDFromContext(ctx) != "t1" {
		t.Fatalf("expected t1")
	}

	enrichedCtx, reqID, traceID := trace.EnrichContext(nil, " ", " ") //nolint:staticcheck // intentionally testing nil context guard
	if enrichedCtx == nil || reqID == "" || traceID == "" {
		t.Fatalf("expected EnrichContext(nil, ...) to generate IDs")
	}
}

func TestHTTPMiddlewarePreservesIncomingHeaders(t *testing.T) {
	var gotReqID, gotTraceID string
	handler := trace.HTTPMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotReqID = trace.RequestIDFromContext(r.Context())
		gotTraceID = trace.TraceIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set(trace.HeaderRequestID, "req-upstream-1")
	req.Header.Set(trace.HeaderTraceID, "trace-upstream-99")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if gotReqID != "req-upstream-1" || gotTraceID != "trace-upstream-99" {
		t.Fatalf("unexpected context IDs: req=%q trace=%q", gotReqID, gotTraceID)
	}
	if rec.Header().Get(trace.HeaderRequestID) != "req-upstream-1" {
		t.Fatalf("expected X-Request-ID response header to match")
	}
	if rec.Header().Get(trace.HeaderTraceID) != "trace-upstream-99" {
		t.Fatalf("expected X-Trace-ID response header to match")
	}

	// FromHTTPRequest with nil ResponseWriter should not panic.
	updated := trace.FromHTTPRequest(httptest.NewRequest(http.MethodGet, "/no-writer", nil), nil)
	if trace.RequestIDFromContext(updated.Context()) == "" {
		t.Fatalf("expected generated request id with nil writer")
	}
}

func TestInjectHTTPHeaders(t *testing.T) {
	ctx, _, _ := trace.EnrichContext(context.Background(), "req-42", "trace-42")
	outHeaders := make(http.Header)
	trace.InjectHTTPHeaders(ctx, outHeaders)
	trace.InjectHTTPHeaders(ctx, nil) // safe no-op

	if outHeaders.Get(trace.HeaderRequestID) != "req-42" || outHeaders.Get(trace.HeaderTraceID) != "trace-42" {
		t.Fatalf("unexpected injected headers: %+v", outHeaders)
	}
}
