package search

import (
	"slices"
	"sort"
	"strings"

	"github.com/shtmthw/ponnoKhoj/internal/domain"
)

// Candidate is a product matched by text similarity, before ranking.
type Candidate struct {
	ProductID  int64
	Similarity float64 // trigram word similarity in [0, 1], from the database
	Quantity   *domain.Quantity
	// What the product is called. Optional: without them only Similarity
	// and Quantity count. NameEn/NameBn tell what kind of product it is;
	// Key (its search key) and AliasKeys tell which query words it has.
	NameEn, NameBn string
	Key            string
	AliasKeys      []string
	// Via is the search that found the product; the zero value is the
	// query's own (Canon).
	Via Alternate
	// Related is set by Rank: the product shares words with the query but
	// is another kind of product than the one asked for ("laptop" finding
	// laptop RAM). It is a suggestion, never the answer.
	Related bool
}

// Ranking weights. A quantity match is a strong signal ("5 kg" asked, 5 kg
// product) but must not outrank a clearly better text match.
const (
	quantityMatchBoost    = 0.25
	quantityMismatchMalus = 0.15
	// kindMatchBoost prefers the product that is the kind asked for over one
	// that merely mentions it in an alias ("headphone": headphones before a
	// headset).
	kindMatchBoost = 0.05
	// relatedFactor sinks products of another kind below every real match.
	relatedFactor = 0.5
)

// Which text matches are kept. Trigram similarity alone admits noise: at
// the database's threshold "charger" matches "chaul" (rice) and "ram"
// matches "router". A match must be decent on its own and not far behind the
// best one.
const (
	MinTextScore = 0.55
	maxBehind    = 0.3
)

// textScore is how well the product's words answer the query, in [0, 1],
// less the discount of the search that found it. It is the share of query
// words the product has (see coverage) or, when the query has a word that
// is not a vocabulary token (a brand, a model code, a typo), the database's
// trigram similarity if that is higher: trigram similarity runs over one
// contiguous stretch of the key and so undervalues words in another order,
// but it is the better judge of a misspelt model name. Vocabulary tokens
// must match whole: by trigrams "phone" is 80% of "headphones".
func textScore(q Query, c Candidate) float64 {
	s := c.Similarity
	if c.Key != "" {
		key := c.Via.Key
		if key == "" {
			key = q.Canon
		}
		words := strings.Fields(key)
		cov, free := coverage(words, q.Quantity, productWords(c))
		switch {
		case sizeOnly(words, q.Quantity):
			// "1 l": only the size to go by, and "1000ml" is not "10000mah".
			if c.Quantity != nil && c.Quantity.Unit != q.Quantity.Unit {
				s = 0
			}
		case free:
			s = max(s, cov)
		default:
			s = cov
		}
	}
	return s * (1 - c.Via.Discount)
}

func sizeOnly(words []string, qty *domain.Quantity) bool {
	return qty != nil && len(words) > 0 && !slices.ContainsFunc(words, func(w string) bool { return w != qty.Token() })
}

// Score combines text relevance with quantity and product-kind agreement.
func Score(q Query, c Candidate) float64 {
	return score(q, textScore(q, c), c.Quantity, kindAgreement(q, c))
}

func score(q Query, text float64, qty *domain.Quantity, kind agreement) float64 {
	s := text
	if q.Quantity != nil && qty != nil {
		if *q.Quantity == *qty {
			s += quantityMatchBoost
		} else {
			s -= quantityMismatchMalus
		}
	}
	switch kind {
	case kindSame:
		s += kindMatchBoost
	case kindOther:
		s *= relatedFactor
	}
	return s
}

