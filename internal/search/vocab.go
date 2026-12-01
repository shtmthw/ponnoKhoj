package search

import (
	"fmt"
	"strings"
)

// A concept is one thing shoppers ask for, with every way they spell it:
// English (singular and plural), Banglish and Bangla. Folding the spellings
// onto one token lets "pen drive", "pendrive", "flash drive" and "পেনড্রাইভ"
// find the same products, and "tel" find oil rather than Tenda routers.
//
// Kind concepts name a type of product ("laptop", "rice", "mouse"), as
// opposed to attributes ("wifi", "mustard"). They decide what a product is:
// "8GB Laptop RAM" mentions a laptop but is RAM, so a search for "laptop"
// must not answer with it (see Rank).
//
// Related concepts are near neighbours that are not the same thing
// (earphones and earbuds, laptop and notebook): a search for one also looks
// for the other, ranked a little lower.
type concept struct {
	token   string
	kind    bool
	terms   []string
	related []string
}

// vocabulary lists the concepts. Terms are written as a shopper would type
// them; init derives their search keys (and English plurals) with the same
// normalization as queries. Only true synonyms go in terms: anything that
// would merge two different products ("bluetooth speaker" and "speaker",
// "mustard oil" and "oil") stays out, and an ambiguous word ("notebook",
// "computer") is a concept of its own with related links instead.
var vocabulary = []concept{
	// ---- Computers ----
	{token: "laptop", kind: true, terms: []string{"laptop", "lap top", "ল্যাপটপ", "লেপটপ", "ল্যাপটব"}, related: []string{"notebook"}},
	{token: "notebook", kind: true, terms: []string{"notebook", "নোটবুক"}, related: []string{"laptop"}},
	{token: "desktop", kind: true, terms: []string{"desktop", "desktop pc", "desktop computer", "ডেস্কটপ"}, related: []string{"computer"}},
	{token: "computer", kind: true, terms: []string{"computer", "কম্পিউটার", "কমপিউটার"}, related: []string{"desktop", "laptop"}},
	{token: "monitor", kind: true, terms: []string{"monitor", "মনিটর", "মনিটার"}},
	{token: "keyboard", kind: true, terms: []string{"keyboard", "key board", "কিবোর্ড", "কি বোর্ড", "কীবোর্ড"}},
	{token: "mouse", kind: true, terms: []string{"mouse", "mice", "মাউস"}},
	// "Keyboard Mouse Combo" is both a keyboard and a mouse (see productKinds).
	{token: "combo", terms: []string{"combo", "কম্বো"}},
	{token: "ram", kind: true, terms: []string{"ram", "ram memory", "র\u200d্যাম", "র্যাম", "রেম"}},
	{token: "ssd", kind: true, terms: []string{"ssd", "solid state drive", "এসএসডি"}, related: []string{"hdd"}},
	{token: "hdd", kind: true, terms: []string{"hdd", "hard disk", "hard drive", "harddisk", "হার্ডডিস্ক", "হার্ড ডিস্ক"}, related: []string{"ssd"}},
	{token: "pendrive", kind: true, terms: []string{"pendrive", "pen drive", "flash drive", "usb flash drive", "usb drive", "thumb drive", "mobile disk", "usb mobile disk", "পেনড্রাইভ", "পেন ড্রাইভ", "মোবাইল ডিস্ক", "ফ্ল্যাশ ড্রাইভ"}},
	{token: "memorycard", kind: true, terms: []string{"memory card", "memorycard", "sd card", "micro sd", "microsd", "micro sd card", "microsd card", "microsdxc", "microsdhc", "tf card", "মেমোরি কার্ড", "মেমরি কার্ড"}},
	{token: "gpu", kind: true, terms: []string{"gpu", "graphics card", "graphic card", "vga card", "গ্রাফিক্স কার্ড"}},
	{token: "processor", kind: true, terms: []string{"processor", "cpu", "প্রসেসর"}},
	{token: "motherboard", kind: true, terms: []string{"motherboard", "mother board", "mainboard", "মাদারবোর্ড"}},
	{token: "printer", kind: true, terms: []string{"printer", "প্রিন্টার"}},
	{token: "ups", kind: true, terms: []string{"ups", "ইউপিএস"}},
	{token: "webcam", kind: true, terms: []string{"webcam", "web cam", "web camera", "ওয়েবক্যাম", "ওয়েব ক্যামেরা"}, related: []string{"camera"}},

	// ---- Networking ----
	{token: "router", kind: true, terms: []string{"router", "wifi router", "wi fi router", "wireless router", "রাউটার", "ওয়াইফাই রাউটার"}, related: []string{"extender"}},
	{token: "wifi", terms: []string{"wifi", "wi fi", "wireless fidelity", "ওয়াইফাই", "ওয়াই ফাই"}, related: []string{"router"}},
	{token: "extender", kind: true, terms: []string{"extender", "range extender", "wifi extender", "wi fi extender", "wi fi range extender", "repeater", "wifi repeater", "এক্সটেন্ডার", "রিপিটার"}, related: []string{"router"}},
	{token: "wifiadapter", kind: true, terms: []string{"wifiadapter", "wifi adapter", "wi fi adapter", "usb wifi adapter", "usb wi fi adapter", "wireless adapter", "usb wifi", "wifi dongle", "ওয়াইফাই অ্যাডাপ্টার"}, related: []string{"adapter"}},

	// ---- Phones and power ----
	{token: "phone", kind: true, terms: []string{"phone", "mobile", "mobile phone", "smartphone", "smart phone", "cell phone", "ফোন", "মোবাইল", "মোবাইল ফোন", "স্মার্টফোন"}},
	{token: "tablet", kind: true, terms: []string{"tablet", "ট্যাবলেট পিসি"}},
	{token: "watch", kind: true, terms: []string{"watch", "ঘড়ি", "ঘড়ী"}, related: []string{"smartwatch"}},
	{token: "smartwatch", kind: true, terms: []string{"smartwatch", "smart watch", "স্মার্ট ওয়াচ", "স্মার্টওয়াচ"}, related: []string{"watch"}},
	{token: "powerbank", kind: true, terms: []string{"powerbank", "power bank", "পাওয়ার ব্যাংক", "পাওয়ারব্যাংক", "পাওয়ার ব্যাঙ্ক"}, related: []string{"charger"}},
	{token: "charger", kind: true, terms: []string{"charger", "wall charger", "fast charger", "চার্জার"}, related: []string{"adapter", "cable"}},
	{token: "adapter", kind: true, terms: []string{"adapter", "adaptor", "অ্যাডাপ্টার", "এডাপ্টার"}, related: []string{"charger", "wifiadapter"}},
	{token: "cable", kind: true, terms: []string{"cable", "data cable", "charging cable", "ক্যাবল", "ডাটা ক্যাবল"}, related: []string{"charger"}},
	// A phone cover is not a phone: "mobile cover" must not read as "mobile".
	{token: "cover", kind: true, terms: []string{"cover", "back cover", "case", "phone case", "mobile cover", "phone cover", "কভার", "ব্যাক কভার"}},
	{token: "casing", kind: true, terms: []string{"casing", "pc case", "computer case", "cabinet", "কেসিং"}},
	{token: "battery", kind: true, terms: []string{"battery", "ব্যাটারি", "ব্যাটারী"}},

	// ---- Audio ----
	{token: "earbuds", kind: true, terms: []string{"earbuds", "earbud", "ear buds", "ear bud", "buds", "tws", "true wireless", "true wireless earbuds", "wireless earbuds", "ইয়ারবাড", "ইয়ারবাডস", "এয়ারবাড", "এয়ারবাডস"}, related: []string{"earphone", "headphone"}},
	{token: "earphone", kind: true, terms: []string{"earphone", "ear phone", "in ear", "handsfree", "hands free", "ইয়ারফোন", "এয়ারফোন", "হ্যান্ডসফ্রি"}, related: []string{"earbuds", "headphone", "headset"}},
	{token: "headphone", kind: true, terms: []string{"headphone", "head phone", "হেডফোন"}, related: []string{"headset", "earphone", "earbuds"}},
	{token: "headset", kind: true, terms: []string{"headset", "head set", "হেডসেট"}, related: []string{"headphone", "earphone"}},
	{token: "speaker", kind: true, terms: []string{"speaker", "sound box", "soundbox", "স্পিকার", "সাউন্ড বক্স"}},
	{token: "microphone", kind: true, terms: []string{"microphone", "mic", "মাইক", "মাইক্রোফোন"}},
	{token: "camera", kind: true, terms: []string{"camera", "ক্যামেরা"}, related: []string{"cctv", "webcam"}},
	{token: "cctv", kind: true, terms: []string{"cctv", "ip camera", "cc camera", "security camera", "wifi camera", "wi fi camera", "সিসি ক্যামেরা", "সিসিটিভি", "আইপি ক্যামেরা"}, related: []string{"camera"}},
	{token: "tv", kind: true, terms: []string{"tv", "television", "smart tv", "led tv", "টিভি", "টেলিভিশন"}, related: []string{"monitor"}},

	// ---- Home appliances ----
	{token: "bulb", kind: true, terms: []string{"bulb", "led bulb", "light bulb", "energy bulb", "energy saving bulb", "light", "led light", "বাল্ব", "বাতি", "লাইট"}},
	{token: "fan", kind: true, terms: []string{"fan", "ceiling fan", "table fan", "ফ্যান", "পাখা"}},
	{token: "iron", kind: true, terms: []string{"iron", "electric iron", "ইস্ত্রি", "আয়রন"}},
	{token: "ricecooker", kind: true, terms: []string{"rice cooker", "ricecooker", "রাইস কুকার"}},
	{token: "blender", kind: true, terms: []string{"blender", "mixer grinder", "juicer blender", "ব্লেন্ডার"}},
	{token: "kettle", kind: true, terms: []string{"kettle", "electric kettle", "কেটলি"}},
	{token: "trimmer", kind: true, terms: []string{"trimmer", "shaver", "ট্রিমার"}},
	{token: "multiplug", kind: true, terms: []string{"multiplug", "multi plug", "extension cord", "extension board", "power strip", "মাল্টিপ্লাগ"}},

	// ---- Brands people spell two ways, or in Bangla ----
	{token: "tplink", terms: []string{"tplink", "tp link", "টিপি লিংক"}},
	{token: "a4tech", terms: []string{"a4tech", "a4 tech", "এফোরটেক"}},
	{token: "sandisk", terms: []string{"sandisk", "san disk", "স্যানডিস্ক"}},
	{token: "logitech", terms: []string{"logitech", "লজিটেক", "লগিটেক"}},
	{token: "samsung", terms: []string{"samsung", "স্যামসাং"}},
	{token: "xiaomi", terms: []string{"xiaomi", "শাওমি"}},
	{token: "lenovo", terms: []string{"lenovo", "লেনোভো"}},
	{token: "asus", terms: []string{"asus", "আসুস"}},
	{token: "acer", terms: []string{"acer", "এসার"}},
	{token: "dell", terms: []string{"dell", "ডেল"}},
	{token: "hp", terms: []string{"hp", "এইচপি"}},
	{token: "apple", terms: []string{"apple", "অ্যাপল"}},
	{token: "walton", terms: []string{"walton", "ওয়ালটন"}},

	// ---- Groceries ----
	{token: "rice", kind: true, terms: []string{"rice", "chal", "chaal", "chaul", "chawal", "bhat", "চাল", "চাউল", "ভাত"}},
	{token: "flour", kind: true, terms: []string{"flour", "wheat flour", "atta", "ata", "আটা"}, related: []string{"maida"}},
	{token: "maida", kind: true, terms: []string{"maida", "moida", "ময়দা"}, related: []string{"flour"}},
	{token: "lentil", kind: true, terms: []string{"lentil", "dal", "daal", "dhal", "pulse", "ডাল"}},
	{token: "masoor", terms: []string{"masoor", "masur", "mosur", "moshur", "musur", "mushur", "মসুর", "মুশুর"}},
	{token: "chickpea", kind: true, terms: []string{"chickpea", "chick pea", "chola", "chhola", "chana", "boot", "ছোলা", "বুট"}},
	{token: "oil", kind: true, terms: []string{"oil", "tel", "teil", "cooking oil", "edible oil", "তেল", "ভোজ্য তেল"}},
	{token: "soybean", terms: []string{"soybean", "soyabean", "soya", "সয়াবিন"}},
	{token: "mustard", terms: []string{"mustard", "shorisha", "sorisha", "shorisa", "sarisha", "সরিষা", "সরিষার"}},
	{token: "sugar", kind: true, terms: []string{"sugar", "chini", "cini", "চিনি"}},
	{token: "salt", kind: true, terms: []string{"salt", "lobon", "labon", "lobn", "nun", "লবণ", "লবন", "নুন"}},
	{token: "egg", kind: true, terms: []string{"egg", "dim", "deem", "anda", "ডিম"}},
	{token: "milk", kind: true, terms: []string{"milk", "dudh", "doodh", "দুধ"}},
	{token: "onion", kind: true, terms: []string{"onion", "peyaj", "piaz", "piyaj", "peyaz", "piyaz", "পেঁয়াজ", "পিঁয়াজ", "পেয়াজ"}},
	{token: "potato", kind: true, terms: []string{"potato", "alu", "aloo", "আলু"}},
	{token: "garlic", kind: true, terms: []string{"garlic", "rosun", "roshun", "rasun", "রসুন"}},
	{token: "ginger", kind: true, terms: []string{"ginger", "ada", "আদা"}},
	{token: "chili", kind: true, terms: []string{"chili", "chilli", "chile", "morich", "moric", "mirchi", "মরিচ", "লঙ্কা"}},
	{token: "turmeric", kind: true, terms: []string{"turmeric", "holud", "halud", "haldi", "হলুদ"}},
	{token: "spice", kind: true, terms: []string{"spice", "masala", "moshla", "mosla", "মসলা", "মশলা"}},
	{token: "tea", kind: true, terms: []string{"tea", "cha", "cha pata", "tea leaf", "tea leaves", "চা", "চা পাতা"}},
	{token: "coffee", kind: true, terms: []string{"coffee", "kofi", "কফি"}},
	{token: "water", kind: true, terms: []string{"water", "pani", "paani", "drinking water", "পানি"}},
	{token: "biscuit", kind: true, terms: []string{"biscuit", "biskut", "cookie", "বিস্কুট"}},
	{token: "noodles", kind: true, terms: []string{"noodles", "noodle", "নুডলস"}},
	{token: "bread", kind: true, terms: []string{"bread", "pauruti", "পাউরুটি"}},
	{token: "chicken", kind: true, terms: []string{"chicken", "murgi", "মুরগি", "মুরগী"}},
	{token: "fish", kind: true, terms: []string{"fish", "mach", "maach", "মাছ"}},
	{token: "ghee", kind: true, terms: []string{"ghee", "ghi", "ঘি"}},
	{token: "honey", kind: true, terms: []string{"honey", "modhu", "মধু"}},
	{token: "soap", kind: true, terms: []string{"soap", "saban", "shaban", "sabun", "সাবান"}},
	// Before toothpaste's "paste": thermal paste is a computer part.
	{token: "thermalpaste", kind: true, terms: []string{"thermal paste", "thermal compound", "থার্মাল পেস্ট"}},
	{token: "toothpaste", kind: true, terms: []string{"toothpaste", "tooth paste", "paste", "monjon", "টুথপেস্ট", "পেস্ট", "মাজন"}},
	{token: "shampoo", kind: true, terms: []string{"shampoo", "sampu", "shampu", "শ্যাম্পু"}},
	{token: "detergent", kind: true, terms: []string{"detergent", "washing powder", "detergent powder", "ডিটারজেন্ট"}},
	{token: "dishwash", kind: true, terms: []string{"dishwash", "dish wash", "dishwashing", "dish washing", "dish soap", "dishwashing liquid", "dish washing liquid", "ডিশ ওয়াশ"}},
}

