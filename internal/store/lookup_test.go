package store

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestCachedLookup(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		var (
			calls atomic.Int32
			addr  atomic.Value
			down  atomic.Bool
		)
		addr.Store("10.0.0.1")
		lookup := cachedLookup(func(_ context.Context, _ string) ([]string, error) {
			calls.Add(1)
			time.Sleep(5 * time.Second)
			if down.Load() {
				return nil, errors.New("no answer")
			}
			return []string{addr.Load().(string)}, nil
		}, time.Now)
		// check asks five times at once: they must share one lookup.
		check := func(step, want string, wantCalls int32, wait time.Duration) {
			t.Helper()
			start := time.Now()
			var wg sync.WaitGroup
			for range 5 {
				wg.Go(func() {
					if got, err := lookup(t.Context(), "db.example"); err != nil || len(got) != 1 || got[0] != want {
						t.Errorf("%s: %v, %v, want %s", step, got, err, want)
					}
				})
			}
			wg.Wait()
			if took := time.Since(start); took != wait {
				t.Errorf("%s: waited %s, want %s", step, took, wait)
			}
			time.Sleep(6 * time.Second) // let a renewal finish
			if n := calls.Load(); n != wantCalls {
				t.Errorf("%s: %d lookups, want %d", step, n, wantCalls)
			}
		}
		check("first", "10.0.0.1", 1, 5*time.Second)
		addr.Store("10.0.0.2")
		check("cached", "10.0.0.1", 1, 0)
		time.Sleep(addressTTL)
		check("expired: the old address at once", "10.0.0.1", 2, 0)
		check("renewed", "10.0.0.2", 2, 0)
		down.Store(true)
		time.Sleep(addressTTL)
		check("DNS down: the last address", "10.0.0.2", 3, 0)

		if _, err := lookup(t.Context(), "other.example"); err == nil {
			t.Error("an unknown host without DNS returned no error")
		}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		if _, err := lookup(ctx, "slow.example"); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("a caller that gave up got %v", err)
		}
		time.Sleep(10 * time.Second)
	})
}