// Rank turns raw catalog matches into the candidates to offer, best first:
//   - a product found by several searches is kept once, at its best score;
//   - weak text matches, and matches far behind the best one, are dropped;
//   - products of another kind than the one the query names are dropped
//     when anything of the right kind matched, and otherwise kept with
//     Related set, as suggestions;
//   - the rest are ordered by Score. Ties keep their incoming order: the
//     database already orders them deterministically (whole-key
//     similarity, then product ID), which puts the product whose model is in
//     the query ahead of others that only share its brand.
//
// It reuses the backing array of cands.
func Rank(q Query, cands []Candidate) []Candidate {
	type ranked struct {
		c     Candidate
		text  float64
		score float64
	}
	// One entry per product: its best-scoring match.
	at := map[int64]int{}
	var all []ranked
	top := 0.0
	for _, c := range cands {
		kind := kindAgreement(q, c)
		c.Related = kind == kindOther
		if !foundFairly(c) {
			continue
		}
		text := textScore(q, c)
		r := ranked{c: c, text: text, score: score(q, text, c.Quantity, kind)}
		top = max(top, text)
		if i, ok := at[c.ProductID]; ok {
			if r.score > all[i].score {
				all[i] = r
			}
			continue
		}
		at[c.ProductID] = len(all)
		all = append(all, r)
	}
	floor := max(MinTextScore, top-maxBehind)
	all = slices.DeleteFunc(all, func(r ranked) bool { return r.text < floor })
	if slices.ContainsFunc(all, func(r ranked) bool { return !r.c.Related }) {
		all = slices.DeleteFunc(all, func(r ranked) bool { return r.c.Related })
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].score > all[j].score })
	out := cands[:0]
	for _, r := range all {
		out = append(out, r.c)
	}
	return out
}

// foundFairly reports whether an alternate search's match counts. A swap
// ("earphone" searched as "earbuds") finds only that kind. The unfolded
// spelling is a fallback for words that are also names ("ada" is ginger,
// and the start of "Adata"): what it finds of another kind than the query
// names is noise, not a suggestion ("mic" finding a microSD card).
func foundFairly(c Candidate) bool {
	switch {
	case c.Via.Kind != "":
		return slices.Contains(productKinds(c), c.Via.Kind)
	case c.Via.Discount > 0:
		return !c.Related
	}
	return true
}

// productWords is every search-key word of a product (its key and its
// aliases), with the vocabulary tokens they spell.
func productWords(c Candidate) map[string]bool {
	set := map[string]bool{}
	for _, k := range append([]string{c.Key}, c.AliasKeys...) {
		ws := strings.Fields(k)
		for _, w := range append(ws, conceptTokens(ws)...) {
			set[w] = true
		}
	}
	return set
}

// coverage is the share of query words the product has: exactly (1), or,
// for a word that is not a vocabulary token, as a word that starts with it
// ("logi" -> "logitech": 0.9) or with a close spelling (see spellingScore).
// The quantity token is left out: Score weighs size on its own. free
// reports whether any query word is not a vocabulary token.
func coverage(query []string, qty *domain.Quantity, product map[string]bool) (cov float64, free bool) {
	var sum float64
	n := 0
	for _, w := range query {
		if qty != nil && w == qty.Token() {
			continue
		}
		n++
		_, token := vocab.byToken[w]
		free = free || !token
		if product[w] {
			sum++
			continue
		}
		if token {
			continue
		}
		bestW := 0.0
		for pw := range product {
			if len(w) >= 3 && strings.HasPrefix(pw, w) {
				bestW = max(bestW, 0.9)
				continue
			}
			bestW = max(bestW, spellingScore(w, pw))
		}
		sum += bestW
	}
	if n == 0 {
		return 0, true // only a size: nothing for coverage to judge
	}
	return sum / float64(n), free
}

// spellingScore is how likely word a is a misspelling of b, in [0, 0.8]:
// one edit (a letter wrong, missing, extra or two swapped) apart for words
// of 4+ letters ("rise" -> "rice", "minikat" -> "miniket") scores 0.8, two
// edits for 8+ letters 0.7, as long as the first letters agree (people
// rarely mistype the first letter, and "house" is not a misspelt "mouse");
// failing that, trigram similarity if at least 0.5. Words with digits are
// model codes and sizes, where one character is another product ("c6" vs
// "c64", "32gb" vs "64gb"): they must match whole.
func spellingScore(a, b string) float64 {
	if len(a) < 4 || len(b) < 4 || hasDigit(a) || hasDigit(b) {
		return 0
	}
	maxEdits := 1
	if len(a) >= 8 {
		maxEdits = 2
	}
	if a[0] == b[0] {
		switch editDistance(a, b, maxEdits) {
		case 1:
			return 0.8
		case 2:
			return 0.7
		}
	}
	if s := trigramSimilarity(a, b); s >= 0.5 {
		return min(s, 0.8)
	}
	return 0
}

