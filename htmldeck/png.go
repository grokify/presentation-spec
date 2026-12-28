package htmldeck

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/chromedp/chromedp"
)

// ToPNGs converts an HTML deck (per the deck-pdf/v1 contract) into one PNG
// per `.deck-page` element, in page order.
func ToPNGs(ctx context.Context, opts Options) ([][]byte, error) {
	var shots [][]byte
	err := withBrowser(ctx, opts, func(taskCtx context.Context, baseURL string) error {
		if err := prepareDeck(taskCtx, baseURL, opts); err != nil {
			return err
		}
		n, err := pageCount(taskCtx)
		if err != nil {
			return err
		}

		shots = make([][]byte, n)
		for i := 1; i <= n; i++ {
			sel := fmt.Sprintf(`[data-deck-page="%d"]`, i)
			var buf []byte
			if err := chromedp.Run(taskCtx, chromedp.Screenshot(sel, &buf, chromedp.NodeVisible, chromedp.ByQuery)); err != nil {
				return fmt.Errorf("failed to screenshot page %d (%s): %w", i, sel, err)
			}
			shots[i-1] = buf
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("htmldeck: %w", err)
	}
	return shots, nil
}

// ToPNGFiles is ToPNGs plus writing each page to outDir as
// slide-01.png, slide-02.png, ... (zero-padded to the deck's page count).
func ToPNGFiles(ctx context.Context, opts Options, outDir string) ([]string, error) {
	shots, err := ToPNGs(ctx, opts)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, fmt.Errorf("htmldeck: failed to create output directory %q: %w", outDir, err)
	}

	width := len(fmt.Sprintf("%d", len(shots)))
	if width < 2 {
		width = 2
	}
	paths := make([]string, len(shots))
	for i, data := range shots {
		name := fmt.Sprintf("slide-%0*d.png", width, i+1)
		p := filepath.Join(outDir, name)
		if err := os.WriteFile(p, data, 0o644); err != nil { //nolint:gosec // image output needs to be readable
			return nil, fmt.Errorf("htmldeck: failed to write %q: %w", p, err)
		}
		paths[i] = p
	}
	return paths, nil
}
