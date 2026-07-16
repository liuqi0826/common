package utils

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestDurationHelpers(t *testing.T) {
	if MinDuration(time.Second, time.Millisecond) != time.Millisecond {
		t.Fatal("MinDuration")
	}
	if MaxDuration(time.Second, time.Millisecond) != time.Second {
		t.Fatal("MaxDuration")
	}
	if ClampDuration(5, 1, 3) != 3 || ClampDuration(0, 1, 3) != 1 {
		t.Fatal("ClampDuration")
	}
}

func TestSleepContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := SleepContext(ctx, time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}

func TestRetrySuccess(t *testing.T) {
	var n atomic.Int32
	err := Retry(context.Background(), RetryPolicy{MaxAttempts: 5, Initial: time.Millisecond, MaxDelay: time.Millisecond, Multiplier: 2}, func(context.Context) error {
		if n.Add(1) < 3 {
			return errors.New("tmp")
		}
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if n.Load() != 3 {
		t.Fatalf("attempts=%d", n.Load())
	}
}

func TestRetryExhausted(t *testing.T) {
	err := Retry(context.Background(), RetryPolicy{MaxAttempts: 2, Initial: time.Millisecond, MaxDelay: time.Millisecond}, func(context.Context) error {
		return errors.New("fail")
	}, nil)
	if !Is(err, ErrRetryExhausted) {
		t.Fatalf("got %v", err)
	}
}

func TestRetryResult(t *testing.T) {
	v, err := RetryResult(context.Background(), DefaultRetryPolicy(), func(context.Context) (int, error) {
		return 42, nil
	}, nil)
	if err != nil || v != 42 {
		t.Fatalf("%v %d", err, v)
	}
}

func TestRetryNonRetryable(t *testing.T) {
	permanent := errors.New("no")
	err := Retry(context.Background(), DefaultRetryPolicy(), func(context.Context) error {
		return permanent
	}, func(error) bool { return false })
	if !Is(err, permanent) {
		t.Fatalf("got %v", err)
	}
}
