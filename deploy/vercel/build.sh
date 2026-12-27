#!/usr/bin/env bash
# Vercel's build step (vercel.json, buildCommand): compile the server and, for
# a production deployment, bring the database schema up to date first.
#
# Migrations are additive (docs/runbook.md, "Roll back"), so the deployment
# that is live keeps working on the new schema while this one is built.
# Preview deployments never migrate: they often share the production database.
set -euo pipefail

out="${VERCEL_OUTPUT_FILE:?set by the Vercel build}"
module=github.com/shtmthw/ponnoKhoj/internal/version
commit="${VERCEL_GIT_COMMIT_SHA:-unknown}"

# .vercelignore removes the files in .git before this runs, so git fails here
# ("error obtaining VCS status: exit status 128") and Go must not ask it; the
# commit is set below instead.
# Through GOFLAGS, so that it covers `go run` as well.
export GOFLAGS="${GOFLAGS:+$GOFLAGS }-buildvcs=false"

CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X ${module}.Version=0.0.0-vercel -X ${module}.Commit=${commit:0:12} -X ${module}.Date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -o "$out" ./cmd/server

if [[ "${VERCEL_ENV:-}" == production ]]; then
  if [[ -z "${DATABASE_URL:-}${DATABASE_URL_UNPOOLED:-}" ]]; then
    echo "DATABASE_URL is not set for Production (Project Settings, Environment Variables); see docs/vercel.md" >&2
    exit 1
  fi
  go run ./cmd/ponnokhoj migrate up
fi
