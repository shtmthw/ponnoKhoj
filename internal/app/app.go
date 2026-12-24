// Package app wires ponnoKhoj's services together. The CLI's serve and
// worker commands and the integration tests all build the application here,
// so tests exercise exactly what runs in production.
package app

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/shtmthw/ponnoKhoj/internal/api"
	"github.com/shtmthw/ponnoKhoj/internal/auth"
	"github.com/shtmthw/ponnoKhoj/internal/config"
	"github.com/shtmthw/ponnoKhoj/internal/domain"
	"github.com/shtmthw/ponnoKhoj/internal/estimate"
	"github.com/shtmthw/ponnoKhoj/internal/httpx"
	"github.com/shtmthw/ponnoKhoj/internal/jobs"
	"github.com/shtmthw/ponnoKhoj/internal/llm"
	"github.com/shtmthw/ponnoKhoj/internal/migrations"
	"github.com/shtmthw/ponnoKhoj/internal/moderation"
	"github.com/shtmthw/ponnoKhoj/internal/observability"
	"github.com/shtmthw/ponnoKhoj/internal/pricefinder"
	"github.com/shtmthw/ponnoKhoj/internal/sources"
	"github.com/shtmthw/ponnoKhoj/internal/store"
	"github.com/shtmthw/ponnoKhoj/internal/store/db"
	"github.com/shtmthw/ponnoKhoj/internal/vendor"
	"github.com/shtmthw/ponnoKhoj/internal/version"
	"github.com/shtmthw/ponnoKhoj/internal/web"
)

// Runtime is what both long-running commands (and the integration tests)
// set up first: configuration, logging, metrics, the database and the
// online source registry.
type Runtime struct {
	Cfg      config.Config
	Log      *slog.Logger
	Metrics  *observability.Metrics
	Store    *store.Store
	Registry *sources.Registry
	// Runner works the job queues from inside requests; nil unless the
	// configuration says SERVERLESS.
	Runner   *jobs.Runner
	shutdown []func(context.Context) error
}

// NewRuntime builds the runtime from an already validated configuration.
func NewRuntime(ctx context.Context, cfg config.Config, stderr io.Writer, service string) (*Runtime, error) {
	log := observability.NewLogger(stderr, cfg.LogFormat, cfg.LogLevel).With("service", service)
	slog.SetDefault(log)
	log.Info("starting", "version", version.Version, "commit", version.Commit, "env", cfg.Env)

	traceShutdown, err := observability.SetupTracing(ctx, cfg.TracingEnabled, service)
	if err != nil {
		return nil, err
	}
	st, err := store.Open(ctx, cfg.DatabaseURL, int32(cfg.DBMaxConns)) //nolint:gosec // validated to [2, 200]
	if err != nil {
		return nil, err
	}
	registry, err := sources.NewRegistry(sources.RegistryConfig{
		Enabled: cfg.SourceEnabled, ContactURL: cfg.PublicBaseURL, DemoShopBaseURL: cfg.DemoShopBaseURL,
	}, cfg.SourcesEnabled)
	if err != nil {
		st.Close()
		return nil, err
	}
	rt := &Runtime{
		Cfg: cfg, Log: log, Metrics: observability.NewMetrics(), Store: st, Registry: registry,
		shutdown: []func(context.Context) error{traceShutdown},
	}
	if cfg.Serverless {
		rt.UseRunner(nil)
	}
	return rt, nil
}

// UseRunner builds the serverless job runner. llmClient overrides the
// configured LLM endpoint (tests); nil uses the configuration. It must come
// before Handlers.
func (rt *Runtime) UseRunner(llmClient llm.Client) {
	deps := rt.workerDeps(llmClient)
	deps.EstimateTimeout = rt.estimateBudget()
	rt.Runner = jobs.NewRunner(deps)
	rt.shutdown = append(rt.shutdown, func(ctx context.Context) error { return rt.Runner.Close(ctx) })
}

// Time budgets of requests that do background work themselves. The longest,
// an estimate with the largest allowed LLM_TIMEOUT plus the runner's grace
// for stopping, stays under Vercel's 300 s limit for one request.
const (
	refreshBudget   = 90 * time.Second
	housekeepBudget = 100 * time.Second
	serverlessLimit = 290 * time.Second
)

// estimateBudget is how long one estimate may take: the model's budget plus
// time to gather evidence and save.
func (rt *Runtime) estimateBudget() time.Duration {
	if !rt.Cfg.LLMEnabled {
		return 45 * time.Second
	}
	return rt.Cfg.LLMTimeout + 45*time.Second
}

// driver lets the price finder run queued jobs within a request.
type driver struct{ rt *Runtime }

