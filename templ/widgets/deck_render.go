package widgets

import (
	"fmt"
	"html"
	"math"
	"strings"

	"github.com/grokify/presentation-spec/spec"
)

// roleColorStr resolves an open role to its shared color slot:
// role "X" → var(--role-color-X, currentColor). Mirrors the Lit components and
// the sequence widget's roleColor, but for a plain string role.
func roleColorStr(role string) string {
	id := identCSS(role)
	if id == "" {
		return "currentColor"
	}
	return fmt.Sprintf("var(--role-color-%s, currentColor)", id)
}

// slideHead writes the shared optional slide header (eyebrow/heading/subhead),
// identical to the sequence widget so every migrated slide shares one header look.
func slideHead(b *strings.Builder, eyebrow, heading, subhead string) {
	if eyebrow == "" && heading == "" && subhead == "" {
		return
	}
	b.WriteString(`<div class="slide-head">`)
	if eyebrow != "" {
		fmt.Fprintf(b, `<div class="eyebrow">%s</div>`, html.EscapeString(eyebrow))
	}
	if heading != "" {
		fmt.Fprintf(b, `<h2>%s</h2>`, html.EscapeString(heading))
	}
	if subhead != "" {
		fmt.Fprintf(b, `<p class="lead muted" style="margin-top:6px;">%s</p>`, html.EscapeString(subhead))
	}
	b.WriteString(`</div>`)
}

// renderSectionDividerHTML builds the HTML for a section_divider widget. Self-
// contained (no slide header). The number accent is resolved inline from the open
// role contract (or --sd-accent). Structure/color are consumed via --pds-sd-* /
// --sd-* in SectionDividerBaseCSS.
func renderSectionDividerHTML(s *spec.SectionDividerSpec) string {
	if s == nil {
		return ""
	}
	accent := "var(--sd-accent, currentColor)"
	if id := identCSS(s.Kind); id != "" {
		accent = fmt.Sprintf("var(--role-color-%s, currentColor)", id)
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="deck-slide"><div class="pds-sd" style="--pds-sd-accent:%s">`, accent)
	if s.Number != "" {
		fmt.Fprintf(&b, `<div class="pds-sd-num">%s</div>`, html.EscapeString(s.Number))
	}
	fmt.Fprintf(&b, `<h2 class="pds-sd-title">%s</h2>`, html.EscapeString(s.Title))
	if s.Lead != "" {
		fmt.Fprintf(&b, `<p class="pds-sd-lead">%s</p>`, html.EscapeString(s.Lead))
	}
	b.WriteString(`</div></div>`)
	return b.String()
}

// renderCompareHTML builds the HTML for a compare_panel widget: an optional slide
// header + N role-accented columns of key/value rows. Each column's accent is
// resolved inline from the open role contract.
func renderCompareHTML(s *spec.CompareSpec) string {
	if s == nil {
		return ""
	}
	n := len(s.Columns)
	if n == 0 {
		n = 2
	}
	var b strings.Builder
	b.WriteString(`<div class="deck-slide">`)
	slideHead(&b, s.Eyebrow, s.Heading, s.Subhead)
	fmt.Fprintf(&b, `<div class="pds-cmp" style="--pds-cmp-n:%d">`, n)
	for _, col := range s.Columns {
		fmt.Fprintf(&b, `<div class="pds-cmp-col" style="--pds-cmp-a:%s">`, roleColorStr(col.Kind))
		if col.Title != "" {
			fmt.Fprintf(&b, `<h3 class="pds-cmp-title">%s</h3>`, html.EscapeString(col.Title))
		}
		for i, it := range col.Items {
			cls := "pds-cmp-row"
			if i == 0 {
				cls += " first"
			}
			fmt.Fprintf(&b, `<div class="%s">`, cls)
			if it.Label != "" {
				fmt.Fprintf(&b, `<span class="pds-cmp-k">%s</span>`, html.EscapeString(it.Label))
			}
			fmt.Fprintf(&b, `<span class="pds-cmp-v">%s</span></div>`, html.EscapeString(it.Value))
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</div>`)
	if s.Footnote != "" {
		fmt.Fprintf(&b, `<p class="lead" style="font-size:17px;margin-top:16px;">%s</p>`, html.EscapeString(s.Footnote))
	}
	b.WriteString(`</div>`)
	return b.String()
}

// sysBorderPoint returns the point on node n's border along the ray from n's
// center toward (tx, ty). Ports the Lit component's borderPoint so edges clip to
// node borders identically.
func sysBorderPoint(n spec.SystemNode, tx, ty float64) (float64, float64) {
	cx := n.X + n.W/2
	cy := n.Y + n.H/2
	dx := tx - cx
	dy := ty - cy
	if dx == 0 && dy == 0 {
		return cx, cy
	}
	sx := math.Inf(1)
	sy := math.Inf(1)
	if dx != 0 {
		sx = (n.W / 2) / math.Abs(dx)
	}
	if dy != 0 {
		sy = (n.H / 2) / math.Abs(dy)
	}
	s := math.Min(sx, sy)
	return cx + dx*s, cy + dy*s
}

