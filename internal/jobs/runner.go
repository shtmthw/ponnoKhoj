package jobs

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/shtmthw/ponnoKhoj/internal/store/db"
)

// Runner works the job queues from inside requests, for hosts that have no
// worker process and only run an instance while it is answering one (see
// docs/vercel.md). A request that waits for a job calls Await: that starts
// a short-lived River client, which works whatever is queued until the
// caller has what it came for, and then stops cleanly, all before the
// request is answered.
//
// The jobs, their retries and their uniqueness are exactly those of the
// worker process; only who runs them differs.
type Runner struct {
	deps   WorkerDeps
	holder string
	// tick is how often a waiting request looks again.
	tick time.Duration

	mu     sync.Mutex
	queues map[string]*queueRun
	closed bool
}

// queueRun is this process's work on one queue, shared by every request
// waiting on it.
type queueRun struct {
	mu      sync.Mutex
	waiters int
	client  *river.Client[pgx.Tx]
	renewed time.Time
}

// leaseTTL is how long a queue stays claimed by a process that stopped
// renewing (it was killed), and leaseRenew how often a live one renews.
// leasePause keeps the polite distance between two holders' requests to the
// same shop (see sources.realShopInterval).
const (
	leaseTTL   = 45 * time.Second
	leaseRenew = 15 * time.Second
	leasePause = 5 * time.Second
	// stopGrace is how long jobs may keep running once nobody waits for the
	// queue any more. Jobs cut off here are retried later.
	stopGrace = 25 * time.Second
	// upkeepFor is how long a client stays up when River's own upkeep has
	// something to do: winning its leader election, then moving due retries
	// and the jobs of killed processes back into the queue.
	upkeepFor = 12 * time.Second
)

// NewRunner builds a runner.
func NewRunner(deps WorkerDeps) *Runner {
	var b [8]byte
	_, _ = rand.Read(b[:]) // crypto/rand.Read never fails on supported platforms
	return &Runner{deps: deps, holder: hex.EncodeToString(b[:]), tick: 400 * time.Millisecond, queues: map[string]*queueRun{}}
}

// leased says whether only one process at a time may work a queue. Offer
// refreshes read other people's shops at a polite pace that each process can
// only keep for itself; estimates touch no shop and run side by side.
func leased(queue string) bool { return queue == QueueRefresh }

// Await works queue until done reports true, the queue is empty, or budget
// is spent. It does not stop when ctx is cancelled (the shopper closed the
// page): the work is paid for and the next visitor will want it.
func (r *Runner) Await(ctx context.Context, queue string, budget time.Duration, done func(context.Context) (bool, error)) error {
	return r.await(ctx, queue, budget, time.Time{}, done)
}

// await is Await with a client kept up until upkeepUntil even if the queue
// is empty.
func (r *Runner) await(ctx context.Context, queue string, budget time.Duration, upkeepUntil time.Time, done func(context.Context) (bool, error)) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), budget)
	defer cancel()
	run := r.join(queue)
	defer r.leave(ctx, run, queue)
	for {
		ok, err := done(ctx)
		if ctx.Err() != nil {
			return nil // out of budget
		}
		if err != nil || ok {
			return err
		}
		b, err := r.backlog(ctx, queue)
		if err != nil {
			return err
		}
		if b.overdue > 0 && upkeepUntil.IsZero() {
			upkeepUntil = time.Now().Add(upkeepFor)
		}
		upkeep := time.Now().Before(upkeepUntil)
		if b.waiting+b.running == 0 && !upkeep {
			return nil // nothing left that could make done true
		}
		if err := r.ensure(ctx, run, queue, b.waiting > 0 || upkeep); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return nil // out of budget; the job is still queued or running
		case <-time.After(r.tick):
		}
	}
}

// Housekeep runs the maintenance job and works off what is queued, within
// budget: what the worker process does all the time, done once per scheduled
// call. River's own upkeep runs alongside for at least upkeepFor.
func (r *Runner) Housekeep(ctx context.Context, budget time.Duration) error {
	client, err := river.NewClient(riverpgxv5.New(r.deps.Store.Pool), &river.Config{Logger: r.deps.Log})
	if err != nil {
		return fmt.Errorf("jobs: insert-only client: %w", err)
	}
	if _, err := client.Insert(ctx, MaintenanceArgs{}, nil); err != nil {
		return fmt.Errorf("jobs: enqueue maintenance: %w", err)
	}
	untilEmpty := func(context.Context) (bool, error) { return false, nil }
	start := time.Now()
	if err := r.await(ctx, QueueRefresh, budget, start.Add(upkeepFor), untilEmpty); err != nil {
		return err
	}
	return r.Await(ctx, QueueEstimate, max(budget-time.Since(start), 5*time.Second), untilEmpty)
}

