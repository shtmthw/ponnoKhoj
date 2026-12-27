// Package pricefinder answers a shopper's search across the three price
// sources: local listings, cached online offers and estimates. It is shared
// by the HTML pages and the JSON API.
package pricefinder

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/shtmthw/ponnoKhoj/internal/domain"
	"github.com/shtmthw/ponnoKhoj/internal/estimate"
	"github.com/shtmthw/ponnoKhoj/internal/geo"
	"github.com/shtmthw/ponnoKhoj/internal/observability"
	"github.com/shtmthw/ponnoKhoj/internal/search"
	"github.com/shtmthw/ponnoKhoj/internal/store"
	"github.com/shtmthw/ponnoKhoj/internal/store/db"
)

// Enqueuer queues background work.
type Enqueuer interface {
	EnqueueRefreshOffers(ctx context.Context, productID int64) error
	EnqueueEstimate(ctx context.Context, productID int64, cell string, radiusM int) error
}

// Driver works queued jobs on hosts without a worker process. Each method
// returns when the job's result is stored or its time budget is spent.
type Driver interface {
	DriveEstimate(ctx context.Context, productID int64, cell string, radiusM int) error
	DriveRefresh(ctx context.Context, productID int64) error
}

// Config configures searching.
type Config struct {
	DefaultRadiusM int
	MaxRadiusM     int
	Freshness      domain.FreshnessPolicy
	OfferCacheTTL  time.Duration
	OfferMaxAge    time.Duration
	// SourcesEnabled is how many online sources are switched on, and
	// SearchSourcesEnabled how many of them can search by text (the rest
	// read known product pages only).
	SourcesEnabled       int
	SearchSourcesEnabled int
	PageSize             int
	// Driver is nil where a worker process runs the queues.
	Driver Driver
}

// Service implements search.
type Service struct {
	store     *store.Store
	estimates *estimate.Service
	enqueuer  Enqueuer
	cfg       Config
	metrics   *observability.Metrics
	log       *slog.Logger
	now       func() time.Time

	// Search counts are aggregated in memory and written by FlushStats:
	// writing on every search made all concurrent searches queue on the
	// same search_stats row lock (and on a WAL flush each).
	statsMu sync.Mutex
	stats   map[statKey]int64
}

type statKey struct{ cell, mode string }

// NewService builds the search service.
func NewService(st *store.Store, est *estimate.Service, enq Enqueuer, cfg Config, metrics *observability.Metrics, log *slog.Logger) *Service {
	if cfg.PageSize <= 0 {
		cfg.PageSize = 20
	}
	return &Service{store: st, estimates: est, enqueuer: enq, cfg: cfg, metrics: metrics, log: log, now: time.Now, stats: map[statKey]int64{}}
}

// Errors.
var (
	ErrBadCursor       = errors.New("pricefinder: invalid cursor")
	ErrProductNotFound = errors.New("pricefinder: product not found")
	ErrNeedsLocation   = errors.New("pricefinder: a location is required")
)

// Request is one search.
type Request struct {
	Query      string
	CategoryID *int64
	Mode       domain.Mode
	// Place is where the shopper is: an exact point, an upazila or a
	// district. nil means no location was given.
	Place *Place
	// RadiusM applies to an exact point only.
	RadiusM int
	// ProductID selects a specific product among the candidates (0 = best match).
	ProductID int64
	Cursor    string
}

// Product is a catalog product in search results.
type Product struct {
	ID         int64           `json:"id"`
	NameEn     string          `json:"name_en"`
	NameBn     string          `json:"name_bn"`
	Brand      string          `json:"brand,omitempty"`
	Model      string          `json:"model,omitempty"`
	Quantity   domain.Quantity `json:"-"`
	CategoryID int64           `json:"category_id"`
	IsDemo     bool            `json:"is_demo"`
	Score      float64         `json:"score,omitempty"`
	// Related marks a suggestion: the product shares words with the query
	// but is another kind of product than the one asked for.
	Related bool `json:"related,omitempty"`
}

// LocalListing is one nearby shop's price.
type LocalListing struct {
	ListingID   int64
	Price       domain.Money
	InStock     bool
	UnderReview bool // flagged by the price anomaly guard, not yet reviewed
	UpdatedAt   time.Time
	Freshness   domain.Freshness
	ShopID      int64
	ShopName    string
	ShopAddress string
	ShopPhone   string
	Location    geo.Point
	// DistanceM is from the shopper's exact point; HasDistance is false for
	// area-scoped searches, where there is no point to measure from.
	DistanceM     float64
	HasDistance   bool
	AreaEn        string
	AreaBn        string
	ParentAreaEn  string
	ParentAreaBn  string
	DirectionsURL string
	IsDemo        bool
}

