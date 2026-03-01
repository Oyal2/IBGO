package ratelimit

import "context"

// RateLimiter controls the outbound message rate to IB Gateway/TWS.
// Implement this interface to provide custom rate limiting behavior
// such as shared limiters across multiple clients, adaptive backoff,
// or no-op limiters for testing.
type RateLimiter interface {
	Wait(ctx context.Context) error
	TryAcquire() bool
	Close()
}
