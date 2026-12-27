# Online sources

Every online shop ponnoKhoj knows is listed here with its compliance decision. The same decisions are encoded in `internal/sources/source.go` (`Catalog`). A source can be named in `SOURCES_ENABLED` only if it is `approved` (or the fictional `demo` shop). Everything else is refused at startup. Policy and mechanics: [ADR 0011](adr/0011-online-sources-product-pages.md).

Reviewed 2026-11-10; extended 2026-11-29 (three shops added, five more reviewed and turned down). Re-review a store whenever its terms or robots.txt change, and at least every six months.

## How ponnoKhoj reads a shop

- **Product pages only.** The reference catalog (`internal/seed/data/catalog.json`) maps each product to specific product-page URLs. The worker re-reads those pages when a cached offer is older than `OFFER_CACHE_TTL` (6 h on kind). It never crawls, follows links, or uses a shop's search. Products nobody asked for lately are read again too, after twice that time and at most 8 per housekeeping run, so that a first search finds prices.
- **Structured data.** The worker parses the schema.org `Product` / `Offer` the shop publishes for search engines, as JSON-LD or microdata (`internal/sources/jsonld.go`, `microdata.go`). It reads price, currency, availability and the canonical URL. It does not parse the visual HTML, with one approved exception: Agora, which publishes no structured data, is read from its own product block ([ADR 0018](adr/0018-agora-html-product-pages.md), `internal/sources/agora.go`).
- **Polite fetching** (`internal/sources/fetch.go`):
  - It checks robots.txt before every request (cached).
  - At most one request per 5 s per host.
  - User-Agent: `ponnoKhojBot/1.0 (+<PUBLIC_BASE_URL>)`, so a site owner can find and contact us.
  - It honours `Retry-After` up to 30 s, and a circuit breaker opens after 5 consecutive failures.
- **Attribution.** Offers show the shop name, link to the shop's own page, and carry the disclaimer "prices may have changed; confirm on the shop's site".
- **Matching.** Page titles are matched to the catalog product, and a confidence below 0.6 (`matching.MinConfidence`) drops the offer. Variant conflicts (32 GB vs 128 GB, 10000 mAh vs 20000 mAh) cap the score at 0.2.

## Decisions

| Source | Site | Access method | robots.txt | Terms of service | Decision |
|---|---|---|---|---|---|
| `demoshop` | built into ponnoKhoj (`/demo-shop/`) | demo (JSON-LD search pages) | Only `ponnoKhojBot` allowed | Fictional data, labelled "Demo" everywhere | **demo**: dev/CI only, refused in prod |
| `startech` | Star Tech, https://www.startech.com.bd | product pages, schema.org microdata | `Allow: /`; disallows `/product/search?*` and tracking/query-string URLs; sitemap published | Terms cover sales, warranty and privacy; nothing on automated access | **approved** (owner asked for legitimate online stores; enabled on kind) |
| `techland` | Tech Land BD, https://www.techlandbd.com | product pages, schema.org JSON-LD | `Allow: /`; disallows every URL with a query string (`/*?`) | Terms cover pricing, orders and warranty; nothing on automated access | **approved** (enabled on kind) |
| `ryans` | Ryans Computers, https://www.ryans.com | n/a | `Allow: /` | **Forbids** "data mining, robots, or similar data gathering and extraction tools" and "robots, scrapers, offline readers" | **forbidden**: cannot be enabled. Would need written permission or an official feed. |
| `pchouse` | PC House, https://www.pchouse.com.bd | product pages, schema.org structured data | `Allow: /`; sitemap published | Terms cover orders, payment, delivery and warranty; nothing on automated access | **approved** 2026-11-29 (owner asked for more online shops) |
| `computervillage` | Computer Village, https://www.computervillage.com.bd | product pages, schema.org structured data | `Allow: /`; disallows search, sort, filter and account routes; sitemap published | Terms cover orders, payment and warranty; nothing on automated access | **approved** 2026-11-29 |
| `skyland` | Skyland Computer BD, https://www.skyland.com.bd | product pages, schema.org structured data | `Allow: /`; disallows search, sort, filter and account routes; sitemap published | Terms cover orders, payment and warranty; nothing on automated access | **approved** 2026-11-29 |
| `agora` | Agora Superstores, https://agorasuperstores.com | product pages (`/product-details/<slug>?prod_id=<id>`), the shop's own markup ([ADR 0018](adr/0018-agora-html-product-pages.md)) | `User-agent: * Allow: /` | Terms cover orders, delivery, payment and returns; nothing on automated access ("non-commercial and domestic use" refers to the delivery service) | **approved** 2026-11-30 by the owner, groceries; the only source read without structured data |
| `pickaboo` | Pickaboo, https://www.pickaboo.com | n/a | Disallows `/catalog/` and many paths | **Forbids** using the site "to spam, phish, pharm, pretext, spider crawl, or scrape"; footer calls scraping "legally prohibited" | **forbidden** |
| `applegadgets` | Apple Gadgets, https://www.applegadgetsbd.com | n/a | `Allow: /`; disallows query strings | "You must not: Republish material ... Reproduce, duplicate or copy material from Apple Gadgets" | **forbidden**: would need permission |
| `gadgetandgear` | Gadget & Gear, https://gadgetandgear.com | n/a | `Allow: /` | Site content may be copied only "for your personal, information and non-commercial use" | **pending review**: needs permission |
| `ultratech` | Ultra Technology, https://www.ultratech.com.bd | product pages, structured data (not built) | `Allow: /` with `Crawl-Delay: 20` | Terms page answered 503 during review | **pending review**: needs a completed ToS review and owner approval (terms page still answered 503 on 2026-11-29) |

