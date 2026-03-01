package ratelimit

import (
	"context"
	"testing"
	"time"
)

func TestLimiter_InitialBurst(t *testing.T) {
	rate := 10
	l := NewTokenBucketLimiter(rate)
	defer l.Close()

	// Should be able to acquire `rate` tokens immediately (burst).
	ctx := context.Background()
	for i := 0; i < rate; i++ {
		if err := l.Wait(ctx); err != nil {
			t.Fatalf("burst token %d: %v", i, err)
		}
	}
}

func TestLimiter_TryAcquire(t *testing.T) {
	l := NewTokenBucketLimiter(5)
	defer l.Close()

	// Drain all tokens.
	for i := 0; i < 5; i++ {
		if !l.TryAcquire() {
			t.Fatalf("expected token %d to be available", i)
		}
	}

	// Next acquire should fail immediately.
	if l.TryAcquire() {
		t.Error("expected TryAcquire to return false on empty bucket")
	}
}

func TestLimiter_WaitContextCancelled(t *testing.T) {
	l := NewTokenBucketLimiter(1)
	defer l.Close()

	// Drain the single token.
	ctx := context.Background()
	if err := l.Wait(ctx); err != nil {
		t.Fatalf("drain token: %v", err)
	}

	// Next wait with a cancelled context should return immediately.
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := l.Wait(cancelCtx); err == nil {
		t.Error("expected error from cancelled context")
	}
}

func TestLimiter_WaitContextTimeout(t *testing.T) {
	l := NewTokenBucketLimiter(1)
	defer l.Close()

	// Drain the single token.
	ctx := context.Background()
	if err := l.Wait(ctx); err != nil {
		t.Fatalf("drain token: %v", err)
	}

	// Wait with a very short timeout.
	timeoutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	start := time.Now()
	err := l.Wait(timeoutCtx)
	elapsed := time.Since(start)

	if err == nil {
		t.Error("expected timeout error")
	}
	if elapsed > 100*time.Millisecond {
		t.Errorf("waited %v, expected ~10ms", elapsed)
	}
}

func TestLimiter_Refill(t *testing.T) {
	// Rate of 100/s means one token every 10ms.
	l := NewTokenBucketLimiter(100)
	defer l.Close()

	ctx := context.Background()

	// Drain all tokens.
	for i := 0; i < 100; i++ {
		err := l.Wait(ctx)
		if err != nil {
			t.Errorf("unexpected error from Wait after Close: %v", err)
		}
	}

	// Wait for some refill. At 100/s, ~50ms should give us ~5 tokens.
	time.Sleep(50 * time.Millisecond)

	available := l.Available()
	if available < 2 || available > 10 {
		t.Errorf("after 50ms at 100/s, expected 2-10 tokens, got %d", available)
	}
}

func TestLimiter_SustainedRate(t *testing.T) {
	rate := 50
	l := NewTokenBucketLimiter(rate)
	defer l.Close()

	ctx := context.Background()

	// Drain initial burst.
	for i := 0; i < rate; i++ {
		err := l.Wait(ctx)
		if err != nil {
			t.Errorf("unexpected error from Wait after Close: %v", err)
		}
	}

	// Send 10 messages at the sustained rate. Each should take ~20ms (1/50s).
	start := time.Now()
	for i := 0; i < 10; i++ {
		if err := l.Wait(ctx); err != nil {
			t.Fatalf("sustained message %d: %v", i, err)
		}
	}
	elapsed := time.Since(start)

	// 10 messages at 50/s should take ~200ms. Allow generous tolerance.
	if elapsed < 100*time.Millisecond {
		t.Errorf("10 messages took %v, expected ≥100ms at 50 msg/s", elapsed)
	}
	if elapsed > 500*time.Millisecond {
		t.Errorf("10 messages took %v, expected ≤500ms at 50 msg/s", elapsed)
	}
}

func TestLimiter_Available(t *testing.T) {
	l := NewTokenBucketLimiter(10)
	defer l.Close()

	if got := l.Available(); got != 10 {
		t.Errorf("initial available = %d, want 10", got)
	}

	l.TryAcquire()
	l.TryAcquire()
	l.TryAcquire()

	if got := l.Available(); got != 7 {
		t.Errorf("after 3 acquires, available = %d, want 7", got)
	}
}

func TestLimiter_CloseIdempotent(t *testing.T) {
	l := NewTokenBucketLimiter(10)

	// Should not panic.
	l.Close()
	l.Close()
	l.Close()
}

func TestLimiter_WaitAfterClose(t *testing.T) {
	l := NewTokenBucketLimiter(1)

	// Drain token.
	err := l.Wait(context.Background())
	if err != nil {
		t.Errorf("unexpected error from Wait after Close: %v", err)
	}

	// Close the limiter.
	l.Close()

	// Wait should return immediately with an error.
	err = l.Wait(context.Background())
	if err == nil {
		t.Error("expected error from Wait after Close")
	}
}

func TestLimiter_ZeroRate(t *testing.T) {
	// Rate of 0 should default to 1.
	l := NewTokenBucketLimiter(0)
	defer l.Close()

	if got := l.Available(); got != 1 {
		t.Errorf("available = %d, want 1 (default for rate=0)", got)
	}
}

func TestLimiter_NegativeRate(t *testing.T) {
	l := NewTokenBucketLimiter(-5)
	defer l.Close()

	if got := l.Available(); got != 1 {
		t.Errorf("available = %d, want 1 (default for negative rate)", got)
	}
}
