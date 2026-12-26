package slog

import stdslog "log/slog"

// Standard structured log field keys shared across Digibank services.
const (
	TagKey        = "tag"
	TagService    = "service"
	TagServiceID  = "service_id"
	TagEnv        = "env"
	TagRequestID  = "request_id"
	TagTraceID    = "trace_id"
	TagSpanID     = "span_id"
	TagUserID     = "user_id"
	TagCustomerID = "customer_id"
	TagSessionID  = "session_id"
	TagDeviceID   = "device_id"
	TagHTTPMethod = "method"
	TagHTTPPath   = "path"
	TagHTTPStatus = "status"
	TagLatencyMs  = "latency_ms"
	TagClientIP   = "ip"
	TagError      = "error"
	TagErrorCode  = "error_code"
)

// Attr re-exports stdlib log/slog.Attr so callers only need to import common/slog.
type Attr = stdslog.Attr

// Typed attribute helpers for structured logging.
func String(key, value string) Attr          { return stdslog.String(key, value) }
func Int(key string, value int) Attr         { return stdslog.Int(key, value) }
func Int64(key string, value int64) Attr     { return stdslog.Int64(key, value) }
func Uint64(key string, value uint64) Attr   { return stdslog.Uint64(key, value) }
func Float64(key string, value float64) Attr { return stdslog.Float64(key, value) }
func Bool(key string, value bool) Attr       { return stdslog.Bool(key, value) }
func Any(key string, value any) Attr         { return stdslog.Any(key, value) }

// Err constructs a standard error attribute.
func Err(err error) Attr {
	if err == nil {
		return stdslog.String(TagError, "")
	}
	return stdslog.String(TagError, err.Error())
}
