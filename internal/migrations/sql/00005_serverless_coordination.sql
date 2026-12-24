-- +goose Up
-- Coordination between short-lived processes. On a serverless host (Vercel)
-- there is no single worker and no long-lived web pod, so what used to live
-- in one process's memory lives here. Additive: the previous release ignores
-- both tables (expand/contract).

-- Who may work a queue right now. Online shops are read at a polite pace that
-- only holds if one process at a time does the reading. A holder renews its
-- lease while it works; one that dies loses it when the lease expires.
CREATE TABLE worker_leases (
    name       text PRIMARY KEY CHECK (name <> ''),
    holder     text NOT NULL CHECK (holder <> ''),
    expires_at timestamptz NOT NULL
);

-- Per-client request counts in one-minute windows, shared by every process.
-- key is a limiter name and a keyed hash of the client address, never the
-- address itself. Unlogged: losing the counts in a crash only resets limits.
CREATE UNLOGGED TABLE rate_counters (
    key          text        NOT NULL,
    window_start timestamptz NOT NULL,
    hits         integer     NOT NULL DEFAULT 1 CHECK (hits > 0),
    PRIMARY KEY (key, window_start)
);
CREATE INDEX rate_counters_window_idx ON rate_counters (window_start);

-- +goose Down
DROP TABLE rate_counters;
DROP TABLE worker_leases;
