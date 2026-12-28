package templ

// SequenceBaseCSS is the structural stylesheet for the sequence_diagram widget.
// It ships with the widget (appended after DefaultCSS) and is BRAND- AND
// VOCABULARY-AGNOSTIC: layout only. It names no roles. Every color reads a
// custom property with a currentColor fallback, so the diagram renders themeless.
//
// Color is resolved per element by the renderer, which sets --seq-actor-color /
// --seq-msg-color to var(--role-color-<role>, currentColor) inline (open
// vocabulary). This file therefore contains NO [data-role] rules — it only
// consumes --seq-*-color. That is deliberately identical to the Lit Web
// Component's shadow styles (plexusone/components/lit/pds-sequence-diagram.js):
// both renderers share ONE open contract so a single skin drives both.
//
// Public theming contract — a theme SETS these (they inherit into light DOM and,
// for the Web Component, through the shadow boundary):
//
//	--role-color-<role>  SHARED across all role-colored components; one per role
//	                     the data uses; the role name is OPEN (e.g.
//	                     --role-color-agent, --role-color-primary)
//	--seq-label-color --seq-note-color --seq-lifeline --seq-footnote-color
//	                     component-local structural surfaces
//
// Internal (set inline by the renderer; do not set directly):
//
//	--seq-msg-color --seq-actor-color
//
// Geometry comes from --n on .seq and --from/--to on each .seq-msg, which the
// renderer computes from actor order.
const SequenceBaseCSS = `/* sequence_diagram — structure only (brand- and vocabulary-agnostic; color via inline --seq-*-color) */
.seq { display: flex; flex-direction: column; flex: 1; min-height: 0; }
.seq-head { display: grid; grid-template-columns: repeat(var(--n), 1fr); margin-bottom: 4px; }
.seq-actor { display: flex; justify-content: center; }
.seq-badge {
  display: inline-flex; align-items: center; gap: 7px; padding: 7px 12px; border-radius: 999px;
  font-family: var(--font-mono, ui-monospace, monospace); font-size: 12.5px; font-weight: 600;
  white-space: nowrap;
  color: var(--seq-actor-color, currentColor);
  border: 1px solid color-mix(in srgb, var(--seq-actor-color, currentColor) 50%, transparent);
  background: color-mix(in srgb, var(--seq-actor-color, currentColor) 8%, transparent);
  box-shadow: 0 0 20px -8px color-mix(in srgb, var(--seq-actor-color, currentColor) 40%, transparent);
}
.seq-dot { width: 9px; height: 9px; border-radius: 999px; flex: none; background: var(--seq-actor-color, currentColor); }
.seq-body { position: relative; flex: 1; min-height: 0; display: flex; flex-direction: column; }
.seq-lifelines { position: absolute; inset: 0; display: grid; grid-template-columns: repeat(var(--n), 1fr); pointer-events: none; z-index: 0; }
.seq-lifelines i { justify-self: center; width: 2px; background: var(--seq-lifeline, currentColor); opacity: 0.5; }
.seq-msgs { position: relative; z-index: 2; flex: 1; display: flex; flex-direction: column; justify-content: space-evenly; padding: 8px 0; }
.seq-msg { display: grid; grid-template-columns: repeat(var(--n), 1fr); grid-template-rows: auto auto; row-gap: 4px; }
.seq-label {
  grid-row: 1; grid-column: var(--from) / var(--to); align-self: end; text-align: center;
  font-family: var(--font-mono, ui-monospace, monospace); font-size: 12px; line-height: 1.3;
  color: var(--seq-label-color, currentColor); padding: 0 6px;
}
.seq-label small { color: var(--seq-note-color, currentColor); opacity: 0.75; }
.seq-line {
  grid-row: 2; grid-column: var(--from) / var(--to); align-self: center;
  height: 0; margin: 0 10px; position: relative;
  border-top: 2px solid var(--seq-msg-color, currentColor);
}
.seq-msg[data-dashed] .seq-line { border-top-style: dashed; }
.seq-msg[data-dir="ltr"] .seq-line::after {
  content: ""; position: absolute; right: -2px; top: -5px;
  border: 5px solid transparent; border-left: 9px solid var(--seq-msg-color, currentColor);
}
.seq-msg[data-dir="rtl"] .seq-line::after {
  content: ""; position: absolute; left: -2px; top: -5px;
  border: 5px solid transparent; border-right: 9px solid var(--seq-msg-color, currentColor);
}
.seq-self {
  grid-row: 2; grid-column: var(--from) / var(--to); align-self: center; justify-self: center;
  height: 18px; width: 60%; position: relative;
  border: 2px solid var(--seq-msg-color, currentColor); border-left: none; border-radius: 0 6px 6px 0;
}
.seq-self::after {
  content: ""; position: absolute; left: -2px; bottom: -6px;
  border: 5px solid transparent; border-right: 9px solid var(--seq-msg-color, currentColor);
}
.seq-footnote { margin-top: 6px; font-size: 12px; font-family: var(--font-mono, ui-monospace, monospace); color: var(--seq-footnote-color, currentColor); opacity: 0.85; }
`
