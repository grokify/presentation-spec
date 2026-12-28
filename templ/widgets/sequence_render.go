package widgets

import (
	"fmt"
	"html"
	"strings"

	"github.com/grokify/presentation-spec/spec"
)

// renderSequenceHTML builds the HTML for a sequence_diagram widget from
// structured data. It emits ONLY semantic hooks — stable class names, the role
// via data-role, arrow direction via data-dir, and geometry as CSS custom
// properties (--n, --from, --to) computed from the actor order. Color is
// resolved through the SHARED OPEN role contract: for role "X" the renderer sets
// --seq-actor-color / --seq-msg-color to var(--role-color-X, currentColor). It
// names NO roles and picks NO brand tokens; a theme skins it by binding
// --role-color-<role> for whatever roles its data uses (see SequenceBaseCSS).
// This is byte-for-byte the same contract the Lit Web Component realizes, so a
// single --role-color-* skin drives both renderers (and every other role-colored
// component in the system).
//
// Text is HTML-escaped. The markup is wrapped in the .deck-slide slide frame and
// reuses the shared header classes (.slide-head/.eyebrow/h2/.lead).
func renderSequenceHTML(s *spec.SequenceSpec) string {
	if s == nil {
		return ""
	}
	n := len(s.Actors)
	var b strings.Builder

	b.WriteString(`<div class="deck-slide">`)

	// Header (reuses shared slide-head classes)
	if s.Eyebrow != "" || s.Heading != "" || s.Subhead != "" {
		b.WriteString(`<div class="slide-head">`)
		if s.Eyebrow != "" {
			fmt.Fprintf(&b, `<div class="eyebrow">%s</div>`, html.EscapeString(s.Eyebrow))
		}
		if s.Heading != "" {
			fmt.Fprintf(&b, `<h2>%s</h2>`, html.EscapeString(s.Heading))
		}
		if s.Subhead != "" {
			fmt.Fprintf(&b, `<p class="lead muted" style="margin-top:6px;">%s</p>`, html.EscapeString(s.Subhead))
		}
		b.WriteString(`</div>`)
	}

	// Diagram
	fmt.Fprintf(&b, `<div class="seq" style="--n:%d">`, n)

	// Actor badges — data-role hook plus the resolved open-vocabulary color slot.
	b.WriteString(`<div class="seq-head">`)
	for _, a := range s.Actors {
		fmt.Fprintf(&b,
			`<div class="seq-actor"%s style="--seq-actor-color:%s"><span class="seq-badge"><span class="seq-dot"></span>%s</span></div>`,
			roleAttr(a.Role), roleColor(a.Role), html.EscapeString(a.Label))
	}
	b.WriteString(`</div>`)

	// Body: lifelines + messages
	b.WriteString(`<div class="seq-body"><div class="seq-lifelines">`)
	for range s.Actors {
		b.WriteString(`<i></i>`)
	}
	b.WriteString(`</div><div class="seq-msgs">`)

	for _, m := range s.Messages {
		from, to := seqFromTo(s.Actors, m.From, m.To)
		var attrs strings.Builder
		attrs.WriteString(roleAttr(m.Role))
		if m.From == m.To {
			attrs.WriteString(` data-self`)
		} else {
			fmt.Fprintf(&attrs, ` data-dir="%s"`, seqDir(s.Actors, m))
		}
		if m.Dashed {
			attrs.WriteString(` data-dashed`)
		}
		fmt.Fprintf(&b, `<div class="seq-msg"%s style="--from:%d;--to:%d;--seq-msg-color:%s">`, attrs.String(), from, to, roleColor(m.Role))
		// label
		fmt.Fprintf(&b, `<div class="seq-label">%s`, html.EscapeString(m.Label))
		if m.Note != "" {
			fmt.Fprintf(&b, ` <small>%s</small>`, html.EscapeString(m.Note))
		}
		b.WriteString(`</div>`)
		// arrow: self-loop or directed line
		if m.From == m.To {
			b.WriteString(`<div class="seq-self"></div>`)
		} else {
			b.WriteString(`<div class="seq-line"></div>`)
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</div></div>`) // .seq-msgs .seq-body
	b.WriteString(`</div>`)       // .seq

	if s.Footnote != "" {
		fmt.Fprintf(&b, `<div class="seq-footnote">%s</div>`, html.EscapeString(s.Footnote))
	}

	b.WriteString(`</div>`) // .deck-slide
	return b.String()
}

// roleAttr emits a data-role attribute (empty when no role, so the theme's
// default applies). This is a styling/debugging hook only — color comes from
// roleColor, not from a [data-role] CSS rule.
func roleAttr(r spec.SequenceRole) string {
	if r == "" {
		return ""
	}
	return fmt.Sprintf(` data-role="%s"`, html.EscapeString(string(r)))
}

// roleColor resolves a role to its color slot under the shared open role
// contract: role "X" → var(--role-color-X, currentColor). --role-color-* is a
// design-system-wide vocabulary shared by every role-colored component, so one
// brand binding skins them all. With no role, or no matching --role-color-*
// bound by the theme, the diagram falls back to currentColor. The role is
// sanitized to a CSS-ident-safe token so it is safe to interpolate into a
// custom-property name inside a style attribute.
func roleColor(r spec.SequenceRole) string {
	id := identCSS(string(r))
	if id == "" {
		return "currentColor"
	}
	return fmt.Sprintf("var(--role-color-%s, currentColor)", id)
}

// identCSS keeps only characters valid in the tail of a CSS custom-property
// name (letters, digits, hyphen), matching the Lit component's `ident` helper so
// both renderers derive identical slot names from the same role strings.
func identCSS(s string) string {
	var b strings.Builder
	for _, c := range s {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-':
			b.WriteRune(c)
		}
	}
	return b.String()
}

// seqIndex returns the 1-based column of an actor id (1 if not found).
func seqIndex(actors []spec.SequenceActor, id string) int {
	for i, a := range actors {
		if a.ID == id {
			return i + 1
		}
	}
	return 1
}

// seqFromTo returns the CSS grid line numbers spanning from the lower to the
// higher actor (self-calls span a single column). These are pure geometry
// derived from the data — the only "style" the renderer emits.
func seqFromTo(actors []spec.SequenceActor, from, to string) (int, int) {
	a, b := seqIndex(actors, from), seqIndex(actors, to)
	if a > b {
		a, b = b, a
	}
	return a, b + 1
}

// seqDir returns "ltr" when the arrow points toward a later actor, else "rtl".
func seqDir(actors []spec.SequenceActor, m spec.SequenceMessage) string {
	if seqIndex(actors, m.From) <= seqIndex(actors, m.To) {
		return "ltr"
	}
	return "rtl"
}
