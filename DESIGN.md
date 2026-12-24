---
name: ponnoKhoj
description: Find the best price for a product in Bangladesh, from online shops and local shops near you.
colors:
  brand: "#0b6e4f"
  brand-dark: "#08513a"
  brand-soft: "#e3f3ec"
  brand-ink: "#ffffff"
  accent: "#d9822b"
  accent-ink: "#9a5410"
  accent-soft: "#fdf0e1"
  bg: "#f4f6f3"
  surface: "#ffffff"
  surface-2: "#f8faf7"
  ink: "#16201b"
  muted: "#5b6a63"
  line: "#e1e6df"
  line-strong: "#c9d1c7"
  hero-muted: "#d9efe5"
  focus: "#f2a900"
  ok-bg: "#e3f4ea"
  ok-ink: "#0a4a35"
  ok-line: "#a8dcc0"
  warn-bg: "#fdf3d8"
  warn-ink: "#6b4a00"
  warn-line: "#efd38f"
  bad-bg: "#fce6e3"
  bad-ink: "#8a1f14"
  bad-line: "#eeb0a8"
  demo-bg: "#ebe8fb"
  demo-ink: "#3a2f8a"
  demo-line: "#c4bdf0"
typography:
  display:
    fontFamily: "Anek Bangla, system-ui, Noto Sans Bengali, sans-serif"
    fontSize: "clamp(2.1rem, 1.55rem + 2.6vw, 3.4rem)"
    fontWeight: 750
    lineHeight: 1.05
    letterSpacing: "-0.025em"
  headline:
    fontFamily: "Anek Bangla, system-ui, Noto Sans Bengali, sans-serif"
    fontSize: "1.6rem"
    fontWeight: 700
    lineHeight: 1.2
    letterSpacing: "-0.012em"
  title:
    fontFamily: "Anek Bangla, system-ui, Noto Sans Bengali, sans-serif"
    fontSize: "1.25rem"
    fontWeight: 700
    lineHeight: 1.2
    letterSpacing: "-0.012em"
  price:
    fontFamily: "Anek Bangla, system-ui, Noto Sans Bengali, sans-serif"
    fontSize: "1.4rem"
    fontWeight: 750
    lineHeight: 1.1
    letterSpacing: "-0.015em"
    fontFeature: "tnum, lnum"
  body:
    fontFamily: "Anek Bangla, system-ui, Noto Sans Bengali, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.55
  label:
    fontFamily: "Anek Bangla, system-ui, Noto Sans Bengali, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 600
    lineHeight: 1.45
  tag:
    fontFamily: "Anek Bangla, system-ui, Noto Sans Bengali, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 650
    lineHeight: 1.45
rounded:
  xs: "6px"
  sm: "10px"
  md: "14px"
  lg: "20px"
  pill: "999px"
spacing:
  gutter: "16px"
  gutter-wide: "24px"
  gap: "16px"
  row: "15px"
  header: "56px"
  target: "44px"
components:
  button-primary:
    backgroundColor: "{colors.brand}"
    textColor: "{colors.brand-ink}"
    rounded: "{rounded.sm}"
    padding: "9.6px 18.4px"
    height: "44px"
  button-primary-hover:
    backgroundColor: "{colors.brand-dark}"
    textColor: "{colors.brand-ink}"
  button-secondary:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.brand-dark}"
    rounded: "{rounded.sm}"
    padding: "9.6px 18.4px"
    height: "44px"
  button-secondary-hover:
    backgroundColor: "{colors.brand-soft}"
    textColor: "{colors.brand-dark}"
  button-estimate:
    backgroundColor: "{colors.accent}"
    textColor: "#1f1406"
    rounded: "{rounded.sm}"
    padding: "9.6px 18.4px"
    height: "44px"
  input:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    rounded: "{rounded.sm}"
    padding: "10.4px 13.6px"
    height: "48px"
  query-box:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
    padding: "4.8px 4.8px 4.8px 12.8px"
  chip:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    rounded: "{rounded.pill}"
    padding: "4.8px 14.4px"
    height: "40px"
  chip-current:
    backgroundColor: "{colors.brand-soft}"
    textColor: "{colors.brand-dark}"
    rounded: "{rounded.pill}"
  status-tag:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.muted}"
    typography: "{typography.tag}"
    rounded: "{rounded.xs}"
    padding: "1.6px 7.2px"
  lowest-price-tag:
    backgroundColor: "{colors.brand}"
    textColor: "{colors.brand-ink}"
    typography: "{typography.tag}"
    rounded: "{rounded.xs}"
    padding: "1.3px 7.2px"
  panel:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
    padding: "16px"
  board-cell:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
    padding: "12.8px 15.2px"
  board-cell-win:
    backgroundColor: "{colors.brand-soft}"
    textColor: "{colors.brand-dark}"
    rounded: "{rounded.md}"
  source-tabs:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.muted}"
    rounded: "{rounded.md}"
    padding: "4.8px"
  source-tab-current:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    rounded: "{rounded.sm}"
    height: "44px"
  map-pin:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    rounded: "{rounded.xs}"
    padding: "2.4px 7.2px"
  map-pin-best:
    backgroundColor: "{colors.brand}"
    textColor: "{colors.brand-ink}"
    rounded: "{rounded.xs}"
  home-search-card:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    rounded: "{rounded.lg}"
    padding: "16px"
