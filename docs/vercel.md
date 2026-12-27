# Deploying on Vercel

One Vercel project runs the whole site: shoppers, shop owners and admins use the same server at different, separately secured addresses. It fits the free Hobby plan. The database lives elsewhere (Vercel has no PostgreSQL of its own).

| Who | Address | Access |
|---|---|---|
| Shoppers | `/`, `/search`, `/shops/…`, `/api/v1/…` | public, rate-limited |
| Shop owners | `/vendor/…`, sign in at `/vendor/login` | shop owner accounts; anyone can sign up |
| Admins | `/admin`, sign in at `/admin/login` | admin accounts only, made with `ponnokhoj admin create`; 12-hour sessions |
| Vercel's scheduler | `/internal/cron` | `CRON_SECRET` as a bearer token |

Each login accepts its own kind of account only, and nobody can become an admin through the site.

## 1. Create the database

Use PostgreSQL 17 (what the tests run on) with **PostGIS** and **pg_trgm**. [Neon](https://neon.com/docs/extensions/pg-extensions) has both. Create it in **Singapore**, next to the function region in `vercel.json` (`sin1`); every page makes several database round trips, so distance between the two is what makes the site slow.

Copy two connection strings:

- the **pooled** one (on Neon the host ends in `-pooler`), for the site;
- the **direct** one, for migrations and the commands below.

## 2. Import the project

In Vercel, import the Git repository. `vercel.json` sets the framework, the build command, the region and the schedule, so leave the build settings alone.

Add these under *Settings → Environment Variables*, for **Production**:

| Variable | Value |
|---|---|
| `DATABASE_URL` | the pooled connection string |
| `DATABASE_URL_UNPOOLED` | the direct connection string |
| `APP_SECRET` | `openssl rand -hex 32` |
| `CRON_SECRET` | `openssl rand -hex 24` |
| `SOURCES_ENABLED` | `startech,techland,pchouse,computervillage,skyland,agora` for live online prices |

For AI estimates, add:

| Variable | Value |
|---|---|
| `LLM_ENABLED` | `true` |
| `LLM_BASE_URL`, `LLM_MODEL`, `LLM_API_KEY` | your OpenAI-compatible provider |
| `LLM_TIMEOUT` | `150s` for free hosted models; at most `200s` here |
| `LLM_MAX_TOKENS` | `8192` for reasoning models, which otherwise run out before they answer |

Everything else has a default that suits Vercel (production mode, secure cookies, no metrics port, the client address from Vercel's proxy). [configuration.md](configuration.md) lists every variable; one you set always wins.

Deploy. The build compiles the server and, for production, applies pending migrations first. If a migration fails, the build fails and the live site stays as it was.

## 3. Load the data and create the first admin

Once, from your own machine, with the **direct** connection string:

```sh
read -rs DATABASE_URL_UNPOOLED && export DATABASE_URL_UNPOOLED   # paste it; nothing is shown or kept in history
go run ./cmd/ponnokhoj seed                                      # districts, categories, reference catalogue
go run ./cmd/ponnokhoj admin create --email you@example.com      # asks for a password
```

`seed` makes over a thousand small writes, so give it a few minutes over a long distance. Run it again after a release that changes the catalogue or the search vocabulary. `admin create` on an existing account resets its password, makes it an admin and signs it out everywhere.

To fill an empty site, `go run ./cmd/ponnokhoj seed --demo-shops 200` adds 200 fictional shops across Dhaka and Chattogram. They are labelled "Demo", priced within a few percent of the current online prices, and estimates that use them say so. Nobody can sign in as their owner, so unlike `seed --demo` this is safe on a public site. Remove them with `seed --remove-demo-shops` once real shops have joined.

Then check `https://<your-site>/readyz` (it should say `ready`) and sign in at `/admin/login`.

## How it works without a worker

Elsewhere a separate `ponnokhoj worker` process refreshes online prices and computes estimates. Vercel runs the server only while it answers requests, so here (`SERVERLESS=true`, the default on Vercel) those requests do the work:

- A search still answers at once from the cache. When its prices are stale, or someone asks for an estimate, the page polls as it always has, and the poll runs the queued job and answers with the result.
- Once an hour `/internal/cron` does the housekeeping: expired sessions and estimates, stale online prices (products people look for first, then the longest unread), the dates of demo shops' prices, and jobs whose instance was stopped halfway.
- Only one instance at a time reads the online shops (a lease in Postgres), so the one-page-per-five-seconds promise to each shop holds however many instances run.
- Limits on sign-in, estimates and reports are counted in Postgres, because instances come and go.

The decision and its alternatives are in [ADR 0019](adr/0019-serverless-on-vercel.md).

## Limits to know about

- **Terms.** Vercel's [terms](https://vercel.com/legal/terms) allow the Hobby plan for personal or non-commercial use only. Move to Pro before the site earns money.
- **Time.** Vercel stops a request after 300 s on Hobby. An estimate's budget is `LLM_TIMEOUT` plus 45 s, which is why `LLM_TIMEOUT` is capped.
- **Usage.** Waiting for a slow model costs memory time (Hobby includes 360 GB-hours a month) but almost no CPU time. If you get near a limit, lower `LLM_TIMEOUT` or run `housekeeping` in `vercel.json` less often.
- **Schedule.** `schedules` in `vercel.json` is a Vercel beta. If it is not available to you, replace it with `"crons": [{ "path": "/internal/cron", "schedule": "17 20 * * *" }]`; on Hobby a cron job runs at most once a day.
- **Preview deployments** never migrate. They need their own variables; give them a separate database, not the production one.
- **Map tiles** come from OpenStreetMap's volunteer servers. For real traffic set `MAP_TILE_URL` to a tile provider.
- **Metrics.** There is no Prometheus endpoint here. Use Vercel's logs; each request logs its route, status and duration as JSON.

## Try the build locally

```sh
npx vercel@latest build   # needs a linked project (vercel link); writes .vercel/output, deploys nothing
```

To run the server the same way without Vercel, set `SERVERLESS=true` and start only `ponnokhoj serve`.
