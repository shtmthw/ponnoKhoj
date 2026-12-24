//go:build integration

package integration

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/shtmthw/ponnoKhoj/internal/auth"
	"github.com/shtmthw/ponnoKhoj/internal/domain"
	"github.com/shtmthw/ponnoKhoj/internal/jobs"
	"github.com/shtmthw/ponnoKhoj/internal/moderation"
	"github.com/shtmthw/ponnoKhoj/internal/store"
	"github.com/shtmthw/ponnoKhoj/internal/store/db"
	"github.com/shtmthw/ponnoKhoj/internal/vendor"
)

const testCronSecret = "integration-cron-secret"

var serverlessEnv = map[string]string{
	"SERVERLESS": "true", "CRON_SECRET": testCronSecret, "METRICS_ADDR": "off",
	"SOURCES_ENABLED": "demoshop", "DEMO_SHOP_ENABLED": "true",
}

func count(t *testing.T, st *store.Store, query string, args ...any) int {
	t.Helper()
	var n int
	if err := st.Pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

// htmx sends a request the way HTMX does.
func (b *browser) htmx(method, path string, form url.Values) (int, string, http.Header) {
	b.t.Helper()
	req, err := http.NewRequest(method, b.base+path, strings.NewReader(form.Encode()))
	if err != nil {
		b.t.Fatal(err)
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	req.Header.Set("Origin", b.base)
	req.Header.Set("HX-Request", "true")
	return b.do(req)
}

// Without any worker process, the request that waits for a result produces
// it: an estimate started by one request is ready in the answer to the next.
func TestServerlessWorksItsOwnQueues(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dbURL := newDB(t, true)
	st := openStore(t, dbURL)
	w := newWorld(t, st)
	rice := w.product(t, "Miniket Rice 5 kg", "মিনিকেট চাল ৫ কেজি", "5 kg")
	for i, price := range []int64{40000, 40500, 41000, 41500} {
		w.listing(t, w.shop(t, "Shop "+itoa(int64(i)), w.north(float64(200*(i+1))), domain.ShopVerified), rice, price, time.Hour)
	}
	a := startApp(t, dbURL, serverlessEnv, false, nil)
	b := newBrowser(t, a.server.URL)

	place := url.Values{"product": {itoa(rice)}, "where": {"area"}, "district": {itoa(w.areaID)}}
	if code, body, _ := b.htmx(http.MethodPost, "/estimate", place); code != 200 || !strings.Contains(body, "est-pending") {
		t.Fatalf("start = %d, want the working state at once: %.300s", code, body)
	}
	if code, body, _ := b.htmx(http.MethodGet, "/estimate?"+place.Encode(), nil); code != 200 || !strings.Contains(body, "est-result") {
		t.Fatalf("first poll = %d, want the finished estimate: %.300s", code, body)
	}
	if code, body, _ := b.htmx(http.MethodGet, "/online?product="+itoa(rice), nil); code != 200 || !strings.Contains(body, "Miniket Rice 5kg") || strings.Contains(body, "every 3s") {
		t.Fatalf("online poll = %d, want settled offers: %.300s", code, body)
	}
	// Nothing keeps running once the requests are answered.
	if n := count(t, st, `SELECT count(*) FROM river_job WHERE state NOT IN ('completed')`); n != 0 {
		t.Errorf("%d jobs left unfinished", n)
	}
	if n := count(t, st, `SELECT count(*) FROM river_leader`); n != 0 {
		t.Error("a River client is still running")
	}
	// The JSON API behaves the same way.
	if err := st.Pool.QueryRow(ctx, `DELETE FROM estimates RETURNING id`).Scan(new(int64)); err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest(http.MethodPost, a.server.URL+"/api/v1/estimates", strings.NewReader(`{"product_id":`+itoa(rice)+`,"district_id":`+itoa(w.areaID)+`}`))
	if code, body, _ := b.do(req); code != http.StatusAccepted || !strings.Contains(body, `"pending"`) {
		t.Fatalf("API start = %d %.200s", code, body)
	}
	if code, body, _ := b.get("/api/v1/estimates?product_id=" + itoa(rice) + "&district_id=" + itoa(w.areaID)); code != 200 || !strings.Contains(body, `"state":"ready"`) {
		t.Fatalf("API poll = %d %.200s", code, body)
	}
}

// Several instances share one database: each job runs once, and only one
// instance at a time reads the online shops.
func TestServerlessInstancesShareTheQueue(t *testing.T) {
	t.Parallel()
	dbURL := newDB(t, true)
	st := openStore(t, dbURL)
	w := newWorld(t, st)
	products := []int64{
		w.product(t, "Miniket Rice 5 kg", "মিনিকেট চাল ৫ কেজি", "5 kg"),
		w.product(t, "LED Bulb 12W", "এলইডি বাল্ব ১২ ওয়াট", "1 pc"),
		w.product(t, "Red Lentil 1 kg", "মসুর ডাল ১ কেজি", "1 kg"),
	}
	var apps []*testApp
	for range 3 {
		apps = append(apps, startApp(t, dbURL, serverlessEnv, false, nil))
	}
	var wg sync.WaitGroup
	for _, a := range apps {
		for _, p := range products {
			wg.Add(1)
			go func() {
				defer wg.Done()
				b := newBrowser(t, a.server.URL)
				b.client.Timeout = 60 * time.Second
				if code, body, _ := b.htmx(http.MethodGet, "/online?product="+itoa(p), nil); code != 200 || strings.Contains(body, "every 3s") {
					t.Errorf("online poll for %d = %d, still refreshing", p, code)
				}
			}()
		}
	}
	wg.Wait()
	if n := count(t, st, `SELECT count(*) FROM river_job WHERE kind = 'refresh_offers'`); n != len(products) {
		t.Errorf("%d refreshes ran for %d products", n, len(products))
	}
	if n := count(t, st, `SELECT count(*) FROM river_job WHERE attempt <> 1 OR state <> 'completed'`); n != 0 {
		t.Errorf("%d jobs were retried or left over", n)
	}
	ctx := context.Background()
	one := db.AcquireLeaseParams{Name: "test", Holder: "one", TtlSeconds: 60}
	two := db.AcquireLeaseParams{Name: "test", Holder: "two", TtlSeconds: 60}
	for i, step := range []struct {
		p    db.AcquireLeaseParams
		want int64
	}{{one, 1}, {two, 0}, {one, 1}} {
		if n, err := st.AcquireLease(ctx, step.p); err != nil || n != step.want {
			t.Errorf("lease step %d: %d, %v, want %d", i, n, err, step.want)
		}
	}
	if err := st.ReleaseLease(ctx, db.ReleaseLeaseParams{Name: "test", Holder: "one"}); err != nil {
		t.Fatal(err)
	}
	if n, err := st.AcquireLease(ctx, two); err != nil || n != 1 {
		t.Errorf("a released lease could not be taken: %d, %v", n, err)
	}
}

// The scheduled call does the housekeeping, including picking up a job whose
// instance was killed; nobody else can trigger it.
func TestServerlessCron(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dbURL := newDB(t, true)
	st := openStore(t, dbURL)
	w := newWorld(t, st)
	rice := w.product(t, "Miniket Rice 5 kg", "মিনিকেট চাল ৫ কেজি", "5 kg")
	a := startApp(t, dbURL, serverlessEnv, false, nil)
	b := newBrowser(t, a.server.URL)
	b.client.Timeout = 60 * time.Second

	enq, err := jobs.NewEnqueuer(st.Pool, quietLog())
	if err != nil {
		t.Fatal(err)
	}
	if err := enq.EnqueueRefreshOffers(ctx, rice); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`UPDATE river_job SET state = 'running', attempt = 1, attempted_at = now() - interval '1 hour', attempted_by = '{dead}'`,
		`INSERT INTO sessions (user_id, token_hash, expires_at) SELECT id, decode(repeat('ab', 32), 'hex'), now() - interval '1 minute' FROM users LIMIT 1`,
	} {
		if _, err := st.Pool.Exec(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	cron := func(token string) int {
		req, _ := http.NewRequest(http.MethodGet, a.server.URL+"/internal/cron", nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		code, _, _ := b.do(req)
		return code
	}
	for _, token := range []string{"", "wrong", testCronSecret + "x"} {
		if code := cron(token); code != http.StatusUnauthorized {
			t.Errorf("cron with token %q = %d, want 401", token, code)
		}
	}
	if n := count(t, st, `SELECT count(*) FROM river_job WHERE kind = 'maintenance'`); n != 0 {
		t.Error("an unauthorized call queued work")
	}
	if code := cron(testCronSecret); code != 200 {
		t.Fatalf("cron = %d", code)
	}
	if n := count(t, st, `SELECT count(*) FROM sessions WHERE expires_at < now()`); n != 0 {
		t.Error("expired sessions were not deleted")
	}
	if n := count(t, st, `SELECT count(*) FROM river_job WHERE kind = 'refresh_offers' AND state = 'running'`); n != 0 {
		t.Error("the killed instance's job was not rescued")
	}

	// Without the secret there is no such page, and a worker deployment has none.
	plain := startApp(t, dbURL, map[string]string{"CRON_SECRET": testCronSecret}, false, nil)
	if code, _, _ := newBrowser(t, plain.server.URL).get("/internal/cron"); code != http.StatusNotFound {
		t.Errorf("cron on a worker deployment = %d, want 404", code)
	}
}

// A new instance starts with empty in-memory limits; the count in Postgres
// still stops someone guessing passwords across instances.
func TestSharedLoginLimit(t *testing.T) {
	t.Parallel()
	dbURL := newDB(t, true)
	st := openStore(t, dbURL)
	env := map[string]string{"SERVERLESS": "true", "RATE_LIMIT_AUTH_PER_MIN": "4"}
	// Stay clear of the minute boundary, where the window starts over.
	if s := time.Now().Second(); s > 45 {
		time.Sleep(time.Duration(61-s) * time.Second)
	}
	codes := map[int]int{}
	for range 3 {
		b := newBrowser(t, startApp(t, dbURL, env, false, nil).server.URL)
		for range 2 { // within the in-memory burst of 2
			code, _, _ := b.post("/admin/login", url.Values{"email": {"nobody@example.test"}, "password": {"whatever password"}})
			codes[code]++
		}
	}
	if codes[http.StatusUnauthorized] != 4 || codes[http.StatusTooManyRequests] != 2 {
		t.Errorf("status codes = %v, want four 401 and two 429", codes)
	}
	if n := count(t, st, `SELECT count(*) FROM rate_counters WHERE key LIKE '%127.0.0.1%'`); n != 0 {
		t.Error("a client address was stored")
	}
}

func TestSeparateEntrances(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dbURL := newDB(t, true)
	st := openStore(t, dbURL)
	w := newWorld(t, st)
	a := startApp(t, dbURL, nil, false, nil)
	login := func(path, email string) (int, string, http.Header, *browser) {
		b := newBrowser(t, a.server.URL)
		code, body, hdr := b.post(path, url.Values{"email": {email}, "password": {testPassword}})
		return code, body, hdr, b
	}
	if code, body, _, b := login("/vendor/login", w.admin.Email); code != http.StatusUnauthorized || !strings.Contains(body, "Use the admin login page") {
		t.Errorf("admin at the vendor entrance = %d", code)
	} else if code, _, _ := b.get("/admin"); code != http.StatusSeeOther {
		t.Errorf("a refused login still opened a session: /admin = %d", code)
	}
	if code, body, _, _ := login("/admin/login", w.vendor.Email); code != http.StatusUnauthorized || !strings.Contains(body, "not an admin account") {
		t.Errorf("vendor at the admin entrance = %d", code)
	}
	if code, _, hdr, _ := login("/vendor/login", w.vendor.Email); code != http.StatusSeeOther || hdr.Get("Location") != "/vendor" {
		t.Errorf("vendor login = %d to %q", code, hdr.Get("Location"))
	}
	code, _, hdr, b := login("/admin/login", w.admin.Email)
	if code != http.StatusSeeOther || hdr.Get("Location") != "/admin" || !strings.Contains(hdr.Get("Set-Cookie"), "Max-Age=43200") {
		t.Errorf("admin login = %d to %q, cookie %q", code, hdr.Get("Location"), hdr.Get("Set-Cookie"))
	}
	if n := count(t, st, `SELECT count(*) FROM sessions WHERE user_id = $1 AND expires_at > now() + interval '13 hours'`, w.admin.ID); n != 0 {
		t.Error("an admin session outlives ADMIN_SESSION_TTL")
	}
	if code, _, _ := b.get("/admin"); code != 200 {
		t.Errorf("/admin = %d", code)
	}

	// The operator resets the password: every session ends, a locked account opens.
	if _, err := st.Pool.Exec(ctx, `UPDATE users SET locked_until = now() + interval '1 hour', failed_logins = 9 WHERE id = $1`, w.admin.ID); err != nil {
		t.Fatal(err)
	}
	svc, err := auth.NewService(st, auth.Config{SessionTTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetPassword(ctx, w.admin.Email, "a brand new password", domain.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := b.get("/admin"); code != http.StatusSeeOther {
		t.Errorf("the old session survived a password reset: %d", code)
	}
	if _, _, err := svc.LoginAs(ctx, domain.RoleAdmin, w.admin.Email, "a brand new password"); err != nil {
		t.Errorf("login with the new password: %v", err)
	}
}

// Text Postgres cannot store must be a normal submission, not a 500.
func TestFormsTakeAnyBytes(t *testing.T) {
	t.Parallel()
	dbURL := newDB(t, true)
	st := openStore(t, dbURL)
	w := newWorld(t, st)
	a := startApp(t, dbURL, nil, false, nil)
	shop := w.shop(t, "Shop", w.center, domain.ShopVerified)
	b := newBrowser(t, a.server.URL)
	for _, junk := range []string{"\x00", "\xff\xfe"} {
		email := "junk" + itoa(int64(len(junk))) + "@example.test"
		if code, body, _ := b.post("/vendor/signup", url.Values{"name": {"Ra" + junk + "him"}, "email": {email}, "password": {testPassword}}); code != http.StatusSeeOther {
			t.Errorf("sign-up with %q = %d: %.200s", junk, code, body)
		}
		form := url.Values{"name": {"My" + junk + " Shop"}, "description": {"We sell rice and lentils " + junk}, "address": {"Road" + junk}, "area": {itoa(w.areaID)}, "lat": {"22.33"}, "lng": {"91.83"}}
		if code, _, _ := b.post("/vendor/shops/new", form); code != http.StatusSeeOther {
			t.Errorf("shop with %q = %d", junk, code)
		}
		if code, _, _ := b.post("/vendor/products/new", url.Values{"name_en": {"Puffed" + junk + " Rice"}, "category": {itoa(w.catID)}, "size": {"500 g"}}); code != http.StatusSeeOther {
			t.Errorf("proposal with %q = %d", junk, code)
		}
		if code, _, _ := b.post("/report", url.Values{"target": {"shop"}, "id": {itoa(shop)}, "shop": {itoa(shop)}, "reason": {"closed"}, "note": {"shut" + junk}}); code != http.StatusSeeOther {
			t.Errorf("report with %q = %d", junk, code)
		}
	}
	// A pin abroad is a mistake (often latitude and longitude swapped).
	form := url.Values{"name": {"Swapped"}, "description": {"We sell rice and lentils here"}, "address": {"Road"}, "area": {itoa(w.areaID)}, "lat": {"91.83"}, "lng": {"22.33"}}
	form.Set("lat", "48.85")
	if code, body, _ := b.post("/vendor/shops/new", form); code != http.StatusUnprocessableEntity || !strings.Contains(body, "outside Bangladesh") {
		t.Errorf("a shop in Paris = %d", code)
	}
}

// Moderation decisions hold, and an owner who corrects a price has a way back.
func TestHiddenListingLifecycle(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := openStore(t, newDB(t, true))
	w := newWorld(t, st)
	mod := moderation.NewService(st, 3, "report-hash-secret-0123456789abcdef")
	rice := w.product(t, "Miniket Rice 5 kg", "মিনিকেট চাল ৫ কেজি", "5 kg")
	for i := range 6 {
		w.listing(t, w.shop(t, "Other "+itoa(int64(i)), w.north(float64(100*(i+1))), domain.ShopVerified), rice, 40000, time.Hour)
	}
	shop := w.shop(t, "Mine", w.center, domain.ShopVerified)
	set := func(price domain.Money) vendor.ListingResult {
		t.Helper()
		res, err := w.vendors.SetListing(ctx, w.vendor, shop, rice, price, true)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	state := func(id int64) (flagged, hidden bool) {
		t.Helper()
		l, err := st.GetListing(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return l.AnomalyFlagged, l.AutoHidden
	}

	// Approved once, the same price is not flagged again when re-saved.
	res := set(500000)
	if !res.Flagged {
		t.Fatal("a price 12 times the median was not flagged")
	}
	if err := mod.ReviewAnomaly(ctx, w.admin, res.ID, false); err != nil {
		t.Fatal(err)
	}
	if again := set(500000); again.Flagged {
		t.Error("re-saving an approved price put it back in the queue")
	}
	// Rejected: hidden, and deleting it to start over is refused.
	if again := set(600000); !again.Flagged {
		t.Fatal("a new extreme price was not flagged")
	}
	if err := mod.ReviewAnomaly(ctx, w.admin, res.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := w.vendors.DeleteListing(ctx, w.vendor, res.ID); err == nil {
		t.Error("a hidden listing could be deleted, and so re-added clean")
	}
	// Corrected: back to an admin, still hidden, also after another save.
	for range 2 {
		if fixed := set(40500); !fixed.Hidden || !fixed.Flagged {
			t.Errorf("corrected price = %+v, want hidden and queued for review", fixed)
		}
	}
	if flagged, hidden := state(res.ID); !flagged || !hidden {
		t.Errorf("flagged %v, hidden %v", flagged, hidden)
	}
	if err := mod.ReviewAnomaly(ctx, w.admin, res.ID, false); err != nil {
		t.Fatal(err)
	}
	if flagged, hidden := state(res.ID); flagged || hidden {
		t.Errorf("after approval: flagged %v, hidden %v, want visible", flagged, hidden)
	}
	// Hidden by shoppers' reports: approving the price does not overrule
	// reports that are still open.
	for _, ip := range []string{"203.0.113.1", "203.0.113.2", "203.0.113.3"} {
		if _, err := mod.Report(ctx, moderation.TargetListing, res.ID, "wrong_price", "", ip); err != nil {
			t.Fatal(err)
		}
	}
	set(40600)
	if err := mod.ReviewAnomaly(ctx, w.admin, res.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, hidden := state(res.ID); !hidden {
		t.Error("approving the price overruled open reports")
	}
}

// A transaction-mode pooler (PgBouncer, Neon) refuses connections that set
// unknown startup parameters, and the site must run behind one.
func TestConnectionsSuitAPooler(t *testing.T) {
	t.Parallel()
	st := openStore(t, newDB(t, true))
	for name := range st.Pool.Config().ConnConfig.RuntimeParams {
		if name != "application_name" {
			t.Errorf("connections set startup parameter %q", name)
		}
	}
	var got string
	err := st.InSearchTx(context.Background(), func(*db.Queries) error { return nil })
	if err == nil {
		err = st.Pool.QueryRow(context.Background(), `SELECT coalesce(current_setting('pg_trgm.word_similarity_threshold', true), '')`).Scan(&got)
	}
	if err != nil || got == store.WordSimilarityThreshold {
		t.Errorf("the search threshold leaked out of its transaction: %q, %v", got, err)
	}
}
