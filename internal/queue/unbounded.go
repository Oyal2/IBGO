// Package queue provides an unbounded FIFO queue used between the socket
// reader and the message dispatcher.
//
// The official IB clients place an unbounded queue between the reader
// thread and the decode/callback thread (Python queue.Queue, C#/Java
// Queue<EMessage>+signal) so a slow consumer can never backpressure the
// socket. This package is the Go equivalent.
package queue

import "sync"

// growthWarnThreshold is the queue depth at which the first slow-consumer
// warning fires; subsequent warnings fire at every doubling.
const growthWarnThreshold = 4096

// WarnFunc is invoked (on the pushing goroutine) when the queue depth
// crosses a warning threshold. May be nil.
type WarnFunc func(depth int)

// Unbounded is an unbounded FIFO queue safe for one or more producers and
// consumers. Pop blocks until an item is available or Close is called.
type Unbounded[T any] struct {
	mu       sync.Mutex
	notEmpty sync.Cond
	items    []T
	closed   bool
	nextWarn int
	warn     WarnFunc
}

// NewUnbounded creates an empty queue. warn may be nil.
func NewUnbounded[T any](warn WarnFunc) *Unbounded[T] {
	q := &Unbounded[T]{
		nextWarn: growthWarnThreshold,
		warn:     warn,
	}
	q.notEmpty.L = &q.mu
	return q
}

// Push appends an item. Push never blocks. Pushing to a closed queue is a
// no-op (the item is discarded).
func (q *Unbounded[T]) Push(item T) {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return
	}
	q.items = append(q.items, item)
	depth := len(q.items)
	warn := q.warn
	shouldWarn := depth >= q.nextWarn
	if shouldWarn {
		q.nextWarn *= 2
	}
	q.mu.Unlock()

	q.notEmpty.Signal()
	if shouldWarn && warn != nil {
		warn(depth)
	}
}

// Pop removes and returns the oldest item, blocking until one is
// available. It returns ok=false only when the queue is closed and fully
// drained.
func (q *Unbounded[T]) Pop() (item T, ok bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	for len(q.items) == 0 && !q.closed {
		q.notEmpty.Wait()
	}
	if len(q.items) == 0 {
		return item, false
	}

	item = q.items[0]
	// Zero the slot so the backing array does not pin the popped item.
	var zero T
	q.items[0] = zero
	q.items = q.items[1:]

	// Reset capacity once fully drained so a burst does not pin a large
	// backing array forever.
	if len(q.items) == 0 {
		q.items = nil
		if q.nextWarn > growthWarnThreshold {
			q.nextWarn = growthWarnThreshold
		}
	}
	return item, true
}

// Len returns the current queue depth.
func (q *Unbounded[T]) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.items)
}

// Close marks the queue closed and wakes all blocked Pop calls. Items
// already queued remain poppable; further Push calls are discarded.
func (q *Unbounded[T]) Close() {
	q.mu.Lock()
	q.closed = true
	q.mu.Unlock()
	q.notEmpty.Broadcast()
}
