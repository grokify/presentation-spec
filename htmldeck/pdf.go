package htmldeck

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// ToPDF converts an HTML deck (per the deck-pdf/v1 contract) into a PDF,
// one page per `.deck-page` element, and writes it to outputPath.
//
// Each page is printed individually (with its sibling .deck-page elements
// temporarily hidden) and the results are merged, rather than relying on a
// single Page.printToPDF call over the whole document paginated via CSS
// `break-after: page`. At the time this was written, that single-call
// approach silently truncated decks beyond a handful of pages in headless
// Chrome — reproducible even with a trivial fixture with no framework or
// diagram library involved — while printing one page at a time and merging
// was reliable at every page count tested. This also sidesteps needing
// Chrome's print pagination to agree with the deck's own .deck-page
// boundaries at all.
func ToPDF(ctx context.Context, opts Options, outputPath string) error {
	var pagePDFs [][]byte
	err := withBrowser(ctx, opts, func(taskCtx context.Context, baseURL string) error {
		if err := prepareDeck(taskCtx, baseURL, opts); err != nil {
			return err
		}
		n, err := pageCount(taskCtx)
		if err != nil {
			return err
		}

		pagePDFs = make([][]byte, n)
		for i := 0; i < n; i++ {
			data, err := printSinglePage(taskCtx, i)
			if err != nil {
				return fmt.Errorf("failed to print page %d of %d: %w", i+1, n, err)
			}
			pagePDFs[i] = data
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("htmldeck: %w", err)
	}

	merged, err := mergePDFs(pagePDFs)
	if err != nil {
		return fmt.Errorf("htmldeck: failed to merge %d page(s) into one PDF: %w", len(pagePDFs), err)
	}

	if dir := filepath.Dir(outputPath); dir != "." {
		if mkErr := os.MkdirAll(dir, 0o755); mkErr != nil {
			return fmt.Errorf("htmldeck: failed to create output directory %q: %w", dir, mkErr)
		}
	}
	if err := os.WriteFile(outputPath, merged, 0o644); err != nil { //nolint:gosec // PDF output needs to be readable
		return fmt.Errorf("htmldeck: failed to write %q: %w", outputPath, err)
	}
	return nil
}

// printSinglePage hides every `.deck-page` except the one at index i (0-based)
// and prints exactly that page, then restores visibility. Printing one page
// at a time avoids relying on Chrome's own CSS-driven multi-page pagination
// — see the ToPDF doc comment for why.
func printSinglePage(ctx context.Context, i int) (_ []byte, err error) {
	showOnly := fmt.Sprintf(`
		document.querySelectorAll('.deck-page').forEach((el, idx) => {
			el.style.display = (idx === %d) ? '' : 'none'
		}); true`, i)
	restore := `document.querySelectorAll('.deck-page').forEach((el) => { el.style.display = '' }); true`

	var ok bool
	if err := chromedp.Run(ctx, chromedp.Evaluate(showOnly, &ok)); err != nil {
		return nil, fmt.Errorf("failed to isolate page for printing: %w", err)
	}
	defer func() {
		if restoreErr := chromedp.Run(ctx, chromedp.Evaluate(restore, &ok)); restoreErr != nil && err == nil {
			err = fmt.Errorf("failed to restore page visibility: %w", restoreErr)
		}
	}()

	var data []byte
	err = chromedp.Run(ctx, chromedp.ActionFunc(func(ctx context.Context) error {
		d, _, printErr := page.PrintToPDF().
			WithPreferCSSPageSize(true).
			WithPrintBackground(true).
			WithMarginTop(0).
			WithMarginBottom(0).
			WithMarginLeft(0).
			WithMarginRight(0).
			Do(ctx)
		data = d
		return printErr
	}))
	if err != nil {
		return nil, err
	}
	return data, nil
}

// mergePDFs concatenates single-page PDFs (in order) into one PDF.
func mergePDFs(pages [][]byte) ([]byte, error) {
	if len(pages) == 1 {
		return pages[0], nil
	}
	readers := make([]io.ReadSeeker, len(pages))
	for i, p := range pages {
		readers[i] = bytes.NewReader(p)
	}
	var out bytes.Buffer
	if err := api.MergeRaw(context.Background(), readers, &out, false, model.NewDefaultConfiguration()); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// prepareDeck navigates to the deck's print view, waits for it to signal
// readiness, and scales any overflowing slide to fit its declared page
// height. It is shared by ToPDF and ToPNGs so both formats apply the exact
// same layout; neither currently needs the resolved page size back (PDF
// pages are sized per the deck's own `@page` CSS rule, and PNG capture reads
// each element's own bounding box), so this only returns an error.
func prepareDeck(ctx context.Context, baseURL string, opts Options) error {
	if err := navigateAndWaitReady(ctx, baseURL, opts.timeout()); err != nil {
		return err
	}
	_, height := pageSize(ctx, opts)
	reports, err := fitPagesToSize(ctx, height, opts.minScale())
	if err != nil {
		return err
	}
	reportScaling(reports, opts.OnPageScaled)
	return nil
}