// DriveEstimate implements pricefinder.Driver.
func (d driver) DriveEstimate(ctx context.Context, productID int64, cell string, radiusM int) error {
	return d.rt.Runner.Await(ctx, jobs.QueueEstimate, d.rt.estimateBudget(), func(ctx context.Context) (bool, error) {
		status, err := d.rt.Store.GetEstimateStatus(ctx, db.GetEstimateStatusParams{ProductID: productID, Cell: cell, RadiusM: int32(radiusM)}) //nolint:gosec // radius is bucketed to <= 25000
		if store.IsNotFound(err) {
			return true, nil
		}
		return status != string(domain.EstimatePending), err
	})
}

// DriveRefresh implements pricefinder.Driver.
func (d driver) DriveRefresh(ctx context.Context, productID int64) error {
	asked := time.Now()
	return d.rt.Runner.Await(ctx, jobs.QueueRefresh, refreshBudget, func(ctx context.Context) (bool, error) {
		row, err := d.rt.Store.GetProductRefresh(ctx, productID)
		if store.IsNotFound(err) {
			return true, nil
		}
		if err != nil {
			return false, err
		}
		// Attempted recently enough that a search would not queue it again.
		return row.LastAttemptAt != nil && asked.Sub(*row.LastAttemptAt) <= d.rt.Cfg.OfferCacheTTL, nil
	})
}

// Close flushes tracing and closes the pool: the last shutdown step.
// ctx may already be cancelled (shutdown); the steps get their own deadline.
func (rt *Runtime) Close(ctx context.Context) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	for _, fn := range rt.shutdown {
		if err := fn(ctx); err != nil {
			rt.Log.Warn("shutdown step failed", "error", err)
		}
	}
	rt.Store.Close()
	rt.Log.Info("shutdown: database pool closed")
}

// statsFlushInterval is how often aggregated search counts are written.
const statsFlushInterval = 30 * time.Second

// flushSearchStats writes the finder's search counts every
// statsFlushInterval and once more during shutdown, before the pool closes.
func (rt *Runtime) flushSearchStats(finder *pricefinder.Service) {
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(statsFlushInterval)
		defer tick.Stop()
		for {
			select {
			case <-tick.C:
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				if err := finder.FlushStats(ctx); err != nil {
					rt.Log.Warn("could not record search stats", "error", err)
				}
				cancel()
			case <-stop:
				return
			}
		}
	}()
	rt.shutdown = append(rt.shutdown, func(ctx context.Context) error {
		close(stop)
		<-done
		return finder.FlushStats(ctx)
	})
}

// SyncSources records the source catalog and feature flags in the database.
func (rt *Runtime) SyncSources(ctx context.Context) error {
	return rt.Registry.Sync(ctx, func(ctx context.Context, row sources.SourceRow) error {
		return rt.Store.UpsertSource(ctx, db.UpsertSourceParams{
			ID: row.ID, Name: row.Name, BaseUrl: row.BaseURL, AccessMethod: row.AccessMethod,
			ComplianceStatus: row.Compliance, Enabled: row.Enabled,
		})
	})
}

// ReadyCheck passes when the database answers and its schema is at least
// the version this binary expects. "At least" matters: migrations follow
// expand/contract, so during a rollout the previous release must stay ready
// against the already-migrated schema.
func (rt *Runtime) ReadyCheck(ctx context.Context) error {
	v, err := rt.Store.SchemaVersion(ctx)
	if err != nil {
		return errors.New("database unreachable")
	}
	if want := migrations.ExpectedVersion(); v < want {
		return fmt.Errorf("schema version %d is older than expected %d", v, want)
	}
	return nil
}

// EstimateParams maps the configuration onto the estimator parameters.
func (rt *Runtime) EstimateParams() estimate.Params {
	p := estimate.DefaultParams()
	p.MinEvidence = rt.Cfg.EstimateMinEvidence
	p.FreshFor = rt.Cfg.ListingFreshFor
	p.ListingMaxAge = rt.Cfg.ListingStaleFor
	p.OfferMaxAge = rt.Cfg.OfferMaxAge
	p.EnvelopeLow, p.EnvelopeHigh = rt.Cfg.EstimateEnvelopeLow, rt.Cfg.EstimateEnvelopeHigh
	if rt.Cfg.LLMEnabled {
		// A minute on top for waiting in the queue and gathering evidence.
		p.PendingFor = rt.Cfg.LLMTimeout + time.Minute
	}
	return p
}

