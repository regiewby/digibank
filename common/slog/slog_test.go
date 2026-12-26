package slog_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	stdslog "log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/regiewby/digibank/common/slog"
)

func TestFromContextLogging(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.Config{
		ServiceName: "identity-service",
		Env:         "dev",
		LogLevel:    2, // debug
		LogFormat:   "cglsdebug",
		AddSource:   true,
		Output:      &buf,
	})

	ctx := slog.NewContext(context.Background(), logger)
	ctx = slog.WithFields(ctx, slog.TagRequestID, "req-123")
	ctx = slog.WithFields(ctx) // no-op when empty
	ctx = slog.WithTag(ctx, "extra_tag", "with spaces")

	const logTag = "handlers.signup"
	slog.FromContext(ctx).Debug(logTag, "debug description",
		slog.Int64("i64", 64),
		slog.Uint64("u64", 99),
		slog.Float64("f64", 1.5),
		slog.Bool("ok", true),
		slog.Any("any_val", "abc"),
		slog.Err(nil),
	)
	slog.FromContext(ctx).Info(logTag, "info description")
	slog.FromContext(ctx).Warn(logTag, "warn description")
	slog.FromContext(ctx).Error(logTag, "error description", slog.Err(errors.New("boom")))
	slog.FromContext(ctx).Debugf(logTag, "fmt debug %d", 1)
	slog.FromContext(ctx).Infof(logTag, "fmt info %d", 2)
	slog.FromContext(ctx).Warnf(logTag, "fmt warn %d", 3)
	slog.FromContext(ctx).Errorf(logTag, "fmt error %d", 4)

	output := buf.String()
	expectedSubstrings := []string{
		"[DEBUG]",
		"[INFO ]",
		"[WARN ]",
		"[ERROR]",
		"[slog_test.go:",
		"debug description",
		"info description",
		"warn description",
		"error description",
		"fmt debug 1",
		"fmt info 2",
		"fmt warn 3",
		"fmt error 4",
		"service=identity-service",
		"env=dev",
		"request_id=req-123",
		`extra_tag="with spaces"`,
		"i64=64",
		"u64=99",
		"f64=1.5",
		"ok=true",
		"any_val=abc",
		"tag=handlers.signup",
		"error=boom",
	}

	for _, substr := range expectedSubstrings {
		if !strings.Contains(output, substr) {
			t.Errorf("expected output to contain %q, got:\n%s", substr, output)
		}
	}
}

func TestJSONFormatAndDefaultFallback(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	defer slog.SetDefault(prev)

	slog.SetDefault(nil) // safe no-op

	slog.Init(slog.Config{
		ServiceName: "customer-service",
		LogLevel:    6, // info
		LogFormat:   "json",
		Output:      &buf,
	})

	// Calling FromContext on a plain or nil context falls back to Default().
	slog.FromContext(context.Background()).Debug("service.user", "filtered debug")
	slog.FromContext(context.Background()).Info("service.user", "user created", slog.String(slog.TagUserID, "usr-1"))

	// Nil context and nil logger guards.
	var nilLogger *slog.Logger
	if nilLogger.StdLogger() == nil {
		t.Fatalf("expected StdLogger on nil receiver to fall back to default")
	}
	if slog.FromContext(nil) == nil { //nolint:staticcheck // intentionally testing nil context guard
		t.Fatalf("expected FromContext(nil) to return default logger")
	}
	if slog.NewContext(nil, nil) == nil { //nolint:staticcheck // intentionally testing nil context guard
		t.Fatalf("expected NewContext(nil, nil) to return non-nil context")
	}

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected 1 JSON log line (debug filtered), got %d:\n%s", len(lines), buf.String())
	}

	var record map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &record); err != nil {
		t.Fatalf("unmarshal json log: %v", err)
	}
	if record["msg"] != "user created" || record["tag"] != "service.user" || record["user_id"] != "usr-1" || record["service"] != "customer-service" {
		t.Fatalf("unexpected JSON record: %+v", record)
	}
}

func TestWrapMapLogLevelAndCGLSGroups(t *testing.T) {
	if slog.MapLogLevel(2) != stdslog.LevelDebug ||
		slog.MapLogLevel(6) != stdslog.LevelInfo ||
		slog.MapLogLevel(7) != stdslog.LevelWarn ||
		slog.MapLogLevel(99) != stdslog.LevelError {
		t.Fatalf("unexpected MapLogLevel mapping")
	}

	if slog.Wrap(nil) == nil {
		t.Fatalf("expected Wrap(nil) to return default logger")
	}

	var buf bytes.Buffer
	h := slog.NewCGLSHandler(&buf, nil)
	if h.WithGroup("") != h {
		t.Fatalf("expected empty WithGroup to return same handler")
	}
	grouped := h.WithGroup("http").WithGroup("req").WithAttrs([]stdslog.Attr{
		{}, // empty attr should be skipped cleanly
		stdslog.String("id", "abc"),
	})

	wrapped := slog.Wrap(stdslog.New(grouped))
	if wrapped.With() != wrapped {
		t.Fatalf("expected With() with no args to return same logger")
	}
	wrapped.Info("test", "grouped message", slog.String("key", "val"))

	out := buf.String()
	if !strings.Contains(out, "http.req.id=abc") || !strings.Contains(out, "http.req.key=val") {
		t.Fatalf("expected grouped keys in output, got:\n%s", out)
	}
}

func TestCGLSHandlerConcurrentWrites(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.Config{
		LogLevel:  2,
		LogFormat: "cglsdebug",
		Output:    &buf,
	})
	ctx := slog.NewContext(context.Background(), logger)

	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			slog.FromContext(ctx).Info("worker", "concurrent log", slog.Int("worker_id", id))
		}(i)
	}
	wg.Wait()

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 20 {
		t.Fatalf("expected 20 log lines, got %d", len(lines))
	}
}
