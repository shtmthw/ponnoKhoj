package search

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/shtmthw/ponnoKhoj/internal/domain"
)

func TestNormalize(t *testing.T) {
	t.Parallel()
	tests := []struct{ in, want string }{
		{"", ""},
		{"   ", ""},
		{"  Miniket   RICE  ", "miniket rice"},
		{"মিনিকেট চাল", "মিনিকেট চাল"},
		{"চাল ৫ কেজি", "চাল 5 কেজি"},
		{"৳ ১,২৫০", "1 250"},
		{"1.5 kg", "1.5 kg"},
		{"১.৫ কেজি", "1.5 কেজি"},
		{"rice.", "rice"},
		{".5kg", "5kg"},
		{"Walton WFC-3F5-GDEL-XX", "walton wfc 3f5 gdel xx"},
		{"ｆｕｌｌｗｉｄｔｈ ＫＧ", "fullwidth kg"},      // NFKC folds width
		{"rice\u200cbran\u200d", "rice bran"}, // joiners separate
		{"tea/coffee & sugar", "tea coffee sugar"},
		{"পেঁয়াজ", "পেঁয়াজ"},
		{"line\nbreak\ttab", "line break tab"},
		{"bad\xffutf8", "bad utf8"},
	}
	for _, tc := range tests {
		if got := Normalize(tc.in); got != tc.want {
			t.Errorf("Normalize(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNormalizeTruncates(t *testing.T) {
	t.Parallel()
	got := Normalize(strings.Repeat("চাল ", 500))
	if n := utf8.RuneCountInString(got); n > MaxQueryRunes {
		t.Errorf("normalized length = %d runes, want <= %d", n, MaxQueryRunes)
	}
	if strings.HasSuffix(got, " ") {
		t.Error("truncated output ends in a space")
	}
}

func TestKey(t *testing.T) {
	t.Parallel()
	tests := []struct{ in, want string }{
		{"চাল", "chal"},
		{"মিনিকেট চাল", "miniket chal"},
		{"তেল", "tel"},
		{"ডাল", "dal"},
		{"আলু", "alu"},
		{"চিনি", "chini"},
		{"পেঁয়াজ", "peyaj"},
		{"ডিম", "dim"},
		{"সয়াবিন তেল 1000ml", "syabin tel 1000ml"},
		{"miniket rice 5000g", "miniket rice 5000g"},
		{"rice чай tea", "rice tea"},
		{"1.5", "1.5"},
		{"", ""},
	}
	for _, tc := range tests {
		if got := Key(Normalize(tc.in)); got != tc.want {
			t.Errorf("Key(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestParseQueryUnits(t *testing.T) {
	t.Parallel()
	kg1 := domain.Quantity{Value: 1000, Unit: domain.UnitGram}
	l1 := domain.Quantity{Value: 1000, Unit: domain.UnitMillilitre}
	tests := []struct {
		in       string
		wantKey  string
		wantQty  *domain.Quantity
		wantText string
	}{
		// The brief's equivalence: 1kg = 1000g = ১ কেজি.
		{"rice 1kg", "rice 1000g", &kg1, "rice 1000g"},
		{"rice 1000g", "rice 1000g", &kg1, "rice 1000g"},
		{"rice ১ কেজি", "rice 1000g", &kg1, "rice 1000g"},
		{"Rice 1 KG", "rice 1000g", &kg1, "rice 1000g"},
		{"rice 1000 gm", "rice 1000g", &kg1, "rice 1000g"},
		{"চাল ১কেজি", "chal 1000g", &kg1, "চাল 1000g"},
		// ltr / L / লিটার.
		{"oil 1 ltr", "oil 1000ml", &l1, "oil 1000ml"},
		{"oil 1L", "oil 1000ml", &l1, "oil 1000ml"},
		{"তেল ১ লিটার", "tel 1000ml", &l1, "তেল 1000ml"},
		{"oil 1000 ml", "oil 1000ml", &l1, "oil 1000ml"},
		{"1.5 kg flour", "1500g flour", &domain.Quantity{Value: 1500, Unit: domain.UnitGram}, "1500g flour"},
		{"eggs 1 dozen", "eggs 12pc", &domain.Quantity{Value: 12, Unit: domain.UnitPiece}, "eggs 12pc"},
		{"ডিম ১ হালি", "dim 4pc", &domain.Quantity{Value: 4, Unit: domain.UnitPiece}, "ডিম 4pc"},
		// Numbers that are not quantities stay as they are.
		{"iphone 15", "iphone 15", nil, "iphone 15"},
		{"galaxy a15 5g", "galaxy a15 5g", &domain.Quantity{Value: 5, Unit: domain.UnitGram}, "galaxy a15 5g"},
		{"7 up", "7 up", nil, "7 up"},
		{"1.5 g saffron", "1.5 g saffron", nil, "1.5 g saffron"},
		{"", "", nil, ""},
	}
	for _, tc := range tests {
		q := ParseQuery(tc.in)
		if q.Key != tc.wantKey || q.Text != tc.wantText {
			t.Errorf("ParseQuery(%q): key %q text %q, want key %q text %q", tc.in, q.Key, q.Text, tc.wantKey, tc.wantText)
		}
		switch {
		case (q.Quantity == nil) != (tc.wantQty == nil):
			t.Errorf("ParseQuery(%q): quantity %v, want %v", tc.in, q.Quantity, tc.wantQty)
		case q.Quantity != nil && *q.Quantity != *tc.wantQty:
			t.Errorf("ParseQuery(%q): quantity %+v, want %+v", tc.in, *q.Quantity, *tc.wantQty)
		}
		if q.Empty() != (tc.wantKey == "") {
			t.Errorf("ParseQuery(%q).Empty() wrong", tc.in)
		}
	}
}

func TestParseQueryFirstQuantityWins(t *testing.T) {
	t.Parallel()
	q := ParseQuery("2 kg rice 500 ml oil")
	if q.Quantity == nil || *q.Quantity != (domain.Quantity{Value: 2000, Unit: domain.UnitGram}) {
		t.Fatalf("quantity = %v", q.Quantity)
	}
	if q.Key != "2000g rice 500ml oil" {
		t.Errorf("key = %q", q.Key)
	}
}

func TestProductKey(t *testing.T) {
	t.Parallel()
	qty := &domain.Quantity{Value: 5000, Unit: domain.UnitGram}
	got := ProductKey("Miniket Rice 5 kg", "মিনিকেট চাল ৫ কেজি", "Chashi", "", qty)
	want := "miniket rice 5000g chal chashi"
	if got != want {
		t.Errorf("ProductKey = %q, want %q", got, want)
	}
	if got := ProductKey("Egg", "ডিম", "", "", nil); got != "egg dim" {
		t.Errorf("ProductKey without quantity = %q", got)
	}
	if got := ProductKey("Soap", "", "Lux", "", &domain.Quantity{Value: 100, Unit: domain.UnitGram}); got != "soap lux 100g" {
		t.Errorf("ProductKey appends token = %q", got)
	}
	// An alias key also carries the vocabulary tokens its words spell.
	if got := AliasKey("চাউল ৫ কেজি"); got != "chaul 5000g rice" {
		t.Errorf("AliasKey = %q", got)
	}
	if got := AliasKey("pen drive"); got != "pen drive pendrive" {
		t.Errorf("AliasKey(pen drive) = %q", got)
	}
	// So does a product key: every spelling of a product's type finds it.
	if got := ProductKey("Cruzer Glide 128GB USB 3.0 Flash Drive", "", "SanDisk", "", nil); got != "cruzer glide 128gb usb 3.0 flash drive pendrive sandisk" {
		t.Errorf("ProductKey adds tokens = %q", got)
	}
}

func TestRankQuantity(t *testing.T) {
	t.Parallel()
	kg5 := &domain.Quantity{Value: 5000, Unit: domain.UnitGram}
	kg1 := &domain.Quantity{Value: 1000, Unit: domain.UnitGram}
	q := ParseQuery("miniket rice 5kg")
	cands := []Candidate{
		{ProductID: 1, Similarity: 0.80, Quantity: kg1}, // good text, wrong size
		{ProductID: 2, Similarity: 0.70, Quantity: kg5}, // right size
		{ProductID: 3, Similarity: 0.70, Quantity: nil},
		// A tie keeps the order the database gave (its own tie-breakers),
		// not product ID order.
		{ProductID: 7, Similarity: 0.60, Quantity: kg5},
		{ProductID: 6, Similarity: 0.60, Quantity: kg5},
		// Weak matches are noise: below MinTextScore, or far behind the best.
		{ProductID: 4, Similarity: 0.45, Quantity: kg5},
	}
	if got, want := ids(Rank(q, cands)), []int64{2, 7, 6, 3, 1}; !slices.Equal(got, want) {
		t.Errorf("rank order = %v, want %v", got, want)
	}
	// Without a query quantity only text matters; a tie keeps the incoming
	// order.
	plain := Rank(ParseQuery("rice"), []Candidate{{ProductID: 9, Similarity: 0.6, Quantity: kg1}, {ProductID: 8, Similarity: 0.6}})
	if got := ids(plain); !slices.Equal(got, []int64{9, 8}) {
		t.Errorf("tie should keep the incoming order, got %v", got)
	}
	far := Rank(ParseQuery("rice"), []Candidate{{ProductID: 1, Similarity: 1}, {ProductID: 2, Similarity: 0.65}})
	if got := ids(far); !slices.Equal(got, []int64{1}) {
		t.Errorf("a match far behind the best should be dropped, got %v", got)
	}
}

// product builds a candidate the way pricefinder does, from catalog fields.
func product(id int64, sim float64, nameEn, nameBn string, aliases ...string) Candidate {
	keys := make([]string, 0, len(aliases))
	for _, a := range aliases {
		keys = append(keys, AliasKey(a))
	}
	return Candidate{ProductID: id, Similarity: sim, NameEn: nameEn, NameBn: nameBn, Key: ProductKey(nameEn, nameBn, "", "", nil), AliasKeys: keys}
}

func ids(cs []Candidate) []int64 {
	out := make([]int64, 0, len(cs))
	for _, c := range cs {
		out = append(out, c.ProductID)
	}
	return out
}

// A product that only mentions the kind asked for is not that kind.
func TestRankKinds(t *testing.T) {
	t.Parallel()
	ram := product(1, 1, "8GB DDR4 3200MHz Laptop RAM", "", "ram", "laptop memory")
	laptop := product(2, 0.9, "IdeaPad Slim 3 Core i5 Laptop", "")

	// Nothing of the kind: the RAM is offered as related, never as a match.
	got := Rank(ParseQuery("laptop"), []Candidate{ram})
	if len(got) != 1 || !got[0].Related {
		t.Fatalf("laptop with only laptop RAM = %+v, want one related suggestion", got)
	}
	// A real laptop wins and the RAM is dropped.
	got = Rank(ParseQuery("laptop"), []Candidate{ram, laptop})
	if !slices.Equal(ids(got), []int64{2}) || got[0].Related {
		t.Errorf("laptop = %+v, want the laptop alone", got)
	}
	// Asking for laptop RAM finds the RAM.
	if got := Rank(ParseQuery("laptop ram"), []Candidate{laptop, ram}); len(got) == 0 || got[0].ProductID != 1 || got[0].Related {
		t.Errorf("laptop ram = %+v", got)
	}
	// A combo is each of its kinds; a headset "with microphone" is a headset.
	combo := product(3, 1, "MK215 Wireless Keyboard Mouse Combo", "")
	headset := product(4, 1, "H390 USB Headset with Microphone", "", "headphone")
	headphones := product(5, 1, "W820NB Wireless Over-Ear Headphones", "")
	if got := Rank(ParseQuery("mouse"), []Candidate{combo}); len(got) != 1 || got[0].Related {
		t.Errorf("mouse should match a keyboard-mouse combo: %+v", got)
	}
	if got := Rank(ParseQuery("headphones"), []Candidate{headset, headphones}); !slices.Equal(ids(got), []int64{5, 4}) {
		t.Errorf("headphones = %v, want the headphones before the related headset", ids(got))
	}
	// Groceries: rice is not a rice cooker.
	cooker := product(6, 1, "Rice Cooker 1.8 L", "")
	rice := product(7, 1, "Miniket Rice 5 kg", "মিনিকেট চাল ৫ কেজি")
	if got := Rank(ParseQuery("চাল"), []Candidate{cooker, rice}); !slices.Equal(ids(got), []int64{7}) {
		t.Errorf("চাল = %v, want the rice only", ids(got))
	}
}

func TestRankVocabularyTokensMatchWhole(t *testing.T) {
	t.Parallel()
	// By trigrams "phone" is most of "headphones"; as a word it is not there.
	headphones := product(1, 0.8, "W820NB Wireless Over-Ear Headphones", "")
	if got := Rank(ParseQuery("phone"), []Candidate{headphones}); len(got) != 0 {
		t.Errorf("phone matched %+v", got)
	}
	// "charger" shares trigrams with "chaul" (rice): no match.
	rice := product(2, 0.5, "Miniket Rice 1 kg", "", "chaul")
	if got := Rank(ParseQuery("charger"), []Candidate{rice}); len(got) != 0 {
		t.Errorf("charger matched %+v", got)
	}
	// Words that are not tokens keep their fuzziness: a typo, a prefix, and
	// words in another order.
	kb := product(3, 0.75, "K120 USB Keyboard", "")
	kb.Key = ProductKey("K120 USB Keyboard", "", "Logitech", "K120", nil)
	for _, q := range []string{"keybord", "logi k120", "k120 keyboard logitech"} {
		if got := Rank(ParseQuery(q), []Candidate{kb}); len(got) != 1 {
			t.Errorf("%q did not match the keyboard", q)
		}
	}
}

func TestSpellingScore(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		a, b string
		want float64
	}{
		{"rise", "rice", 0.8},           // a letter wrong
		{"minikat", "miniket", 0.8},     //
		{"laptp", "laptop", 0.8},        // a letter missing
		{"keybord", "keyboard", 0.8},    //
		{"mosue", "mouse", 0.8},         // two letters swapped
		{"headphnes", "headphone", 0.7}, // two edits in a long word
		{"house", "mouse", 0},           // the first letter differs
		{"ram", "rom", 0},               // too short to guess
		{"c64", "c6", 0},                // model codes match whole
		{"32gb", "64gb", 0},
		{"router", "speaker", 0},
	} {
		if got := spellingScore(tc.a, tc.b); got != tc.want {
			t.Errorf("spellingScore(%q, %q) = %.2f, want %.2f", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestRankAlternates(t *testing.T) {
	t.Parallel()
	q := ParseQuery("earphone")
	var swap Alternate
	for _, a := range q.Alternates {
		if a.Kind == "earbuds" {
			swap = a
		}
	}
	if swap.Key != "earbuds" {
		t.Fatalf("earphone alternates = %+v, want an earbuds swap", q.Alternates)
	}
	buds := product(1, 1, "Redmi Buds 6 Active", "")
	buds.Via = swap
	// A swap finds only its own kind, even if the words match.
	adapter := product(2, 1, "Nano USB Wi-Fi Adapter", "", "earbuds")
	adapter.Via = swap
	got := Rank(q, []Candidate{buds, adapter})
	if !slices.Equal(ids(got), []int64{1}) || got[0].Related {
		t.Errorf("earphone via earbuds = %+v", got)
	}
	if s := Score(q, got[0]); s >= 1 {
		t.Errorf("a swap's match should rank below a direct one, score %.2f", s)
	}
	// The same product found twice is kept once, at its better score.
	direct := product(1, 1, "Redmi Buds 6 Active", "", "earphone")
	if got := Rank(q, []Candidate{buds, direct}); len(got) != 1 || got[0].Via.Key != "" {
		t.Errorf("duplicate = %+v", got)
	}
	// The unfolded spelling ("ada": ginger, and the start of "Adata")
	// finds names, but nothing of another kind as a suggestion.
	ada := ParseQuery("ada")
	if ada.Canon != "ginger" || len(ada.Alternates) != 1 || ada.Alternates[0].Key != "ada" {
		t.Fatalf("ada = %+v", ada)
	}
	pendrive := product(3, 0.75, "UV150 32GB USB Mobile Disk", "", "pen drive")
	pendrive.Key = ProductKey("UV150 32GB USB Mobile Disk", "", "Adata", "", nil)
	pendrive.Via = ada.Alternates[0]
	if got := Rank(ada, []Candidate{pendrive}); len(got) != 0 {
		t.Errorf("ada suggested %+v", got)
	}
}

func TestFold(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in, canon string
		kinds     []string
	}{
		{"pen drive", "pendrive", []string{"pendrive"}},
		{"Flash Drive 64GB", "pendrive 64gb", []string{"pendrive"}},
		{"পেনড্রাইভ", "pendrive", []string{"pendrive"}},
		{"chal", "rice", []string{"rice"}},
		{"চাউল ৫ কেজি", "rice 5000g", []string{"rice"}},
		{"sorisha tel", "mustard oil", []string{"oil"}},
		{"তেল ১ লিটার", "oil 1000ml", []string{"oil"}},
		{"eggs", "egg", []string{"egg"}},
		{"ডিম", "egg", []string{"egg"}},
		{"Headphones", "headphone", []string{"headphone"}},
		{"potatoes", "potato", []string{"potato"}},
		{"batteries", "battery", []string{"battery"}},
		{"USB Wi-Fi Adapter", "wifiadapter", []string{"wifiadapter"}},
		{"wi-fi", "wifi", nil},
		{"TP-Link router", "tplink router", []string{"router"}},
		{"ল্যাপটপ", "laptop", []string{"laptop"}},
		{"laptop ram", "laptop ram", []string{"laptop", "ram"}},
		// The longest spelling wins: a phone cover is not a phone.
		{"mobile cover", "cover", []string{"cover"}},
		{"thermal paste", "thermalpaste", []string{"thermalpaste"}},
		{"miniket rice 5kg", "miniket rice 5000g", []string{"rice"}},
		// Spec units join their number, in either script.
		{"pendrive 32 gb", "pendrive 32gb", []string{"pendrive"}},
		{"পেনড্রাইভ ৩২ জিবি", "pendrive 32gb", []string{"pendrive"}},
		{"15.6 inch laptop", "15.6inch laptop", []string{"laptop"}},
		{"powerbank 10000 mah", "powerbank 10000mah", []string{"powerbank"}},
		{"usb 3.0", "usb 3.0", nil},
		{"logitech mk215", "logitech mk215", nil},
		{"", "", nil},
	}
	for _, tc := range tests {
		q := ParseQuery(tc.in)
		if q.Canon != tc.canon || !slices.Equal(q.Kinds, tc.kinds) {
			t.Errorf("ParseQuery(%q): canon %q kinds %v, want %q %v", tc.in, q.Canon, q.Kinds, tc.canon, tc.kinds)
		}
	}
}

func TestProductKinds(t *testing.T) {
	t.Parallel()
	tests := []struct {
		nameEn  string
		aliases []string
		want    []string
	}{
		{"8GB DDR4 3200MHz Laptop RAM", nil, []string{"ram"}},
		{"4200N Wireless Keyboard Mouse Combo", nil, []string{"keyboard", "mouse"}},
		{"H390 USB Headset with Microphone", nil, []string{"headset"}},
		{"Tapo C200 2MP Pan/Tilt Wi-Fi Camera", nil, []string{"cctv"}},
		{"TL-WN725N 150Mbps Nano USB Wi-Fi Adapter", nil, []string{"wifiadapter"}},
		{"Cruzer Glide 128GB USB 3.0 Flash Drive", nil, []string{"pendrive"}},
		{"Red Lentil (Masoor Dal) 1 kg", nil, []string{"lentil"}},
		{"Chili Powder 200 g", nil, []string{"chili"}},
		{"Mustard Oil 1 L", nil, []string{"oil"}},
		{"Powder Milk 500 g", nil, []string{"milk"}},
		// No kind in the name: the aliases say.
		{"Soundcore P30i", []string{"earbuds", "tws"}, []string{"earbuds"}},
		{"Go 4", []string{"bluetooth speaker", "jbl speaker"}, []string{"speaker"}},
		{"Unknown Gadget X1", nil, nil},
	}
	for _, tc := range tests {
		keys := make([]string, 0, len(tc.aliases))
		for _, a := range tc.aliases {
			keys = append(keys, AliasKey(a))
		}
		if got := ProductKinds(tc.nameEn, "", keys); !slices.Equal(got, tc.want) {
			t.Errorf("ProductKinds(%q) = %v, want %v", tc.nameEn, got, tc.want)
		}
	}
}

// Every concept token folds to itself, and every written term to its own
// concept (compileVocabulary panics on clashes at init).
func TestVocabulary(t *testing.T) {
	t.Parallel()
	for _, c := range vocabulary {
		if got, _ := fold([]string{c.token}); len(got) != 1 || got[0] != c.token {
			t.Errorf("token %q folds to %v", c.token, got)
		}
		for _, term := range c.terms {
			key := Key(Normalize(term))
			if key == "" {
				t.Errorf("%s: term %q has an empty key", c.token, term)
				continue
			}
			if got, _ := fold(strings.Fields(key)); len(got) != 1 || got[0] != c.token {
				t.Errorf("%s: term %q (key %q) folds to %v", c.token, term, key, got)
			}
		}
	}
}

func FuzzNormalize(f *testing.F) {
	for _, s := range []string{"", "Miniket Rice 5 kg", "মিনিকেট চাল ৫ কেজি", "৳ ১,২৫০.৫০", "1.5kg", "a.b.c", "ǅ İ ß ﬁ", "\xff\xfe", "ড়ঢ়য়", "é̀", ".5.", "１２３ ＫＧ", "ẞͅΣ"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		n := Normalize(s)
		if !utf8.ValidString(n) {
			t.Fatalf("Normalize(%q) is not valid UTF-8: %q", s, n)
		}
		if utf8.RuneCountInString(n) > MaxQueryRunes {
			t.Fatalf("Normalize(%q) exceeds %d runes", s, MaxQueryRunes)
		}
		if n != strings.TrimSpace(n) || strings.Contains(n, "  ") {
			t.Fatalf("Normalize(%q) = %q has stray whitespace", s, n)
		}
		if again := Normalize(n); again != n {
			t.Fatalf("Normalize is not idempotent for %q: %q -> %q", s, n, again)
		}
		q := ParseQuery(s)
		for _, k := range append([]string{q.Key, q.Canon}, func() []string {
			var alts []string
			for _, a := range q.Alternates {
				alts = append(alts, a.Key)
			}
			return alts
		}()...) {
			for _, r := range k {
				if r != ' ' && r != '.' && (r < 'a' || r > 'z') && (r < '0' || r > '9') {
					t.Fatalf("ParseQuery(%q) key %q contains %q", s, k, r)
				}
			}
		}
		if q.Empty() != (q.Canon == "") {
			t.Fatalf("ParseQuery(%q): Key %q but Canon %q", s, q.Key, q.Canon)
		}
		if q.Quantity != nil && (q.Quantity.Value <= 0 || !domain.ValidUnit(q.Quantity.Unit)) {
			t.Fatalf("ParseQuery(%q) produced invalid quantity %+v", s, *q.Quantity)
		}
	})
}