// vocab is the compiled vocabulary.
var vocab = compileVocabulary(vocabulary)

type compiled struct {
	byTerm   map[string]*concept // term search key -> concept
	byToken  map[string]*concept
	maxWords int // the most words in any term
}

func compileVocabulary(cs []concept) compiled {
	v := compiled{byTerm: map[string]*concept{}, byToken: map[string]*concept{}}
	add := func(c *concept, key string, generated bool) {
		if key == "" {
			return
		}
		if prev, ok := v.byTerm[key]; ok && prev != c {
			if generated {
				return // a written term wins over a derived plural
			}
			panic(fmt.Sprintf("search: vocabulary term %q is in both %q and %q", key, prev.token, c.token))
		}
		v.byTerm[key] = c
		v.maxWords = max(v.maxWords, strings.Count(key, " ")+1)
	}
	for i := range cs {
		c := &cs[i]
		if c.token != Key(Normalize(c.token)) || strings.Contains(c.token, " ") {
			panic(fmt.Sprintf("search: vocabulary token %q is not a single search-key word", c.token))
		}
		if _, dup := v.byToken[c.token]; dup {
			panic(fmt.Sprintf("search: vocabulary token %q is listed twice", c.token))
		}
		v.byToken[c.token] = c
	}
	for i := range cs {
		c := &cs[i]
		for _, r := range c.related {
			if _, ok := v.byToken[r]; !ok {
				panic(fmt.Sprintf("search: concept %q is related to unknown %q", c.token, r))
			}
		}
		add(c, c.token, false)
		for _, t := range c.terms {
			key := Key(Normalize(t))
			add(c, key, false)
			for _, p := range plurals(key) {
				add(c, p, true)
			}
		}
	}
	return v
}

