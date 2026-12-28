package htmldeck

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

// meta mirrors the optional window.__deckMeta a deck may expose per the
// deck-pdf/v1 contract, so page size doesn't have to be passed on the CLI.
type meta struct {
	Width     float64 `json:"width"`
	Height    float64 `json:"height"`
	PageCount int     `json:"pageCount"`
}

// pageSize resolves the effective page size: explicit Options win, otherwise
// the deck's own __deckMeta, otherwise the deck-pdf/v1 default of 1280x720.
// It cannot itself fail: __deckMeta is optional per the contract, so a
// missing or malformed value is intentionally ignored below and just falls
// through to the default rather than failing the whole conversion.
func pageSize(ctx context.Context, opts Options) (width, height float64) {
	if opts.Width > 0 && opts.Height > 0 {
		return float64(opts.Width), float64(opts.Height)
	}

	var m meta
	_ = chromedp.Run(ctx, chromedp.Evaluate(`window.__deckMeta || {}`, &m)) //nolint:errcheck // __deckMeta is optional; see doc comment

	width = float64(opts.Width)
	if width == 0 {
		width = m.Width
	}
	height = float64(opts.Height)
	if height == 0 {
		height = m.Height
	}
	if width == 0 || height == 0 {
		width, height = 1280, 720
	}
	return width, height
}

// navigateAndWaitReady emulates a generously sized desktop viewport (so a
// deck's own responsive/mobile CSS breakpoints never engage regardless of
// its declared page size), loads baseURL+"?print", waits for the deck to
// signal window.__deckReady per the deck-pdf/v1 contract, and waits for web
// fonts. It does not know anything about a specific deck's diagram library
// or framework — that is precisely what the __deckReady signal delegates
// back to the deck itself.
//
// readyTimeout bounds the readiness poll specifically. chromedp.Poll has its
// own internal default timeout (30s) entirely independent of the caller's
// context deadline, so without passing this explicitly, a deck that
// genuinely needs longer than 30s to signal ready (a heavy bundle, several
// diagrams) would fail here even with a generous Options.Timeout — the
// documented "Timeout bounds the whole conversion" would silently not be
// true for this specific step.
func navigateAndWaitReady(ctx context.Context, baseURL string, readyTimeout time.Duration) error {
	printURL := baseURL + "/?print"
	return chromedp.Run(ctx,
		chromedp.EmulateViewport(1440, 1000),
		chromedp.Navigate(printURL),
		chromedp.WaitReady("body"),
		chromedp.Poll(`window.__deckReady === true`, nil, chromedp.WithPollingTimeout(readyTimeout)),
		chromedp.ActionFunc(func(ctx context.Context) error {
			var ignored bool
			awaitPromise := func(p *runtime.EvaluateParams) *runtime.EvaluateParams {
				return p.WithAwaitPromise(true)
			}
			// document.fonts is undefined in some non-browser test shims but
			// present in every real Chrome target; guard defensively anyway.
			return chromedp.Evaluate(`
				(async () => {
					if (window.document && document.fonts && document.fonts.ready) {
						await document.fonts.ready
					}
					return true
				})()`, &ignored, awaitPromise).Do(ctx)
		}),
	)
}

// pageCount returns how many .deck-page elements the print view rendered.
func pageCount(ctx context.Context) (int, error) {
	var n int
	if err := chromedp.Run(ctx, chromedp.Evaluate(`document.querySelectorAll('.deck-page').length`, &n)); err != nil {
		return 0, fmt.Errorf("htmldeck: failed to count .deck-page elements: %w", err)
	}
	if n == 0 {
		return 0, fmt.Errorf("htmldeck: no .deck-page elements found — does the deck implement the deck-pdf/v1 print contract?")
	}
	return n, nil
}

// fitPagesToSize scales down, in place, the content of any .deck-page whose
// content overflows the declared page height, per the deck-pdf/v1 contract:
// each .deck-page's single content wrapper carries the deck-page-content
// class and is the element htmldeck is allowed to transform-scale. Pages
// that already fit are left untouched. Returns one report entry per page.
func fitPagesToSize(ctx context.Context, height float64, minScale float64) ([]scaleReport, error) {
	var reports []scaleReport
	script := fmt.Sprintf(`
		(function () {
			const have = %f
			const minScale = %f
			return [...document.querySelectorAll('.deck-page')].map((pg, i) => {
				const content = pg.querySelector('.deck-page-content') || pg.firstElementChild
				if (!content) return { page: i + 1, need: 0, have, scale: 1 }
				const prevJustify = content.style.justifyContent
				content.style.justifyContent = 'flex-start'
				const need = content.scrollHeight
				content.style.justifyContent = prevJustify
				let scale = 1
				if (need > have) {
					scale = Math.max(minScale, have / need)
					content.style.width = (100 / scale) + '%%'
					content.style.height = (100 / scale) + '%%'
					content.style.transform = 'scale(' + scale + ')'
					content.style.transformOrigin = 'top left'
				}
				return { page: i + 1, need, have, scale }
			})
		})()`, height, minScale)

	if err := chromedp.Run(ctx, chromedp.Evaluate(script, &reports)); err != nil {
		return nil, fmt.Errorf("htmldeck: failed to measure/scale .deck-page content: %w", err)
	}
	return reports, nil
}

type scaleReport struct {
	Page  int     `json:"page"`
	Need  float64 `json:"need"`
	Have  float64 `json:"have"`
	Scale float64 `json:"scale"`
}

func reportScaling(reports []scaleReport, onScaled func(page int, need, have, scale float64)) {
	if onScaled == nil {
		return
	}
	for _, r := range reports {
		if r.Scale < 1 {
			onScaled(r.Page, r.Need, r.Have, r.Scale)
		}
	}
}
