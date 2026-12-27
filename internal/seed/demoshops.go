package seed

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	mathrand "math/rand/v2"
	"time"

	"github.com/shtmthw/ponnoKhoj/internal/auth"
	"github.com/shtmthw/ponnoKhoj/internal/domain"
	"github.com/shtmthw/ponnoKhoj/internal/store"
	"github.com/shtmthw/ponnoKhoj/internal/store/db"
)

// MaxDemoShops bounds DemoShops: beyond it the generated names repeat.
const MaxDemoShops = 400

// neighbourhood is a real part of a city that demo shops are scattered
// around. The coordinates are approximate centres; the shops are fictional.
type neighbourhood struct {
	Name     string
	Lat, Lng float64
	// Upazila is set where the dataset has one. It has no metropolitan
	// thanas, so shops inside the cities belong to the district.
	Upazila string
}

type demoShopCity struct {
	District    string
	PriceFactor float64
	Places      []neighbourhood
}

var demoShopCities = []demoShopCity{
	{District: "Dhaka", PriceFactor: 1.01, Places: []neighbourhood{
		{"Dhanmondi", 23.7465, 90.3760, ""},
		{"Mirpur 10", 23.8069, 90.3687, ""},
		{"Gulshan", 23.7806, 90.4168, ""},
		{"Banani", 23.7940, 90.4043, ""},
		{"Uttara", 23.8728, 90.3984, ""},
		{"Mohammadpur", 23.7662, 90.3589, ""},
		{"Motijheel", 23.7330, 90.4172, ""},
		{"Farmgate", 23.7580, 90.3900, ""},
		{"Bashundhara", 23.8193, 90.4526, ""},
		{"Badda", 23.7806, 90.4267, ""},
		{"Rampura", 23.7612, 90.4208, ""},
		{"Malibagh", 23.7500, 90.4130, ""},
		{"Khilgaon", 23.7516, 90.4250, ""},
		{"Jatrabari", 23.7104, 90.4348, ""},
		{"Lalbagh", 23.7189, 90.3882, ""},
		{"Elephant Road", 23.7387, 90.3850, ""},
		{"Tejgaon", 23.7639, 90.4000, ""},
		{"Savar", 23.8583, 90.2667, "Savar"},
		{"Keraniganj", 23.6950, 90.3560, "Keraniganj"},
		{"Dhamrai", 23.9130, 90.2100, "Dhamrai"},
	}},
	{District: "Chattogram", PriceFactor: 1.00, Places: []neighbourhood{
		{"Agrabad", 22.3235, 91.8125, ""},
		{"GEC Circle", 22.3592, 91.8215, ""},
		{"Chawkbazar", 22.3570, 91.8380, ""},
		{"Nasirabad", 22.3650, 91.8240, ""},
		{"Panchlaish", 22.3665, 91.8330, ""},
		{"Halishahar", 22.3290, 91.7870, ""},
		{"Khulshi", 22.3620, 91.8090, ""},
		{"New Market", 22.3350, 91.8330, ""},
		{"Andarkilla", 22.3400, 91.8380, ""},
		{"Reazuddin Bazar", 22.3365, 91.8305, ""},
		{"Bahaddarhat", 22.3690, 91.8470, ""},
		{"Chandgaon", 22.3760, 91.8560, ""},
		{"Bayezid", 22.3890, 91.8200, ""},
		{"Oxygen", 22.3960, 91.8230, ""},
		{"Pahartali", 22.3640, 91.7900, ""},
		{"EPZ", 22.2900, 91.7790, ""},
		{"Hathazari", 22.5050, 91.8070, "Hathazari"},
		{"Sitakunda", 22.6180, 91.6610, "Sitakunda"},
		{"Patiya", 22.2960, 91.9790, "Patiya"},
		{"Karnafuli", 22.2800, 91.8550, "Karnafuli"},
	}},
}

