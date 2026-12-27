package seed

import (
	"math"
	"strings"
	"testing"

	"github.com/shtmthw/ponnoKhoj/internal/domain"
)

func TestPlanDemoShops(t *testing.T) {
	t.Parallel()
	shops := planDemoShops(MaxDemoShops)
	names := map[string]bool{}
	perCity := map[int]int{}
	for _, s := range shops {
		if names[s.Name] {
			t.Errorf("two shops are called %q", s.Name)
		}
		names[s.Name] = true
		perCity[s.City]++
		if !strings.HasSuffix(s.Name, "(Demo)") || !strings.Contains(s.Kind.Description, "বাস্তব নয়") {
			t.Errorf("%q does not say it is a demo", s.Name)
		}
		if math.Abs(s.Lat-s.Place.Lat) > 0.0041 || math.Abs(s.Lng-s.Place.Lng) > 0.0041 {
			t.Errorf("%q is at %f,%f, far from %s", s.Name, s.Lat, s.Lng, s.Place.Name)
		}
	}
	if len(shops) != MaxDemoShops || perCity[0] != perCity[1] {
		t.Errorf("%d shops, per city %v", len(shops), perCity)
	}
	// A smaller plan is a prefix of a larger one: seeding more only adds.
	for i, s := range planDemoShops(200) {
		if s != shops[i] {
			t.Fatalf("shop %d depends on how many are made: %+v vs %+v", i, s, shops[i])
		}
	}
}

func TestDemoShopListings(t *testing.T) {
	t.Parallel()
	products := []pricedProduct{{ID: 1, Base: 13_500}, {ID: 2, Base: 6_200_000, Electronics: true}}
	sold := map[int64]int{}
	for _, s := range planDemoShops(200) {
		got := s.listings(7, products, 1)
		if again := s.listings(7, products[1:], 1); len(again.ProductIds) == 1 && again.Prices[0] != got.Prices[len(got.Prices)-1] {
			t.Errorf("%s: a product's price depends on the other products", s.Name)
		}
		for i, id := range got.ProductIds {
			sold[id]++
			base := float64(products[id-1].Base)
			if ratio := float64(got.Prices[i]) / base; ratio < 0.92 || ratio > 1.09 {
				t.Errorf("%s sells product %d at %.2f times its online price", s.Name, id, ratio)
			}
			if products[id-1].Electronics && !s.Kind.Electronics || !products[id-1].Electronics && !s.Kind.Groceries {
				t.Errorf("%s (%s) sells product %d", s.Name, s.Kind.Label, id)
			}
			if age := got.AgeMinutes[i]; age < 0 || age > 5*24*60 {
				t.Errorf("listing age %d minutes", age)
			}
		}
	}
	if sold[1] < 60 || sold[2] < 40 {
		t.Errorf("shops per product = %v, want both widely sold", sold)
	}
}

func TestShelfPrice(t *testing.T) {
	t.Parallel()
	for in, want := range map[float64]domain.Money{13_549: 13_500, 47_390: 47_500, 512_345: 510_000, 6_215_100: 6_220_000, 10: 100} {
		if got := shelfPrice(in); got != want {
			t.Errorf("shelfPrice(%v) = %d, want %d", in, got, want)
		}
	}
}
