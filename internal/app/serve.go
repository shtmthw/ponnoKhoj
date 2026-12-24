package app

import (
	"context"
	"io"

	"github.com/shtmthw/ponnoKhoj/internal/config"
	"github.com/shtmthw/ponnoKhoj/internal/httpx"
)

// Serve runs the web server until ctx is cancelled, then shuts down
// gracefully.
func Serve(ctx context.Context, cfg config.Config, stderr io.Writer) error {
	rt, err := NewRuntime(ctx, cfg, stderr, "ponnokhoj-web")
	if err != nil {
		return err
	}
	// Last shutdown step: flush tracing and close the database pool, after
	// the HTTP server has drained.
	defer rt.Close(ctx)

	// Best effort: the worker and seeder also sync, and before migrations
	// have run the table does not exist yet (readiness reports that).
	if err := rt.SyncSources(ctx); err != nil {
		rt.Log.Warn("could not sync online sources (has the schema been migrated?)", "error", err)
	}
	ready := &httpx.Readiness{}
	handler, metrics, err := rt.Handlers(ready) //nolint:contextcheck // Handlers starts the detached search-stats flusher; Runtime.Close stops it
	if err != nil {
		return err
	}
	srv, err := httpx.NewServer(ctx, rt.Log, httpx.ServerConfig{
		Addr: cfg.HTTPAddr, MetricsAddr: cfg.MetricsAddr,
		DrainDelay: cfg.ShutdownDrainDelay, ShutdownTimeout: cfg.ShutdownTimeout,
	}, handler, metrics, ready)
	if err != nil {
		return err
	}
	return srv.Run(ctx)
}
