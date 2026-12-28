package htmldeck_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/grokify/presentation-spec/htmldeck"
)

// lintFixtureHTML deliberately trips every Lint check at once:
//   - a width-based @media query ("media-breakpoint")
//   - a `vw` unit on .hero ("viewport-units")
//   - an infinite CSS animation, so it's still running whenever queried
//     ("running-animation")
//   - an <img> pointing at /slow.png, inserted dynamically (and readiness
//     signaled immediately after, without waiting for it) so it's reliably
//     still loading when Lint runs ("incomplete-image"). It's inserted from
//     inside a window "load" handler, specifically *not* a plain top-level
//     <script> — chromedp.Navigate waits for the browser's load event,
//     which waits for every resource the parser discovers while the
//     document is still parsing, including one a synchronously-executing
//     inline <script> creates. Only a resource added after "load" has
//     already fired is guaranteed not to block navigation on this test's
//     artificial delay.
//   - no print-color-adjust rule anywhere ("print-color-adjust")
const lintFixtureHTML = `<!doctype html><html><head><meta charset="utf-8">
<style>
  body { margin: 0; }
  .deck-page { width: 400px; height: 300px; }
  @media (max-width: 900px) {
    .row { flex-direction: column; }
  }
  .hero { width: 100vw; }
  .spinner { animation: spin 10s linear infinite; }
  @keyframes spin { from { transform: rotate(0deg); } to { transform: rotate(360deg); } }
</style></head><body>
<div class="deck-page" data-deck-page="1">
  <div class="row hero spinner">content</div>
</div>
<script>
  window.addEventListener('load', function () {
    var img = document.createElement('img')
    img.src = '/slow.png'
    document.querySelector('.deck-page').appendChild(img)
    window.__deckReady = true
  })
</script>
</body></html>`

func TestLint(t *testing.T) {
	requireBrowser(t)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(lintFixtureHTML))
	})
	mux.HandleFunc("/slow.png", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second) // still "loading" when Lint runs, well within Options.Timeout below
		w.Header().Set("Content-Type", "image/png")
		// A minimal 1x1 transparent PNG; content doesn't matter for this test.
		_, _ = w.Write([]byte{
			0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
			0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
			0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
			0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
			0x42, 0x60, 0x82,
		})
	})
	srv := httptest.NewServer(mux)
	defer func() {
		srv.CloseClientConnections() // the deliberately-slow request is still in flight; drain it rather than block
		srv.Close()
	}()

	result, err := htmldeck.Lint(context.Background(), htmldeck.Options{
		URL:     srv.URL,
		Timeout: 30 * time.Second,
	})
	if err != nil {
		t.Fatalf("Lint failed: %v", err)
	}

	want := []string{"media-breakpoint", "viewport-units", "running-animation", "incomplete-image", "print-color-adjust"}
	got := map[string]bool{}
	for _, f := range result.Findings {
		got[f.Rule] = true
	}
	for _, rule := range want {
		if !got[rule] {
			t.Errorf("expected a %q finding, got findings: %+v", rule, result.Findings)
		}
	}
}

func TestLint_CleanDeck(t *testing.T) {
	requireBrowser(t)
	dir := t.TempDir()
	clean := `<!doctype html><html><head><meta charset="utf-8">
<style>
  html.print-mode * { -webkit-print-color-adjust: exact; print-color-adjust: exact; }
  .deck-page { width: 400px; height: 300px; }
</style></head><body>
<div class="deck-page" data-deck-page="1">clean</div>
<script>window.__deckReady = true</script>
</body></html>`
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(clean), 0o600); err != nil {
		t.Fatalf("failed to write fixture: %v", err)
	}

	result, err := htmldeck.Lint(context.Background(), htmldeck.Options{
		Dist:    dir,
		Timeout: 15 * time.Second,
	})
	if err != nil {
		t.Fatalf("Lint failed: %v", err)
	}
	if result.HasFindings() {
		t.Errorf("expected no findings for a clean deck, got: %+v", result.Findings)
	}
}
