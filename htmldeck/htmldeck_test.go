package htmldeck_test

import (
	"context"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/grokify/presentation-spec/htmldeck"
	"github.com/pdfcpu/pdfcpu/pkg/api"
)

// fixtureHTML implements the deck-pdf/v1 contract with two slides sized
// 400x300, one of which deliberately overflows its page height so the
// fit-to-page scaling path gets exercised too.
const fixtureHTML = `<!doctype html>
<html><head><meta charset="utf-8">
<style>
  body { margin: 0; font-family: sans-serif; }
  .deck-page { width: 400px; height: 300px; box-sizing: border-box; overflow: hidden; position: relative; }
  .deck-page-content { padding: 16px; box-sizing: border-box; }
</style>
</head>
<body>
<div id="root"></div>
<script>
  window.__deckMeta = { width: 400, height: 300, pageCount: 2 }
  var root = document.getElementById('root')
  if (new URLSearchParams(location.search).has('print')) {
    root.innerHTML =
      '<div class="deck-page" data-deck-page="1">' +
        '<div class="deck-page-content"><h1>Slide One</h1><p>Fits fine.</p></div>' +
      '</div>' +
      '<div class="deck-page" data-deck-page="2">' +
        '<div class="deck-page-content"><h1>Slide Two</h1>' +
        '<p style="height:600px">Deliberately taller than the 300px page, to exercise fit-to-page scaling.</p></div>' +
      '</div>'
  }
  window.__deckReady = true
</script>
</body></html>`

// requireBrowser skips the test if no usable Chrome/Chromium is reachable,
// so this suite degrades gracefully on a machine without a browser installed
// rather than failing CI outright.
func requireBrowser(t *testing.T) {
	t.Helper()
	once.Do(func() {
		// Mirror the exact allocator options withBrowser uses in production
		// (bare NewContext with no flags is flakier to launch in some sandboxes).
		allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(),
			append(chromedp.DefaultExecAllocatorOptions[:],
				chromedp.Flag("disable-gpu", true),
				chromedp.Flag("no-sandbox", true),
				chromedp.Flag("disable-dev-shm-usage", true),
			)...,
		)
		defer cancelAlloc()
		ctx, cancel := chromedp.NewContext(allocCtx)
		defer cancel()
		ctx, cancelTimeout := context.WithTimeout(ctx, 15*time.Second)
		defer cancelTimeout()
		browserErr = chromedp.Run(ctx, chromedp.Navigate("about:blank"))
	})
	if browserErr != nil {
		t.Skipf("skipping: no headless Chrome/Chromium reachable: %v", browserErr)
	}
}

var (
	once       sync.Once
	browserErr error
)

func writeFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(fixtureHTML), 0o600); err != nil {
		t.Fatalf("failed to write fixture: %v", err)
	}
	return dir
}

// writeManyPagesFixture writes a deck-pdf/v1 fixture with n plain 400x300
// pages. Used by TestToPDF_ManyPages to regression-test against a real bug:
// printing the whole document in one Page.printToPDF call, paginated purely
// via CSS `break-after: page`, silently truncated any deck beyond 8 pages in
// the headless Chrome build this was developed against — reproducible even
// with a trivial fixture like this one, with no framework or diagram library
// involved. ToPDF works around it by printing one .deck-page at a time and
// merging the results (see the doc comment on ToPDF), so this test exists to
// make sure that workaround doesn't regress.
func writeManyPagesFixture(t *testing.T, n int) string {
	t.Helper()
	var pages strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&pages, `<div class="deck-page" data-deck-page="%d"><div class="deck-page-content"><h1>Page %d</h1></div></div>`, i, i)
	}
	html := fmt.Sprintf(`<!doctype html><html><head><meta charset="utf-8">
<style>
  body { margin: 0; }
  .deck-page { width: 400px; height: 300px; box-sizing: border-box; }
  .deck-page-content { padding: 16px; box-sizing: border-box; }
</style></head><body>
%s
<script>window.__deckReady = true</script>
</body></html>`, pages.String())

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(html), 0o600); err != nil {
		t.Fatalf("failed to write fixture: %v", err)
	}
	return dir
}