// LocalResult is the local-mode answer.
type LocalResult struct {
	// NeedsLocation is true when no location was given: local prices cannot
	// be searched without one.
	NeedsLocation bool
	// Scope is what was searched: a radius around a point, an upazila, or a
	// whole district.
	Scope      *ResolvedPlace
	RadiusM    int
	Listings   []LocalListing
	Total      int64
	NextCursor string
	// Nearest is set only when the scope has no listing at all: the closest
	// shops listing the product anywhere (within NearestMaxM of the scope's
	// point), nearest first, so an empty result still says where to go. Their
	// distances are from the scope's point; for an area that point stands in
	// for the area (see ResolvedPlace.Approximate).
	Nearest []LocalListing
}

// The fallback for an empty local result: at most NearestLimit shops within
// NearestMaxM.
const (
	NearestLimit = 3
	NearestMaxM  = 60_000
)

// Offer is one cached online price.
type Offer struct {
	ID         int64
	SourceID   string
	SourceName string
	IsDemo     bool
	URL        string
	Title      string
	Price      domain.Money
	InStock    bool
	ObservedAt time.Time
}

// OnlineResult is the online-mode answer.
type OnlineResult struct {
	Offers []Offer
	// SourcesEnabled is how many online sources are switched on. Zero means
	// online prices are unavailable, not that the product is not sold online.
	SourcesEnabled int
	// Refreshing is true when a background refresh was queued for this search.
	Refreshing      bool
	LastRefreshedAt *time.Time
	// FailedSources lists sources that failed on the last refresh.
	FailedSources []string
	// Covered is false when no enabled source can be asked about this
	// product (no page for it at the shops we read, and no searchable shop).
	Covered bool
	// More holds the cached offers of the query's other matches, best match
	// first: "laptop" means every laptop, not only the one selected.
	More []ProductOffers
}

// ProductOffers is one matching product with its cached offers, cheapest first.
type ProductOffers struct {
	Product Product
	Offers  []Offer
}

// Estimate states beyond the stored statuses.
const (
	EstimateNone          = "none"           // not requested
	EstimateSuggested     = "suggested"      // no local listings: an estimate is offered
	EstimateNeedsLocation = "needs_location" // cannot estimate without a location
)

// EstimateResult is the estimate-mode answer.
type EstimateResult struct {
	// State is one of the Estimate* constants or a domain.EstimateStatus
	// value (pending, ready, insufficient_data, failed).
	State   string
	Cell    string
	RadiusM int
	// Place is what the estimate is for; its Point is where evidence is
	// gathered around.
	Place *ResolvedPlace
	View  estimate.View
}

// Response is the answer to a search.
type Response struct {
	Query    search.Query
	Mode     domain.Mode
	Products []Product // candidates, best first
	Selected *Product
	Local    *LocalResult
	Online   *OnlineResult
	Estimate *EstimateResult
}

type cursor struct {
	Price    int64   `json:"p"`
	Distance float64 `json:"d"`
	ID       int64   `json:"i"`
}

