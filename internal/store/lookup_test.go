package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCachedLookup(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	clock := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	calls, addr, fail := 0, "10.0.0.1", error(nil)
	lookup := cachedLookup(func(context.Context, string) ([]string, error) {
		calls++
		if fail != nil {
			return nil, fail
		}
		return []string{addr}, nil
	}, func() time.Time { return clock })
	check := func(step, want string, wantCalls int) {
		t.Helper()
		got, err := lookup(ctx, "db.example")
		if err != nil || len(got) != 1 || got[0] != want || calls != wantCalls {
			t.Errorf("%s: %v, %v after %d lookups, want %s after %d", step, got, err, calls, want, wantCalls)
		}
	}
	check("first", "10.0.0.1", 1)
	addr = "10.0.0.2"
	check("cached", "10.0.0.1", 1)
	clock = clock.Add(addressTTL)
	check("expired", "10.0.0.2", 2)
	clock, fail = clock.Add(addressTTL), errors.New("no answer")
	check("DNS down", "10.0.0.2", 3)
	if _, err := lookup(ctx, "other.example"); err == nil {
		t.Error("an unknown host without DNS returned no error")
	}
}