func TestToPDF(t *testing.T) {
	requireBrowser(t)
	dist := writeFixture(t)
	out := filepath.Join(t.TempDir(), "deck.pdf")

	var scaled []int
	opts := htmldeck.Options{
		Dist:    dist,
		Timeout: 30 * time.Second,
		OnPageScaled: func(page int, needPx, havePx, scale float64) {
			scaled = append(scaled, page)
		},
	}
	if err := htmldeck.ToPDF(context.Background(), opts, out); err != nil {
		t.Fatalf("ToPDF failed: %v", err)
	}

	data, err := os.ReadFile(out) //nolint:gosec // test-controlled path
	if err != nil {
		t.Fatalf("failed to read output PDF: %v", err)
	}
	if !strings.HasPrefix(string(data), "%PDF-") {
		t.Fatalf("output does not look like a PDF (missing %%PDF- header)")
	}
	if len(data) < 200 {
		t.Fatalf("output PDF suspiciously small: %d bytes", len(data))
	}
	if len(scaled) != 1 || scaled[0] != 2 {
		t.Fatalf("expected only page 2 (the overflowing slide) to be scaled, got %v", scaled)
	}
}

// TestToPDF_ManyPages guards against the truncation regression described in
// writeManyPagesFixture: it uses more than 8 pages specifically, since that
// was the exact threshold the underlying bug started truncating at.
func TestToPDF_ManyPages(t *testing.T) {
	requireBrowser(t)
	const want = 12
	dist := writeManyPagesFixture(t, want)
	out := filepath.Join(t.TempDir(), "deck.pdf")

	if err := htmldeck.ToPDF(context.Background(), htmldeck.Options{
		Dist:    dist,
		Timeout: 60 * time.Second,
	}, out); err != nil {
		t.Fatalf("ToPDF failed: %v", err)
	}

	got, err := api.PageCountFile(context.Background(), out)
	if err != nil {
		t.Fatalf("failed to read page count of output PDF: %v", err)
	}
	if got != want {
		t.Fatalf("expected %d pages, got %d", want, got)
	}
}

func TestToPNGFiles(t *testing.T) {
	requireBrowser(t)
	dist := writeFixture(t)
	outDir := t.TempDir()

	paths, err := htmldeck.ToPNGFiles(context.Background(), htmldeck.Options{
		Dist:    dist,
		Timeout: 30 * time.Second,
	}, outDir)
	if err != nil {
		t.Fatalf("ToPNGFiles failed: %v", err)
	}
	if len(paths) != 2 {
		t.Fatalf("expected 2 PNG files, got %d", len(paths))
	}

	for i, p := range paths {
		f, err := os.Open(p) //nolint:gosec // test-controlled path
		if err != nil {
			t.Fatalf("failed to open %q: %v", p, err)
		}
		cfg, err := png.DecodeConfig(f)
		_ = f.Close()
		if err != nil {
			t.Fatalf("failed to decode PNG %q: %v", p, err)
		}
		if cfg.Width != 400 || cfg.Height != 300 {
			t.Errorf("slide %d: expected 400x300, got %dx%d", i+1, cfg.Width, cfg.Height)
		}
	}
}

// TestToPDF_MissingReadySignal verifies that a deck which never sets
// window.__deckReady fails fast with a clear error instead of hanging until
// the outer context is canceled by the caller.
func TestToPDF_MissingReadySignal(t *testing.T) {
	requireBrowser(t)
	dir := t.TempDir()
	notReadyHTML := `<!doctype html><html><body>` +
		`<div class="deck-page" data-deck-page="1"><div class="deck-page-content">Never ready</div></div>` +
		`</body></html>` // no window.__deckReady = true
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(notReadyHTML), 0o600); err != nil {
		t.Fatalf("failed to write fixture: %v", err)
	}

	start := time.Now()
	err := htmldeck.ToPDF(context.Background(), htmldeck.Options{
		Dist:    dir,
		Timeout: 3 * time.Second,
	}, filepath.Join(t.TempDir(), "deck.pdf"))
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected an error when the deck never signals __deckReady")
	}
	if elapsed > 10*time.Second {
		t.Fatalf("ToPDF took %s to fail; Options.Timeout should have bounded it near 3s", elapsed)
	}
}
