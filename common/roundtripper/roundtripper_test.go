package roundtripper_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/regiewby/digibank/common/roundtripper"
	"github.com/regiewby/digibank/common/slog"
	"github.com/regiewby/digibank/common/trace"
)

type errRoundTripper struct {
	err error
}

func (e errRoundTripper) RoundTrip(_ *http.Request) (*http.Response, error) {
	return nil, e.err
}

func testCtx() context.Context {
	logger := slog.New(slog.Config{LogLevel: 2, LogFormat: "text", Output: io.Discard})
	return slog.NewContext(context.Background(), logger)
}

func TestRoundTripper(t *testing.T) {
	t.Run("injects service ID, default headers, and trace headers without mutating original request", func(t *testing.T) {
		var capturedHeaders http.Header
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			capturedHeaders = r.Header.Clone()
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		httpClient := roundtripper.NewHTTPClient(roundtripper.Options{
			ServiceID: "APPLICATION-SERVICE",
			Timeout:   2 * time.Second,
			DefaultHeaders: map[string]string{
				"X-Custom-Header": "custom-val",
			},
		})

		ctx := trace.WithRequestID(testCtx(), "req-123")
		ctx = trace.WithTraceID(ctx, "trace-456")
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/test", nil)
		if err != nil {
			t.Fatalf("new request: %v", err)
		}

		resp, err := httpClient.Do(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		defer func() { _ = resp.Body.Close() }()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		if capturedHeaders.Get(roundtripper.HeaderServiceID) != "APPLICATION-SERVICE" {
			t.Fatalf("expected X-SERVICE-ID header, got %q", capturedHeaders.Get(roundtripper.HeaderServiceID))
		}
		if capturedHeaders.Get("X-Custom-Header") != "custom-val" {
			t.Fatalf("expected X-Custom-Header, got %q", capturedHeaders.Get("X-Custom-Header"))
		}
		if capturedHeaders.Get(trace.HeaderRequestID) != "req-123" || capturedHeaders.Get(trace.HeaderTraceID) != "trace-456" {
			t.Fatalf("expected trace headers propagated, got req=%q trace=%q", capturedHeaders.Get(trace.HeaderRequestID), capturedHeaders.Get(trace.HeaderTraceID))
		}
		if req.Header.Get(roundtripper.HeaderServiceID) != "" {
			t.Fatal("expected original request headers not to be mutated")
		}
	})

	t.Run("preserves caller-supplied headers and handles 4xx and 5xx responses", func(t *testing.T) {
		for _, status := range []int{http.StatusBadRequest, http.StatusInternalServerError} {
			var gotServiceID string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotServiceID = r.Header.Get(roundtripper.HeaderServiceID)
				w.WriteHeader(status)
			}))

			httpClient := roundtripper.NewHTTPClient(roundtripper.Options{
				ServiceID: "APPLICATION-SERVICE",
			})
			req, _ := http.NewRequestWithContext(testCtx(), http.MethodPost, srv.URL+"/test", nil)
			req.Header.Set(roundtripper.HeaderServiceID, "CUSTOM-SDK-CALLER")

			resp, err := httpClient.Do(req)
			srv.Close()
			if err != nil {
				t.Fatalf("unexpected error for status %d: %v", status, err)
			}
			_ = resp.Body.Close()

			if resp.StatusCode != status || gotServiceID != "CUSTOM-SDK-CALLER" {
				t.Fatalf("unexpected status=%d serviceID=%q", resp.StatusCode, gotServiceID)
			}
		}
	})

	t.Run("propagates transport error", func(t *testing.T) {
		httpClient := roundtripper.NewHTTPClient(roundtripper.Options{
			Base:      errRoundTripper{err: errors.New("dial tcp refused")},
			ServiceID: "APPLICATION-SERVICE",
		})
		req, _ := http.NewRequestWithContext(testCtx(), http.MethodGet, "http://example.local/test", nil)

		if _, err := httpClient.Do(req); err == nil {
			t.Fatal("expected transport error")
		}
	})
}