// demoShopWords are flowers, birds and other everyday Bangla words, so that
// no demo shop carries a real business's name.
var demoShopWords = []string{
	"Shapla", "Doel", "Kodom", "Polash", "Shimul", "Beli", "Jui", "Krishnochura", "Bokul", "Golap",
	"Shalik", "Jhorna", "Megh", "Surjo", "Tara", "Nobanno", "Shefali", "Tuntuni", "Joba", "Kash",
}

// demoShopKind is what a demo shop sells.
type demoShopKind struct {
	Label       string
	Groceries   bool
	Electronics bool
	Description string
}

// demoShopKinds is cycled through in every neighbourhood: two grocers, two
// electronics shops and one shop with everything.
var demoShopKinds = []demoShopKind{
	{"General Store", true, false, "Fictional demo grocery: rice, lentils, oil, spices, eggs, vegetables and household goods. ডেমো মুদি দোকান — বাস্তব নয়।"},
	{"Computer & Electronics", false, true, "Fictional demo electronics shop: laptops, computer accessories, networking, audio and storage. ডেমো ইলেকট্রনিক্স দোকান — বাস্তব নয়।"},
	{"Grocery", true, false, "Fictional demo grocery: rice, lentils, oil, spices, eggs, vegetables and household goods. ডেমো মুদি দোকান — বাস্তব নয়।"},
	{"Gadget Corner", false, true, "Fictional demo electronics shop: laptops, computer accessories, networking, audio and storage. ডেমো ইলেকট্রনিক্স দোকান — বাস্তব নয়।"},
	{"Super Shop", true, true, "Fictional demo department store: groceries, household goods and electronics. ডেমো সুপারশপ — বাস্তব নয়।"},
}

// electronicsCategories are the catalog categories an electronics shop sells;
// everything else is a grocer's.
var electronicsCategories = map[string]bool{
	"computer-accessories": true, "networking": true, "laptops": true, "audio": true,
	"storage-memory": true, "mobile-accessories": true, "electronics": true,
}

// demoShop is one generated shop, before it has an ID.
type demoShop struct {
	City  int
	Place neighbourhood
	Kind  demoShopKind
	Name  string
	Lat   float64
	Lng   float64
	// Seed makes the shop's position and prices reproducible.
	Seed uint64
}

// demoRand is a reproducible random source for one shop (and product).
func demoRand(shop uint64, product int64) *mathrand.Rand {
	return mathrand.New(mathrand.NewPCG(20261228+shop, uint64(product))) //nolint:gosec // demo data, not security
}

// planDemoShops lays out n shops, alternating between the cities and going
// round their neighbourhoods. Shop i is the same whatever n is, so seeding
// again with a larger n only adds shops.
func planDemoShops(n int) []demoShop {
	out := make([]demoShop, 0, n)
	for i := range n {
		city := i % len(demoShopCities)
		places := demoShopCities[city].Places
		k := i / len(demoShopCities)
		place, round := k%len(places), k/len(places)
		s := demoShop{City: city, Place: places[place], Kind: demoShopKinds[round%len(demoShopKinds)], Seed: uint64(i)}
		rng := demoRand(s.Seed, 0)
		word := demoShopWords[(place*len(demoShopKinds)+round)%len(demoShopWords)]
		s.Name = fmt.Sprintf("%s %s, %s (Demo)", word, s.Kind.Label, s.Place.Name)
		// Within about 450 m of the neighbourhood's centre.
		s.Lat = s.Place.Lat + (rng.Float64()-0.5)*0.008
		s.Lng = s.Place.Lng + (rng.Float64()-0.5)*0.008
		out = append(out, s)
	}
	return out
}

// pricedProduct is a product a demo shop can list and what it sells for.
type pricedProduct struct {
	ID          int64
	Base        domain.Money
	Electronics bool
}

