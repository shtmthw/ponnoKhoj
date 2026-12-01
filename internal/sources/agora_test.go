package sources

import (
	"errors"
	"net/url"
	"strings"
	"testing"
)

func TestParseAgoraProductPage(t *testing.T) {
	t.Parallel()
	fixture := readFixture(t, "agora_product_teer_soyabean.html")
	page, _ := url.Parse("https://agorasuperstores.com/product-details/teer-soyabean?prod_id=10000149")
	res, err := ParseAgoraProductPage(fixture, page)
	if err != nil {
		t.Fatal(err)
	}
	want := RawOffer{Title: "Teer soyabean oil 2ltr btl", URL: page.String(), Price: 40800, InStock: true}
	if len(res.Offers) != 1 || res.Offers[0] != want || res.Skipped != 0 {
		t.Fatalf("offers = %+v (skipped %d), want exactly %+v", res.Offers, res.Skipped, want)
	}
	// A product that is on the page only as a similar-product card is not
	// read from its card: it has no product block here.
	other := mustURL("https://agorasuperstores.com/product-details/green-field?prod_id=11018")
	if res, err := ParseAgoraProductPage(fixture, other); err != nil || len(res.Offers) != 0 || res.Skipped != 1 {
		t.Errorf("similar product read as the page's product: %+v, %v", res, err)
	}
	if res, err := ParseAgoraProductPage(fixture, mustURL("https://agorasuperstores.com/product-details/x?prod_id=999")); err != nil || len(res.Offers) != 0 || res.Skipped != 0 {
		t.Errorf("absent product: %+v, %v", res, err)
	}
	if _, err := ParseAgoraProductPage(fixture, mustURL("https://agorasuperstores.com/product-details/teer-soyabean")); !errors.Is(err, ErrBadURL) {
		t.Errorf("page without prod_id: %v", err)
	}
}

func TestParseAgoraRules(t *testing.T) {
	t.Parallel()
	page := mustURL("https://agorasuperstores.com/product-details/x?prod_id=7")
	block := func(price, dataPrice, button string) []byte {
		return []byte(`<html><body><div class="col-md-4">
		  <h4 class="fw-bold">Teer Sugar</h4>
		  <p class="text-danger fw-bold mb-1">Teer sugar 1kg pkt</p>
		  <p><span class="similar_product-price" data-i18n-price data-price="` + dataPrice + `">` + price + `</span></p>
		  ` + button + `
		</div></body></html>`)
	}
	inStock := `<button class="similar_product-add-btn add-to-cart" data-prod-id="7" data-name="Teer Sugar" data-price="110"><span data-i18n="add_to_cart">Add To Cart</span></button>`
	disabled := `<button class="similar_product-add-btn add-to-cart" data-prod-id="7" data-price="110" disabled><span data-i18n="out_of_stock">Out Of Stock</span></button>`
	for name, tc := range map[string]struct {
		page    []byte
		offer   bool
		inStock bool
	}{
		"in stock":              {block("৳ 110", "110", inStock), true, true},
		"out of stock":          {block("৳ 110", "110", disabled), true, false},
		"vat rounding":          {block("৳ 110", "110.0025", inStock), true, true},
		"no taka marker":        {block("110", "110", inStock), false, false},
		"price disagrees":       {block("৳ 99", "110", inStock), false, false},
		"price range":           {block("৳ 100 - ৳ 120", "110", inStock), false, false},
		"foreign currency":      {block("$ 110", "110", inStock), false, false},
		"button for other item": {block("৳ 110", "110", strings.Replace(inStock, `"7"`, `"8"`, 1)), false, false},
	} {
		res, err := ParseAgoraProductPage(tc.page, page)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := len(res.Offers) == 1; got != tc.offer {
			t.Errorf("%s: offers = %+v (skipped %d)", name, res.Offers, res.Skipped)
			continue
		}
		if tc.offer && (res.Offers[0].InStock != tc.inStock || res.Offers[0].Price != 11000 || res.Offers[0].Title != "Teer sugar 1kg pkt") {
			t.Errorf("%s: offer = %+v", name, res.Offers[0])
		}
	}
	if res, err := ParseAgoraProductPage([]byte("\x00\x01 not html"), page); err != nil || len(res.Offers) != 0 {
		t.Errorf("garbage page: %+v, %v", res, err)
	}
}

func TestDescriptorProductPage(t *testing.T) {
	t.Parallel()
	agora := Descriptor{BaseURL: "https://agorasuperstores.com", PageQuery: "prod_id"}
	plain := Descriptor{BaseURL: "https://www.startech.com.bd"}
	for raw, want := range map[string]bool{
		"https://agorasuperstores.com/product-details/teer-sugar?prod_id=10001399": true,
		"https://agorasuperstores.com/product-details/teer-sugar":                  false,
		"https://agorasuperstores.com/product-details/x?prod_id=abc":               false,
		"https://agorasuperstores.com/product-details/x?prod_id=1&utm=y":           false,
		"https://agorasuperstores.com/product-details/x?prod_id=1#reviews":         false,
		"https://evil.example/product-details/x?prod_id=1":                         false,
	} {
		if got := agora.ProductPage(raw); got != want {
			t.Errorf("agora.ProductPage(%q) = %v, want %v", raw, got, want)
		}
	}
	if !plain.ProductPage("https://www.startech.com.bd/tp-link-archer-c6") || plain.ProductPage("https://www.startech.com.bd/x?product_id=1") {
		t.Error("a shop without PageQuery takes plain product pages only")
	}
}

func mustURL(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}
	return u
}