---

# Design System: ponnoKhoj

## Overview

**Creative North Star: "The Honest Price Board"**

ponnoKhoj is a price board, not a catalogue. Every screen leads with the number the shopper came for, says where it came from and how fresh it is, and sets the sources side by side so the comparison is already done. The system is quiet everywhere except where a price is speaking: a leaf-grey ground, white surfaces held by 1px hairlines, ink-green text, and two voices of colour that never cross. Paddy green speaks for prices that someone actually listed. Turmeric speaks for the one price that is inferred, the AI estimate, and for nothing else. The honesty is chromatic: a shopper can tell a real price from a guess by its colour before reading a word.

Density is phone-first and list-like. Results are hairline-divided rows with the price column on the right where the eye can run down it, not a stack of equal-weight cards. One family, Anek Bangla, carries both scripts and the ৳ sign, so a Bangla page and an English page are the same object. Depth is flat: borders do the structural work, and only the home search card and the sticky map rail lift off the page.

The ornament budget is one item: the Taka Lens mark (a ৳ whose bowl closes into a magnifying lens) at scale, ghosted behind the deep-green home field and repeated as the logo tile. Motion has one authored moment, fresh prices landing; everything else is a 150 to 250 ms state change.

**Key Characteristics:**
- Price first: heavy (750) tabular figures, right-aligned, with the ৳ in the same face.
- Two colour voices: paddy green for real listed prices and actions, turmeric for the AI estimate only.
- Flat surfaces on 1px hairlines; lists divided, not boxed.
- Shape is assigned by role: rounded-rectangle controls, pill chips, squared status tags.
- One family for Bangla and English, with Bangla given more line height and a lift on small text.
- Every browser surface themed: selection, caret, accent, focus, scrollbar, map controls.

## Colors

A green-on-leaf-grey palette with one warm voice held back for inference, and four muted status families.

### Primary
- **Paddy Green** (brand): real listed prices, primary buttons, links, the selected radius chip, the active nav item's icon, the cheapest map pin, the "Lowest price" tag. Its soft tint (brand-soft) washes the cheapest row and the winning board cell.
- **Deep Paddy** (brand-dark): hover for primary buttons, text on green tints, the winning price's figure, the home hero gradient's dark end.

### Secondary
- **Turmeric** (accent): the AI estimate's range-bar gradient, confidence meter, and the one "Get an estimate" button. Its ink (accent-ink) colours the estimate's price on the board and the estimate source icon; its tint (accent-soft) backs the estimate icon tile, the method tag and the estimate skeleton shimmer.

### Neutral
- **Leaf-Grey Ground** (bg): the page.
- **White Surface** (surface) and **Mist** (surface-2): panels, fields and cards; mist for inset trays (source tabs), hover fills and the map's loading ground.
- **Ink Green** (ink): all body text and headings; also the estimate's "most likely" dot border and the focus ring's inner edge.
- **Sage Muted** (muted): secondary text, meta lines, deltas, icons at rest.
- **Hairline** (line) and **Hairline Strong** (line-strong): dividers and panel borders; field, chip and secondary-button borders.
- **Hero Mist** (hero-muted): the lede on the deep-green home field.
- **Amber Focus** (focus): the keyboard focus outline. It is a utility colour, not a brand voice.

### Status families
Each family is a bg, ink and line triple used together: **ok** (fresh, verified, in stock), **warn** (stale, pending, review), **bad** (out of stock, suspended, errors), **demo** (a violet set marking fictional demo data). Derived tones elsewhere are `color-mix()` of palette values, never new hexes.