// DemoShops creates n fictional, verified shops across Dhaka and Chattogram,
// half in each. Everything is flagged is_demo and labelled "Demo" on the
// site. Real products are priced within a few percent of their current online
// price, so load those first; a product without one is not listed. Unlike
// Demo it makes no account anyone can sign in to, so it may run on a public
// site. Idempotent: running it again refreshes prices and dates.
func DemoShops(ctx context.Context, st *store.Store, authSvc *auth.Service, n int, offersSince time.Time) (DemoSummary, error) {
	var sum DemoSummary
	if n < 1 || n > MaxDemoShops {
		return sum, fmt.Errorf("seed: demo shops: want 1 to %d, got %d", MaxDemoShops, n)
	}
	cats, err := Categories(ctx, st)
	if err != nil {
		return sum, err
	}
	products, err := demoShopProducts(ctx, st, cats, offersSince)
	if err != nil {
		return sum, err
	}
	sum.Products = len(products)
	owner, err := demoShopsOwner(ctx, st, authSvc)
	if err != nil {
		return sum, err
	}
	areas, err := demoShopAreas(ctx, st)
	if err != nil {
		return sum, err
	}
	for i, s := range planDemoShops(n) {
		city := demoShopCities[s.City]
		id, err := ensureDemoShop(ctx, st, owner, areas[city.District+"/"+s.Place.Upazila], city.District, s)
		if err != nil {
			return sum, err
		}
		rows, err := st.UpsertDemoListings(ctx, s.listings(id, products, city.PriceFactor))
		if err != nil {
			return sum, fmt.Errorf("seed: listings of demo shop %d: %w", i+1, err)
		}
		sum.Shops++
		sum.Listings += int(rows)
	}
	return sum, nil
}

// RemoveDemoShops deletes the shops DemoShops made, with their listings.
func RemoveDemoShops(ctx context.Context, st *store.Store) (int64, error) {
	n, err := st.DeleteDemoShops(ctx, domain.DemoShopsOwnerEmail)
	if err != nil {
		return 0, fmt.Errorf("seed: remove demo shops: %w", err)
	}
	return n, nil
}

// demoShopProducts is the generic demo catalog plus every real product that
// has a current online price.
func demoShopProducts(ctx context.Context, st *store.Store, cats map[string]int64, offersSince time.Time) ([]pricedProduct, error) {
	electronics := map[int64]bool{}
	for slug, id := range cats {
		electronics[id] = electronicsCategories[slug]
	}
	ids, err := demoProducts(ctx, st, cats)
	if err != nil {
		return nil, err
	}
	out := make([]pricedProduct, 0, len(ids)+64)
	for i, p := range DemoCatalog {
		out = append(out, pricedProduct{ID: ids[i], Base: domain.Money(p.BaseTaka * domain.PoishaPerTaka), Electronics: electronicsCategories[p.Category]})
	}
	online, err := st.MedianOfferPrices(ctx, offersSince)
	if err != nil {
		return nil, fmt.Errorf("seed: online prices: %w", err)
	}
	for _, r := range online {
		out = append(out, pricedProduct{ID: r.ProductID, Base: domain.Money(r.PricePoisha), Electronics: electronics[r.CategoryID]})
	}
	return out, nil
}

// demoShopsOwner is the account the shops belong to. Its password is random
// and thrown away: nobody can sign in as it.
func demoShopsOwner(ctx context.Context, st *store.Store, authSvc *auth.Service) (int64, error) {
	var secret [32]byte
	_, _ = rand.Read(secret[:]) // never fails (crypto/rand docs)
	u, err := authSvc.CreateUser(ctx, domain.DemoShopsOwnerEmail, hex.EncodeToString(secret[:]), "Demo shops", domain.RoleVendor, true)
	if err == nil {
		return u.ID, nil
	}
	if !errors.Is(err, auth.ErrEmailTaken) {
		return 0, fmt.Errorf("seed: demo shops' owner: %w", err)
	}
	row, err := st.GetUserByEmail(ctx, domain.DemoShopsOwnerEmail)
	if err != nil {
		return 0, fmt.Errorf("seed: demo shops' owner: %w", err)
	}
	return row.ID, nil
}

