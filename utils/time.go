package utils

import (
	"context"
	"time"
)

// MinDuration 返回较小的时长。
func MinDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}

// MaxDuration 返回较大的时长。
func MaxDuration(a, b time.Duration) time.Duration {
	if a > b {
		return a
	}
	return b
}

// ClampDuration 将 d 限制在 [lo, hi]；若 lo>hi 则交换。
func ClampDuration(d, lo, hi time.Duration) time.Duration {
	if lo > hi {
		lo, hi = hi, lo
	}
	if d < lo {
		return lo
	}
	if d > hi {
		return hi
	}
	return d
}

// SleepContext 等待 d 或 ctx 取消，返回 ctx.Err()（若被取消）。
func SleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// SinceMS 返回自 t 以来的毫秒数（非负）。
func SinceMS(t time.Time) int64 {
	ms := time.Since(t).Milliseconds()
	if ms < 0 {
		return 0
	}
	return ms
}

// DeadlineRemaining 返回距 deadline 的剩余时间；已过期返回 0；无 deadline 返回 false。
func DeadlineRemaining(ctx context.Context) (time.Duration, bool) {
	dl, ok := ctx.Deadline()
	if !ok {
		return 0, false
	}
	rem := time.Until(dl)
	if rem < 0 {
		return 0, true
	}
	return rem, true
}
