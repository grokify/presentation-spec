// Command deckpdf converts an HTML deck implementing the deck-pdf/v1
// contract (see docs/reference/html-deck-contract.md) into a PDF or a
// per-slide PNG sequence.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/grokify/presentation-spec/htmldeck"
	"github.com/spf13/cobra"
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var (
	dist     string
	url      string
	width    int
	height   int
	timeout  time.Duration
	minScale float64
	strict   bool
)

var rootCmd = &cobra.Command{
	Use:   "deckpdf",
	Short: "Convert a deck-pdf/v1 HTML presentation to PDF or per-slide PNGs",
	Long: `deckpdf drives headless Chrome against an HTML presentation that implements
the deck-pdf/v1 contract (see docs/reference/html-deck-contract.md): a "?print"
view laying every slide out as a fixed-size .deck-page element, ready for
capture once the deck sets window.__deckReady.

It works against any deck built this way — a hand-authored React/Vite app,
plain HTML, or presentation-spec's own templ output — without knowing
anything about the deck's internals.`,
	SilenceUsage: true, // a runtime failure (bad deck, timeout, --strict finding) isn't a usage error
}

func init() {
	rootCmd.PersistentFlags().StringVar(&dist, "dist", "", "Local directory to serve (e.g. a Vite dist/ build)")
	rootCmd.PersistentFlags().StringVar(&url, "url", "", "Base URL of an already-running server hosting the deck (alternative to --dist)")
	rootCmd.PersistentFlags().IntVar(&width, "width", 0, "Page width in CSS px (default: read from the deck's window.__deckMeta, else 1280)")
	rootCmd.PersistentFlags().IntVar(&height, "height", 0, "Page height in CSS px (default: read from the deck's window.__deckMeta, else 720)")
	rootCmd.PersistentFlags().DurationVar(&timeout, "timeout", 60*time.Second, "Overall timeout for navigation, readiness, and capture")
	rootCmd.PersistentFlags().Float64Var(&minScale, "min-scale", 0, "Smallest fit-to-page scale before leaving a slide's overflow clipped (default 0.7)")

	lintCmd.Flags().BoolVar(&strict, "strict", false, "Exit non-zero if any finding is present (default: warn only)")

	rootCmd.AddCommand(pdfCmd, pngCmd, lintCmd)
}

func buildOptions() htmldeck.Options {
	return htmldeck.Options{
		Dist:     dist,
		URL:      url,
		Width:    width,
		Height:   height,
		Timeout:  timeout,
		MinScale: minScale,
		OnPageScaled: func(page int, needPx, havePx, scale float64) {
			flag := ""
			if scale <= 0.7 {
				flag = "  <-- still tight, trim content"
			}
			fmt.Fprintf(os.Stderr, "slide %d: content %.0fpx > %.0fpx, scaled to %.2f%s\n", page, needPx, havePx, scale, flag)
		},
	}
}

func signalContext() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()
	return ctx, cancel
}

var pdfCmd = &cobra.Command{
	Use:   "pdf -o output.pdf",
	Short: "Render the deck to a single PDF, one page per slide",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out, err := cmd.Flags().GetString("output")
		if err != nil || out == "" {
			return fmt.Errorf("--output is required")
		}
		ctx, cancel := signalContext()
		defer cancel()
		if err := htmldeck.ToPDF(ctx, buildOptions(), out); err != nil {
			return err
		}
		fmt.Printf("wrote %s\n", out)
		return nil
	},
}

var pngCmd = &cobra.Command{
	Use:   "png -o output-dir/",
	Short: "Render the deck to one PNG per slide",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out, err := cmd.Flags().GetString("output")
		if err != nil || out == "" {
			return fmt.Errorf("--output is required")
		}
		ctx, cancel := signalContext()
		defer cancel()
		paths, err := htmldeck.ToPNGFiles(ctx, buildOptions(), out)
		if err != nil {
			return err
		}
		fmt.Printf("wrote %d slide(s) to %s\n", len(paths), out)
		return nil
	},
}

func init() {
	pdfCmd.Flags().StringP("output", "o", "", "Output PDF file (required)")
	pngCmd.Flags().StringP("output", "o", "", "Output directory for slide-NN.png files (required)")
}

var lintCmd = &cobra.Command{
	Use:   "lint",
	Short: "Check a deck's print view for patterns that often export incorrectly",
	Long: `lint navigates to the deck's print view and checks the live rendered state for
patterns that have caused a deck to look correct on screen but export
incorrectly: a responsive media query that may not evaluate the same way
during PDF pagination as on screen, viewport-relative units inside a
fixed-size page, an animation still running when readiness fired, an image
that hadn't finished loading, and a missing print-color-adjust rule.

See https://github.com/grokify/presentation-spec/blob/main/docs/guides/authoring-for-export.md
for what each finding means and how to fix it.

By default lint only warns (exit code 0) — pass --strict to exit non-zero
when any finding is present, e.g. to gate CI.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := signalContext()
		defer cancel()
		result, err := htmldeck.Lint(ctx, buildOptions())
		if err != nil {
			return err
		}
		if !result.HasFindings() {
			fmt.Println("no issues found")
			return nil
		}

		var order []string
		byRule := map[string][]htmldeck.LintFinding{}
		for _, f := range result.Findings {
			if _, ok := byRule[f.Rule]; !ok {
				order = append(order, f.Rule)
			}
			byRule[f.Rule] = append(byRule[f.Rule], f)
		}
		for _, rule := range order {
			fs := byRule[rule]
			fmt.Printf("%s: %d finding(s)\n", rule, len(fs))
			for _, f := range fs {
				fmt.Printf("  - %s\n", f.Message)
			}
		}
		fmt.Printf("\n%d finding(s) across %d check(s)\n", len(result.Findings), len(order))

		if strict {
			return fmt.Errorf("--strict: failing due to %d finding(s)", len(result.Findings))
		}
		return nil
	},
}