func hasDigit(w string) bool { return strings.ContainsAny(w, "0123456789") }

// editDistance is the optimal-string-alignment distance between a and b
// (insertions, deletions, substitutions and adjacent swaps), or limit+1 when
// it exceeds limit.
func editDistance(a, b string, limit int) int {
	if d := len(a) - len(b); d > limit || -d > limit {
		return limit + 1
	}
	prev2 := make([]int, len(b)+1)
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		rowMin := cur[0]
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				cur[j] = min(cur[j], prev2[j-2]+1)
			}
			rowMin = min(rowMin, cur[j])
		}
		if rowMin > limit {
			return limit + 1
		}
		prev2, prev, cur = prev, cur, prev2
	}
	return min(prev[len(b)], limit+1)
}

// trigramSimilarity is pg_trgm's similarity() for two single words: shared
// trigrams over all trigrams, with the word padded by two spaces in front
// and one behind.
func trigramSimilarity(a, b string) float64 {
	ta, tb := trigrams(a), trigrams(b)
	shared := 0
	for t := range ta {
		if tb[t] {
			shared++
		}
	}
	return float64(shared) / float64(len(ta)+len(tb)-shared)
}

func trigrams(w string) map[string]bool {
	p := "  " + w + " "
	set := make(map[string]bool, len(p))
	for i := 0; i+3 <= len(p); i++ {
		set[p[i:i+3]] = true
	}
	return set
}

type agreement int

const (
	kindUnknown agreement = iota // the query names no kind, or the product's kind is unknown
	kindSame                     // the product is a kind the query names
	kindNear                     // the product is a kind related to one the query names
	kindOther                    // the product is another kind of thing
)

func kindAgreement(q Query, c Candidate) agreement {
	if len(q.Kinds) == 0 {
		return kindUnknown
	}
	kinds := productKinds(c)
	if len(kinds) == 0 {
		return kindUnknown
	}
	near := false
	for _, qk := range q.Kinds {
		for _, pk := range kinds {
			if qk == pk {
				return kindSame
			}
			near = near || related(qk, pk)
		}
	}
	if near {
		return kindNear
	}
	return kindOther
}

func productKinds(c Candidate) []string { return ProductKinds(c.NameEn, c.NameBn, c.AliasKeys) }

// ProductKinds tells what kind of product something is, as vocabulary
// tokens, from its names: the last kind word of the English name ("8GB DDR4
// Laptop RAM" is RAM), ignoring what follows "with" or "for" ("Headset with
// Microphone" is a headset). A combo is every kind it names ("Keyboard Mouse
// Combo"). A name without a kind word ("Soundcore P30i") falls back to the
// Bangla name, then to every kind its alias keys name ("earbuds"). Nil means
// the kind is unknown.
func ProductKinds(nameEn, nameBn string, aliasKeys []string) []string {
	for _, name := range []string{nameEn, nameBn} {
		if kinds := nameKinds(name); len(kinds) > 0 {
			return kinds
		}
	}
	var kinds []string
	for _, a := range aliasKeys {
		_, found := fold(strings.Fields(a))
		for _, k := range found {
			if k.kind && !slices.Contains(kinds, k.token) {
				kinds = append(kinds, k.token)
			}
		}
	}
	return kinds
}

func nameKinds(name string) []string {
	text, _ := canonicalizeQuantities(Normalize(name))
	words := strings.Fields(Key(text))
	for i, w := range words {
		if w == "with" || w == "for" || w == "w" {
			words = words[:i]
			break
		}
	}
	_, found := fold(words)
	var kinds []string
	combo := false
	for _, c := range found {
		combo = combo || c.token == "combo"
		if c.kind && !slices.Contains(kinds, c.token) {
			kinds = append(kinds, c.token)
		}
	}
	if len(kinds) > 1 && !combo {
		kinds = kinds[len(kinds)-1:]
	}
	return kinds
}