// renderSystemDiagramHTML builds the SVG for a system_diagram widget: an optional
// slide header + role-colored node boxes at author coordinates + edges auto-clipped
// to node borders with arrowheads. Colors are applied via CSS `style` (SVG
// presentation attributes don't accept var()/color-mix()); mirrors the Lit component.
func renderSystemDiagramHTML(s *spec.SystemDiagramSpec) string {
	if s == nil {
		return ""
	}
	vb := s.ViewBox
	if vb == "" {
		vb = "0 0 1140 400"
	}
	byID := map[string]spec.SystemNode{}
	for _, n := range s.Nodes {
		byID[n.ID] = n
	}
	edgeStroke := "var(--sys-edge-color, currentColor)"
	var b strings.Builder
	b.WriteString(`<div class="deck-slide">`)
	slideHead(&b, s.Eyebrow, s.Heading, s.Subhead)
	fmt.Fprintf(&b, `<svg class="pds-sys" viewBox="%s" role="img" aria-label="%s">`, html.EscapeString(vb), html.EscapeString(s.Label))
	fmt.Fprintf(&b, `<defs><marker id="pds-sys-arrow" markerWidth="9" markerHeight="9" refX="7" refY="3" orient="auto"><path d="M0,0 L7,3 L0,6 Z" style="fill:%s"></path></marker></defs>`, edgeStroke)
	for _, e := range s.Edges {
		a, oka := byID[e.From]
		bn, okb := byID[e.To]
		if !oka || !okb {
			continue
		}
		x1, y1 := sysBorderPoint(a, bn.X+bn.W/2, bn.Y+bn.H/2)
		x2, y2 := sysBorderPoint(bn, a.X+a.W/2, a.Y+a.H/2)
		dash := ""
		if e.Dashed {
			dash = ` stroke-dasharray="5 4"`
		}
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke-width="1.5"%s marker-end="url(#pds-sys-arrow)" style="stroke:%s"></line>`, x1, y1, x2, y2, dash, edgeStroke)
		if e.Label != "" {
			fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-size="11" text-anchor="middle" style="fill:var(--sys-edge-label-color, currentColor);opacity:0.85">%s</text>`, (x1+x2)/2, (y1+y2)/2-6, html.EscapeString(e.Label))
		}
	}
	for _, n := range s.Nodes {
		c := roleColorStr(n.Role)
		cx := n.X + n.W/2
		cy := n.Y + n.H/2
		dash := ""
		if n.Dashed {
			dash = ` stroke-dasharray="5 4"`
		}
		fmt.Fprintf(&b, `<g><rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="12"%s style="fill:color-mix(in srgb, %s 8%%, transparent);stroke:%s;stroke-opacity:0.6"></rect>`, n.X, n.Y, n.W, n.H, dash, c, c)
		ly := cy + 5
		if n.Sublabel != "" {
			ly = cy - 4
		}
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-size="15" font-weight="700" text-anchor="middle" style="fill:%s">%s</text>`, cx, ly, c, html.EscapeString(n.Label))
		if n.Sublabel != "" {
			fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-size="11" text-anchor="middle" style="fill:var(--sys-sublabel-color, currentColor);opacity:0.7">%s</text>`, cx, cy+15, html.EscapeString(n.Sublabel))
		}
		b.WriteString(`</g>`)
	}
	b.WriteString(`</svg></div>`)
	return b.String()
}

// renderCoverHTML builds a cover widget: a hero layout wrapping authored body
// markup (wordmark/heading/lead/footer), left- or center-aligned. Body is emitted
// verbatim (trusted authored content).
func renderCoverHTML(s *spec.CoverSpec) string {
	if s == nil {
		return ""
	}
	align := "left"
	if s.Align == "center" {
		align = "center"
	}
	return fmt.Sprintf(`<div class="deck-slide"><div class="pds-cover pds-cover-%s">%s</div></div>`, align, s.Body)
}

// renderCardGridHTML builds a card_grid widget: an optional slide header, a grid of
// themed card frames (each Kind → --pds-card-accent) wrapping authored body markup,
// and optional trailing content. Card bodies are emitted verbatim (trusted).
func renderCardGridHTML(s *spec.CardGridSpec) string {
	if s == nil {
		return ""
	}
	cols := s.Cols
	if cols == 0 {
		cols = len(s.Cards)
		if cols == 0 {
			cols = 1
		}
	}
	var b strings.Builder
	b.WriteString(`<div class="deck-slide">`)
	slideHead(&b, s.Eyebrow, s.Heading, s.Subhead)
	fmt.Fprintf(&b, `<div class="pds-card-grid" style="--pds-cg-cols:%d">`, cols)
	for _, c := range s.Cards {
		variant := ""
		if c.Variant == "row" {
			variant = " pds-card-row"
		}
		fmt.Fprintf(&b, `<div class="pds-card%s" style="--pds-card-accent:%s">%s</div>`, variant, roleColorStr(c.Kind), c.Body)
	}
	b.WriteString(`</div>`)
	if s.After != "" {
		b.WriteString(s.After)
	}
	if s.Footnote != "" {
		fmt.Fprintf(&b, `<p class="pds-cg-foot lead">%s</p>`, html.EscapeString(s.Footnote))
	}
	b.WriteString(`</div>`)
	return b.String()
}