// plurals returns the English plural spellings of a term's last word.
// Transliterated Bangla produces nonsense plurals, which are harmless: no
// one types them.
func plurals(key string) []string {
	head, last := "", key
	if i := strings.LastIndexByte(key, ' '); i >= 0 {
		head, last = key[:i+1], key[i+1:]
	}
	if len(last) < 3 || last[len(last)-1] < 'a' || last[len(last)-1] > 'z' {
		return nil
	}
	out := []string{head + last + "s"}
	switch {
	case strings.HasSuffix(last, "s"), strings.HasSuffix(last, "x"), strings.HasSuffix(last, "ch"), strings.HasSuffix(last, "sh"):
		out = append(out, head+last+"es")
	case strings.HasSuffix(last, "y") && !strings.ContainsAny(last[len(last)-2:len(last)-1], "aeiou"):
		out = append(out, head+last[:len(last)-1]+"ies")
	case strings.HasSuffix(last, "o"):
		out = append(out, head+last+"es") // potatoes
	}
	return out
}

// fold rewrites search-key words so every spelling of a concept becomes its
// token, longest term first ("usb wi fi adapter" is one wifi adapter, not
// "usb" + wifi + adapter). It also returns the concepts found, in order.
func fold(words []string) ([]string, []*concept) {
	out := make([]string, 0, len(words))
	var found []*concept
	for i := 0; i < len(words); {
		matched := false
		for n := min(vocab.maxWords, len(words)-i); n >= 1; n-- {
			if c, ok := vocab.byTerm[strings.Join(words[i:i+n], " ")]; ok {
				out = append(out, c.token)
				found = append(found, c)
				i += n
				matched = true
				break
			}
		}
		if !matched {
			out = append(out, words[i])
			i++
		}
	}
	return out, found
}

