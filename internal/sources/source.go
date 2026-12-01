package sources

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/shtmthw/ponnoKhoj/internal/search"
)

// Source is one online shop integration. It is one of two kinds:
//   - a Searcher answers free-text queries (the self-hosted demo shop);
//   - a PageReader reads the known product pages of catalog products, for
//     real shops whose robots.txt forbids automated use of their search.
type Source interface {
	ID() string
}

// Searcher is a source that can search the shop by text.
type Searcher interface {
	Source
	// Search returns the offers the shop shows for a query, plus how many
	// products on the page were skipped as unusable.
	Search(ctx context.Context, q search.Query) (ParseResult, error)
}

// PageReader is a source that reads individual product pages.
type PageReader interface {
	Source
	// Owns reports whether a product page URL belongs to this shop.
	Owns(rawURL string) bool
	// ReadPage fetches one product page and returns its offers.
	ReadPage(ctx context.Context, rawURL string) (ParseResult, error)
}

// Descriptor is the registry entry for a source. Every source also has a
// compliance entry in docs/sources.md, recording the robots.txt and terms
// review behind its Compliance value.
type Descriptor struct {
	ID           string
	Name         string
	BaseURL      string // the shop's origin; empty for the demo shop (configured)
	AccessMethod string // official_api | affiliate_feed | structured_data | html | demo
	Compliance   string // approved | pending_review | forbidden | demo
	// PageQuery names the one query parameter a product page URL carries,
	// for a shop that identifies products by it (Agora: prod_id); empty
	// means product pages have no query string.
	PageQuery string
}

// ProductPage reports whether raw is a plain product page URL of this shop:
// on its origin, with no fragment, and no query string beyond PageQuery
// set to a number.
func (d Descriptor) ProductPage(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || d.BaseURL == "" || !strings.HasPrefix(raw, d.BaseURL+"/") || u.Fragment != "" || strings.Contains(raw, "#") {
		return false
	}
	if u.RawQuery == "" {
		return d.PageQuery == ""
	}
	q := u.Query()
	return d.PageQuery != "" && len(q) == 1 && len(q[d.PageQuery]) == 1 && isDigits(q.Get(d.PageQuery)) &&
		u.RawQuery == d.PageQuery+"="+q.Get(d.PageQuery)
}

// CanEnable reports whether the compliance decision allows turning the
// source on. Unclear or forbidden sources can never be enabled by a flag.
func (d Descriptor) CanEnable() bool {
	return d.Compliance == "approved" || d.Compliance == "demo"
}

// Source IDs.
const (
	DemoShopID = "demoshop"
	StarTechID = "startech"
	TechlandID = "techland"
	PCHouseID  = "pchouse"
	CVillageID = "computervillage"
	SkylandID  = "skyland"
)

// realShopInterval spaces requests to a real shop: one every five seconds,
// well under what a person browsing generates. Neither approved shop's
// robots.txt sets a Crawl-delay.
const realShopInterval = 5 * time.Second

