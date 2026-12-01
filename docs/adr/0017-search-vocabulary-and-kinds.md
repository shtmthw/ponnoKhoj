# 0017. A search vocabulary and kind-aware ranking

- Status: accepted
- Date: 2026-11-30

## Context
Product search matched the query's ASCII key ([0015](0015-ascii-search-key.md)) against product keys by trigram word similarity and picked the best match. That went wrong in several ways:
- "laptop" picked *Crucial 8GB DDR4 Laptop RAM*: the word is in its name, at similarity 1.0, though RAM is not a laptop.
- Trigram look-alikes passed the 0.45 threshold and could be picked: "charger" chose Miniket rice (via the alias "chaul"), "phone" matched "head**phone**s", "tel" (oil) matched Tenda routers.
- Synonyms were invisible unless every product carried them as aliases: "earphone", "flash drive", "32 gb", "ল্যাপটপ" found nothing or the wrong thing.

## Options
1. More aliases per product. Cheap, but every product needs every spelling, and it cannot say what a product *is*.
2. Full-text search with a stemmer. Postgres has no Bangla or Banglish stemmer, and stemming does not tell a laptop from laptop RAM either.
3. A small curated vocabulary in Go, applied to queries and product keys alike, plus re-ranking in Go.

## Decision
Option 3 (`internal/search/vocab.go`, `rank.go`):
- **Concepts** list every spelling of a thing (English singular/plural, Banglish, Bangla). A query folds each spelling to the concept's token ("pen drive", "flash drive", "পেনড্রাইভ" → `pendrive`). Product and alias keys keep their words and gain the tokens, so the folded query matches them; `seed` re-keys every row (`seed.Rekey`) so this reaches existing and vendor-proposed products.
- **Kinds.** A concept can name a product type. A product's kind is the last kind word of its name ("Laptop RAM" is RAM; a "Keyboard Mouse Combo" is both; "Headset with Microphone" is a headset), else its aliases'. When a query names a kind, products of another kind are dropped if anything of the right kind matched, and otherwise returned with `related` set, as suggestions that are never selected.
- **Related kinds** (earphone ↔ earbuds, laptop ↔ notebook) are searched too, at a discount, and only count when they find that kind.
- **Scoring in Go**: the share of query words a product has (vocabulary tokens must match whole; other words may be a prefix or one or two edits off, same first letter), or the trigram similarity when the query has non-vocabulary words; then a noise floor (0.55, and within 0.3 of the best).
- Number + spec unit is one word ("32 gb", "৩২ জিবি" → `32gb`).

## Consequences
- Searching by product type works in three scripts, and a weak or wrong-kind match is no longer presented as the answer.
- The vocabulary is hand-maintained. A product whose name and aliases carry no kind word still matches by text, but without kind protection; `TestCatalogKindsAreKnown` keeps the seeded catalog covered. Only true synonyms go into a concept: anything that would merge two different products must stay out.
- A search runs up to five catalog queries (the folded key, the unfolded key, up to three related kinds), each an index scan.
- Revisit if the catalog grows past what a curated vocabulary can cover, or if a proper Bangla analyzer becomes available.