Dark mode remaps every token under `prefers-color-scheme: dark` (values in the sidecar); paddy lightens to a mint green and turmeric to a lighter amber so both voices survive on the near-black ground.

### Named Rules
**The Turmeric Is A Guess Rule.** Turmeric (and its ink and tint) appears only on the AI estimate: its board cell, its panel, its range bar and meter, its method tag, and the button that requests it. Anything coloured turmeric is read as inferred, so a real price must never wear it.

**The Green Means Listed Rule.** A green figure is a price someone listed. The cheapest real source gets the green tint; the estimate can never win the board.

**The Mixed, Not Invented Rule.** The palette is pinned. New tones are `color-mix()` of existing tokens (for example the focus halo is brand at 25% over transparent); never add a hex.

## Typography

**Display Font:** Anek Bangla (with system-ui, Noto Sans Bengali, Hind Siliguri fallbacks)
**Body Font:** Anek Bangla
**Label/Mono Font:** Anek Bangla; no mono face

**Character:** One variable sans (weights 100 to 800) drawn for Bangla with a matching Latin, so both scripts and the ৳ sit on the same rhythm. Self-hosted and split by script: Latin, Latin-ext, Bengali, and a 1 KB ৳-only subset, so an English page never downloads Bangla glyphs.

### Hierarchy
- **Display** (750, fluid clamp, 1.05): the home hero headline only. It is the one fluid size in the system; Bangla gets line-height 1.25 and no negative tracking.
- **Headline** (700, 1.6rem rising to 2rem at 48rem, 1.2): page titles (product, shop, dashboard).
- **Title** (700, 1.25rem, 1.2): panel headings; h3 is 1.0625rem.
- **Price** (750, 1.4rem in rows, 1.5rem in board cells, fluid 1.9 to 2.5rem for the estimate range, tabular lining figures): every money figure. Stat tiles use 1.6rem at 750.
- **Body** (400, 1rem, 1.55; Bangla 1.7): running text, capped at 52 to 64ch in prose blocks.
- **Label** (600, 0.875rem): cell heads, meta lines, hints, deltas (0.8rem).
- **Tag** (650, 0.75rem; Bangla 0.8rem): status tags and the "Lowest price" tag. Table column heads are 0.75rem uppercase with 0.05em tracking in English, plain case in Bangla.

### Named Rules
**The Heavy Number Rule.** Prices are the heaviest text on any screen (750) and always tabular (`tnum`, `lnum`), so a column of prices aligns digit for digit. Headings stop at 700.

**The Bangla Lift Rule.** Bangla glyphs sit smaller at the same size, so Bangla pages get looser line height (body 1.7, headings 1.35), zero letter-spacing, and small text (hints, meta, deltas, tags) lifted to about 0.94rem.

**The Fixed Ramp Rule.** UI sizes are fixed rem steps (0.78, 0.875, 1.0625, 1.25, 1.6, 2rem). Only the home display headline and the estimate range figure scale with the viewport.

## Layout

Mobile-first, one column, inside a 76rem container with a 16px gutter (24px from 48rem) that respects safe-area insets. Body text and controls keep 44px touch targets (2.75rem; small buttons and chips rise to 44px on coarse pointers).

- **Header:** 56px min height; scrolls away on phones, sticky from 48rem.
- **Results:** query bar, place line, product title, the segmented source tabs, then the price board, then hairline price lists per source. From 64rem a sticky map rail (19 to 25rem) sits beside the list; the shop page uses the same split.
- **Board:** one column below 30rem, where each cell reads as a short line (name left, price right); side by side from 30rem.
- **Rows:** a two-column grid, name and address left, price column right; from a 40rem container the price and action sit in one line with a 7rem price column.
- **Candidate chips:** on phones the other matches stay on one line that scrolls sideways and bleeds to the screen's edge, so a dozen of them never push the prices off the first screen.
- **Tables:** on phones, tables marked as cards collapse into one block per row (lead left, figure right, labelled fields below).
- **Rhythm:** 0.5, 0.75, 1, 1.25 and 1.5rem steps; panels 16px padding (about 22 to 24px from 48rem); rows 15px vertical padding.

## Elevation & Depth

Flat by default. Structure comes from 1px hairlines and the leaf-grey ground against white surfaces. Shadows are reserved for things that genuinely float: at rest only the home search card (large shadow) and the map rail (small) lift, map price tags carry a shadow because they sit over tiles, and the selected segment or tab gets a hairline-weight shadow. Board cells and stat tiles gain a soft shadow on hover only, as a response to the pointer. The header is translucent white at 90% with a 10px saturating blur over a hairline.

