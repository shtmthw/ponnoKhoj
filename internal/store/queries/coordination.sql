-- name: AcquireLease :execrows
-- Takes or renews a named lease. One row means the caller holds it now; no
-- row means someone else does.
INSERT INTO worker_leases (name, holder, expires_at)
VALUES (@name, @holder, now() + make_interval(secs => @ttl_seconds::float8))
ON CONFLICT (name) DO UPDATE SET holder = EXCLUDED.holder, expires_at = EXCLUDED.expires_at
WHERE worker_leases.holder = EXCLUDED.holder OR worker_leases.expires_at <= now();

-- name: ReleaseLease :exec
-- Gives a lease up after a short pause, so the next holder's first request
-- to an online shop still keeps its distance from this holder's last one.
UPDATE worker_leases SET expires_at = now() + make_interval(secs => @pause_seconds::float8)
WHERE name = @name AND holder = @holder;

-- name: BumpRateCounter :one
INSERT INTO rate_counters (key, window_start) VALUES (@key, date_trunc('minute', now()))
ON CONFLICT (key, window_start) DO UPDATE SET hits = rate_counters.hits + 1
RETURNING hits;

-- name: DeleteOldRateCounters :execrows
DELETE FROM rate_counters WHERE window_start < now() - interval '10 minutes';
