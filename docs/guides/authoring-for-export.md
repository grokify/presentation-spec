# Authoring Decks for Reliable Export

The [HTML Deck Contract](../reference/html-deck-contract.md) and the
[export guide](html-deck-export.md) cover the *mechanics* of making a deck
convertible: fixed-size pages, a readiness signal, a `?print` view. Neither
covers something just as important: **a deck that looks correct in a browser
is not guaranteed to convert correctly.** The interactive view and the export
path (`Page.printToPDF`, and to a lesser extent a plain screenshot) are
different rendering contexts with different rules, and the export path fails
*silently* rather than throwing an error — a slide can render wrong in the
PDF with nothing in your terminal to tell you so.

This guide is the list of authoring habits that avoid that gap, each drawn
from a real failure, not a hypothetical one. `deckpdf lint` checks several of
these automatically against your deck's live rendered state — see
[the lint command](../getting-started/cli.md#lint) — but it doesn't catch
everything here, so read on regardless.

## Why this is a real risk, not a theoretical one

Two bugs surfaced while building a Vite/React deck against this contract,
neither visible from looking at the deck in a browser:

- **A print-pagination bug in headless Chrome** silently truncated a
  17-slide PDF to 8 pages. Reproducible with a trivial fixture — no
  framework, no diagrams, nothing deck-specific. `htmldeck` works around it
  (see the [v0.2.0 release notes](../releases/v0.2.0.md)), but it's a sharp
  reminder that the print pipeline has its own failure modes independent of
  anything you write.
- **A CSS media query fired in the PDF but not on screen.** A responsive
  `@media (max-width: 900px)` breakpoint — meant for phone-width browsers —
  incorrectly engaged during `Page.printToPDF`, even though the page being
  printed was a fixed 1280px wide and the on-screen view (and even a PNG
  screenshot of the same view) rendered it correctly. A layout that had been
  visually verified in the browser was wrong specifically and only in the
  PDF.

Neither of these would show up in "does the deck look right when I open it in
Chrome." Treat the exported PDF/PNGs as something you check independently,
every time — not something you can infer from the interactive view looking
right.

## Rules

### 1. Don't rely on responsive breakpoints in the print view

Any `@media (max-width: ...)` / `(min-width: ...)` query is a liability in a
print view specifically, for the reason above: Chrome's print-layout pass
does not reliably evaluate media queries against the viewport you emulate
for on-screen rendering. A `.deck-page` is always a fixed size by contract —
it never needs a responsive breakpoint at all.

Don't leave it to chance that the breakpoint won't fire. Pin the desktop
layout explicitly, with enough specificity to win regardless:

```css
/* Wrong: hopes the 900px breakpoint never (mis)fires during export */
@media (max-width: 900px) {
  .row { flex-direction: column; }
}

/* Right: unconditionally correct for the print view, regardless of
   whether the breakpoint above matches during export */
html.print-mode .row { flex-direction: row; }
```

### 2. Avoid viewport-relative units inside a `.deck-page`

`vw`, `vh`, `dvh`, `svh`, `lvh`, `vmin`, `vmax` all compute against the
*browser's* viewport — not against your fixed-size page. A `.deck-page` at a
declared 1280×720 has no relationship to whatever viewport `htmldeck` happens
to emulate for navigation. Use fixed units (`px`, `rem`) for anything inside
a page's content.

### 3. Make sure everything reaches a static end-state before `__deckReady`

A screenshot or a print is a snapshot. A CSS transition, an infinite-loop
animation, a carousel — anything still moving when the capture happens either
gets caught mid-transition or (worse) looks fine most of the time and
occasionally doesn't, depending on timing. If a slide animates on entry, make
sure that animation isn't still running by the time you set
`window.__deckReady = true`, or disable it entirely in the print view.

### 4. Don't gate content on interaction

Hover states, scroll position, click-to-reveal, accordions — nothing gets
hovered, scrolled, or clicked during export. If content only appears on
interaction, it will not appear in the PDF or PNGs at all. Anything that
must appear in the export needs to be visible in the DOM, unconditionally, in
the print view.

### 5. Include every async asset in your readiness check

It's easy to wire up `window.__deckReady` correctly for the one diagram
library your deck uses and forget something else loading asynchronously on
the same slide — a lazy-loaded `<img>`, a canvas draw, a web font. Each of
these needs to be part of what you wait on:

```js
useEffect(() => {
  Promise.all([
    document.fonts.ready,
    ...diagramRenderPromises,
    ...[...document.images].map((img) =>
      img.complete ? Promise.resolve() : new Promise((r) => (img.onload = img.onerror = r))
    ),
  ]).then(() => {
    window.__deckReady = true
  })
}, [])
```

A missing entry here doesn't error — it just means that asset is sometimes
there and sometimes isn't, depending on how fast it happened to load.

### 6. Force print-color-adjust for anything whose color matters

Chrome's default print behavior can drop background colors and adjust colors
for print in ways that look fine on screen but wrong in the PDF. Set this
explicitly for the print view rather than relying on the default:

```css
html.print-mode * {
  -webkit-print-color-adjust: exact;
  print-color-adjust: exact;
}
```

### 7. Treat auto-scaling as a safety net, not a design strategy

`htmldeck` scales down a slide's content if it overflows its page (see the
[export guide](html-deck-export.md#4-fix-any-slide-that-doesnt-fit)), and it
tells you when it had to. That's there for the occasional dense slide, not as
license to stop checking whether content actually fits. A slide that needed
heavy scaling to fit is a slide worth trimming, not a problem that's been
solved.

## Quick checklist

| Check | Why it matters |
|---|---|
| No `@media` width breakpoints affect the print view | Chrome's print pass may not evaluate them the way you expect |
| No `vw`/`vh`/`dvh`/`svh`/`vmin`/`vmax` inside `.deck-page` | These compute against the live viewport, not your fixed page size |
| No animation/transition is still running when `__deckReady` fires | A capture is a snapshot; moving content is caught mid-state |
| No content is gated on hover, scroll, or click | Nothing gets interacted with during export |
| Every async asset (images, fonts, canvas) is in the readiness check | Otherwise it's there or not depending on timing |
| `print-color-adjust: exact` is set for the print view | Backgrounds/colors can otherwise drop out silently |
| Auto-scaling is rare, not routine, across your slides | Heavy scaling is a sign to trim content, not a fix |

## Related

- [HTML Deck Contract](../reference/html-deck-contract.md) — the mechanical
  requirements (page structure, readiness signal, page size)
- [Converting HTML Decks to PDF](html-deck-export.md) — the step-by-step
  conversion walkthrough
