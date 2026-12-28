package htmldeck

import (
	"context"
	"fmt"

	"github.com/chromedp/chromedp"
)

// LintFinding is one potential export-reliability issue found in a deck's
// print view — a pattern that has caused a deck to look correct on screen
// but export incorrectly. See docs/guides/authoring-for-export.md for what
// each Rule means and how to fix it.
type LintFinding struct {
	// Rule identifies which check produced this finding, e.g. "media-breakpoint".
	Rule string
	// Message describes the specific issue found.
	Message string
}

// LintResult is the outcome of Lint.
type LintResult struct {
	Findings []LintFinding
}

// HasFindings reports whether Lint found any issues.
func (r *LintResult) HasFindings() bool { return len(r.Findings) > 0 }

// lintRaw is what the in-page lint script reports back; Lint translates it
// into []LintFinding.
type lintRaw struct {
	MediaBreakpoints  []string `json:"mediaBreakpoints"`
	ViewportUnitRules []struct {
		Selector string `json:"selector"`
		Snippet  string `json:"snippet"`
	} `json:"viewportUnitRules"`
	RunningAnimations []struct {
		Name   string `json:"name"`
		Target string `json:"target"`
	} `json:"runningAnimations"`
	IncompleteImages         []string `json:"incompleteImages"`
	HasPrintColorAdjustExact bool     `json:"hasPrintColorAdjustExact"`
}

// lintScript inspects the live rendered page — not the deck's source files —
// for the patterns described in docs/guides/authoring-for-export.md. It
// walks the CSSOM (recursing into @media/@supports/@layer grouping rules)
// rather than the deck's raw source text, so it reflects exactly what the
// browser resolved rather than requiring htmldeck to parse CSS itself.
const lintScript = `
(function () {
	const mediaBreakpoints = new Set()
	const viewportUnitRules = []
	let hasPrintColorAdjustExact = false

	const viewportUnitRe = /(?:^|[^\w-])\d*\.?\d+(?:vw|vh|dvh|svh|lvh|vmin|vmax)\b/i
	const printAdjustRe = /print-color-adjust\s*:\s*exact/i

	function walkRules(rules) {
		for (const rule of rules) {
			if (rule.media && rule.media.mediaText && /width/i.test(rule.media.mediaText)) {
				mediaBreakpoints.add(rule.media.mediaText)
			}
			if (rule.style) {
				const cssText = rule.style.cssText || ''
				if (viewportUnitRe.test(cssText)) {
					viewportUnitRules.push({
						selector: rule.selectorText || '(unknown selector)',
						snippet: cssText.slice(0, 200),
					})
				}
				if (printAdjustRe.test(cssText)) {
					hasPrintColorAdjustExact = true
				}
			}
			if (rule.cssRules) {
				walkRules(rule.cssRules)
			}
		}
	}

	for (const ss of document.styleSheets) {
		try {
			walkRules(ss.cssRules)
		} catch (e) {
			// Cross-origin stylesheet; cannot introspect, skip it.
		}
	}

	const runningAnimations = (document.getAnimations ? document.getAnimations() : [])
		.filter((a) => a.playState === 'running')
		.map((a) => {
			const target = a.effect && a.effect.target
			let label = '(unknown element)'
			if (target) {
				if (target.id) label = '#' + target.id
				else if (target.className) label = '.' + String(target.className).split(' ')[0]
				else label = target.tagName.toLowerCase()
			}
			return { name: a.animationName || 'transition', target: label }
		})

	const incompleteImages = [...document.images]
		.filter((img) => !img.complete)
		.map((img) => img.currentSrc || img.src || '(no src)')

	return {
		mediaBreakpoints: [...mediaBreakpoints],
		viewportUnitRules,
		runningAnimations,
		incompleteImages,
		hasPrintColorAdjustExact,
	}
})()`

// Lint navigates to the deck's print view, waits for readiness exactly as
// ToPDF/ToPNGs do, and checks the live rendered state for patterns that have
// caused a deck to look correct on screen but export incorrectly:
//
//   - a responsive (width-based) media query, which may not evaluate the
//     same way during PDF pagination as it does on screen
//   - viewport-relative units (vw/vh/etc.) inside a fixed-size page
//   - an animation or transition still running when readiness fired, which
//     a snapshot capture may catch mid-state
//   - an image that hadn't finished loading when readiness fired
//   - no "print-color-adjust: exact" rule anywhere, risking dropped
//     backgrounds/colors in print
//
// These are warnings, not contract violations: Lint itself never fails
// because of what it finds. See docs/guides/authoring-for-export.md for why
// each one matters and how to fix it.
func Lint(ctx context.Context, opts Options) (*LintResult, error) {
	var raw lintRaw
	err := withBrowser(ctx, opts, func(taskCtx context.Context, baseURL string) error {
		if err := navigateAndWaitReady(taskCtx, baseURL, opts.timeout()); err != nil {
			return err
		}
		r, err := chromedp.Run(taskCtx, chromedp.Evaluate[lintRaw](lintScript))
		raw = r
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("htmldeck: %w", err)
	}

	var findings []LintFinding
	for _, mq := range raw.MediaBreakpoints {
		findings = append(findings, LintFinding{
			Rule: "media-breakpoint",
			Message: fmt.Sprintf(
				"media query %q may not evaluate correctly during PDF export; pin the desktop layout for the print view instead of relying on it not firing",
				mq,
			),
		})
	}
	for _, r := range raw.ViewportUnitRules {
		findings = append(findings, LintFinding{
			Rule: "viewport-units",
			Message: fmt.Sprintf(
				"%s uses a viewport-relative unit, which computes against the browser viewport, not your fixed-size page: %s",
				r.Selector, r.Snippet,
			),
		})
	}
	for _, a := range raw.RunningAnimations {
		findings = append(findings, LintFinding{
			Rule: "running-animation",
			Message: fmt.Sprintf(
				"%s (%s) was still running when the deck signaled readiness; a capture is a snapshot and may catch it mid-state",
				a.Target, a.Name,
			),
		})
	}
	for _, src := range raw.IncompleteImages {
		findings = append(findings, LintFinding{
			Rule: "incomplete-image",
			Message: fmt.Sprintf(
				"image %s had not finished loading when the deck signaled readiness; include it in your readiness check",
				src,
			),
		})
	}
	if !raw.HasPrintColorAdjustExact {
		findings = append(findings, LintFinding{
			Rule:    "print-color-adjust",
			Message: `no "print-color-adjust: exact" rule found in any stylesheet; backgrounds and colors that look right on screen can drop out in the PDF`,
		})
	}

	return &LintResult{Findings: findings}, nil
}
