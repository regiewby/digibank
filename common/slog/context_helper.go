package slog

import "context"

type loggerContextKey struct{}

// NewContext attaches logger to ctx so downstream functions can retrieve it via
// FromContext(ctx).
func NewContext(ctx context.Context, logger *Logger) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if logger == nil {
		logger = Default()
	}
	return context.WithValue(ctx, loggerContextKey{}, &Logger{
		logger: logger.StdLogger(),
		ctx:    ctx,
	})
}

// FromContext returns the Logger stored in ctx, falling back to Default() if
// none is attached (or if ctx is nil).
func FromContext(ctx context.Context) *Logger {
	if ctx == nil {
		return Default()
	}
	if l, ok := ctx.Value(loggerContextKey{}).(*Logger); ok && l != nil && l.logger != nil {
		return &Logger{
			logger: l.logger,
			ctx:    ctx,
		}
	}
	return &Logger{
		logger: Default().StdLogger(),
		ctx:    ctx,
	}
}

// WithFields returns a new context whose attached Logger includes the given
// structured key-value pairs or Attrs (e.g. request_id, user_id, service_id).
func WithFields(ctx context.Context, args ...any) context.Context {
	if len(args) == 0 {
		return ctx
	}
	enriched := FromContext(ctx).With(args...)
	return NewContext(ctx, enriched)
}

// WithTag attaches a single key-value pair to the Logger stored in ctx.
func WithTag(ctx context.Context, key string, value any) context.Context {
	return WithFields(ctx, key, value)
}
