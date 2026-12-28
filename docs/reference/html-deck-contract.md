# The deck-pdf/v1 HTML deck contract

`htmldeck` converts an HTML presentation — a hand-authored React/Vite app, a
plain static site, or presentation-spec's own `templ` output — into a PDF or a
per-slide PNG sequence, deterministically, using headless Chrome.

It does this without knowing anything about the deck's internals: no
framework detection, no hardcoded CSS selectors for a particular diagramming
library, no guessing when async rendering has finished. Instead, any deck
that wants to be convertible implements a small contract, described here.
`htmldeck` only ever depends on this contract, never on how a specific deck
is built.

The contract was developed against a Vite/React deck that uses it to
produce both an interactive, keyboard-navigable presentation and a
print-perfect PDF from the same source.

## Why a contract instead of scraping the interactive view

A deck's interactive view is built for a browser window: one slide visible at
a time, arrow-key navigation, CSS that fills whatever viewport it's given.
None of that translates to a fixed-size, paginated PDF. Rather than have the
exporter guess at page boundaries or hardcode "wait 2 seconds and hope," the
deck renders a *second*, print-specific view — every slide laid out as its
own fixed-size page, with an explicit, deck-owned signal for when it's safe
to capture. The exporter is generic; the deck is the only thing that knows
when its own diagrams, fonts, or images have actually finished rendering.

## The contract

A conforming deck:

1. **Recognizes a `?print` query parameter** and, when present, renders a
   print view instead of (or in addition to) its normal interactive view.

2. **Renders one `.deck-page` element per slide**, each a fixed pixel size
   (not a percentage of the viewport), in document order:

   ```html
   <div class="deck-page" data-deck-page="1">
     <div class="deck-page-content">
       <!-- slide content -->
     </div>
   </div>
   ```

   - `class="deck-page"` marks the element as one page/slide. `htmldeck`
     counts these to determine the page count, and PNG export screenshots
     each one individually.
   - `data-deck-page="N"` is a 1-indexed, stable identifier `htmldeck` uses
     to select and order elements — required, since class selectors alone
     don't guarantee order under `querySelectorAll` once frameworks
     reorder DOM nodes.
   - Give each page exactly one **content wrapper** carrying
     `deck-page-content`. If a slide's content is taller than the page, this
     is the element `htmldeck` is allowed to scale down to fit — see
     [Fit-to-page scaling](#fit-to-page-scaling) below.

3. **Sets `window.__deckReady = true`** once the print view has finished all
   asynchronous rendering — diagrams, web fonts, images, anything that
   doesn't exist on first paint. `htmldeck` polls for this and will time out
   (per `Options.Timeout`, default 60s) with a clear error if it's never set,
   rather than silently producing a page with missing diagrams.

   ```js
   useEffect(() => {
     Promise.all([...diagramRenderPromises, document.fonts.ready]).then(() => {
       window.__deckReady = true
     })
   }, [])
   ```

4. **Optionally exposes `window.__deckMeta`** so callers don't need to pass
   `--width`/`--height` on every invocation:

   ```js
   window.__deckMeta = { width: 1280, height: 720, pageCount: slides.length }
   ```

   `Options.Width`/`Options.Height` (or `--width`/`--height` on the CLI)
   always take precedence when set; `__deckMeta` is the fallback; the
   ultimate default is 1280×720.

5. **Uses relative asset paths** (e.g. Vite's `base: './'`), so the built
   `dist/` directory works when served from an arbitrary local path —
   `htmldeck` serves it on a throwaway `127.0.0.1` port, not from the path it
   might eventually be deployed to.

## Print CSS baseline

A print view built this way typically wants:

```css
@page { size: 1280px 720px; margin: 0; }

.deck-page {
  position: relative;
  width: 1280px;
  height: 720px;
  overflow: hidden;
  break-after: page;   /* one .deck-page per PDF page */
}
.deck-page:last-child { break-after: auto; }

.deck-page-content {
  position: absolute;
  inset: 0;
  padding: 2rem 3rem;
}
```

`htmldeck`'s PDF export passes `preferCSSPageSize: true` to Chrome, so the
`@page` rule's size is authoritative — set it to match your `.deck-page`
dimensions (or whatever `Options`/`__deckMeta` declare).

## Fit-to-page scaling

Content that's a little too tall for its page (a dense table, an extra
bullet) is common enough that `htmldeck` handles it rather than requiring
every deck to get every slide pixel-perfect. Before capturing, it measures
each `.deck-page-content`'s natural height; if it exceeds the page height, it
applies a CSS `transform: scale(...)` to shrink that one slide's content
down to fit, down to `Options.MinScale` (default `0.7`). Slides that fit
already are left untouched.

`Options.OnPageScaled` (and the CLI's stderr output) reports every slide that
needed scaling, with the scale factor applied — treat any slide hitting the
`MinScale` floor as a signal to trim its content rather than let it render
uncomfortably small.

## What the contract deliberately leaves out

- **Voiceover/narration text for video generation.** A future integration
  (e.g. with [videoascode](https://github.com/grokify/videoascode)) is
  expected to source per-slide narration from a companion JSON transcript
  file, the same format videoascode already uses for Marp decks — not from a
  new in-page convention. This keeps the contract focused on *rendering*,
  and keeps narration reusable across renderers.
- **Speaker notes, themes, animations.** Out of scope for a static PDF/PNG
  export; a deck can have these in its interactive view without any effect
  on the print view.

## Reference

- Package: [`htmldeck`](../../htmldeck)
- CLI: [`cmd/deckpdf`](../../cmd/deckpdf) — `deckpdf pdf --dist ./dist -o out.pdf`, `deckpdf png --dist ./dist -o ./slides/`
- Satisfying this contract is necessary but not sufficient for a reliable
  export — see [Authoring Decks for Reliable Export](../guides/authoring-for-export.md)
  for the authoring habits (responsive breakpoints, viewport units,
  animations, readiness completeness) that determine whether the export
  actually matches what you see on screen.