// Catalog lists every source ponnoKhoj knows, with its compliance decision
// (reviewed 2026-11-10 and 2026-11-29, details in docs/sources.md). All sources are
// disabled unless named in SOURCES_ENABLED, and only approved (or demo)
// sources can be named there.
var Catalog = []Descriptor{
	{ID: DemoShopID, Name: "ponnoKhoj Demo Shop (fictional)", AccessMethod: "demo", Compliance: "demo"},
	// robots.txt allows product pages and disallows /product/search; the
	// terms (warranty/sales rules) say nothing about automated access.
	// Read through product pages only, via schema.org microdata.
	{ID: StarTechID, Name: "Star Tech", BaseURL: "https://www.startech.com.bd", AccessMethod: "structured_data", Compliance: "approved"},
	// robots.txt allows product pages and disallows every URL with a query
	// string; the terms cover pricing, orders and warranty only. Read
	// through product pages only, via schema.org JSON-LD.
	{ID: TechlandID, Name: "Tech Land BD", BaseURL: "https://www.techlandbd.com", AccessMethod: "structured_data", Compliance: "approved"},
	// robots.txt allows everything and publishes a sitemap; the terms cover
	// orders, payment, delivery and warranty, nothing on automated access.
	// Read through product pages only, via schema.org data.
	{ID: PCHouseID, Name: "PC House", BaseURL: "https://www.pchouse.com.bd", AccessMethod: "structured_data", Compliance: "approved"},
	// robots.txt allows product pages and disallows search, sort and account
	// routes; the terms cover orders, payment and warranty only.
	{ID: CVillageID, Name: "Computer Village", BaseURL: "https://www.computervillage.com.bd", AccessMethod: "structured_data", Compliance: "approved"},
	// robots.txt allows product pages and disallows search, filter and
	// account routes; the terms cover orders, payment and warranty only.
	{ID: SkylandID, Name: "Skyland Computer BD", BaseURL: "https://www.skyland.com.bd", AccessMethod: "structured_data", Compliance: "approved"},
	// Groceries. robots.txt allows everything; the terms cover orders,
	// delivery and payment, nothing on automated access. Its product pages
	// publish no schema.org data, so they are read through Agora's own
	// markup (ADR 0018), approved by the owner on 2026-11-30.
	{ID: AgoraID, Name: "Agora Superstores", BaseURL: "https://agorasuperstores.com", AccessMethod: "html", Compliance: "approved", PageQuery: "prod_id"},
	// The terms forbid "data mining, robots, scrapers ... data gathering and
	// extraction tools" and systematic retrieval into a database without
	// written permission.
	{ID: "ryans", Name: "Ryans Computers", BaseURL: "https://www.ryans.com", AccessMethod: "html", Compliance: "forbidden"},
	// The terms page answered 503 during review and robots.txt asks for a
	// 20-second crawl delay; needs a completed review and owner approval.
	{ID: "ultratech", Name: "Ultra Technology", BaseURL: "https://www.ultratech.com.bd", AccessMethod: "structured_data", Compliance: "pending_review"},
	// The terms forbid using the site "to spam, phish, pharm, pretext,
	// spider crawl, or scrape", and the footer calls scraping prohibited.
	{ID: "pickaboo", Name: "Pickaboo", BaseURL: "https://www.pickaboo.com", AccessMethod: "html", Compliance: "forbidden"},
	// The terms say "You must not: Republish material ... Reproduce,
	// duplicate or copy material from Apple Gadgets"; showing its prices
	// would need permission.
	{ID: "applegadgets", Name: "Apple Gadgets", BaseURL: "https://www.applegadgetsbd.com", AccessMethod: "structured_data", Compliance: "forbidden"},
	// The terms allow copies of site content only "for your personal,
	// information and non-commercial use"; needs permission.
	{ID: "gadgetandgear", Name: "Gadget & Gear", BaseURL: "https://gadgetandgear.com", AccessMethod: "structured_data", Compliance: "pending_review"},
}

// ProductPageSource reads a real shop's product pages (robots.txt checked
// on every fetch by the Fetcher) and extracts the offer: the schema.org data
// by default, or the shop's own markup for a shop that publishes none.
type ProductPageSource struct {
	id      string
	origin  *url.URL
	fetcher *Fetcher
	parse   func(page []byte, pageURL *url.URL) (ParseResult, error)
}

// NewProductPageSource builds a page reader for the shop at baseURL that
// reads schema.org structured data.
func NewProductPageSource(id, baseURL string, fetcher *Fetcher) (*ProductPageSource, error) {
	return newPageSource(id, baseURL, fetcher, ParseProductPage)
}

func newPageSource(id, baseURL string, fetcher *Fetcher, parse func([]byte, *url.URL) (ParseResult, error)) (*ProductPageSource, error) {
	origin, err := url.Parse(baseURL)
	if err != nil || origin.Scheme != "https" || origin.Host == "" {
		return nil, fmt.Errorf("sources: %s: base URL must be https", id)
	}
	return &ProductPageSource{id: id, origin: origin, fetcher: fetcher, parse: parse}, nil
}

// ID implements Source.
func (s *ProductPageSource) ID() string { return s.id }

// Owns implements PageReader.
func (s *ProductPageSource) Owns(rawURL string) bool {
	u, err := url.Parse(rawURL)
	return err == nil && u.Scheme == s.origin.Scheme && strings.EqualFold(u.Host, s.origin.Host)
}

// ReadPage implements PageReader.
func (s *ProductPageSource) ReadPage(ctx context.Context, rawURL string) (ParseResult, error) {
	if !s.Owns(rawURL) {
		return ParseResult{}, fmt.Errorf("source %s: %w: %s is not on %s", s.id, ErrBadURL, rawURL, s.origin.Host)
	}
	page, err := url.Parse(rawURL)
	if err != nil {
		return ParseResult{}, ErrBadURL
	}
	body, err := s.fetcher.Get(ctx, rawURL)
	if err != nil {
		return ParseResult{}, fmt.Errorf("source %s: %w", s.id, err)
	}
	res, err := s.parse(body, page)
	if err != nil {
		return ParseResult{}, fmt.Errorf("source %s: parse: %w", s.id, err)
	}
	return res, nil
}

// StructuredDataSource searches a shop through its on-site search page and
// reads the schema.org JSON-LD that page embeds.
type StructuredDataSource struct {
	id      string
	baseURL string
	// searchPath is appended to baseURL; "{query}" is replaced by the
	// URL-escaped query text.
	searchPath string
	fetcher    *Fetcher
}