func encodeCursor(c cursor) string {
	raw, _ := json.Marshal(c) // a struct of numbers always encodes
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodeCursor(s string) (cursor, error) {
	if s == "" {
		return cursor{Price: 0, Distance: -1, ID: 0}, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || len(raw) > 200 {
		return cursor{}, ErrBadCursor
	}
	var c cursor
	if err := json.Unmarshal(raw, &c); err != nil || c.Price <= 0 || c.ID <= 0 || c.Distance < 0 || c.Distance != c.Distance {
		return cursor{}, ErrBadCursor
	}
	return c, nil
}

// maxCandidates is how many product matches are offered to choose from:
// enough for a whole product type ("laptop", "router") at once.
const maxCandidates = 12

// Candidates returns the catalog products matching free text, best first.
// It searches with the query's folded key and its alternates (the unfolded
// spelling, related kinds), then ranks the matches together. When nothing
// of the kind the query names is in the catalog, the products returned are
// only related to it, and each has Related set.
func (s *Service) Candidates(ctx context.Context, q search.Query, categoryID *int64, limit int) ([]Product, error) {
	if q.Empty() {
		return nil, nil
	}
	var cands []search.Candidate
	byID := map[int64]db.SearchProductsRow{}
	err := s.store.InSearchTx(ctx, func(tx *db.Queries) error {
		for _, via := range q.Searches() {
			rows, err := tx.SearchProducts(ctx, db.SearchProductsParams{Key: via.Key, CategoryID: categoryID, MaxResults: 40})
			if err != nil {
				return fmt.Errorf("pricefinder: search products: %w", err)
			}
			for _, r := range rows {
				qty := domain.Quantity{Value: r.Quantity, Unit: domain.Unit(r.Unit)}
				var aliases []string
				if r.AliasKeys != "" {
					aliases = strings.Split(r.AliasKeys, "|")
				}
				cands = append(cands, search.Candidate{
					ProductID: r.ID, Similarity: r.Similarity, Quantity: &qty,
					NameEn: r.NameEn, NameBn: r.NameBn, Key: r.SearchKey, AliasKeys: aliases, Via: via,
				})
				byID[r.ID] = r
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	cands = search.Rank(q, cands)
	out := make([]Product, 0, min(len(cands), limit))
	for _, c := range cands[:min(len(cands), limit)] {
		r := byID[c.ProductID]
		out = append(out, Product{
			ID: r.ID, NameEn: r.NameEn, NameBn: r.NameBn, Brand: r.Brand, Model: r.Model,
			Quantity: *c.Quantity, CategoryID: r.CategoryID, IsDemo: r.IsDemo, Score: search.Score(q, c), Related: c.Related,
		})
	}
	return out, nil
}

// Search runs a search in the requested mode(s).
func (s *Service) Search(ctx context.Context, req Request) (Response, error) {
	resp := Response{Query: search.ParseQuery(req.Query), Mode: req.Mode}
	after, err := decodeCursor(req.Cursor)
	if err != nil {
		return resp, err
	}
	radius := geo.ClampRadius(req.RadiusM, s.cfg.DefaultRadiusM, s.cfg.MaxRadiusM)

	resp.Products, err = s.Candidates(ctx, resp.Query, req.CategoryID, maxCandidates)
	if err != nil {
		return resp, err
	}
	switch {
	case req.ProductID > 0:
		p, err := s.Product(ctx, req.ProductID)
		if err != nil {
			return resp, err
		}
		resp.Selected = &p
	case len(resp.Products) > 0 && !resp.Products[0].Related:
		resp.Selected = &resp.Products[0]
		if req.Mode == domain.ModeOnline {
			if resp.Selected, err = s.preferSoldOnline(ctx, resp.Products); err != nil {
				return resp, err
			}
		}
	default:
		// No match, or only related products ("laptop" when the catalog
		// has laptop RAM but no laptop): nothing is picked for the shopper.
		s.countSearch(ctx, req.Mode, nil, "no_match")
		return resp, nil
	}

	productID := resp.Selected.ID
	place, err := s.Resolve(ctx, req.Place)
	if err != nil {
		return resp, err
	}
	if req.Mode == domain.ModeLocal || req.Mode == domain.ModeAll {
		resp.Local, err = s.local(ctx, productID, place, radius, after)
		if err != nil {
			return resp, err
		}
	}
	if req.Mode == domain.ModeOnline || req.Mode == domain.ModeAll {
		resp.Online, err = s.online(ctx, productID)
		if err != nil {
			return resp, err
		}
		if resp.Online.More, err = s.moreOnline(ctx, resp.Products, productID); err != nil {
			return resp, err
		}
	}
	if req.Mode == domain.ModeEstimate || req.Mode == domain.ModeAll {
		// A search (GET) never starts an estimate: starting one is an
		// explicit action (POST /estimate or POST /api/v1/estimates). Here
		// it is looked up, and suggested when nothing local was found.
		resp.Estimate, err = s.Estimate(ctx, productID, place, radius, false)
		if err != nil {
			return resp, err
		}
		if resp.Estimate.State == EstimateNone && resp.Local != nil && !resp.Local.NeedsLocation && resp.Local.Total == 0 {
			resp.Estimate.State = EstimateSuggested
		}
	}
	s.countSearch(ctx, req.Mode, place, "ok")
	return resp, nil
}

// preferSoldOnline picks, among the candidates tied for the best score, the
// first one an enabled online source can be asked about. A generic product
// and a branded one often tie ("soybean oil 5 l" is both the generic demo oil
// with local listings and Fresh's 5 L bottle at Agora); on the online tab
// the one with online prices is the useful answer. Without such a product,
// or when a text-searching source covers everything, the best match stays.
func (s *Service) preferSoldOnline(ctx context.Context, products []Product) (*Product, error) {
	if s.cfg.SourcesEnabled == 0 || s.cfg.SearchSourcesEnabled > 0 {
		return &products[0], nil
	}
	const tie = 1e-9
	for i := range products {
		if products[i].Score < products[0].Score-tie {
			break
		}
		pages, err := s.store.CountProductSourceURLs(ctx, products[i].ID)
		if err != nil {
			return nil, fmt.Errorf("pricefinder: product pages: %w", err)
		}
		if pages > 0 {
			return &products[i], nil
		}
	}
	return &products[0], nil
}

// Product loads one active product.
func (s *Service) Product(ctx context.Context, id int64) (Product, error) {
	row, err := s.store.GetProduct(ctx, id)
	if store.IsNotFound(err) || (err == nil && row.Status != "active") {
		return Product{}, ErrProductNotFound
	}
	if err != nil {
		return Product{}, fmt.Errorf("pricefinder: load product: %w", err)
	}
	return Product{
		ID: row.ID, NameEn: row.NameEn, NameBn: row.NameBn, Brand: row.Brand, Model: row.Model,
		Quantity: domain.Quantity{Value: row.Quantity, Unit: domain.Unit(row.Unit)}, CategoryID: row.CategoryID, IsDemo: row.IsDemo,
	}, nil
}

func (s *Service) local(ctx context.Context, productID int64, place *ResolvedPlace, radius int, after cursor) (*LocalResult, error) {
	if place == nil {
		return &LocalResult{NeedsLocation: true, RadiusM: radius}, nil
	}
	var (
		res *LocalResult
		err error
	)
	if place.Kind != ScopePoint {
		res, err = s.localArea(ctx, productID, place, after)
	} else {
		res, err = s.localPoint(ctx, productID, place, radius, after)
	}
	if err != nil || res.Total > 0 || place.Point == nil {
		return res, err
	}
	res.Nearest, err = s.nearest(ctx, productID, *place.Point)
	return res, err
}

// nearest lists the closest shops that list a product, from a point.
func (s *Service) nearest(ctx context.Context, productID int64, from geo.Point) ([]LocalListing, error) {
	now := s.now()
	rows, err := s.store.NearestListings(ctx, db.NearestListingsParams{
		Lat: from.Lat, Lng: from.Lng, ProductID: productID, VisibleSince: now.Add(-s.cfg.Freshness.StaleFor),
		MaxDistanceM: NearestMaxM, LimitN: NearestLimit,
	})
	if err != nil {
		return nil, fmt.Errorf("pricefinder: nearest listings: %w", err)
	}
	out := make([]LocalListing, 0, len(rows))
	for _, r := range rows {
		p := geo.Point{Lat: r.Lat, Lng: r.Lng}
		out = append(out, LocalListing{
			ListingID: r.ListingID, Price: domain.Money(r.PricePoisha), InStock: r.InStock, UnderReview: r.AnomalyFlagged,
			UpdatedAt: r.UpdatedAt, Freshness: s.cfg.Freshness.Of(r.UpdatedAt, now),
			ShopID: r.ShopID, ShopName: r.ShopName, ShopAddress: r.ShopAddress, ShopPhone: r.ShopPhone,
			Location: p, DistanceM: r.DistanceM, HasDistance: true,
			AreaEn: r.AreaEn, AreaBn: r.AreaBn, ParentAreaEn: r.ParentAreaEn, ParentAreaBn: r.ParentAreaBn,
			DirectionsURL: geo.DirectionsURL(p), IsDemo: r.IsDemo,
		})
	}
	return out, nil
}

// localPoint lists the shops within a radius of an exact point, cheapest
// first.
func (s *Service) localPoint(ctx context.Context, productID int64, place *ResolvedPlace, radius int, after cursor) (*LocalResult, error) {
	loc := place.Point
	now := s.now()
	visibleSince := now.Add(-s.cfg.Freshness.StaleFor)
	rows, err := s.store.SearchLocalListings(ctx, db.SearchLocalListingsParams{
		Lat: loc.Lat, Lng: loc.Lng, ProductID: productID, VisibleSince: visibleSince, RadiusM: float64(radius),
		AfterPrice: after.Price, AfterDistance: after.Distance, AfterID: after.ID,
		PageSize: int32(s.cfg.PageSize + 1), //nolint:gosec // page size is a small constant
	})
	if err != nil {
		return nil, fmt.Errorf("pricefinder: local listings: %w", err)
	}
	total, err := s.store.CountLocalListings(ctx, db.CountLocalListingsParams{
		Lat: loc.Lat, Lng: loc.Lng, ProductID: productID, VisibleSince: visibleSince, RadiusM: float64(radius),
	})
	if err != nil {
		return nil, fmt.Errorf("pricefinder: count local listings: %w", err)
	}
	res := &LocalResult{Scope: place, RadiusM: radius, Total: total, Listings: []LocalListing{}}
	if len(rows) > s.cfg.PageSize {
		rows = rows[:s.cfg.PageSize]
		last := rows[len(rows)-1]
		res.NextCursor = encodeCursor(cursor{Price: last.PricePoisha, Distance: last.DistanceM, ID: last.ListingID})
	}
	for _, r := range rows {
		p := geo.Point{Lat: r.Lat, Lng: r.Lng}
		res.Listings = append(res.Listings, LocalListing{
			ListingID: r.ListingID, Price: domain.Money(r.PricePoisha), InStock: r.InStock, UnderReview: r.AnomalyFlagged,
			UpdatedAt: r.UpdatedAt, Freshness: s.cfg.Freshness.Of(r.UpdatedAt, now),
			ShopID: r.ShopID, ShopName: r.ShopName, ShopAddress: r.ShopAddress, ShopPhone: r.ShopPhone,
			Location: p, DistanceM: r.DistanceM, HasDistance: true,
			AreaEn: r.AreaEn, AreaBn: r.AreaBn, ParentAreaEn: r.ParentAreaEn, ParentAreaBn: r.ParentAreaBn,
			DirectionsURL: geo.DirectionsURL(p), IsDemo: r.IsDemo,
		})
	}
	return res, nil
}

// localArea lists the shops registered in an upazila, or anywhere in a
// district, cheapest first.
func (s *Service) localArea(ctx context.Context, productID int64, place *ResolvedPlace, after cursor) (*LocalResult, error) {
	now := s.now()
	visibleSince := now.Add(-s.cfg.Freshness.StaleFor)
	rows, err := s.store.SearchAreaListings(ctx, db.SearchAreaListingsParams{
		ProductID: productID, VisibleSince: visibleSince, AreaID: place.AreaID,
		AfterPrice: after.Price, AfterID: after.ID,
		PageSize: int32(s.cfg.PageSize + 1), //nolint:gosec // page size is a small constant
	})
	if err != nil {
		return nil, fmt.Errorf("pricefinder: area listings: %w", err)
	}
	total, err := s.store.CountAreaListings(ctx, db.CountAreaListingsParams{ProductID: productID, VisibleSince: visibleSince, AreaID: place.AreaID})
	if err != nil {
		return nil, fmt.Errorf("pricefinder: count area listings: %w", err)
	}
	res := &LocalResult{Scope: place, Total: total, Listings: []LocalListing{}}
	if len(rows) > s.cfg.PageSize {
		rows = rows[:s.cfg.PageSize]
		last := rows[len(rows)-1]
		res.NextCursor = encodeCursor(cursor{Price: last.PricePoisha, Distance: 0, ID: last.ListingID})
	}
	for _, r := range rows {
		p := geo.Point{Lat: r.Lat, Lng: r.Lng}
		res.Listings = append(res.Listings, LocalListing{
			ListingID: r.ListingID, Price: domain.Money(r.PricePoisha), InStock: r.InStock, UnderReview: r.AnomalyFlagged,
			UpdatedAt: r.UpdatedAt, Freshness: s.cfg.Freshness.Of(r.UpdatedAt, now),
			ShopID: r.ShopID, ShopName: r.ShopName, ShopAddress: r.ShopAddress, ShopPhone: r.ShopPhone,
			Location: p, AreaEn: r.AreaEn, AreaBn: r.AreaBn, ParentAreaEn: r.ParentAreaEn, ParentAreaBn: r.ParentAreaBn,
			DirectionsURL: geo.DirectionsURL(p), IsDemo: r.IsDemo,
		})
	}
	return res, nil
}

// Online is the online-mode answer for one product on its own. The search
// page's online panel polls it while a refresh runs: Refreshing stays true
// until the worker has recorded an attempt (re-queuing is a no-op while the
// refresh is in flight), so the panel knows when to stop asking.
func (s *Service) Online(ctx context.Context, productID int64) (*OnlineResult, error) {
	return s.online(ctx, productID)
}

// OnlineSettled is Online for a caller that can wait, such as the panel's
// poll. Without a worker process it runs a pending refresh first; with one
// it is just Online.
func (s *Service) OnlineSettled(ctx context.Context, productID int64) (*OnlineResult, error) {
	res, err := s.online(ctx, productID)
	if err != nil || !res.Refreshing || s.cfg.Driver == nil {
		return res, err
	}
	if err := s.cfg.Driver.DriveRefresh(ctx, productID); err != nil {
		s.log.ErrorContext(ctx, "could not run the offers refresh", "product_id", productID, "error", err)
		return res, nil
	}
	return s.online(ctx, productID)
}

// EstimateSettled is Estimate for a caller that can wait. Without a worker
// process it runs a pending estimate first; with one it is just Estimate.
func (s *Service) EstimateSettled(ctx context.Context, productID int64, place *ResolvedPlace, radiusM int, start bool) (*EstimateResult, error) {
	res, err := s.Estimate(ctx, productID, place, radiusM, start)
	if err != nil || res.State != string(domain.EstimatePending) || s.cfg.Driver == nil {
		return res, err
	}
	if err := s.cfg.Driver.DriveEstimate(ctx, productID, res.Cell, res.RadiusM); err != nil {
		s.log.ErrorContext(ctx, "could not run the estimate", "product_id", productID, "error", err)
		return res, nil
	}
	return s.Estimate(ctx, productID, place, radiusM, false)
}

// online returns cached offers immediately and queues a refresh when the
// cache is stale (stale-while-revalidate).
func (s *Service) online(ctx context.Context, productID int64) (*OnlineResult, error) {
	now := s.now()
	res := &OnlineResult{SourcesEnabled: s.cfg.SourcesEnabled, Offers: []Offer{}, FailedSources: []string{}}
	if s.cfg.SourcesEnabled == 0 {
		return res, nil
	}
	pages, err := s.store.CountProductSourceURLs(ctx, productID)
	if err != nil {
		return nil, fmt.Errorf("pricefinder: product pages: %w", err)
	}
	res.Covered = pages > 0 || s.cfg.SearchSourcesEnabled > 0
	if !res.Covered {
		return res, nil
	}
	state, err := s.store.TouchProductRequest(ctx, productID)
	if err != nil {
		return nil, fmt.Errorf("pricefinder: refresh state: %w", err)
	}
	res.LastRefreshedAt = state.LastSuccessAt
	res.FailedSources = state.FailedSources
	if state.LastAttemptAt == nil || now.Sub(*state.LastAttemptAt) > s.cfg.OfferCacheTTL {
		if err := s.enqueuer.EnqueueRefreshOffers(ctx, productID); err != nil {
			// Serving the cached offers matters more than the refresh.
			s.log.ErrorContext(ctx, "could not queue offers refresh", "product_id", productID, "error", err)
		} else {
			res.Refreshing = true
		}
	}
	rows, err := s.store.ListOffersByProduct(ctx, db.ListOffersByProductParams{
		ProductID: productID, ObservedSince: now.Add(-s.cfg.OfferMaxAge), MaxResults: 50,
	})
	if err != nil {
		return nil, fmt.Errorf("pricefinder: offers: %w", err)
	}
	for _, r := range rows {
		res.Offers = append(res.Offers, Offer{
			ID: r.ID, SourceID: r.SourceID, SourceName: r.SourceName, IsDemo: r.ComplianceStatus == "demo",
			URL: r.Url, Title: r.Title, Price: domain.Money(r.PricePoisha), InStock: r.InStock, ObservedAt: r.ObservedAt,
		})
	}
	return res, nil
}

// maxMoreOffers bounds the offers shown for the other matches together.
const maxMoreOffers = 100

// moreOnline returns the cached offers of the matches that are not selected.
// It only reads: the scheduled refresh keeps every product's prices warm, so
// one search never sends the shops a dozen page requests.
func (s *Service) moreOnline(ctx context.Context, products []Product, selected int64) ([]ProductOffers, error) {
	if s.cfg.SourcesEnabled == 0 {
		return nil, nil
	}
	ids := make([]int64, 0, len(products))
	for _, p := range products {
		if p.ID != selected && !p.Related {
			ids = append(ids, p.ID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.store.ListOffersByProducts(ctx, db.ListOffersByProductsParams{
		ProductIds: ids, ObservedSince: s.now().Add(-s.cfg.OfferMaxAge), MaxResults: maxMoreOffers,
	})
	if err != nil {
		return nil, fmt.Errorf("pricefinder: offers of other matches: %w", err)
	}
	offers := map[int64][]Offer{}
	for _, r := range rows {
		offers[r.ProductID] = append(offers[r.ProductID], Offer{
			ID: r.ID, SourceID: r.SourceID, SourceName: r.SourceName, IsDemo: r.ComplianceStatus == "demo",
			URL: r.Url, Title: r.Title, Price: domain.Money(r.PricePoisha), InStock: r.InStock, ObservedAt: r.ObservedAt,
		})
	}
	var out []ProductOffers
	for _, p := range products {
		if len(offers[p.ID]) > 0 {
			out = append(out, ProductOffers{Product: p, Offers: offers[p.ID]})
		}
	}
	return out, nil
}

// Estimate looks up the estimate for a product at a place. With start=true
// it also starts one when none is cached. The place's point is coarsened to
// its ~1 km geohash cell before anything is stored or queued. Area-scoped
// places (district, upazila) are estimated around their representative
// point from a wider starting radius.
func (s *Service) Estimate(ctx context.Context, productID int64, place *ResolvedPlace, radiusM int, start bool) (*EstimateResult, error) {
	radius := geo.ClampRadius(radiusM, s.cfg.DefaultRadiusM, s.cfg.MaxRadiusM)
	if place == nil || place.Point == nil {
		return &EstimateResult{State: EstimateNeedsLocation, RadiusM: geo.BucketRadius(radius), Place: place}, nil
	}
	radius = geo.BucketRadius(place.estimateRadius(radius))
	cell := place.Point.Cell()
	res := &EstimateResult{State: EstimateNone, Cell: cell, RadiusM: radius, Place: place}
	view, found, err := s.estimates.Lookup(ctx, productID, cell, radius)
	if err != nil {
		return nil, err
	}
	if found && view.Status != domain.EstimateFailed {
		res.State, res.View = string(view.Status), view
		return res, nil
	}
	if !start {
		if found {
			res.State, res.View = string(view.Status), view
		}
		return res, nil
	}
	started, err := s.estimates.Begin(ctx, productID, cell, radius)
	if err != nil {
		return nil, err
	}
	if started {
		if err := s.enqueuer.EnqueueEstimate(ctx, productID, cell, radius); err != nil {
			return nil, err
		}
	}
	res.State = string(domain.EstimatePending)
	return res, nil
}

// countSearch records the search in metrics and in the coarse per-cell
// aggregate table. Only the ~1 km cell is stored, never the coordinates.
func (s *Service) countSearch(ctx context.Context, mode domain.Mode, place *ResolvedPlace, outcome string) {
	if s.metrics != nil {
		s.metrics.Searches.WithLabelValues(string(mode), outcome).Inc()
	}
	cell := "none"
	if place != nil && place.Point != nil {
		cell = place.Point.Cell()
	}
	s.statsMu.Lock()
	s.stats[statKey{cell, string(mode)}]++
	s.statsMu.Unlock()
}

// FlushStats writes the search counts gathered since the last flush. The
// serve process calls it periodically and on shutdown. Counts that fail to
// write are kept for the next flush.
func (s *Service) FlushStats(ctx context.Context) error {
	s.statsMu.Lock()
	pending := s.stats
	s.stats = map[statKey]int64{}
	s.statsMu.Unlock()
	var errs []error
	for k, n := range pending {
		if err := s.store.BumpSearchStat(ctx, db.BumpSearchStatParams{Cell: k.cell, Mode: k.mode, Searches: n}); err != nil {
			errs = append(errs, err)
			s.statsMu.Lock()
			s.stats[k] += n
			s.statsMu.Unlock()
		}
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("pricefinder: flush search stats: %w", err)
	}
	return nil
}
