// Package htmldeck converts a built HTML presentation — a static site such as
// a React/Vite production build — into a PDF or a per-slide PNG sequence,
// using headless Chrome via chromedp.
//
// Unlike [github.com/grokify/presentation-spec/templ], which renders
// presentation-spec's own PresentationSpec IR, htmldeck works against *any*
// HTML deck that implements the "deck-pdf/v1" contract described in
// docs/reference/html-deck-contract.md: a `?print` view that lays every slide
// out as a fixed-size `.deck-page` element and signals completion via
// `window.__deckReady`. This lets a hand-authored React/Vite presentation be
// converted deterministically, without htmldeck knowing anything about the
// deck's internals (diagram libraries, fonts, frameworks).
package htmldeck

import "time"

// Options configures a conversion. Dist and URL are mutually exclusive: set
// Dist to serve a local static build directory for the duration of the call,
// or URL to point at an already-running server (e.g. a dev server during
// iteration). Either way the target is expected to serve the deck at that
// root and respond to the `?print` query parameter per the deck-pdf/v1
// contract.
type Options struct {
	// Dist is a local directory to serve over HTTP for the duration of the
	// conversion (e.g. a Vite `dist/` build). Mutually exclusive with URL.
	Dist string

	// URL is the base URL of an already-running server hosting the deck.
	// Mutually exclusive with Dist. "?print" is appended automatically.
	URL string

	// Width and Height are the expected page size in CSS pixels. They should
	// match the deck's own `.deck-page` size; if zero, htmldeck reads them
	// from the deck's `window.__deckMeta` instead (see the contract doc).
	Width  int
	Height int

	// MinScale is the smallest fit-to-page scale htmldeck will apply to a
	// slide whose content overflows its declared page size, before giving up
	// and leaving the overflow (clipped by the page's own `overflow: hidden`).
	// Zero uses the default of 0.7.
	MinScale float64

	// Timeout bounds the whole conversion (navigation, readiness wait, font
	// loading, and the print/screenshot calls). Zero uses a 60s default.
	Timeout time.Duration

	// OnPageScaled, if set, is called once per slide that needed to be
	// scaled down to fit its page, so callers can surface a "slide N is
	// tight, consider trimming content" diagnostic the way the export
	// pipeline that preceded this package did.
	OnPageScaled func(page int, needPx, havePx float64, scale float64)
}

const (
	defaultMinScale = 0.7
	defaultTimeout  = 60 * time.Second
)

func (o Options) minScale() float64 {
	if o.MinScale > 0 {
		return o.MinScale
	}
	return defaultMinScale
}

func (o Options) timeout() time.Duration {
	if o.Timeout > 0 {
		return o.Timeout
	}
	return defaultTimeout
}
