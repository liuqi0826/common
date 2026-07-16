package utils

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"math"
	"time"
)

// ErrRetryExhausted 表示重试次数用尽。
var ErrRetryExhausted = errors.New("utils: retry exhausted")

// RetryPolicy 指数退避重试策略。
type RetryPolicy struct {
	MaxAttempts int           // 含首次，<=0 视为 1
	Initial     time.Duration // 首次失败后等待；<=0 视为 50ms
	MaxDelay    time.Duration // 单次等待上限；<=0 视为 30s
	Multiplier  float64       // 退避倍数；<=1 视为 2
	Jitter      float64       // 抖动比例 [0,1]；0 表示无抖动
}

// DefaultRetryPolicy 返回常用默认策略。
func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxAttempts: 5,
		Initial:     50 * time.Millisecond,
		MaxDelay:    30 * time.Second,
		Multiplier:  2,
		Jitter:      0.2,
	}
}

func (this RetryPolicy) normalized() RetryPolicy {
	if this.MaxAttempts <= 0 {
		this.MaxAttempts = 1
	}
	if this.Initial <= 0 {
		this.Initial = 50 * time.Millisecond
	}
	if this.MaxDelay <= 0 {
		this.MaxDelay = 30 * time.Second
	}
	if this.Multiplier <= 1 {
		this.Multiplier = 2
	}
	if this.Jitter < 0 {
		this.Jitter = 0
	}
	if this.Jitter > 1 {
		this.Jitter = 1
	}
	return this
}

func (this RetryPolicy) delay(attempt int) time.Duration {
	// attempt: 0 = 第一次失败后的等待
	d := float64(this.Initial) * math.Pow(this.Multiplier, float64(attempt))
	if d > float64(this.MaxDelay) {
		d = float64(this.MaxDelay)
	}
	if this.Jitter > 0 {
		d = d * (1 - this.Jitter + this.Jitter*randFloat01())
	}
	return time.Duration(d)
}

func randFloat01() float64 {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 0.5
	}
	n := binary.LittleEndian.Uint64(b[:]) >> 11 // 53 bits
	return float64(n) / (1 << 53)
}

// Retry 按策略执行 fn，直到成功、不可重试错误、ctx 取消或次数耗尽。
// 若 shouldRetry 为 nil，则任意非 nil error 均可重试。
func Retry(ctx context.Context, policy RetryPolicy, fn func(ctx context.Context) error, shouldRetry func(error) bool) error {
	policy = policy.normalized()
	var last error
	for attempt := 0; attempt < policy.MaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		last = fn(ctx)
		if last == nil {
			return nil
		}
		if shouldRetry != nil && !shouldRetry(last) {
			return last
		}
		if attempt+1 >= policy.MaxAttempts {
			break
		}
		if err := SleepContext(ctx, policy.delay(attempt)); err != nil {
			return err
		}
	}
	if last == nil {
		return ErrRetryExhausted
	}
	return errors.Join(ErrRetryExhausted, last)
}

// RetryResult 带返回值的重试。
func RetryResult[T any](ctx context.Context, policy RetryPolicy, fn func(ctx context.Context) (T, error), shouldRetry func(error) bool) (T, error) {
	var zero T
	var out T
	err := Retry(ctx, policy, func(ctx context.Context) error {
		v, e := fn(ctx)
		if e != nil {
			return e
		}
		out = v
		return nil
	}, shouldRetry)
	if err != nil {
		return zero, err
	}
	return out, nil
}
