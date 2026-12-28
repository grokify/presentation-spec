package templ

// SectionDividerBaseCSS is the structural stylesheet for the section_divider
// widget. Brand-agnostic; prefixed (.pds-sd-*) so it is safe in the deck's light
// DOM. Color comes from --pds-sd-accent (set inline by the renderer) and the
// --sd-* structural tokens (theme-bound). Mirrors the Lit component's shadow CSS.
const SectionDividerBaseCSS = `/* section_divider — structure only (color via --pds-sd-accent / --sd-*) */
.pds-sd { display: flex; flex-direction: column; justify-content: center; height: 100%; gap: 14px; }
.pds-sd-num { font-family: var(--font-mono, ui-monospace, monospace); font-size: 88px; font-weight: 700; line-height: 1; color: var(--pds-sd-accent, currentColor); }
.pds-sd-title { margin: 0; font-family: var(--font-mono, inherit); font-size: 46px; font-weight: 700; letter-spacing: -0.02em; color: var(--sd-title-color, currentColor); }
.pds-sd-lead { margin: 0; font-size: 20px; line-height: 1.5; color: var(--sd-lead-color, currentColor); max-width: 60ch; }
`

// CompareBaseCSS is the structural stylesheet for the compare_panel widget.
// Prefixed (.pds-cmp-*) for the light DOM. Per-column accent comes from
// --pds-cmp-a (set inline); structural surfaces use --cmp-* (theme-bound).
const CompareBaseCSS = `/* compare_panel — structure only (accent via --pds-cmp-a; surfaces via --cmp-*) */
.pds-cmp { display: grid; grid-template-columns: repeat(var(--pds-cmp-n, 2), 1fr); gap: 18px; flex: 1; min-height: 0; }
.pds-cmp-col { display: flex; flex-direction: column; min-width: 0; border: 1px solid var(--cmp-border, color-mix(in srgb, var(--pds-cmp-a, currentColor) 24%, transparent)); border-radius: 14px; padding: 18px 20px; background: var(--cmp-bg, color-mix(in srgb, var(--pds-cmp-a, currentColor) 5%, transparent)); }
.pds-cmp-title { margin: 0 0 10px; font-family: var(--font-mono, inherit); font-size: 17px; font-weight: 700; color: var(--pds-cmp-a, currentColor); }
.pds-cmp-row { display: flex; gap: 12px; padding: 9px 0; border-top: 1px solid var(--cmp-divider, color-mix(in srgb, currentColor 12%, transparent)); }
.pds-cmp-row.first { border-top: none; }
.pds-cmp-k { flex: 0 0 32%; font-family: var(--font-mono, inherit); font-size: 12px; line-height: 1.4; color: var(--cmp-key-color, currentColor); opacity: 0.72; }
.pds-cmp-v { flex: 1; min-width: 0; font-size: 14px; line-height: 1.45; color: var(--cmp-value-color, currentColor); }
`

// SystemDiagramBaseCSS is the structural stylesheet for the system_diagram widget.
// Colors are inline on the SVG; this only sizes it.
const SystemDiagramBaseCSS = `/* system_diagram — structure only (colors inline on the SVG) */
.pds-sys { width: 100%; height: 100%; flex: 1; min-height: 0; font-family: var(--font-mono, ui-monospace, monospace); }
`

// CoverBaseCSS is the structural stylesheet for the cover widget. Prefixed
// (.pds-cover-*) for the light DOM; mirrors the Lit component's hero typography.
const CoverBaseCSS = `/* cover — hero layout + typography (.pds-cover-*) */
.pds-cover { box-sizing: border-box; height: 100%; display: flex; flex-direction: column; justify-content: center; gap: 18px; }
.pds-cover-center { text-align: center; align-items: center; }
.pds-cover-left { text-align: left; align-items: flex-start; }
.pds-cover .wordmark { font-family: var(--font-mono, monospace); font-weight: 700; font-size: 18px; letter-spacing: -0.01em; margin-bottom: 6px; }
.pds-cover h1 { margin: 0; font-family: var(--font-mono, monospace); font-weight: 700; font-size: var(--cover-title-size, 64px); letter-spacing: -0.02em; line-height: 1.06; color: var(--cover-title-color, inherit); }
.pds-cover .lead { margin: 0; font-size: 22px; line-height: 1.5; color: var(--cover-lead-color, inherit); max-width: 54ch; }
.pds-cover-center .lead { margin-left: auto; margin-right: auto; }
.pds-cover .cover-footer { margin-top: 14px; width: 100%; }
`

// CardGridBaseCSS is the structural stylesheet for the card_grid widget. Prefixed
// (.pds-card*, .pds-cg-*) for the light DOM; the card frame mirrors the Lit card.
const CardGridBaseCSS = `/* card_grid — grid + themed card frame (.pds-card*, accent via --pds-card-accent) */
.pds-card-grid { display: grid; grid-template-columns: repeat(var(--pds-cg-cols, 2), 1fr); gap: 16px; flex: 1; min-height: 0; }
.pds-card { --a: var(--pds-card-accent, currentColor); box-sizing: border-box; display: flex; flex-direction: column; gap: 12px; border-radius: var(--card-radius, 16px); padding: var(--card-pad, 22px 24px); background: var(--card-bg, color-mix(in srgb, var(--a) 7%, transparent)); border: 1px solid var(--card-border, color-mix(in srgb, var(--a) 32%, transparent)); box-shadow: var(--card-glow, 0 0 44px -20px color-mix(in srgb, var(--a) 55%, transparent)); }
.pds-card.pds-card-row { flex-direction: row; align-items: center; gap: 18px; }
.pds-card h3 { margin: 0; font-family: var(--font-mono, inherit); font-size: 19px; font-weight: 700; }
.pds-card p { margin: 0; font-size: 15px; line-height: 1.5; }
.pds-card ul { margin: 0; padding-left: 18px; font-size: 14px; line-height: 1.6; }
.pds-cg-foot { margin-top: 16px; }
`