### Shadow Vocabulary
- **Hairline lift** (`0 1px 2px rgba(16,32,24,.06)`): the selected tab or segment, the results query bar, the map rail, the estimate dot.
- **Hover lift** (`0 1px 2px rgba(16,32,24,.06), 0 4px 14px rgba(16,32,24,.06)`): board cells and linked stat tiles on hover; map price tags.
- **Card lift** (`0 2px 6px rgba(16,32,24,.08), 0 18px 40px rgba(8,40,28,.16)`): the home search card on the green field. Nowhere else.

### Named Rules
**The Flat-By-Default Rule.** Surfaces are flat at rest. A shadow means the thing floats (the home search card, the map rail, a pin) or is answering the pointer.

**The No Card-In-Card Rule.** A bordered panel never holds another bordered card. Inside a panel, content is divided by hairlines; the cheapest row is marked by a tint, not a box.

## Shapes

Shape is assigned by role, so form tells you what a thing is before its colour does.

- **Rounded rectangles (10px):** buttons, inputs, selects, segments, flash messages, notices.
- **Panels (14px):** panels and cards, the query box, the source tab tray, board cells, stat tiles, the map.
- **Hero card (20px):** the home search card and the shop-owner band.
- **Pills (999px):** chips only (candidate products, radius choices, example searches) and the estimate's range track.
- **Squared tags (6px):** status tags, the "Lowest price" tag, map price tags, the online source monogram.
- **Dots:** freshness is a 0.5rem dot in the status colour followed by words; the estimate's "most likely" marker is a white dot with a 3px ink ring.
- **Icons:** one drawn set on a 24-unit grid, 1.75 round strokes, `currentColor`, always decorative beside text.

### Named Rules
**The Pills Are Choices Rule.** A pill is something you pick from a set. Actions are rounded rectangles; status is a squared tag.

## Components