// EstimateService builds the estimate service. Only the worker passes
// withLLM: the web process merely looks estimates up. llmClient overrides the
// HTTP client (tests pass a fake); nil uses the configured endpoint.
func (rt *Runtime) EstimateService(withLLM bool, llmClient llm.Client) *estimate.Service {
	var agent *estimate.Agent
	if withLLM && rt.Cfg.LLMEnabled {
		if llmClient == nil {
			llmClient = llm.NewHTTPClient(rt.Cfg.LLMBaseURL, rt.Cfg.LLMAPIKey)
		}
		agent = estimate.NewAgent(llmClient, estimate.AgentConfig{
			Model: rt.Cfg.LLMModel, MaxSteps: rt.Cfg.LLMMaxSteps, Timeout: rt.Cfg.LLMTimeout, MaxTokens: rt.Cfg.LLMMaxTokens,
		})
	}
	return estimate.NewService(rt.Store, rt.EstimateParams(), rt.Cfg.EstimateTTL, agent, rt.Metrics, rt.Log)
}

// Handlers builds the main HTTP handler (web UI, JSON API, health endpoints,
// full middleware chain) and the metrics handler.
func (rt *Runtime) Handlers(ready *httpx.Readiness) (main, metrics http.Handler, err error) {
	cfg := rt.Cfg
	authSvc, err := auth.NewService(rt.Store, auth.Config{SessionTTL: cfg.SessionTTL, AdminSessionTTL: cfg.AdminSessionTTL, CookieSecure: cfg.CookieSecure})
	if err != nil {
		return nil, nil, err
	}
	enqueuer, err := jobs.NewEnqueuer(rt.Store.Pool, rt.Log)
	if err != nil {
		return nil, nil, err
	}
	freshness := domain.FreshnessPolicy{FreshFor: cfg.ListingFreshFor, StaleFor: cfg.ListingStaleFor}
	finderCfg := pricefinder.Config{
		DefaultRadiusM: cfg.SearchDefaultRadiusM, MaxRadiusM: cfg.SearchMaxRadiusM, Freshness: freshness,
		OfferCacheTTL: cfg.OfferCacheTTL, OfferMaxAge: cfg.OfferMaxAge, SourcesEnabled: len(rt.Registry.Enabled()), SearchSourcesEnabled: rt.Registry.SearchersEnabled(),
	}
	if rt.Runner != nil {
		finderCfg.Driver = driver{rt}
	}
	finder := pricefinder.NewService(rt.Store, rt.EstimateService(false, nil), enqueuer, finderCfg, rt.Metrics, rt.Log)
	rt.flushSearchStats(finder)
	vendorSvc := vendor.NewService(rt.Store, vendor.Config{AutoVerifyShops: cfg.AutoVerifyShops, Freshness: freshness, CSVMaxRows: cfg.CSVMaxRows})
	moderationSvc := moderation.NewService(rt.Store, cfg.ReportHideThreshold, cfg.AppSecret)

	ipResolver := httpx.NewClientIPResolver(cfg.TrustedProxies).FromHeader(cfg.ClientIPHeader)
	searchLimit := httpx.NewRateLimiter(cfg.RateLimitSearchPerMin)
	estimateLimit := httpx.NewRateLimiter(cfg.RateLimitEstimatePerMin)
	authLimit := httpx.NewRateLimiter(cfg.RateLimitAuthPerMin)
	reportLimit := httpx.NewRateLimiter(cfg.RateLimitReportPerMin)
	if cfg.Serverless {
		// Instances come and go with traffic, so the limits that protect
		// accounts, moderation and the LLM bill are counted in Postgres too.
		estimateLimit.Share(rt.sharedCounter("estimate"))
		authLimit.Share(rt.sharedCounter("auth"))
		reportLimit.Share(rt.sharedCounter("report"))
	}

	webSrv, err := web.New(web.Deps{
		Cfg: cfg, Store: rt.Store, Auth: authSvc, Finder: finder, Vendor: vendorSvc, Moderation: moderationSvc,
		Log: rt.Log, ClientIP: ipResolver.ClientKey,
		Limits: web.Limits{
			Search: searchLimit, Estimate: estimateLimit,
			// The estimate panel polls every 2 s while pending; give it its
			// own budget so polling cannot starve searching.
			Poll:   httpx.NewRateLimiter(max(cfg.RateLimitSearchPerMin, 60)),
			Auth:   authLimit,
			Report: reportLimit,
		},
	})
	if err != nil {
		return nil, nil, err
	}
	apiSrv := api.New(api.Deps{
		Cfg: cfg, Store: rt.Store, Finder: finder, Log: rt.Log, ClientIP: ipResolver.ClientKey,
		SearchLimit: searchLimit, EstimateLimit: estimateLimit,
	})

	router := httpx.NewRouter()
	router.Handle("GET /livez", httpx.LivezHandler())
	router.Handle("GET /readyz", httpx.ReadyzHandler(ready, rt.ReadyCheck))
	apiSrv.Register(router)
	webSrv.Register(router)
	if rt.Runner != nil && cfg.CronSecret != "" {
		router.Handle("GET /internal/cron", rt.cronHandler(finder))
	}

	tileOrigin, err := cfg.MapTileOrigin()
	if err != nil {
		return nil, nil, err
	}
	handler := httpx.Chain(router,
		httpx.Observe(rt.Log, rt.Metrics, observability.Tracer(), ipResolver.ClientIP),
		httpx.Recover(rt.Log),
		httpx.SecurityHeaders(httpx.SecurityConfig{TileOrigin: tileOrigin, HSTS: cfg.Env == "prod"}),
		httpx.CrossOrigin(),
		// Global body cap: the CSV upload limit plus form overhead. Ordinary
		// forms apply a much smaller cap of their own.
		httpx.BodyLimit(cfg.CSVMaxBytes+64<<10),
		httpx.TimeoutFunc(rt.requestLimit),
	)
	metricsMux := http.NewServeMux()
	metricsMux.Handle("GET /metrics", rt.Metrics.Handler())

	return handler, metricsMux, nil
}

