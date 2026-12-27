<img src="internal/web/static/favicon.svg" alt="ponnoKhoj logo: a taka sign (৳) whose bowl closes into a magnifying lens" width="72" height="72">

# ponnoKhoj (পণ্যখোঁজ)

[![CI](https://github.com/shtmthw/ponnoKhoj/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/shtmthw/ponnoKhoj/actions/workflows/ci.yml)
[![Docker Hub](https://img.shields.io/docker/v/matthew552/ponnokhoj?label=docker%20hub)](https://hub.docker.com/r/matthew552/ponnokhoj)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

**Find the best price for a product (*ponno*) in Bangladesh, at the shops near you and online.**

**Live: https://ponno-khoj.vercel.app/**

Most neighbourhood shops in Bangladesh don't sell online, and online prices are often higher than what you'd pay down the
road. ponnoKhoj shows both side by side: prices that local shop owners list themselves, prices read from online shops, and,
when nobody nearby lists the product, an AI estimate built only from real evidence.

![ponnoKhoj home page: type a product, then pick a district, an upazila or an exact location](docs/screenshots/home.png)

> **A human + AI agents project.** ponnoKhoj is built by **Matthew (anon14none)**, the human developer, together with AI
> coding agents. Matthew sets the direction, designs the system and reviews the work; the agents help write, test and ship
> it. It is a working showcase: every flow works end to end, and the shops in its demo data are fictional and labelled
> "Demo".

## What it does

**Search the way you'd say it.** Type in English, Bangla or Banglish. "pen drive", "flash drive" and "পেনড্রাইভ" find the
same thing, "১ কেজি" and "1kg" mean the same size, "32 gb" matches 32GB, and "laptop" finds laptops, not laptop RAM. Then
say where: a district, an upazila or thana, or an exact spot on the map with a radius of up to 25 km.

**Get three kinds of price, together or one at a time:**

| | Where the price comes from |
|---|---|
| 🏪 **Local shops** | Prices shop owners list themselves, no online store needed. Cheapest first, with distance, address, map and a directions link. |
| 🌐 **Online** | The product pages of six online shops: electronics and laptops from [Star Tech](https://www.startech.com.bd), [Tech Land BD](https://www.techlandbd.com), [PC House](https://www.pchouse.com.bd), [Computer Village](https://www.computervillage.com.bd) and [Skyland](https://www.skyland.com.bd), and branded groceries from [Agora Superstores](https://agorasuperstores.com). Prices refresh in the background, and the page updates itself when fresh ones arrive. |
| 📈 **AI estimate** | When nobody nearby lists the product: a price **range** with a confidence level, a plain explanation in English and Bangla, the model used, and every piece of evidence it relied on. |

**Know how old a price is.** Every result shows when its price was last seen. Shop prices count as fresh for 7 days, are
marked "may be outdated" up to 30 days, and are hidden after that. If an online shop couldn't be read, the page says so
instead of quietly leaving it out.

**Use it on a phone, in either language.** The site is built for phones first, works fully in Bangla and in English, follows
the phone's light or dark setting, and keeps working without JavaScript. Shoppers never need an account.

## A quick tour

### Local shops near you, cheapest first

Shops list their own prices, so a corner shop with no website shows up next to everyone else. Each shop has its own page with
a map, its full price list, a directions link, and a **Report** button for prices that look wrong.

| Search results by area | A shop's page |
|---|---|
| ![Local shop results, cheapest first](docs/screenshots/local-shops.png) | ![Shop page with map and price list](docs/screenshots/shop.png) |

### Online prices from real shops

ponnoKhoj reads the public product pages of shops whose terms and robots.txt allow it, links straight to each shop's own
page, and highlights the lowest price. Here, one laptop across five shops:

![Online prices for one laptop from five shops](docs/screenshots/online-prices.png)

### An AI estimate when nobody lists the product

No shop in Narayanganj lists this rice, so the AI builds a price range from nearby evidence. It shows how sure it is, explains
itself in plain words, and lists every price it used. **No evidence, no guess:** with too little data you get no estimate
rather than a made-up number.

![AI price estimate with its evidence](docs/screenshots/ai-estimate.png)

| The same estimate in Bangla | Every source at once, around an exact location |
|---|---|
| ![AI price estimate in Bangla](docs/screenshots/ai-estimate-bangla.png) | ![Local shops, online prices and the AI estimate around a pin on the map](docs/screenshots/all-sources-map.png) |

Drop a pin and pick a radius to see nearby shops on a map, online prices and the estimate together. When none of the online
shops sells the product, the page says so.

### Built for phones

Results read as one clean list, the search form folds away once you've searched, and the shop owner and admin tables turn
into compact rows on a small screen. One typeface (Anek Bangla, served by the site itself) covers both Bangla and English.

| Home | Local shops, cheapest first | AI estimate in Bangla, dark theme |
|---|---|---|
| ![Home page on a phone](docs/screenshots/phone-home.png) | ![Local shop results on a phone](docs/screenshots/phone-results.png) | ![AI estimate in Bangla on a phone, dark theme](docs/screenshots/phone-estimate-bangla.png) |

### For shop owners

You don't need an online store. Sign up under **For shop owners**, add your shop with a pin on the map, and list your prices
one by one or with a CSV upload. If a product is missing from the catalogue, you can propose it. Your shop appears in search
once an admin verifies it. When your prices start to age, one click confirms they're all still right.

| My shops | Managing prices |
|---|---|
| ![Shop owner dashboard](docs/screenshots/vendor-dashboard.png) | ![Shop owner price management](docs/screenshots/vendor-prices.png) |

### For admins

One review page covers shop verification, shopper reports, proposed products, unusual prices, and every online source with
its compliance decision and health.

![Admin review page](docs/screenshots/admin.png)

## Honest about its limits

- **Estimates are ranges, not quotes.** The real price may be higher or lower. The AI only sees evidence ponnoKhoj gathered
  itself, and its answer is checked: it must cite real evidence and stay within a sensible range of it, or the plain
  statistical estimate is shown instead. See [how estimates work](docs/estimation.md).
- **Online coverage is a fixed list.** The six online shops are read for a reference catalogue of 66 products (53
  electronics, laptops included, and 13 branded groceries). Most grocery sites don't allow automated price reading, so those
  are left out. Every shop that was considered, and why it was or wasn't used, is in [docs/sources.md](docs/sources.md).
- **Polite reading.** ponnoKhoj checks robots.txt, fetches at most one page every 5 seconds per shop, and identifies itself
  so a shop owner can get in touch.
- **Your location stays rough.** Only a rounded location (about 1 km) is ever stored.
- **Demo data is labelled.** The local shops in the demo are fictional and marked "Demo" everywhere they appear.

---

## For developers

ponnoKhoj is one Go binary on PostgreSQL. The same binary runs the web server (`serve`), the background worker (`worker`),
database migrations (`migrate`) and the seeder (`seed`).

### Quick start: run it on your machine

You need **Go 1.27.5** or newer and **Docker** (only for the database; any PostgreSQL 17 with PostGIS and pg_trgm works).

**1. Start a database.** PostgreSQL 17 with PostGIS; pg_trgm ships with Postgres.

```sh
git clone https://github.com/shtmthw/ponnoKhoj.git && cd ponnoKhoj

docker run -d --name ponnokhoj-db \
  -e POSTGRES_USER=ponnokhoj -e POSTGRES_PASSWORD=ponnokhoj -e POSTGRES_DB=ponnokhoj \
  -p 127.0.0.1:5432:5432 postgis/postgis:17-3.6
```

**2. Configure it.** Copy the example settings and replace every `CHANGE_ME`:

```sh
cp .env.example .env.dev   # git-ignored
```

- `DATABASE_URL`: use the database password from step 1 (`ponnokhoj` above).
- `APP_SECRET`: any random string of at least 32 characters, e.g. the output of `openssl rand -hex 24`.
- `SEED_ADMIN_PASSWORD` and `SEED_VENDOR_PASSWORD`: at least 10 characters each. They become the demo accounts' passwords.

Nothing reads `.env.dev` on its own, so load it into each terminal you use, then check it:

```sh
set -a; . ./.env.dev; set +a
go run ./cmd/ponnokhoj config check   # validates and prints the settings, secrets redacted
```

**3. Create the schema and load the data.**

```sh
go run ./cmd/ponnokhoj migrate up
go run ./cmd/ponnokhoj seed --demo
```

`seed` loads Bangladesh's districts and upazilas, the product categories and the reference catalogue of online products.
`--demo` adds the fictional demo shops, their prices, and the demo admin and shop owner accounts. Both are safe to run again.

**4. Start the web server and the worker,** each in its own terminal (with `.env.dev` loaded):

```sh
go run ./cmd/ponnokhoj serve                       # http://localhost:8080
METRICS_ADDR=:9091 go run ./cmd/ponnokhoj worker   # online price refreshes and estimates
```

The worker needs its own `METRICS_ADDR`: both processes serve Prometheus metrics on `:9090` by default, and the second one to
start would stop with "address already in use". Without the worker, search still works, but online prices and estimates never
arrive (unless you set `SERVERLESS=true`, which makes the web server do that work itself).

**5. Try it.** Open <http://localhost:8080> and click one of the example searches. To see the shop owner and admin pages,
sign in at <http://localhost:8080/vendor/login> as `vendor@ponnokhoj.test`, or at <http://localhost:8080/admin/login> as
`admin@ponnokhoj.test`, with the passwords you set in step 2.

With the example settings, online prices come from a built-in fictional shop served by ponnoKhoj itself under `/demo-shop/`,
and estimates are statistical, so nothing leaves your machine. To use the real shops and an AI model, change these in
`.env.dev` and restart both processes:

```sh
SOURCES_ENABLED=startech,techland,pchouse,computervillage,skyland,agora
LLM_ENABLED=true
LLM_BASE_URL=https://openrouter.ai/api/v1   # any OpenAI-compatible API, e.g. http://localhost:11434/v1 for Ollama
LLM_MODEL=<model name>
LLM_API_KEY=<key>                           # can stay empty for a local Ollama
LLM_TIMEOUT=150s                            # free hosted models can take a minute or more
```

Real shops are read one page every 5 seconds per shop, so their prices fill in gradually. Every setting is described in
[docs/configuration.md](docs/configuration.md).

> **Good to know**
> - Templates and static files are embedded in the binary, so restart `serve` after changing anything under
>   `internal/web/`.
> - Demo prices are dated relative to when you seeded. If estimates start saying the evidence is too old, run
>   `seed --demo` again to refresh them.
> - Run `seed` again after changing the search vocabulary or normalisation in `internal/search`, so stored products get
>   fresh search keys.

### Other ways to run it

| | Command | What you get |
|---|---|---|
| **Docker Compose** | `make dev-up` / `make dev-down` | The whole stack in containers on <http://localhost:8080>, with the demo shop and no AI. Builds the image and generates random secrets and demo passwords into `deploy/compose/.env`. Needs Go and Docker with Buildx and Compose. |
| **Local Kubernetes** | `make kind-up` / `make kind-down` | The production setup on [kind](https://kind.sigs.k8s.io) (CloudNativePG, cert-manager, Envoy Gateway) on <http://localhost:8088>, with the real shops and AI estimates through OpenRouter. Put your key in the generated `deploy/k8s/overlays/dev/.env.dev` as `LLM_API_KEY`, then `make deploy-dev`. Needs `kind` and `kubectl`. `KIND_OVERLAY=ci` runs the offline variant CI uses. |
| **Docker image** | `docker.io/matthew552/ponnokhoj` | linux/amd64 and linux/arm64. `main` is the newest build of `main`; pin `sha-<commit>`. Point it at PostgreSQL with PostGIS and pg_trgm, run `migrate up` and `seed` once (and `seed` again after each upgrade), then `serve` and `worker`. |

**Deploy to Vercel** (the free plan is enough) with a PostgreSQL database such as Neon: [docs/vercel.md](docs/vercel.md) walks
through it.

On Linux with Docker Desktop, start the engine first with `systemctl --user start docker-desktop`. The [runbook](docs/runbook.md)
covers the kind cluster, deploys, rollbacks and restores.

### Working on the code

`make help` lists every target. The ones you'll use most:

| Command | What it does |
|---|---|
| `make test` | Unit tests with the race detector, shuffled, with coverage |
| `make test-integration` | Integration tests against a real PostGIS (testcontainers, so Docker must be running) |
| `make lint` | gofmt, go vet, golangci-lint and `go mod tidy` checks |
| `make generate` | Regenerate the sqlc database code after editing `internal/store/queries/*.sql` |
| `go test ./internal/web -update` | Rewrite the HTML golden files after an intended template change |
| `make eval` | Backtest the price estimator against its committed accuracy thresholds |
| `make ci` | Every CI gate, locally: lint, tests, fuzzing, coverage, vulnerability scan, manifests, image checks, the kind end-to-end tests |

The pinned dev tools (sqlc, golangci-lint, kustomize, kubeconform, govulncheck) live in `tools/go.mod` and run through
`go tool`, so there's nothing to install globally. `make tools` downloads and builds them up front.

### How it's built

- **Backend:** Go with `net/http`, pgx and sqlc, goose migrations and River background jobs, all on **PostgreSQL 17 with
  PostGIS and pg_trgm**. PostgreSQL is the only stateful dependency; it holds the job queue too.
- **Frontend:** server-rendered `html/template` pages enhanced with HTMX, and Leaflet maps on OpenStreetMap. The only
  JavaScript is vendored HTMX and Leaflet plus one small map script (`internal/web/static/app.js`). Fonts are self-hosted.
  There's no Node build step.
- **Searches never wait on the network:** online prices come from a cache that the worker refreshes, and estimates run as
  background jobs that the page polls.
- **Ops:** a distroless container image, Kubernetes manifests (Kustomize, Gateway API), Prometheus metrics, optional
  OpenTelemetry tracing.

### Documentation

| Read this | For |
|---|---|
| [docs/architecture.md](docs/architecture.md) | How the pieces fit: packages, data model, indexes, deployment |
| [docs/configuration.md](docs/configuration.md) | Every environment variable and its default |
| [docs/api.md](docs/api.md) | The read-only JSON API under `/api/v1` |
| [docs/estimation.md](docs/estimation.md) | How the AI estimate gathers evidence, validates the model and is backtested |
| [docs/sources.md](docs/sources.md) | Each online shop, how it's read, and its compliance decision |
| [docs/data-sources.md](docs/data-sources.md) | Where the area data comes from, and its known gaps |
| [docs/vercel.md](docs/vercel.md) | Deploying on Vercel, and how the site runs there without a worker |
| [docs/runbook.md](docs/runbook.md) | Operating it: kind, deploys, rollbacks, restores, secrets |
| [docs/adr/](docs/adr/README.md) | Architecture decision records |
| [PRODUCT.md](PRODUCT.md) · [DESIGN.md](DESIGN.md) | The product brief and the design system |
| [SECURITY.md](SECURITY.md) | How to report a vulnerability privately |

Before opening a pull request, run `make ci`: passing it locally means what a green pipeline means.

## License

[MIT](LICENSE) © Matthew (anon14none). HTMX, Leaflet, the Anek Bangla font (OFL), the area dataset and OpenStreetMap data
keep their own licenses. Map data © OpenStreetMap contributors (ODbL).