### Buttons
Confident and plain: solid colour, no gradient, a 1px press-down on active.
- **Shape:** rounded rectangle (10px), 44px min height, 650 weight.
- **Primary:** paddy green with white text; hover deep paddy. Used for Search, Directions-level primary actions, saves.
- **Secondary:** white with deep-paddy text and a strong hairline border; hover fills with the green tint. Directions and Visit shop in rows use this.
- **Ghost:** transparent, deep-paddy text; hover green tint.
- **Danger:** white with bad-ink text on a bad-line border; a solid variant for confirmed deletes.
- **Estimate:** turmeric with dark brown text (#1f1406). Only the "Get an estimate" request.
- **Sizes:** small (2.4rem, 44px on touch), big (3.1rem), block.
- **Focus:** the system ring (see Do's).

### Chips
- **Style:** pill, white, strong hairline border, ink text at 0.9rem; example-search chips sit on mist with a lighter border.
- **State:** hover turns the border paddy. Current candidate product: green tint fill, paddy border, deep-paddy text. Current radius: solid paddy with white text.

### Cards / Containers
- **Corner Style:** 14px.
- **Background:** white on the leaf-grey ground.
- **Shadow Strategy:** none at rest (see Elevation).
- **Border:** 1px hairline.
- **Internal Padding:** 16px, about 22 by 24px from 48rem. Panel heads carry a 2rem icon tile in the source's colour (green tint for local, mist with a hairline for online, turmeric tint for estimate).

### Inputs / Fields
- **Style:** white, 1px strong hairline, 10px corners, 48px min height, 1rem text.
- **Focus:** border turns paddy with a 3px paddy halo at 25%.
- **Price inputs:** a muted ৳ sits inside the field's left edge.
- **Error:** bad-ink text with an alert icon beneath the field.

### Logo
- **Mark (the Taka Lens):** a ৳ drawn in round strokes whose bowl closes into a magnifying lens with a short handle at 45°, so *ponno* (the price) and *khoj* (the search) are one glyph. It sits on a 16-unit-radius tile on a 64 grid: tile in paddy (brand), strokes in brand-ink (white in light mode, near-black on the mint tile in dark mode), 5-unit strokes and a 6.5-unit handle. Drawn inline in `layout.html` so it follows the theme.
- **Favicon:** the same drawing, flat paddy and white, with heavier strokes (6.5, handle 8) so the lens stays open at 16px.
- **Wordmark:** Anek Bangla 750, two-tone: "ponno" in ink and "Khoj" in paddy (পণ্য and খোঁজ in Bangla), split at the word boundary so the Bangla conjuncts are never broken.
- **At scale:** the bare glyph in white at 6% is the home hero's ghost ornament.

### Navigation
Header links are 44px rounded-rectangle hit areas, 550 weight, muted icons. The current page sits on the green tint with deep-paddy text and a paddy icon. The language switch carries a strong hairline border. On phones, labels shorten and signed-in links take their own row.

### The Query Box
The search field and its button are one object: a search icon, the input and an inline primary Search button inside a 14px bordered box. Focus lights the whole box (paddy border plus halo). The home variant is larger with a 2px green-tinted border; on narrow phones the button drops its icon.

### The Price Board
Three cells side by side, each the lowest price from one source (local shops, online, AI estimate): a muted head with the source icon, the figure at 1.5rem/750, and a sub line (count, freshness or confidence). The cheapest real source wins: green-tinted cell, half-paddy border, deep-paddy figure and a "Lowest price" tag. The estimate cell's figure is in turmeric ink and can never win. Under 30rem each cell becomes one line, name left and price right.

### The Price Row
Hairline-divided list rows. Left: shop name (650), address and distance, then a meta line with the freshness dot and "updated" age. Right: the price column, then the action. The cheapest row is tinted green with its price in deep paddy and a "Lowest price" tag; every other row shows a muted "৳N more" delta under its price.

### Source Tabs
A segmented strip of four (All, Local shops, Online, AI estimate) in a mist tray with a hairline and 14px corners. The current tab is a white 10px segment with a hairline-weight shadow and a paddy icon. Below 26rem it becomes a 2 by 2 grid, never a sideways scroll.

### Map Price Tags
Leaflet pins drawn as squared white price tags with a hairline, a small pointer and a hover-lift shadow, in tabular 0.8rem/700. The cheapest pin is solid paddy and stacks on top (z-order by price). Overlapping tags are lifted clear of each other and keep a hairline leader down to their point. Map controls and attribution are themed to the surface and hairline tokens.

### The Estimate Range
The range figure in heavy ink, then a pill track whose turmeric gradient peaks in the middle and fades toward mist at both ends, with an ink-ringed white dot at the most likely price and low/high labels beneath. Beside it, facts set on 2px hairline tops: most likely price and a three-bar turmeric confidence meter. A method tag in turmeric tint, the plain-language explanation and an evidence disclosure follow.

### Motion
The one authored moment: when online prices or the estimate land over HTMX, the matching board cell swaps in place with a 3px paddy ring at 35% that fades over 1.1s, and the estimate's dot starts at the low end and settles into position over 0.9s, both on `cubic-bezier(.22,1,.36,1)`. Everything else is a 150 to 250 ms colour, border or chevron transition. Under `prefers-reduced-motion` all of it, including the spinner and shimmer, is switched off.

## Do's and Don'ts

### Do:
- **Do** give every price 750 weight with tabular lining figures and the ৳ in Anek Bangla.
- **Do** right-align prices in a column and show a "৳N more" delta against the cheapest.
- **Do** tint the cheapest real source green and tag it "Lowest price"; tint, don't box.
- **Do** divide lists with 1px hairlines.
- **Do** show freshness as a coloured dot followed by words.
- **Do** derive any new tone with `color-mix()` from palette tokens.
- **Do** use a 2px ink ring inside a 3px amber (#f2a900) outline, offset 2px, for keyboard focus; it holds 3:1 on every surface.
- **Do** theme the browser's own surfaces: selection (paddy at 26%), caret and accent-color (paddy), placeholder (muted), scrollbar, autofill, Leaflet controls and popups.
- **Do** give Bangla looser line height and lift its small text.
- **Do** keep every touch target at least 44px.

### Don't:
- **Don't** use turmeric outside the AI estimate.
- **Don't** use pills for actions or status; actions are 10px rounded rectangles, status is a 6px squared tag.
- **Don't** put a bordered card inside a bordered panel.
- **Don't** put an eyebrow or kicker above a heading.
- **Don't** leave a browser surface in its default styling.
- **Don't** lift a surface with a shadow at rest unless it floats (the home search card, the map rail, map tags).
- **Don't** add a second authored animation; new motion is a 150 to 250 ms state change and turns off under reduced motion.
- **Don't** add a hex outside the pinned palette.
