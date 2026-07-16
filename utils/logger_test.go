package utils

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestLoggerLevels(t *testing.T) {
	var buf bytes.Buffer
	SetDefaultLogger(CreateLogger(&buf, slog.LevelDebug))
	t.Cleanup(func() {
		SetDefaultLogger(CreateLogger(nil, slog.LevelInfo))
	})

	Debug("dbg", "k", 1)
	Info("inf", "k", 2)
	Warn("wrn", "k", 3)
	Error("err", "k", 4)

	out := buf.String()
	for _, want := range []string{"dbg", "inf", "wrn", "err"} {
		if !strings.Contains(out, want) {
			t.Fatalf("log missing %q in %q", want, out)
		}
	}
}

func TestJSONLogger(t *testing.T) {
	var buf bytes.Buffer
	l := CreateJSONLogger(&buf, slog.LevelInfo)
	l.Info("hello", "n", 7)
	if !strings.Contains(buf.String(), `"msg":"hello"`) {
		t.Fatalf("json log: %s", buf.String())
	}
}

func TestWithLogger(t *testing.T) {
	var buf bytes.Buffer
	SetDefaultLogger(CreateLogger(&buf, slog.LevelInfo))
	t.Cleanup(func() {
		SetDefaultLogger(CreateLogger(nil, slog.LevelInfo))
	})
	With("svc", "utils").Info("ready")
	if !strings.Contains(buf.String(), "svc=utils") {
		t.Fatalf("with attrs: %s", buf.String())
	}
}
