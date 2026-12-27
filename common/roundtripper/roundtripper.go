package roundtripper

import (
	"net/http"
	"strings"
	"time"

	"github.com/regiewby/digibank/common/slog"
	"github.com/regiewby/digibank/common/trace"
)

const (
	logTag          = "common.roundtripper"
	HeaderServiceID = "X-SERVICE-ID"
	defaultTimeout  = 10 * time.Second
)

type Options struct {
	Base           http.RoundTripper
	ServiceID      string
	Timeout        time.Duration
	DefaultHeaders map[string]string
}

// RoundTripper wraps an underlying http.RoundTripper to inject internal service headers,
// propagate distributed trace headers, and emit structured outbound HTTP logs for Digibank SDK clients.
type RoundTripper struct {
	base           http.RoundTripper
	serviceID      string
	defaultHeaders map[string]string
}

func New(opts Options) *RoundTripper {
	base := opts.Base
	if base == nil {
		base = http.DefaultTransport
	}

	headers := make(map[string]string, len(opts.DefaultHeaders))
	for k, v := range opts.DefaultHeaders {
		if trimmedKey := strings.TrimSpace(k); trimmedKey != "" {
			headers[trimmedKey] = v
		}
	}

	return &RoundTripper{
		base:           base,
		serviceID:      strings.TrimSpace(opts.ServiceID),
		defaultHeaders: headers,
	}
}

// NewHTTPClient returns an *http.Client backed by this RoundTripper, ready to pass to
// Digibank internal service SDKs via WithHTTPClient(...).
func NewHTTPClient(opts Options) *http.Client {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: New(opts),
	}
}

func (rt *RoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	cloned := req.Clone(ctx)

	if rt.serviceID != "" && cloned.Header.Get(HeaderServiceID) == "" {
		cloned.Header.Set(HeaderServiceID, rt.serviceID)
	}
	for k, v := range rt.defaultHeaders {
		if cloned.Header.Get(k) == "" {
			cloned.Header.Set(k, v)
		}
	}

	trace.InjectHTTPHeaders(ctx, cloned.Header)

	start := time.Now()
	resp, err := rt.base.RoundTrip(cloned)
	latencyMs := time.Since(start).Milliseconds()

	logger := slog.FromContext(ctx)
	if err != nil {
		logger.Error(logTag, "outbound HTTP request failed",
			slog.String(slog.TagHTTPMethod, cloned.Method),
			slog.String("host", cloned.URL.Host),
			slog.String(slog.TagHTTPPath, cloned.URL.Path),
			slog.Int64(slog.TagLatencyMs, latencyMs),
			slog.Err(err),
		)
		return nil, err
	}

	attrs := []any{
		slog.String(slog.TagHTTPMethod, cloned.Method),
		slog.String("host", cloned.URL.Host),
		slog.String(slog.TagHTTPPath, cloned.URL.Path),
		slog.Int(slog.TagHTTPStatus, resp.StatusCode),
		slog.Int64(slog.TagLatencyMs, latencyMs),
	}

	switch {
	case resp.StatusCode >= http.StatusInternalServerError:
		logger.Error(logTag, "outbound HTTP request server error", attrs...)
	case resp.StatusCode >= http.StatusBadRequest:
		logger.Warn(logTag, "outbound HTTP request client error", attrs...)
	default:
		logger.Info(logTag, "outbound HTTP request completed", attrs...)
	}

	return resp, nil
}
