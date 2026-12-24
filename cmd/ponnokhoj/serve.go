package main

import (
	"context"
	"io"
	"os"

	"github.com/shtmthw/ponnoKhoj/internal/app"
	"github.com/shtmthw/ponnoKhoj/internal/config"
)

func newRuntime(ctx context.Context, stderr io.Writer, service string) (*app.Runtime, error) {
	cfg, err := config.Load(os.LookupEnv)
	if err != nil {
		return nil, err
	}
	return app.NewRuntime(ctx, cfg, stderr, service)
}

func cmdServe(ctx context.Context, stderr io.Writer) error {
	cfg, err := config.Load(os.LookupEnv)
	if err != nil {
		return err
	}
	return app.Serve(ctx, cfg, stderr)
}
