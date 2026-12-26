package slog

import (
	"context"
	"fmt"
	"io"
	stdslog "log/slog"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Config controls how a Logger instance is constructed.
type Config struct {
	ServiceName string
	Env         string
	LogLevel    int
	LogFormat   string
	AddSource   bool
	Output      io.Writer
}

// Logger wraps the standard library *log/slog.Logger with tag-first convenience
// methods so services can call:
//
//	slog.FromContext(ctx).Info(logTag, "description")
//	slog.FromContext(ctx).Warn(logTag, "description", "key", val)
//	slog.FromContext(ctx).Debug(logTag, "description")
//	slog.FromContext(ctx).Error(logTag, "description", slog.Err(err))
type Logger struct {
	logger *stdslog.Logger
	ctx    context.Context
}

var defaultLogger atomic.Pointer[Logger]

func init() {
	defaultLogger.Store(New(Config{
		LogLevel:  6,
		LogFormat: "text",
		Output:    os.Stdout,
	}))
}

// Init creates a Logger from cfg, sets it as the package default (and stdlib
// slog default), and returns it.
func Init(cfg Config) *Logger {
	l := New(cfg)
	SetDefault(l)
	return l
}

// New constructs a new Logger from cfg without changing the global default.
func New(cfg Config) *Logger {
	out := cfg.Output
	if out == nil {
		out = os.Stdout
	}

	opts := &stdslog.HandlerOptions{
		Level:     MapLogLevel(cfg.LogLevel),
		AddSource: cfg.AddSource,
	}

	var handler stdslog.Handler
	format := strings.ToLower(strings.TrimSpace(cfg.LogFormat))
	switch {
	case format == "json":
		handler = stdslog.NewJSONHandler(out, opts)
	case strings.HasPrefix(format, "cgls"):
		handler = NewCGLSHandler(out, opts)
	default:
		handler = stdslog.NewTextHandler(out, opts)
	}

	base := stdslog.New(handler)
	var baseAttrs []any
	if cfg.ServiceName != "" {
		baseAttrs = append(baseAttrs, stdslog.String(TagService, cfg.ServiceName))
	}
	if cfg.Env != "" {
		baseAttrs = append(baseAttrs, stdslog.String(TagEnv, cfg.Env))
	}
	if len(baseAttrs) > 0 {
		base = base.With(baseAttrs...)
	}

	return &Logger{
		logger: base,
		ctx:    context.Background(),
	}
}

// Wrap creates a Logger from an existing standard library *log/slog.Logger.
func Wrap(l *stdslog.Logger) *Logger {
	if l == nil {
		return Default()
	}
	return &Logger{
		logger: l,
		ctx:    context.Background(),
	}
}

// Default returns the package-level default Logger.
func Default() *Logger {
	if l := defaultLogger.Load(); l != nil {
		return l
	}
	return &Logger{
		logger: stdslog.Default(),
		ctx:    context.Background(),
	}
}

// SetDefault replaces the package-level default Logger and stdlib slog default.
func SetDefault(l *Logger) {
	if l == nil || l.logger == nil {
		return
	}
	defaultLogger.Store(&Logger{
		logger: l.logger,
		ctx:    context.Background(),
	})
	stdslog.SetDefault(l.logger)
}

// StdLogger returns the underlying *log/slog.Logger for interop with libraries
// such as GORM, Gin, or Sarama.
func (l *Logger) StdLogger() *stdslog.Logger {
	if l == nil || l.logger == nil {
		return Default().logger
	}
	return l.logger
}

// With returns a derived Logger that includes the given structured attributes.
func (l *Logger) With(args ...any) *Logger {
	base := l.StdLogger()
	if len(args) == 0 {
		return l
	}
	ctx := context.Background()
	if l != nil && l.ctx != nil {
		ctx = l.ctx
	}
	return &Logger{
		logger: base.With(args...),
		ctx:    ctx,
	}
}

func (l *Logger) Debug(tag, msg string, args ...any) {
	l.log(stdslog.LevelDebug, tag, msg, args...)
}

func (l *Logger) Info(tag, msg string, args ...any) {
	l.log(stdslog.LevelInfo, tag, msg, args...)
}

func (l *Logger) Warn(tag, msg string, args ...any) {
	l.log(stdslog.LevelWarn, tag, msg, args...)
}

func (l *Logger) Error(tag, msg string, args ...any) {
	l.log(stdslog.LevelError, tag, msg, args...)
}

func (l *Logger) Debugf(tag, format string, args ...any) {
	l.log(stdslog.LevelDebug, tag, fmt.Sprintf(format, args...))
}

func (l *Logger) Infof(tag, format string, args ...any) {
	l.log(stdslog.LevelInfo, tag, fmt.Sprintf(format, args...))
}

func (l *Logger) Warnf(tag, format string, args ...any) {
	l.log(stdslog.LevelWarn, tag, fmt.Sprintf(format, args...))
}

func (l *Logger) Errorf(tag, format string, args ...any) {
	l.log(stdslog.LevelError, tag, fmt.Sprintf(format, args...))
}

func (l *Logger) log(level stdslog.Level, tag, msg string, args ...any) {
	base := l.StdLogger()
	ctx := context.Background()
	if l != nil && l.ctx != nil {
		ctx = l.ctx
	}

	if !base.Enabled(ctx, level) {
		return
	}

	// Capture the caller's PC skipping runtime.Callers, (*Logger).log, and the wrapper method.
	var pcs [1]uintptr
	runtime.Callers(3, pcs[:])

	rec := stdslog.NewRecord(time.Now(), level, msg, pcs[0])
	if tag != "" {
		rec.AddAttrs(stdslog.String(TagKey, tag))
	}
	if len(args) > 0 {
		rec.Add(args...)
	}

	_ = base.Handler().Handle(ctx, rec)
}

// MapLogLevel converts integer config levels to stdlib slog.Level.
func MapLogLevel(logLevel int) stdslog.Level {
	switch logLevel {
	case 0, 1, 2, 3, 4, 5:
		return stdslog.LevelDebug
	case 6:
		return stdslog.LevelInfo
	case 7, 8:
		return stdslog.LevelWarn
	default:
		return stdslog.LevelError
	}
}

// CGLSHandler is a custom slog.Handler that formats logs in CGLS format:
// [YYYY-MM-DD HH:MM:SS.mmm] [LEVEL] [file:line] message key=value
type CGLSHandler struct {
	opts  *stdslog.HandlerOptions
	mu    *sync.Mutex
	w     io.Writer
	attrs []stdslog.Attr
	group string
}

// NewCGLSHandler creates a new thread-safe CGLS format handler.
func NewCGLSHandler(w io.Writer, opts *stdslog.HandlerOptions) *CGLSHandler {
	if opts == nil {
		opts = &stdslog.HandlerOptions{}
	}
	return &CGLSHandler{
		opts: opts,
		mu:   &sync.Mutex{},
		w:    w,
	}
}

// Enabled reports whether the handler handles records at the given level.
func (h *CGLSHandler) Enabled(_ context.Context, level stdslog.Level) bool {
	minLevel := stdslog.LevelInfo
	if h.opts.Level != nil {
		minLevel = h.opts.Level.Level()
	}
	return level >= minLevel
}

// Handle formats and writes a log record.
func (h *CGLSHandler) Handle(_ context.Context, r stdslog.Record) error {
	buf := make([]byte, 0, 1024)

	timestamp := r.Time.Format("2006-01-02 15:04:05.000")
	buf = fmt.Appendf(buf, "[%s] ", timestamp)

	levelStr := h.formatLevel(r.Level)
	buf = fmt.Appendf(buf, "[%s] ", levelStr)

	if h.opts.AddSource && r.PC != 0 {
		fs := runtime.CallersFrames([]uintptr{r.PC})
		f, _ := fs.Next()
		if f.File != "" {
			file := f.File
			if idx := strings.LastIndex(file, "/"); idx >= 0 {
				file = file[idx+1:]
			}
			buf = fmt.Appendf(buf, "[%s:%d] ", file, f.Line)
		}
	}

	buf = fmt.Appendf(buf, "%s", r.Message)

	for _, attr := range h.attrs {
		buf = h.appendAttr(buf, attr)
	}

	r.Attrs(func(attr stdslog.Attr) bool {
		buf = h.appendAttr(buf, attr)
		return true
	})

	buf = append(buf, '\n')

	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := h.w.Write(buf)
	return err
}

func (h *CGLSHandler) formatLevel(level stdslog.Level) string {
	switch level {
	case stdslog.LevelDebug:
		return "DEBUG"
	case stdslog.LevelInfo:
		return "INFO "
	case stdslog.LevelWarn:
		return "WARN "
	case stdslog.LevelError:
		return "ERROR"
	default:
		return level.String()
	}
}

func (h *CGLSHandler) appendAttr(buf []byte, attr stdslog.Attr) []byte {
	if attr.Equal(stdslog.Attr{}) {
		return buf
	}

	key := attr.Key
	if h.group != "" {
		key = h.group + "." + key
	}

	buf = append(buf, ' ')
	buf = append(buf, key...)
	buf = append(buf, '=')

	value := attr.Value.String()
	if strings.Contains(value, " ") {
		buf = fmt.Appendf(buf, "%q", value)
	} else {
		buf = append(buf, value...)
	}

	return buf
}

// WithAttrs returns a new handler with additional attributes.
func (h *CGLSHandler) WithAttrs(attrs []stdslog.Attr) stdslog.Handler {
	newAttrs := make([]stdslog.Attr, 0, len(h.attrs)+len(attrs))
	newAttrs = append(newAttrs, h.attrs...)
	newAttrs = append(newAttrs, attrs...)
	return &CGLSHandler{
		opts:  h.opts,
		mu:    h.mu,
		w:     h.w,
		attrs: newAttrs,
		group: h.group,
	}
}

// WithGroup returns a new handler with a group name.
func (h *CGLSHandler) WithGroup(name string) stdslog.Handler {
	if name == "" {
		return h
	}
	newGroup := name
	if h.group != "" {
		newGroup = h.group + "." + name
	}
	return &CGLSHandler{
		opts:  h.opts,
		mu:    h.mu,
		w:     h.w,
		attrs: h.attrs,
		group: newGroup,
	}
}
