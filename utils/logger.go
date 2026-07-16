package utils

import (
	"context"
	"io"
	"log/slog"
	"os"
	"sync"
)

var (
	loggerMu sync.RWMutex
	logger   = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
)

// SetDefaultLogger 替换包级默认日志器。
func SetDefaultLogger(l *slog.Logger) {
	if l == nil {
		return
	}
	loggerMu.Lock()
	logger = l
	loggerMu.Unlock()
}

// DefaultLogger 返回包级默认日志器。
func DefaultLogger() *slog.Logger {
	loggerMu.RLock()
	defer loggerMu.RUnlock()
	return logger
}

// CreateLogger 创建文本格式日志器；w 为 nil 时写到 stderr。
func CreateLogger(w io.Writer, level slog.Level) *slog.Logger {
	if w == nil {
		w = os.Stderr
	}
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level}))
}

// CreateJSONLogger 创建 JSON 格式日志器。
func CreateJSONLogger(w io.Writer, level slog.Level) *slog.Logger {
	if w == nil {
		w = os.Stderr
	}
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level}))
}

func log() *slog.Logger {
	loggerMu.RLock()
	defer loggerMu.RUnlock()
	return logger
}

// Debug 输出 Debug 级别日志。
func Debug(msg string, args ...any) { log().Debug(msg, args...) }

// Info 输出 Info 级别日志。
func Info(msg string, args ...any) { log().Info(msg, args...) }

// Warn 输出 Warn 级别日志。
func Warn(msg string, args ...any) { log().Warn(msg, args...) }

// Error 输出 Error 级别日志。
func Error(msg string, args ...any) { log().Error(msg, args...) }

// DebugContext 带 context 的 Debug 日志。
func DebugContext(ctx context.Context, msg string, args ...any) {
	log().DebugContext(ctx, msg, args...)
}

// InfoContext 带 context 的 Info 日志。
func InfoContext(ctx context.Context, msg string, args ...any) {
	log().InfoContext(ctx, msg, args...)
}

// WarnContext 带 context 的 Warn 日志。
func WarnContext(ctx context.Context, msg string, args ...any) {
	log().WarnContext(ctx, msg, args...)
}

// ErrorContext 带 context 的 Error 日志。
func ErrorContext(ctx context.Context, msg string, args ...any) {
	log().ErrorContext(ctx, msg, args...)
}

// With 返回绑定属性的子日志器（不改变包级默认）。
func With(args ...any) *slog.Logger {
	return log().With(args...)
}