// requestLimit is how long a request may take. Pages answer from the
// database and get 15 s. A bulk upload writes thousands of rows. Without a
// worker process, the requests that wait for a job run it.
func (rt *Runtime) requestLimit(r *http.Request) time.Duration {
	if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/vendor/shops/") && strings.HasSuffix(r.URL.Path, "/bulk") {
		return 2 * time.Minute
	}
	if rt.Runner != nil {
		switch r.URL.Path {
		case "/estimate", "/online", "/api/v1/estimates", "/internal/cron":
			return serverlessLimit
		}
	}
	return 15 * time.Second
}

// sharedCounter counts a limiter's events in Postgres. Clients are stored as
// a keyed hash, never as an address.
func (rt *Runtime) sharedCounter(limiter string) httpx.SharedCounter {
	return func(ctx context.Context, client string) (int, error) {
		mac := hmac.New(sha256.New, []byte(rt.Cfg.AppSecret))
		mac.Write([]byte("rate:" + limiter + ":" + client))
		n, err := rt.Store.BumpRateCounter(ctx, limiter+":"+hex.EncodeToString(mac.Sum(nil)[:16]))
		if err != nil {
			rt.Log.WarnContext(ctx, "shared rate limit unavailable", "limiter", limiter, "error", err)
			return 0, fmt.Errorf("app: shared rate limit: %w", err)
		}
		return int(n), nil
	}
}

// cronHandler does the worker's periodic housekeeping when the host's
// scheduler calls it. The caller proves itself with CRON_SECRET as a bearer
// token, which is how Vercel signs its scheduled requests.
func (rt *Runtime) cronHandler(finder *pricefinder.Service) http.Handler {
	want := sha256.Sum256([]byte("Bearer " + rt.Cfg.CronSecret))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := sha256.Sum256([]byte(r.Header.Get("Authorization")))
		if subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
			httpx.WriteError(w, r, http.StatusUnauthorized, "unauthorized", "missing or wrong bearer token")
			return
		}
		err := errors.Join(rt.Runner.Housekeep(r.Context(), housekeepBudget), finder.FlushStats(r.Context()))
		if err != nil {
			rt.Log.ErrorContext(r.Context(), "housekeeping failed", "error", err)
			httpx.WriteError(w, r, http.StatusInternalServerError, "internal", "housekeeping failed")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
}

// WorkerClient builds the River client that works the queues. llmClient
// overrides the configured LLM endpoint (tests); nil uses the configuration.
func (rt *Runtime) WorkerClient(llmClient llm.Client) (*jobs.Worker, error) {
	return jobs.NewWorker(rt.workerDeps(llmClient))
}

func (rt *Runtime) workerDeps(llmClient llm.Client) jobs.WorkerDeps {
	return jobs.WorkerDeps{
		Store:     rt.Store,
		Refresher: jobs.NewRefresher(rt.Store, rt.Registry.Enabled(), rt.Metrics, rt.Log),
		Estimates: rt.EstimateService(true, llmClient),
		Metrics:   rt.Metrics, Log: rt.Log,
		OfferCacheTTL: rt.Cfg.OfferCacheTTL, OfferMaxAge: rt.Cfg.OfferMaxAge, Concurrency: rt.Cfg.WorkerConcurrency,
	}
}
