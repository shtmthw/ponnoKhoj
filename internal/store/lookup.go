package store

import (
	"context"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/sync/singleflight"
)

const (
	// addressTTL is how long a database host's address is used before it is
	// looked up again.
	addressTTL = time.Minute
	// lookupTimeout leaves room for the resolver's own five-second retries.
	lookupTimeout = 15 * time.Second
)

// cachedLookup remembers the database host's address and never has two
// lookups of it under way. Every new connection asks for the address, and
// identical DNS queries sent at the same moment get lost: five at once took
// 5 to 10 s (the resolver's retry), one alone a few milliseconds. The first
// requests on a fresh serverless instance hit exactly that. A known address
// is returned at once even when it has expired; the renewal runs alongside.
func cachedLookup(lookup pgconn.LookupFunc, now func() time.Time) pgconn.LookupFunc {
	type entry struct {
		addrs []string
		at    time.Time
	}
	var (
		mu     sync.Mutex
		cache  = map[string]entry{}
		flight singleflight.Group
	)
	renew := func(ctx context.Context, host string) <-chan singleflight.Result {
		return flight.DoChan(host, func() (any, error) {
			// Shared by every waiting connection, so not bound to one's context.
			ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), lookupTimeout)
			defer cancel()
			addrs, err := lookup(ctx, host)
			if err == nil && len(addrs) > 0 {
				mu.Lock()
				cache[host] = entry{addrs, now()}
				mu.Unlock()
			}
			return addrs, err
		})
	}
	return func(ctx context.Context, host string) ([]string, error) {
		mu.Lock()
		e, ok := cache[host]
		mu.Unlock()
		if ok {
			if now().Sub(e.at) >= addressTTL {
				renew(ctx, host)
			}
			return e.addrs, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case res := <-renew(ctx, host):
			addrs, _ := res.Val.([]string)
			return addrs, res.Err
		}
	}
}
