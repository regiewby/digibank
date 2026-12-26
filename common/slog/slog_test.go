package slog_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/regiewby/digibank/common/slog"
)

func TestFromContextLogging(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.Config{
		ServiceName: "identity-service",
		LogLevel:    2, // debug
		LogFormat:   "cglsdebug",
		AddSource:   true,
		Output:      &buf,
	})

	ctx := slog.NewContext(context.Background(), logger)
	ctx = slog.WithFields(ctx, slog.TagRequestID, "req-123")

	const logTag = "handlers.signup"
	slog.FromContext(ctx).Debug(logTag, "debug description")
	slog.FromContext(ctx).Info(logTag, "info description")
	slog.FromContext(ctx).Warn(logTag, "warn description")
	slog.FromContext(ctx).Error(logTag, "error description", slog.Err(errors.New("boom")))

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
		"service=identity-service",
		"request_id=req-123",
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

	slog.Init(slog.Config{
		ServiceName: "customer-service",
		LogLevel:    6, // info
		LogFormat:   "json",
		Output:      &buf,
	})

	// Calling FromContext on a plain context falls back to Default().
	slog.FromContext(context.Background()).Debug("service.user", "filtered debug")
	slog.FromContext(context.Background()).Info("service.user", "user created", slog.String(slog.TagUserID, "usr-1"))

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
