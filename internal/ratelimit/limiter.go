// Package ratelimit provides a token bucket rate limiter to keep
// outbound message rates within IB's 50 messages/second limit.
//
// IB Gateway enforces a hard limit of 50 messages per second across
// all connected clients. Exceeding this limit results in a temporary
// pacing violation (error code 100). The default rate of 45 msg/s
// leaves headroom for other connected clients and internal messages.
package ratelimit

import (
	"context"
	"sync"
	"time"
)

// TokenBucketLimiter implements a token bucket rate limiter. Tokens are added
// to the bucket at a fixed rate (one per interval). Callers acquire
// a token by calling Wait, which blocks until a token is available
// or the provided context is cancelled.
//
// The bucket capacity is a tenth of the rate (see burstFor), so no one-second
// window can carry much more than the rate itself.
type TokenBucketLimiter struct {
	tokens chan bool
	done   chan bool
	once   sync.Once
}

// New creates a TokenBucketLimiter that allows rate messages per second.
// The bucket is pre-filled to capacity, allowing a small initial burst.
// A background goroutine refills the bucket at the specified rate.
//
// Call Close when the limiter is no longer needed to stop the
// background goroutine.
func NewTokenBucketLimiter(rate int) *TokenBucketLimiter {
	if rate <= 0 {
		rate = 1
	}

	capacity := burstFor(rate)
	l := &TokenBucketLimiter{
		tokens: make(chan bool, capacity),
		done:   make(chan bool),
	}

	// Pre-fill the bucket to capacity.
	for range capacity {
		l.tokens <- true
	}

	go l.refill(rate)
	return l
}

// burstFor returns the bucket capacity for a rate.
//
// A bucket sized to the full rate and pre-filled lets a whole second's worth
// of messages out at once and then keeps refilling, so a single one-second
// window could carry close to twice the rate: at the default 45/s, roughly 90
// messages, against IB's hard 50 per second. A re-subscribe sweep over held
// market-data lines is exactly that shape of burst. At a tenth of the rate the
// worst window is rate + rate/10, 49 at the default.
func burstFor(rate int) int {
	if b := rate / 10; b > 1 {
		return b
	}
	return 1
}

// Wait blocks until a token is available or ctx is cancelled.
// Returns nil on success, or ctx.Err() if the context expired.
func (l *TokenBucketLimiter) Wait(ctx context.Context) error {
	select {
	case <-l.tokens:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-l.done:
		return context.Canceled
	}
}

// TryAcquire attempts to acquire a token without blocking.
// Returns true if a token was acquired, false otherwise.
func (l *TokenBucketLimiter) TryAcquire() bool {
	select {
	case <-l.tokens:
		return true
	default:
		return false
	}
}

// Available returns the number of tokens currently in the bucket.
// This is approximate — the count may change between the call and
// when the caller acts on the result.
func (l *TokenBucketLimiter) Available() int {
	return len(l.tokens)
}

// Close stops the background refill goroutine. Safe to call multiple times.
func (l *TokenBucketLimiter) Close() {
	l.once.Do(func() {
		close(l.done)
	})
}

// refill adds tokens to the bucket at a fixed rate. One token is
// added per interval (1/rate seconds). If the bucket is full, the
// token is discarded.
func (l *TokenBucketLimiter) refill(rate int) {
	interval := time.Second / time.Duration(rate)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-l.done:
			return
		case <-ticker.C:
			select {
			case l.tokens <- true:
			default:
				// Bucket full, discard token.
			}
		}
	}
}