// NewStructuredDataSource builds a JSON-LD source.
func NewStructuredDataSource(id, baseURL, searchPath string, fetcher *Fetcher) *StructuredDataSource {
	return &StructuredDataSource{id: id, baseURL: strings.TrimRight(baseURL, "/"), searchPath: searchPath, fetcher: fetcher}
}

// ID implements Source.
func (s *StructuredDataSource) ID() string { return s.id }

// Search implements Source.
func (s *StructuredDataSource) Search(ctx context.Context, q search.Query) (ParseResult, error) {
	text := q.Raw
	if text == "" {
		text = q.Text
	}
	target := s.baseURL + strings.ReplaceAll(s.searchPath, "{query}", url.QueryEscape(text))
	base, err := url.Parse(target)
	if err != nil {
		return ParseResult{}, ErrBadURL
	}
	body, err := s.fetcher.Get(ctx, target)
	if err != nil {
		return ParseResult{}, fmt.Errorf("source %s: %w", s.id, err)
	}
	res, err := ParseStructuredData(body, base)
	if err != nil {
		return ParseResult{}, fmt.Errorf("source %s: parse: %w", s.id, err)
	}
	return res, nil
}

// RegistryConfig carries what the registry needs from configuration.
type RegistryConfig struct {
	Enabled         func(id string) bool
	ContactURL      string
	DemoShopBaseURL string
}

// Registry holds the descriptors and the instantiated, enabled sources.
type Registry struct {
	descriptors []Descriptor
	enabled     map[string]Source
	baseURLs    map[string]string
}

// NewRegistry instantiates every source that is both flagged on and allowed
// by its compliance decision. Flags naming unknown or non-enableable sources
// are an error, so a typo cannot silently disable a source or, worse, be
// mistaken for an approval.
func NewRegistry(cfg RegistryConfig, flagged []string) (*Registry, error) {
	r := &Registry{descriptors: Catalog, enabled: map[string]Source{}, baseURLs: map[string]string{}}
	known := map[string]Descriptor{}
	for _, d := range Catalog {
		known[d.ID] = d
	}
	for _, id := range flagged {
		d, ok := known[id]
		if !ok {
			return nil, fmt.Errorf("sources: SOURCES_ENABLED names unknown source %q", id)
		}
		if !d.CanEnable() {
			return nil, fmt.Errorf("sources: source %q cannot be enabled: compliance status is %q (see docs/sources.md)", id, d.Compliance)
		}
	}
	for _, d := range Catalog {
		if !cfg.Enabled(d.ID) || !d.CanEnable() {
			continue
		}
		switch d.ID {
		case DemoShopID:
			fetcher := NewFetcher(FetcherConfig{ContactURL: cfg.ContactURL, MinInterval: 200 * time.Millisecond}) // our own demo shop
			r.enabled[d.ID] = NewStructuredDataSource(d.ID, cfg.DemoShopBaseURL, "/search?q={query}", fetcher)
			r.baseURLs[d.ID] = cfg.DemoShopBaseURL
		default:
			// Each shop gets its own fetcher: no shared cookies, limits or
			// breaker state across shops.
			fetcher := NewFetcher(FetcherConfig{ContactURL: cfg.ContactURL, MinInterval: realShopInterval})
			parse := ParseProductPage
			if d.ID == AgoraID {
				parse = ParseAgoraProductPage
			}
			src, err := newPageSource(d.ID, d.BaseURL, fetcher, parse)
			if err != nil {
				return nil, err
			}
			r.enabled[d.ID] = src
			r.baseURLs[d.ID] = d.BaseURL
		}
	}
	return r, nil
}

// Descriptors lists all known sources.
func (r *Registry) Descriptors() []Descriptor { return r.descriptors }

// IsEnabled reports whether a source is instantiated.
func (r *Registry) IsEnabled(id string) bool { _, ok := r.enabled[id]; return ok }

// BaseURL returns the configured base URL of an enabled source ("" otherwise).
func (r *Registry) BaseURL(id string) string { return r.baseURLs[id] }

// SearchersEnabled counts the enabled sources that can search by text.
func (r *Registry) SearchersEnabled() int {
	n := 0
	for _, s := range r.enabled {
		if _, ok := s.(Searcher); ok {
			n++
		}
	}
	return n
}

// Enabled returns the enabled sources in catalog order.
func (r *Registry) Enabled() []Source {
	out := make([]Source, 0, len(r.enabled))
	for _, d := range r.descriptors {
		if s, ok := r.enabled[d.ID]; ok {
			out = append(out, s)
		}
	}
	return out
}