// specUnits are the units of electronics specs, by every search-key
// spelling, Bangla included ("৩২ জিবি" is 32 GB). Sizes of goods (kg,
// litre, pieces) are quantities instead (domain.ParseQuantity).
var specUnits = map[string]string{
	"gb": "gb", "gigabyte": "gb", "jibi": "gb", "gigabait": "gb",
	"tb": "tb", "terabyte": "tb", "tibi": "tb",
	"mb": "mb", "megabyte": "mb", "embi": "mb",
	"mah": "mah", "emeeich": "mah",
	"mbps": "mbps", "hz": "hz", "mhz": "mhz", "ghz": "ghz",
	"w": "w", "watt": "w", "oyat": "w",
	"inch": "inch", "inchi": "inch",
}

// joinSpecs writes a number and the spec unit after it as one word, the way
// a product title spells it: "32 gb" and "৩২ জিবি" -> "32gb", "15.6 inch" ->
// "15.6inch". A number already joined to a unit spelt another way is
// respelt ("32gigabyte" -> "32gb").
func joinSpecs(words []string) []string {
	out := make([]string, 0, len(words))
	for i := 0; i < len(words); i++ {
		w := words[i]
		if num, unit := splitLeadingNumber(w); num != "" && unit != "" {
			if u, ok := specUnits[unit]; ok {
				w = num + u
			}
		} else if num != "" && i+1 < len(words) {
			if u, ok := specUnits[words[i+1]]; ok {
				w = num + u
				i++
			}
		}
		out = append(out, w)
	}
	return out
}

// conceptTokens returns the words a query could fold or join to that are not
// already among a product's words: its concept tokens ("flash drive" ->
// "pendrive") and joined specs ("15.6 inch" -> "15.6inch").
func conceptTokens(words []string) []string {
	_, found := fold(words)
	have := map[string]bool{}
	for _, w := range words {
		have[w] = true
	}
	var out []string
	add := func(w string) {
		if !have[w] {
			have[w] = true
			out = append(out, w)
		}
	}
	for _, c := range found {
		add(c.token)
	}
	for _, w := range joinSpecs(words) {
		add(w)
	}
	return out
}

// related reports whether two concept tokens are linked either way.
func related(a, b string) bool {
	for _, t := range [2][2]string{{a, b}, {b, a}} {
		if c, ok := vocab.byToken[t[0]]; ok {
			for _, r := range c.related {
				if r == t[1] {
					return true
				}
			}
		}
	}
	return false
}
