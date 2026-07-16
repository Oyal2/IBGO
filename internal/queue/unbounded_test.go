package queue

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestUnbounded_FIFOOrder(t *testing.T) {
	q := NewUnbounded[int](nil)
	for i := 0; i < 100; i++ {
		q.Push(i)
	}
	for i := 0; i < 100; i++ {
		got, ok := q.Pop()
		if !ok {
			t.Fatalf("Pop()[%d]: unexpected close", i)
		}
		if got != i {
			t.Fatalf("Pop()[%d] = %d, want %d", i, got, i)
		}
	}
}

func TestUnbounded_PopBlocksUntilPush(t *testing.T) {
	q := NewUnbounded[string](nil)

	got := make(chan string, 1)
	go func() {
		v, ok := q.Pop()
		if ok {
			got <- v
		}
	}()

	// Give the goroutine time to block in Pop.
	time.Sleep(20 * time.Millisecond)
	q.Push("hello")

	select {
	case v := <-got:
		if v != "hello" {
			t.Fatalf("Pop() = %q, want %q", v, "hello")
		}
	case <-time.After(time.Second):
		t.Fatal("Pop did not unblock after Push")
	}
}

func TestUnbounded_CloseDrainsRemaining(t *testing.T) {
	q := NewUnbounded[int](nil)
	q.Push(1)
	q.Push(2)
	q.Close()

	if v, ok := q.Pop(); !ok || v != 1 {
		t.Fatalf("Pop() = %d,%v; want 1,true", v, ok)
	}
	if v, ok := q.Pop(); !ok || v != 2 {
		t.Fatalf("Pop() = %d,%v; want 2,true", v, ok)
	}
	if _, ok := q.Pop(); ok {
		t.Fatal("Pop() after drain should report closed")
	}
}

func TestUnbounded_CloseUnblocksPop(t *testing.T) {
	q := NewUnbounded[int](nil)

	done := make(chan struct{})
	go func() {
		_, ok := q.Pop()
		if ok {
			t.Error("Pop() = ok on empty closed queue")
		}
		close(done)
	}()

	time.Sleep(20 * time.Millisecond)
	q.Close()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Pop did not unblock after Close")
	}
}

func TestUnbounded_PushAfterCloseDiscarded(t *testing.T) {
	q := NewUnbounded[int](nil)
	q.Close()
	q.Push(42)
	if got := q.Len(); got != 0 {
		t.Fatalf("Len() = %d after Push-on-closed, want 0", got)
	}
}

func TestUnbounded_WarnFiresAtThresholdAndDoublings(t *testing.T) {
	var warns atomic.Int32
	q := NewUnbounded[int](func(depth int) { warns.Add(1) })

	for i := 0; i < growthWarnThreshold*2; i++ {
		q.Push(i)
	}
	// One warning at the threshold, one at the first doubling.
	if got := warns.Load(); got != 2 {
		t.Fatalf("warn count = %d, want 2", got)
	}
}

func TestUnbounded_ConcurrentProducersConsumers(t *testing.T) {
	const producers = 4
	const perProducer = 10_000

	q := NewUnbounded[int](nil)
	var wg sync.WaitGroup

	for p := 0; p < producers; p++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perProducer; i++ {
				q.Push(i)
			}
		}()
	}

	var popped atomic.Int64
	var cwg sync.WaitGroup
	for c := 0; c < 2; c++ {
		cwg.Add(1)
		go func() {
			defer cwg.Done()
			for {
				if _, ok := q.Pop(); !ok {
					return
				}
				popped.Add(1)
			}
		}()
	}

	wg.Wait()
	// Wait for consumers to drain everything, then close.
	for q.Len() > 0 {
		time.Sleep(time.Millisecond)
	}
	q.Close()
	cwg.Wait()

	if got := popped.Load(); got != producers*perProducer {
		t.Fatalf("popped %d items, want %d", got, producers*perProducer)
	}
}
