# 0019. Run on Vercel without a worker process

- Status: accepted
- Date: 2026-12-25
- Amends: [0004](0004-river-periodic-jobs.md), [0007](0007-in-memory-rate-limits.md)

## Context
The site should run on Vercel's free plan. There, a Go server is one function: an instance runs while it answers requests, is frozen or removed afterwards, and may take 300 s per request. That breaks four assumptions: a `worker` process that is always up, a second port for metrics, limits and politeness kept in one process's memory, and database connections with session state (serverless databases are reached through PgBouncer in transaction mode, which refused our connections outright because of a startup parameter).

## Options
1. Keep the worker on another host, and only the web process on Vercel.
2. Vercel's own background products (Queues, Workflows, Daemons). Queues and Workflows have no Go SDK. A Daemon is a container that is always on, which does not suit a free plan.
3. Run River's jobs inside the requests that wait for them.

## Decision
Option 3, switched on by `SERVERLESS` (the default on Vercel). The page already polls for estimates and fresh prices. In this mode the poll calls `jobs.Runner`, which starts a short-lived, poll-only River client, waits for the result and stops the client before answering. Jobs, retries and uniqueness are River's, unchanged.

- Offer refreshes and estimates are separate River queues. Refreshes need a lease (`worker_leases`), so one instance at a time reads the online shops. Estimates touch no shop and run side by side.
- `/internal/cron`, called hourly by Vercel's scheduler with `CRON_SECRET`, runs the maintenance job and gives River time for its upkeep: due retries, and jobs still marked running after their instance was killed.
- Limits on sign-in, estimates and reports are also counted per minute in Postgres (`rate_counters`, keyed hashes, unlogged).
- The search threshold is set per transaction, not per connection. This applies everywhere, so there is one code path.
- `cmd/server` exists because Vercel looks for an entrypoint with that name. It runs the same `app.Serve` as `ponnokhoj serve`.

## Consequences
- Kubernetes, Compose and local setups keep the worker and behave as before.
- A visitor who closes the page does not stop the job: the request finishes it. One who never polls (no JavaScript) waits on the form post instead.
- An instance killed mid-job leaves that job for up to ten minutes plus the next upkeep.
- `LLM_TIMEOUT` is capped at 200 s in this mode.
