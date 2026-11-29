package lima

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunAllLimitsParallelism(t *testing.T) {
	var running, peak atomic.Int32

	err := RunAll([]string{"a", "b", "c", "d", "e", "f"}, 2, 0, func(string) error {
		n := running.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		running.Add(-1)
		return nil
	})

	if err != nil {
		t.Fatalf("RunAll = %v", err)
	}
	if got := peak.Load(); got != 2 {
		t.Errorf("peak parallelism = %d, want 2", got)
	}
}

func TestRunAllRetriesAndJoinsErrors(t *testing.T) {
	retryDelay = 0
	t.Cleanup(func() { retryDelay = 3 * time.Second })

	var mu sync.Mutex
	calls := map[string]int{}
	errBroken := errors.New("broken")

	err := RunAll([]string{"flaky", "broken", "ok"}, 3, 1, func(name string) error {
		mu.Lock()
		calls[name]++
		n := calls[name]
		mu.Unlock()

		switch {
		case name == "flaky" && n == 1:
			return errors.New("transient")
		case name == "broken":
			return errBroken
		}
		return nil
	})

	if !errors.Is(err, errBroken) {
		t.Errorf("RunAll = %v, want the broken VM's error", err)
	}
	if err != nil && err.Error() != "broken" {
		t.Errorf("RunAll = %q, want only the error that survived retries", err)
	}

	want := map[string]int{"flaky": 2, "broken": 2, "ok": 1}
	for name, n := range want {
		if calls[name] != n {
			t.Errorf("%s called %d times, want %d", name, calls[name], n)
		}
	}
}

func TestParallelism(t *testing.T) {
	t.Cleanup(func() { SetConfigParallelism(DefaultParallelism) })

	for value, want := range map[string]int{"": DefaultParallelism, "1": 1, "5": 5, "0": DefaultParallelism, "x": DefaultParallelism} {
		t.Setenv("SHIKARI_PARALLELISM", value)
		if got := Parallelism(); got != want {
			t.Errorf("SHIKARI_PARALLELISM=%q: Parallelism() = %d, want %d", value, got, want)
		}
	}

	SetConfigParallelism(6)
	t.Setenv("SHIKARI_PARALLELISM", "")
	if got := Parallelism(); got != 6 {
		t.Errorf("config parallelism = %d, want 6", got)
	}
	t.Setenv("SHIKARI_PARALLELISM", "2")
	if got := Parallelism(); got != 2 {
		t.Errorf("env override = %d, want 2", got)
	}
}

func TestRunAllContextStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var started atomic.Int32

	err := RunAllContext(ctx, []string{"a", "b", "c", "d"}, 1, 0, func(ctx context.Context, name string) error {
		started.Add(1)
		cancel()
		return nil
	})

	if !errors.Is(err, context.Canceled) {
		t.Errorf("RunAllContext = %v, want context.Canceled", err)
	}
	if got := started.Load(); got != 1 {
		t.Errorf("started = %d, want 1", got)
	}
}

func TestRunAllContextCancelsRetryWait(t *testing.T) {
	origDelay := retryDelay
	retryDelay = 10 * time.Second
	t.Cleanup(func() { retryDelay = origDelay })

	ctx, cancel := context.WithCancel(context.Background())
	start := time.Now()

	err := RunAllContext(ctx, []string{"flaky"}, 1, 2, func(ctx context.Context, name string) error {
		go func() {
			time.Sleep(20 * time.Millisecond)
			cancel()
		}()
		return errors.New("boom")
	})

	if !errors.Is(err, context.Canceled) {
		t.Errorf("RunAllContext = %v, want context.Canceled", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("retry wait was not cancelled promptly: took %v", elapsed)
	}
}
