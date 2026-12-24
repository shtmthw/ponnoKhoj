// Command server runs the ponnoKhoj web server and nothing else. It is the
// entrypoint Vercel looks for (docs/vercel.md); everywhere else the same
// server is `ponnokhoj serve`.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata" // the function's file system may have no zoneinfo; embed it

	"github.com/shtmthw/ponnoKhoj/internal/app"
	"github.com/shtmthw/ponnoKhoj/internal/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load(os.LookupEnv)
	if err != nil {
		return err
	}
	return app.Serve(ctx, cfg, os.Stderr)
}
