# 0018. Read Agora's product pages from its own markup

- Status: accepted
- Date: 2026-11-30
- Amends: [0011](0011-online-sources-product-pages.md)

## Context
ADR 0011 reads online shops only through the schema.org data their product pages publish, never their visual HTML. Groceries had no online source: a review of eight Bangladeshi grocery shops (docs/sources.md, "Grocery shops") found Chaldal, Khaas Food and Othoba refusing our bot in robots.txt; Shwapno and Daraz forbidding automated access in their terms; Meena Bazar and Unimart serving JavaScript-only pages. Agora Superstores allows everything in robots.txt and its terms say nothing on automated access, but its product pages publish no schema.org data.

## Options
1. Keep the rule: no online grocery prices.
2. Ask Agora for permission or a feed first.
3. Allow a shop-specific reader of the shop's own markup, for a shop whose robots.txt and terms allow it, with owner approval.

## Decision
Option 3, approved by the owner on 2026-11-30, for Agora only (`sources.ParseAgoraProductPage`). Everything else in ADR 0011 stands: product pages only, a curated catalog of page URLs, the polite fetcher. The reader takes an offer only from the page's own product block: the add-to-cart button whose `data-prod-id` equals the page URL's `prod_id`, the full product name in that block, and a visible price that names taka and agrees with the button's `data-price` to within ৳1. Anything else yields no offer.

## Consequences
- Branded staples (rice, atta, oil, sugar, salt, dal, tea, water) get online prices.
- A redesign of Agora's product page stops offers until the reader is updated; it shows as skipped offers or empty refreshes in the worker log and in `make sources-smoke`, never as a wrong price.
- Agora chooses the product by the URL's slug, not by `prod_id`: one slug ("teer-soyabean") can cover several sizes, and the page then shows the first of them whatever the `prod_id` says. The `prod_id` check refuses such pages, so the catalog only maps products whose own URL shows them; adding one means reading its page once first.
- Another shop without structured data needs its own review and its own decision; this is not a general licence to parse HTML.