Looked at but not added:
- **Global Brand** (globalbrand.com.bd): robots.txt blocks AI agents (ClaudeBot, Amazonbot, CCBot and others). This review was AI-assisted, so it was left out to respect that intent.
- **Binary Logic** (binarylogic.com.bd), **Potaka IT** (potakait.com): answer even robots.txt with an anti-bot challenge page.
- **Vibe Gaming** (vibegaming.com.bd): robots.txt answers 403 to our User-Agent.
- **Sumash Tech** (sumashtech.com): its terms render only with JavaScript, so they could not be reviewed.
- **Daraz** (www.daraz.com.bd): robots.txt disallows `/catalog/` and many query patterns; the marketplace terms need a separate review. Not reviewed.
- **Othoba** (www.othoba.com): robots.txt disallows `/search?` and catalog AJAX endpoints. Not reviewed.

### Grocery shops (reviewed 2026-11-30)

Looked at to give groceries online prices. Only Agora can be used:

| Shop | robots.txt | Terms / pages | Outcome |
|---|---|---|---|
| **Chaldal** (chaldal.com) | Refuses `ponnoKhojBot` | not reached | out: robots.txt |
| **Khaas Food** (khaasfood.com) | Refuses `ponnoKhojBot` | not reached | out: robots.txt |
| **Othoba** (www.othoba.com) | Refuses `ponnoKhojBot` | not reached | out: robots.txt |
| **Shwapno** (www.shwapno.com) | `Allow: /*`; disallows query strings and `/api*` | §11.5 "Do not use or launch any automated system or program in connection with our website"; §11.6 "… or scrape or hack the website" | **forbidden** |
| **Daraz** (www.daraz.com.bd) | Disallows `/catalog/`, `/wow/` and others | Prohibits "any collection and use of any product listings, descriptions, or prices … or any use of data mining, robots, or similar data gathering and extraction tools" | **forbidden** |
| **Meena Bazar** (meenabazaronline.com) | None: every URL, robots.txt included, returns the JavaScript app shell | Pages carry no data without running JavaScript | out: nothing readable |
| **Unimart** (unimart.online) | `Allow: /` | JavaScript app; the sitemap lists no product pages | out: nothing readable |
| **Agora** (agorasuperstores.com) | `User-agent: * Allow: /` | Terms cover orders, delivery and payment; nothing on automated access ("non-commercial and domestic use" refers to the delivery service). Product pages are server-rendered but publish **no schema.org data**: the price is only in the shop's own markup | **approved** by the owner, read from its own markup ([ADR 0018](adr/0018-agora-html-product-pages.md)); see the table above |

Online prices exist for the products in the reference catalog: 53 electronics (laptops included since 2026-11-30) and 13 branded groceries from Agora (see [Grocery shops](#grocery-shops-reviewed-2026-11-30)). Agora picks a product by its URL's slug and ignores `prod_id`, so where several sizes share a slug only the one the page actually shows is mapped; the reader refuses a page whose product is not the `prod_id` asked for. A shop's page is mapped to a product only when the page is for the same configuration: where one shop sells a model with more RAM or storage than the others (e.g. Tech Land's 1 TB TUF A16, PC House's 16 GB IdeaPad Slim 3), that page is left out rather than matched.

## Disabling a misbehaving source

Remove it from `SOURCES_ENABLED` and restart the worker (see [runbook](runbook.md#disable-a-misbehaving-source)). Cached offers expire on their own; the UI then shows "not covered".

## Shops that refuse the host

On Vercel, PC House and Skyland answer our requests with an error (4xx), while both answer the same requests from a home connection; both sites are behind Cloudflare. We do not work around that from Vercel. Their prices appear on the site when `ponnokhoj worker` runs on the operator's own computer against the production database, and expire after `OFFER_MAX_AGE` (7 days).

## Checking that adapters still work

- `make sources-smoke` reads one live product page per approved source through the production fetcher. It is manual and never runs in CI.
- CI uses only committed fixtures (`test/fixtures/sources/`).