// demoShopAreas maps "District/Upazila" (upazila may be empty) to area IDs.
func demoShopAreas(ctx context.Context, st *store.Store) (map[string]int64, error) {
	out := map[string]int64{}
	for _, city := range demoShopCities {
		district, err := st.GetAreaByName(ctx, db.GetAreaByNameParams{Kind: "district", NameEn: city.District})
		if err != nil {
			return nil, fmt.Errorf("seed: district %q not found (run the area seed first): %w", city.District, err)
		}
		out[city.District+"/"] = district
		upazilas, err := st.ListUpazilasByDistrict(ctx, &district)
		if err != nil {
			return nil, fmt.Errorf("seed: upazilas of %s: %w", city.District, err)
		}
		for _, u := range upazilas {
			out[city.District+"/"+u.NameEn] = u.ID
		}
		for _, p := range city.Places {
			if _, ok := out[city.District+"/"+p.Upazila]; !ok {
				return nil, fmt.Errorf("seed: upazila %q not found in %s", p.Upazila, city.District)
			}
		}
	}
	return out, nil
}

func ensureDemoShop(ctx context.Context, st *store.Store, owner, areaID int64, district string, s demoShop) (int64, error) {
	id, err := st.FindShopByOwnerAndName(ctx, db.FindShopByOwnerAndNameParams{OwnerID: owner, Name: s.Name})
	if err == nil {
		return id, nil
	}
	if !store.IsNotFound(err) {
		return 0, fmt.Errorf("seed: find demo shop: %w", err)
	}
	id, err = st.CreateShop(ctx, db.CreateShopParams{
		OwnerID: owner, Name: s.Name, Description: s.Kind.Description, Address: fmt.Sprintf("%s, %s (fictional demo address)", s.Place.Name, district),
		AreaID: areaID, Lat: s.Lat, Lng: s.Lng, OpeningHours: "10:00–21:00 (demo)", Status: string(domain.ShopVerified), IsDemo: true,
	})
	if err != nil {
		return 0, fmt.Errorf("seed: create demo shop %q: %w", s.Name, err)
	}
	return id, nil
}

// listings picks what the shop sells and at which price. Grocers carry most
// everyday goods; an electronics shop carries about half of the catalog.
func (s demoShop) listings(shopID int64, products []pricedProduct, cityFactor float64) db.UpsertDemoListingsParams {
	out := db.UpsertDemoListingsParams{ShopID: shopID}
	// Some shops are a little dearer than others.
	shopFactor := cityFactor * (0.96 + demoRand(s.Seed, 1).Float64()*0.09)
	for _, p := range products {
		// Seeded per product, so a product added later does not reshuffle
		// what the shop sells.
		rng := demoRand(s.Seed, p.ID+1)
		pick, noise, stock, age := rng.Float64(), rng.Float64(), rng.Float64(), rng.Float64()
		sells, share := s.Kind.Groceries, 0.75
		if p.Electronics {
			sells, share = s.Kind.Electronics, 0.5
		}
		if !sells || pick >= share {
			continue
		}
		out.ProductIds = append(out.ProductIds, p.ID)
		out.Prices = append(out.Prices, int64(shelfPrice(float64(p.Base)*shopFactor*(0.985+noise*0.03))))
		out.InStock = append(out.InStock, stock < 0.93)
		out.AgeMinutes = append(out.AgeMinutes, int32(age*5*24*60))
	}
	return out
}

// shelfPrice rounds to an amount a shop would write on a label.
func shelfPrice(poisha float64) domain.Money {
	taka := poisha / domain.PoishaPerTaka
	step := 1.0
	switch {
	case taka >= 20_000:
		step = 100
	case taka >= 2_000:
		step = 50
	case taka >= 200:
		step = 5
	}
	return domain.Money(int64(math.Max(math.Round(taka/step)*step, 1)) * domain.PoishaPerTaka)
}
