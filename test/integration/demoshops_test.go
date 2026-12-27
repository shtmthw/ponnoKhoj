//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/shtmthw/ponnoKhoj/internal/auth"
	"github.com/shtmthw/ponnoKhoj/internal/domain"
	"github.com/shtmthw/ponnoKhoj/internal/estimate"
	"github.com/shtmthw/ponnoKhoj/internal/geo"
	"github.com/shtmthw/ponnoKhoj/internal/observability"
	"github.com/shtmthw/ponnoKhoj/internal/seed"
	"github.com/shtmthw/ponnoKhoj/internal/store/db"
)

// TestCatalogOnlineAndDemoShops: a search for a kind of product shows every
// match's online offers, products nobody asked for are refreshed too, and
// the demo shops give local prices and estimates near the online ones.
func TestCatalogOnlineAndDemoShops(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dbURL := newDB(t, true)
	st := openStore(t, dbURL)
	cats, err := seed.Categories(ctx, st)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := seed.Catalog(ctx, st, cats); err != nil {
		t.Fatal(err)
	}
	// No worker runs here, so the enabled shop is never contacted.
	a := startApp(t, dbURL, map[string]string{"SOURCES_ENABLED": "startech"}, false, nil)
	b := newBrowser(t, a.server.URL)

	// Idle products are the ones with a page at an enabled shop.
	withPage := count(t, st, `SELECT count(DISTINCT product_id) FROM product_source_urls WHERE source_id = 'startech'`)
	now := time.Now()
	idle := func() []int64 {
		before := now.Add(-12 * time.Hour)
		ids, err := st.ListIdleProductsToRefresh(ctx, db.ListIdleProductsToRefreshParams{IdleBefore: &before, MaxResults: 1000})
		if err != nil {
			t.Fatal(err)
		}
		return ids
	}
	first := idle()
	if len(first) != withPage {
		t.Errorf("%d idle products, want the %d that Star Tech has a page for", len(first), withPage)
	}
	if err := st.RecordProductRefresh(ctx, db.RecordProductRefreshParams{ProductID: first[0], Succeeded: true, FailedSources: []string{}}); err != nil {
		t.Fatal(err)
	}
	if again := idle(); len(again) != withPage-1 || again[0] == first[0] {
		t.Errorf("a product read just now is still idle (%d left)", len(again))
	}

	// Every laptop is offered at Star Tech for ৳60,000.
	if _, err := st.Pool.Exec(ctx, `INSERT INTO offers (source_id, product_id, url, title, price_poisha, in_stock, match_confidence, observed_at)
		SELECT 'startech', p.id, 'https://www.startech.com.bd/p' || p.id, 'Offer for ' || p.model, 6000000, true, 1, now()
		FROM products p WHERE p.category_id = $1`, cats["laptops"]); err != nil {
		t.Fatal(err)
	}
	laptops := count(t, st, `SELECT count(*) FROM offers`)
	if code, body, _ := b.get("/search?q=laptop&mode=online"); code != 200 || strings.Count(body, "Offer for ") != laptops {
		t.Errorf("search for laptop = %d with %d offers, want %d", code, strings.Count(body, "Offer for "), laptops)
	}

	authSvc, err := auth.NewService(st, auth.Config{SessionTTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	const shops = 40 // one shop per neighbourhood, all grocers; the next 40 sell electronics
	since := now.Add(-time.Hour)
	if _, err := seed.DemoShops(ctx, st, authSvc, seed.MaxDemoShops+1, since); err == nil {
		t.Error("too many demo shops were accepted")
	}
	if _, err := seed.DemoShops(ctx, st, authSvc, shops, since); err != nil {
		t.Fatal(err)
	}
	sum, err := seed.DemoShops(ctx, st, authSvc, 2*shops, since)
	if err != nil {
		t.Fatal(err)
	}
	if n := count(t, st, `SELECT count(*) FROM shops WHERE is_demo AND status = 'verified'`); n != 2*shops || sum.Shops != n {
		t.Errorf("%d demo shops, want %d (summary %+v)", n, 2*shops, sum)
	}
	if n := count(t, st, `SELECT count(*) FROM listings`); n != sum.Listings {
		t.Errorf("%d listings, summary says %d", n, sum.Listings)
	}
	// The dataset's Dhaka point; the search is by district.
	dhaka, err := st.GetAreaByName(ctx, db.GetAreaByNameParams{Kind: "district", NameEn: "Dhaka"})
	if err != nil {
		t.Fatal(err)
	}
	if code, body, _ := b.get("/search?q=laptop&mode=local&district=" + itoa(dhaka)); code != 200 || !strings.Contains(body, "(Demo)") {
		t.Errorf("no demo shop in Dhaka sells the laptop (%d)", code)
	}

	// An estimate finds enough evidence and marks what came from demo shops.
	area, err := st.GetArea(ctx, dhaka)
	if err != nil {
		t.Fatal(err)
	}
	var laptop int64
	if err := st.Pool.QueryRow(ctx, `SELECT min(product_id) FROM offers`).Scan(&laptop); err != nil {
		t.Fatal(err)
	}
	est := estimate.NewService(st, estimate.DefaultParams(), time.Hour, nil, observability.NewMetrics(), quietLog())
	cell := geo.Point{Lat: area.Lat, Lng: area.Lng}.Cell()
	if _, err := est.Begin(ctx, laptop, cell, 10_000); err != nil {
		t.Fatal(err)
	}
	if err := est.Run(ctx, laptop, cell, 10_000); err != nil {
		t.Fatal(err)
	}
	view, _, err := est.Lookup(ctx, laptop, cell, 10_000)
	if err != nil {
		t.Fatal(err)
	}
	if view.Status != domain.EstimateReady || !view.Evidence.HasDemo() {
		t.Errorf("estimate = %s, demo evidence %v", view.Status, view.Evidence.HasDemo())
	}
	if view.Point < 5_400_000 || view.Point > 6_600_000 {
		t.Errorf("estimate ৳%d for a laptop that sells for ৳60,000 online", view.Point/100)
	}

	// Prices of demo shops never go stale; other shops' prices do.
	if _, err := st.Pool.Exec(ctx, `UPDATE listings SET updated_at = now() - interval '20 days'`); err != nil {
		t.Fatal(err)
	}
	if n, err := st.RenewDemoListings(ctx, domain.DemoShopsOwnerEmail); err != nil || int(n) != sum.Listings {
		t.Errorf("renewed %d of %d listings (%v)", n, sum.Listings, err)
	}
	if n := count(t, st, `SELECT count(*) FROM listings WHERE updated_at < now() - interval '6 days' OR updated_at > now()`); n != 0 {
		t.Errorf("%d listings have a wrong date after renewal", n)
	}
	if n, err := seed.RemoveDemoShops(ctx, st); err != nil || n != 2*shops {
		t.Errorf("removed %d shops (%v)", n, err)
	}
	if n := count(t, st, `SELECT count(*) FROM listings`); n != 0 {
		t.Errorf("%d listings outlived their shops", n)
	}
}
