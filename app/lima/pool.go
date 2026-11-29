package lima

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"
)

// DefaultParallelism is how many limactl commands run at once, unless
// config or SHIKARI_PARALLELISM says otherwise.
const DefaultParallelism = 3

var configParallelism = DefaultParallelism

// SetConfigParallelism sets the fallback parallelism loaded from user config.
// SHIKARI_PARALLELISM still takes precedence when set.
func SetConfigParallelism(n int) {
	if n >= 1 {
		configParallelism = n
	} else {
		configParallelism = DefaultParallelism
	}
}

// retryDelay is how long to wait before retrying a failed command.
var retryDelay = 3 * time.Second

// Parallelism returns how many limactl commands to run at once, from
// SHIKARI_PARALLELISM, else user config, else DefaultParallelism.
func Parallelism() int {
	value := os.Getenv("SHIKARI_PARALLELISM")
	if value == "" {
		return configParallelism
	}

	n, err := strconv.Atoi(value)
	if err != nil || n < 1 {
		fmt.Fprintf(os.Stderr, "ignoring SHIKARI_PARALLELISM=%q, it must be a number above 0\n", value)
		return configParallelism
	}

	return n
}

// RunAll calls fn for every VM name, with at most parallelism calls running at
// once, and retries each failed call up to retries times. It returns the
// errors of the calls that still failed, joined.
func RunAll(names []string, parallelism int, retries int, fn func(vmName string) error) error {
	return RunAllContext(context.Background(), names, parallelism, retries, func(_ context.Context, vmName string) error {
		return fn(vmName)
	})
}

// RunAllContext calls fn for every VM name, respecting context cancellation.
// When ctx is cancelled, no new tasks are started and pending retries abort
// immediately.
func RunAllContext(ctx context.Context, names []string, parallelism int, retries int, fn func(ctx context.Context, vmName string) error) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if parallelism < 1 {
		parallelism = 1
	}

	var wg sync.WaitGroup
	slots := make(chan struct{}, parallelism)
	errs := make([]error, len(names))

	for i, name := range names {
		if ctx.Err() != nil {
			errs[i] = ctx.Err()
			break
		}

		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
			errs[i] = ctx.Err()
			wg.Wait()
			return errors.Join(errs...)
		}

		wg.Add(1)
		go func(i int, name string) {
			defer wg.Done()
			defer func() { <-slots }()

			err := fn(ctx, name)
			for attempt := 1; err != nil && attempt <= retries && ctx.Err() == nil; attempt++ {
				outputMu.Lock()
				fmt.Fprintf(os.Stderr, "[%s] %v, retrying (%d/%d)\n", name, err, attempt, retries)
				outputMu.Unlock()

				if retryDelay > 0 {
					timer := time.NewTimer(retryDelay)
					select {
					case <-ctx.Done():
						timer.Stop()
						errs[i] = ctx.Err()
						return
					case <-timer.C:
					}
				}
				if ctx.Err() != nil {
					errs[i] = ctx.Err()
					return
				}
				err = fn(ctx, name)
			}
			errs[i] = err
		}(i, name)
	}

	wg.Wait()

	return errors.Join(errs...)
}

// Names returns the names of the instances.
func Names(instances []LimaVM) []string {
	names := make([]string, 0, len(instances))
	for _, instance := range instances {
		names = append(names, instance.Name)
	}

	return names
}