// Close hard-stops whatever still runs, so that its jobs are released for a
// retry instead of looking busy until rescueAfter. It is the last step
// before the pool closes.
func (r *Runner) Close(ctx context.Context) error {
	r.mu.Lock()
	r.closed = true
	runs := r.queues
	r.queues = map[string]*queueRun{}
	r.mu.Unlock()
	var errs []error
	for queue, run := range runs {
		run.mu.Lock()
		if run.client != nil {
			if err := run.client.StopAndCancel(ctx); err != nil {
				errs = append(errs, fmt.Errorf("jobs: stop queue %s: %w", queue, err))
			}
			run.client = nil
		}
		run.mu.Unlock()
	}
	return errors.Join(errs...)
}

func (r *Runner) isClosed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.closed
}

func (r *Runner) join(queue string) *queueRun {
	r.mu.Lock()
	run, ok := r.queues[queue]
	if !ok {
		run = &queueRun{}
		r.queues[queue] = run
	}
	r.mu.Unlock() // before run.mu: a queue that is stopping must not hold up the others
	run.mu.Lock()
	run.waiters++
	run.mu.Unlock()
	return run
}

// leave drops a waiter. The last one stops the client and waits for its
// running jobs, because the instance may be frozen once it has answered.
func (r *Runner) leave(ctx context.Context, run *queueRun, queue string) {
	run.mu.Lock()
	defer run.mu.Unlock()
	run.waiters--
	if run.waiters > 0 || run.client == nil {
		return
	}
	r.stop(ctx, run, queue)
}

// stop ends the queue's client. ctx may be spent already; stopping gets its
// own time. The caller holds run.mu.
func (r *Runner) stop(ctx context.Context, run *queueRun, queue string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), stopGrace+10*time.Second)
	defer cancel()
	// SoftStopTimeout (below) turns this into a hard stop after stopGrace.
	if err := run.client.Stop(ctx); err != nil {
		r.deps.Log.ErrorContext(ctx, "queue did not stop cleanly", "queue", queue, "error", err)
	}
	run.client = nil
	if leased(queue) {
		if err := r.deps.Store.ReleaseLease(ctx, db.ReleaseLeaseParams{Name: queue, Holder: r.holder, PauseSeconds: leasePause.Seconds()}); err != nil {
			r.deps.Log.WarnContext(ctx, "could not release the queue lease", "queue", queue, "error", err)
		}
	}
}

// ensure keeps this process's client for the queue running, starting one if
// there is work to pick up and no other process holds the lease.
func (r *Runner) ensure(ctx context.Context, run *queueRun, queue string, work bool) error {
	run.mu.Lock()
	defer run.mu.Unlock()
	if r.isClosed() || (run.client == nil && !work) {
		return nil // shutting down, or another process is running what is left
	}
	if leased(queue) && (run.client == nil || time.Since(run.renewed) > leaseRenew) {
		n, err := r.deps.Store.AcquireLease(ctx, db.AcquireLeaseParams{Name: queue, Holder: r.holder, TtlSeconds: leaseTTL.Seconds()})
		if err != nil {
			return fmt.Errorf("jobs: queue lease: %w", err)
		}
		if n == 0 {
			if run.client != nil { // frozen past the TTL and overtaken
				r.stop(ctx, run, queue)
			}
			return nil
		}
		run.renewed = time.Now()
	}
	if run.client != nil {
		return nil
	}
	cfg := workerConfig(r.deps, queue)
	cfg.PollOnly = true // LISTEN does not work through a transaction-mode pooler
	cfg.FetchPollInterval = 500 * time.Millisecond
	cfg.SoftStopTimeout = stopGrace
	client, err := river.NewClient(riverpgxv5.New(r.deps.Store.Pool), cfg)
	if err != nil {
		return fmt.Errorf("jobs: serverless client: %w", err)
	}
	// Not the request's context: cancelling it would hard-stop every job.
	if err := client.Start(context.WithoutCancel(ctx)); err != nil {
		return fmt.Errorf("jobs: start serverless client: %w", err)
	}
	run.client = client
	return nil
}

// backlog is the state of one queue across every process.
type backlog struct {
	waiting int64 // due and free to be picked up
	running int64 // being worked
	// overdue jobs need River's upkeep before anyone can pick them up:
	// failed ones whose retry is due, and ones still marked running long
	// after their process must have died.
	overdue int64
}

func (r *Runner) backlog(ctx context.Context, queue string) (backlog, error) {
	var b backlog
	err := r.deps.Store.Pool.QueryRow(ctx, `
SELECT count(*) FILTER (WHERE state = 'available'),
       count(*) FILTER (WHERE state = 'running' AND NOT stuck),
       count(*) FILTER (WHERE state = 'retryable' OR (state = 'running' AND stuck))
FROM (SELECT state, attempted_at < now() - make_interval(secs => $2) AS stuck
      FROM river_job
      WHERE queue = $1 AND state IN ('available', 'running', 'retryable') AND scheduled_at <= now()) j`,
		queue, rescueAfter.Seconds()).Scan(&b.waiting, &b.running, &b.overdue)
	if err != nil {
		return backlog{}, fmt.Errorf("jobs: queue backlog: %w", err)
	}
	return b, nil
}
