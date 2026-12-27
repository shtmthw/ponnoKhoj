package store

import (
	"context"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

// addressTTL is how long a database host's address is reused.
const addressTTL = time.Minute

// cachedLookup remembers the database host's address. Without it every new
// connection asks DNS again, and a single lost DNS packet costs a resolver's
// five-second timeout: a burst of first requests on a fresh serverless
// instance then waited longer than a request may take. An expired address is
// still used when the lookup fails.
func cachedLookup(lookup pgconn.LookupFunc, now func() time.Time) pgconn.LookupFunc {
	type entry struct {
		addrs []string
		at    time.Time
	}
	var mu sync.Mutex
	cache := map[string]entry{}
	return func(ctx context.Context, host string) ([]string, error) {
		mu.Lock()
		e, ok := cache[host]
		mu.Unlock()
		if ok && now().Sub(e.at) < addressTTL {
			return e.addrs, nil
		}
		// Not under the lock: one slow lookup must not hold up the others.
		addrs, err := lookup(ctx, host)
		if err != nil || len(addrs) == 0 {
			if ok {
				return e.addrs, nil
			}
			return addrs, err
		}
		mu.Lock()
		cache[host] = entry{addrs, now()}
		mu.Unlock()
		return addrs, nil
	}
}
