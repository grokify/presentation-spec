package htmldeck

import (
	"context"
	"fmt"

	"github.com/chromedp/chromedp"
)

// withBrowser launches a headless Chrome instance scoped to opts.Timeout,
// serves opts.Dist (or points at opts.URL), and runs fn against the
// resulting task context. It is the shared setup behind ToPDF and ToPNGs so
// the two formats can never drift in how the browser is configured.
func withBrowser(ctx context.Context, opts Options, fn func(taskCtx context.Context, baseURL string) error) (err error) {
	baseURL, stop, err := resolveBaseURL(opts)
	if err != nil {
		return err
	}
	defer func() {
		if stopErr := stop(context.Background()); stopErr != nil && err == nil {
			err = fmt.Errorf("failed to stop deck server: %w", stopErr)
		}
	}()

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx,
		append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.Flag("disable-gpu", true),
			chromedp.Flag("no-sandbox", true),
			chromedp.Flag("disable-dev-shm-usage", true),
		)...,
	)
	defer cancelAlloc()

	taskCtx, cancelTask := chromedp.NewContext(allocCtx)
	defer cancelTask()

	// The first chromedp call starts the browser, which then lives as long as
	// that call's context. Start it before deriving the timeout so the
	// deadline bounds the conversion, not the browser's lifetime.
	if err := chromedp.Do(taskCtx); err != nil {
		return fmt.Errorf("failed to start Chrome: %w", err)
	}

	taskCtx, cancelTimeout := context.WithTimeout(taskCtx, opts.timeout())
	defer cancelTimeout()

	return fn(taskCtx, baseURL)
}

// step adapts an action that returns a value into a step for chromedp.Do,
// for actions whose value the caller does not need (the error is kept).
func step[T any](a chromedp.Action[T]) chromedp.Action[chromedp.Void] {
	return func(ctx context.Context, t *chromedp.Target) (chromedp.Void, error) {
		if _, err := a(ctx, t); err != nil {
			return chromedp.Void{}, err
		}
		return chromedp.Void{}, nil
	}
}
