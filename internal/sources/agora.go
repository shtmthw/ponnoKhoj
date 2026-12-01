package sources

import (
	"bytes"
	"fmt"
	"net/url"
	"strings"

	"golang.org/x/net/html"

	"github.com/shtmthw/ponnoKhoj/internal/domain"
)

// AgoraID is Agora Superstores, the one grocery shop whose robots.txt and
// terms allow ponnoKhoj (docs/sources.md).
const AgoraID = "agora"

// agoraPriceTolerance is how far the visible price may be from the
// add-to-cart button's data-price (which carries VAT rounding, such as
// 465.0025) before the page counts as contradicting itself.
const agoraPriceTolerance = domain.Money(100) // ৳1

// ParseAgoraProductPage reads one Agora Superstores product page. Agora
// publishes no schema.org data, so this reads its own markup (ADR 0018):
// the main product is the add-to-cart button whose data-prod-id is the
// page's prod_id (the "similar products" on the page have their own ids),
// and its column holds the product's full name and visible ৳ price. The
// price must name taka and agree with the button's data-price; a disabled
// button or an "out of stock" label means out of stock. A page that does not
// have that shape yields no offer, never a guess.
func ParseAgoraProductPage(page []byte, pageURL *url.URL) (ParseResult, error) {
	if pageURL == nil {
		return ParseResult{}, ErrBadURL
	}
	prodID := pageURL.Query().Get("prod_id")
	if !isDigits(prodID) {
		return ParseResult{}, fmt.Errorf("%w: %s has no numeric prod_id", ErrBadURL, pageURL)
	}
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return ParseResult{}, fmt.Errorf("sources: agora: %w", err)
	}
	button := findNode(doc, func(n *html.Node) bool {
		return n.Data == "button" && attr(n, "data-prod-id") == prodID && hasClass(n, "add-to-cart")
	})
	if button == nil || button.Parent == nil {
		return ParseResult{}, nil // no product on the page (removed, or a redesign)
	}
	column := button.Parent

	// The product's full name ("Teer soyabean oil 2ltr btl") is only in the
	// page's own product block; a similar-product card has none, so it is
	// never read as the product.
	title := ""
	if p := findNode(column, func(n *html.Node) bool { return n.Data == "p" && hasClass(n, "text-danger") }); p != nil {
		title = cleanTitle(textOf(p))
	}
	priceNode := findNode(column, func(n *html.Node) bool {
		return n != button && hasAttr(n, "data-price") && hasClass(n, "similar_product-price")
	})
	if title == "" || priceNode == nil {
		return ParseResult{Skipped: 1}, nil
	}
	price, ok := takaPrice(textOf(priceNode))
	if !ok {
		return ParseResult{Skipped: 1}, nil // no clear taka price: skipped, never guessed
	}
	if data, ok := takaPrice("৳" + attr(button, "data-price")); ok && (data-price > agoraPriceTolerance || price-data > agoraPriceTolerance) {
		return ParseResult{Skipped: 1}, nil // the page contradicts itself
	}
	outOfStock := hasAttr(button, "disabled") ||
		findNode(button, func(n *html.Node) bool { return attr(n, "data-i18n") == "out_of_stock" }) != nil
	return ParseResult{Offers: []RawOffer{{Title: title, URL: pageURL.String(), Price: price, InStock: !outOfStock}}}, nil
}

// takaPrice parses a visible price that names taka ("৳ 408").
func takaPrice(text string) (domain.Money, bool) {
	if !HasBDTMarker(text) {
		return 0, false
	}
	price, err := ParsePrice(text)
	return price, err == nil
}

// findNode returns the first element under n (n included), in document
// order, for which match is true.
func findNode(n *html.Node, match func(*html.Node) bool) *html.Node {
	if n.Type == html.ElementNode && match(n) {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if found := findNode(c, match); found != nil {
			return found
		}
	}
	return nil
}

func hasClass(n *html.Node, class string) bool {
	for _, c := range strings.Fields(attr(n, "class")) {
		if c == class {
			return true
		}
	}
	return false
}

// textOf is the text content of n, scripts and styles excluded.
func textOf(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		switch {
		case n.Type == html.TextNode:
			b.WriteString(n.Data)
			b.WriteByte(' ')
		case n.Type == html.ElementNode && (n.Data == "script" || n.Data == "style"):
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.Join(strings.Fields(b.String()), " ")
}

func isDigits(s string) bool {
	if s == "" || len(s) > 20 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
