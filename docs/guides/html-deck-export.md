# Converting HTML Decks to PDF

This guide walks through taking an existing HTML presentation — a
hand-authored React/Vite app, a plain static site, anything — and making it
convertible to a print-perfect PDF (or a per-slide PNG sequence) with the
`deckpdf` CLI.

If your deck is already built from presentation-spec's own `PresentationSpec`
JSON, you don't need any of this: use `render --format pdf` instead (see the
[CLI Reference](../getting-started/cli.md)). This guide is for decks that
aren't.

For the full technical contract this guide implements a minimal version of,
see the [HTML Deck Contract reference](../reference/html-deck-contract.md).

## 1. Add a print view

Your deck almost certainly has an interactive view built for a browser
window — one slide visible at a time. That view doesn't translate to a
paginated PDF, so add a second view, triggered by a `?print` query
parameter, that lays every slide out as its own fixed-size page:

```html
<style>
  @page { size: 1280px 720px; margin: 0; }

  .deck-page {
    position: relative;
    width: 1280px;
    height: 720px;
    overflow: hidden;
    break-after: page;
  }
  .deck-page:last-child { break-after: auto; }
</style>
```

```js
const isPrint = new URLSearchParams(location.search).has('print')
```

In a framework, this is usually a second top-level component that maps over
your existing slide list and renders each one inside a `.deck-page` wrapper,
rather than the single-slide-at-a-time view:

```jsx
function PrintView({ slides }) {
  return slides.map((Slide, i) => (
    <div className="deck-page" data-deck-page={i + 1} key={i}>
      <Slide />
    </div>
  ))
}
```

The `data-deck-page="N"` attribute (1-indexed) is required — `deckpdf` uses
it to select and order pages reliably, since class selectors alone don't
guarantee order once a framework reorders DOM nodes.

## 2. Signal when the deck is ready

`deckpdf` doesn't know anything about your diagram library, web fonts, or
images — it can't guess when it's safe to capture. Your deck tells it, by
setting `window.__deckReady = true` once everything has actually finished
rendering:

```js
useEffect(() => {
  Promise.all([
    document.fonts.ready,
    ...myDiagramRenderPromises, // however your deck tracks async rendering
  ]).then(() => {
    window.__deckReady = true
  })
}, [])
```

If your deck has nothing async to wait for, set it immediately — but still
set it. `deckpdf` polls for this signal and fails with a clear error if it's
never set, rather than guessing and possibly capturing an incomplete page.

## 3. Build and convert

```bash
# Build your deck however you normally do (e.g. a Vite production build)
npm run build

# Convert the build output to a PDF
go run github.com/grokify/presentation-spec/cmd/deckpdf@latest pdf \
  --dist ./dist -o presentation.pdf

# Or to one PNG per slide
go run github.com/grokify/presentation-spec/cmd/deckpdf@latest png \
  --dist ./dist -o ./slides/
```

`--dist` serves the given directory over a throwaway local port for the
duration of the conversion — your build's asset paths should be relative
(e.g. Vite's `base: './'`) so this works regardless of where it's served
from.

## 4. Fix any slide that doesn't fit

If a slide's content is taller than its declared page size, `deckpdf` scales
it down to fit automatically and prints a warning:

```
slide 9: content 840px > 720px, scaled to 0.86
```

A scale factor close to 1.0 is nothing to worry about. If a slide hits the
scaling floor (`--min-scale`, default 0.7) the warning says so explicitly —
treat that as a signal to trim the slide's content rather than ship it
uncomfortably small:

```
slide 10: content 1020px > 720px, scaled to 0.71  <-- still tight, trim content
```

## Check for common mistakes

Before troubleshooting a specific failure, run:

```bash
deckpdf lint --dist ./dist
```

It checks the deck's print view for several of the patterns in
[Authoring Decks for Reliable Export](authoring-for-export.md) automatically
— a responsive breakpoint that might misfire during export, viewport-relative
units, an animation still running at readiness, an image that hadn't
finished loading, and a missing print-color-adjust rule.

## Troubleshooting

**"no .deck-page elements found"** — `deckpdf` navigated to `?print`
successfully but found nothing to capture. Double-check your print view
actually renders when that query parameter is present, and that it uses the
`deck-page` class name exactly.

**Timed out waiting for readiness** — `window.__deckReady` was never set.
Add logging around whatever sets it to confirm it actually runs, and check
`--timeout` is generous enough for your deck's diagrams/fonts to finish
loading (default 60s).

**A layout looks different in the PDF than on screen** — the most common
cause is a responsive/mobile CSS breakpoint firing in the PDF that doesn't
fire on screen or in a PNG export. Print-specific pagination in headless
Chrome doesn't always evaluate media queries against the same width you
emulate for on-screen rendering. Pin the desktop layout explicitly for your
print view rather than relying on the breakpoint not firing, e.g.:

```css
html.print-mode .my-row-layout { flex-direction: row; }
```

using a selector specific enough to beat the breakpoint regardless of
whether it (incorrectly) matches during PDF generation.

For this and other gaps between "looks right on screen" and "exports
correctly" — animations, viewport units, async assets not covered by your
readiness check — see
[Authoring Decks for Reliable Export](authoring-for-export.md).
