# CLI Reference

## render

The main command for rendering PresentationSpec files.

### Usage

```bash
render [spec.json] [flags]
render [command]
```

### Commands

| Command | Description |
|---------|-------------|
| `serve` | Start a dev server with live reload |
| `help` | Help about any command |
| `completion` | Generate shell completion scripts |

### Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--output` | `-o` | `<name>-output/` | Output directory (HTML) or file (PDF) |
| `--file` | `-f` | | Output single HTML file (no assets) |
| `--format` | | `html` | Output format: `html`, `pdf` |
| `--validate` | | `false` | Validate spec before rendering |
| `--validate-only` | | `false` | Validate only, don't render |
| `--watch` | `-w` | `false` | Watch for changes and auto-rebuild |
| `--speaker-notes` | | `false` | Generate speaker notes view |
| `--theme` | | | Named embedded theme bundle to append (e.g. `stage`) |
| `--theme-dir` | | | Directory with a `theme.css` and/or `theme.js` to append after `--theme` |
| `--css` | | | CSS file appended last, for one-off overrides (HTML only) |
| `--page-size` | | `Letter` | PDF page size: Letter, A4, Legal, Tabloid |
| `--landscape` | | `true` | PDF landscape orientation |
| `--help` | `-h` | | Show help |

### Examples

#### Render to HTML

```bash
# Default output directory (presentation-output/)
render presentation.json

# Custom output directory
render presentation.json -o dist/

# Single HTML file (no assets)
render presentation.json -f presentation.html
```

#### Render to PDF

```bash
# Default output (presentation.pdf)
render presentation.json --format pdf

# Custom output path
render presentation.json --format pdf -o report.pdf

# A4 paper size
render presentation.json --format pdf --page-size A4

# Portrait orientation
render presentation.json --format pdf --landscape=false
```

#### Validation

```bash
# Validate before rendering
render presentation.json --validate -o output/

# Validate only (no output)
render presentation.json --validate-only
```

#### Watch Mode

```bash
# Watch for changes
render presentation.json -o output/ --watch
```

#### Speaker Notes

```bash
# Generate with speaker notes view
render presentation.json -o output/ --speaker-notes
```

#### Themes

```bash
# Fixed 1280x720 stage scaled to the viewport (add ?capture=1 to hide chrome)
render presentation.json -o output/ --theme stage

# A theme kept in your own repository (theme.css and/or theme.js)
render presentation.json -o output/ --theme stage --theme-dir ./my-theme

# One-off CSS overrides, appended last
render presentation.json -o output/ --css overrides.css
```

---

## render serve

Start a development server with live reload.

### Usage

```bash
render serve [spec.json] [flags]
```

### Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--port` | `-p` | `8080` | Port to listen on |
| `--host` | | `localhost` | Host to bind to |
| `--output` | `-o` | `<name>-output/` | Output directory |
| `--no-watch` | | `false` | Disable auto-rebuild |
| `--no-browser` | | `false` | Don't open browser on start |

### Examples

```bash
# Default (localhost:8080)
render serve presentation.json

# Custom port
render serve presentation.json --port 3000

# Bind to all interfaces
render serve presentation.json --host 0.0.0.0

# Disable auto-rebuild
render serve presentation.json --no-watch
```

---

## genschema

Generate JSON Schema from Go types.

### Usage

```bash
genschema [flags]
```

### Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--output` | `-o` | `schema/presentation.schema.json` | Output path |

### Examples

```bash
# Default output
genschema

# Custom output path
genschema -o docs/schema.json
```

---

## deckpdf

Converts any HTML deck implementing the
[deck-pdf/v1 contract](../reference/html-deck-contract.md) — not just a
`PresentationSpec` JSON file — into a PDF or a per-slide PNG sequence. See
the [Converting HTML Decks to PDF guide](../guides/html-deck-export.md) for a
full walkthrough.

### Usage

```bash
deckpdf pdf --dist ./dist -o presentation.pdf
deckpdf png --dist ./dist -o ./slides/
```

### Commands

| Command | Description |
|---------|--------------|
| `pdf` | Render the deck to a single PDF, one page per slide |
| `png` | Render the deck to one PNG per slide |
| `lint` | Check the deck's print view for patterns that often export incorrectly |

### Flags

| Flag | Default | Description |
|------|---------|--------------|
| `--dist` | | Local directory to serve (e.g. a Vite `dist/` build) |
| `--url` | | Base URL of an already-running server hosting the deck (alternative to `--dist`) |
| `--width` | *(from `window.__deckMeta`, else 1280)* | Page width in CSS px |
| `--height` | *(from `window.__deckMeta`, else 720)* | Page height in CSS px |
| `--timeout` | `60s` | Overall timeout for navigation, readiness, and capture |
| `--min-scale` | `0.7` | Smallest fit-to-page scale before leaving a slide's overflow clipped |
| `-o`, `--output` | | Output PDF file (`pdf`) or directory (`png`) — required |

`--dist` and `--url` are mutually exclusive; exactly one is required.

### Examples

#### Render to PDF

```bash
# From a local build directory
deckpdf pdf --dist ./dist -o presentation.pdf

# Against an already-running dev server
deckpdf pdf --url http://localhost:5173 -o presentation.pdf

# Override the page size instead of reading window.__deckMeta
deckpdf pdf --dist ./dist --width 1920 --height 1080 -o presentation.pdf
```

#### Render to per-slide PNGs

```bash
deckpdf png --dist ./dist -o ./slides/
# writes ./slides/slide-01.png, slide-02.png, ...
```

Slides whose content overflows their page are scaled down to fit and
reported on stderr:

```
slide 9: content 840px > 720px, scaled to 0.86
slide 10: content 1020px > 720px, scaled to 0.71  <-- still tight, trim content
```

#### Lint

```bash
deckpdf lint --dist ./dist
```

Checks the deck's print view for patterns that have caused a deck to look
correct on screen but export incorrectly — see
[Authoring Decks for Reliable Export](../guides/authoring-for-export.md) for
what each finding means:

```
media-breakpoint: 1 finding(s)
  - media query "(max-width: 900px)" may not evaluate correctly during PDF export; pin the desktop layout for the print view instead of relying on it not firing

1 finding(s) across 1 check(s)
```

By default `lint` only warns (exit code 0). Pass `--strict` to exit non-zero
when any finding is present, e.g. to gate CI:

```bash
deckpdf lint --dist ./dist --strict
```

---

## Shell Completion

Generate shell completion scripts for enhanced CLI experience.

### Bash

```bash
render completion bash > /etc/bash_completion.d/render
```

### Zsh

```bash
render completion zsh > "${fpath[1]}/_render"
```

### Fish

```bash
render completion fish > ~/.config/fish/completions/render.fish
```

### PowerShell

```powershell
render completion powershell | Out-String | Invoke-Expression
```
