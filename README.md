# PresentationSpec

[![Go CI][go-ci-svg]][go-ci-url]
[![Go Lint][go-lint-svg]][go-lint-url]
[![Go SAST][go-sast-svg]][go-sast-url]
[![Docs][docs-godoc-svg]][docs-godoc-url]
[![Docs][docs-mkdoc-svg]][docs-mkdoc-url]
[![Visualization][viz-svg]][viz-url]
[![License][license-svg]][license-url]

 [go-ci-svg]: https://github.com/grokify/presentation-spec/actions/workflows/go-ci.yaml/badge.svg?branch=main
 [go-ci-url]: https://github.com/grokify/presentation-spec/actions/workflows/go-ci.yaml
 [go-lint-svg]: https://github.com/grokify/presentation-spec/actions/workflows/go-lint.yaml/badge.svg?branch=main
 [go-lint-url]: https://github.com/grokify/presentation-spec/actions/workflows/go-lint.yaml
 [go-sast-svg]: https://github.com/grokify/presentation-spec/actions/workflows/go-sast-codeql.yaml/badge.svg?branch=main
 [go-sast-url]: https://github.com/grokify/presentation-spec/actions/workflows/go-sast-codeql.yaml
 [docs-godoc-svg]: https://pkg.go.dev/badge/github.com/grokify/presentation-spec
 [docs-godoc-url]: https://pkg.go.dev/github.com/grokify/presentation-spec
 [docs-mkdoc-svg]: https://img.shields.io/badge/Go-dev%20guide-blue.svg
 [docs-mkdoc-url]: https://grokify.github.io/presentation-spec
 [viz-svg]: https://img.shields.io/badge/visualizaton-Go-blue.svg
 [viz-url]: https://mango-dune-07a8b7110.1.azurestaticapps.net/?repo=grokify%2Fpresentation-spec
 [loc-svg]: https://tokei.rs/b1/github/grokify/presentation-spec
 [repo-url]: https://github.com/grokify/presentation-spec
 [license-svg]: https://img.shields.io/badge/license-MIT-blue.svg
 [license-url]: https://github.com/grokify/presentation-spec/blob/main/LICENSE

A Go-first specification library for presentations. Define your presentation once in a format-agnostic intermediate representation (IR), then render to multiple output formats deterministically.

## Features

- 🎯 **Go-first**: Go types are the source of truth
- 📋 **JSON Schema**: Auto-generated schema from Go types for validation and editor support
- 🔄 **Format-agnostic**: Render to web, PDF, PPTX, and more
- 📊 **Data-driven**: Connect widgets to external data sources
- 🛡️ **Type-safe**: Strong typing prevents common errors
- 🌐 **Convert any HTML deck**: `htmldeck` turns a hand-authored React/Vite
  deck (or any HTML implementing a small contract) into a PDF or per-slide
  PNGs too — not just presentation-spec's own IR ([details below](#converting-any-html-deck-to-pdf-or-pngs))

## Installation

```bash
go get github.com/grokify/presentation-spec
```

## Quick Start

### Define a Presentation

```go
package main

import (
    "encoding/json"
    "fmt"

    "github.com/grokify/presentation-spec/spec"
)

func main() {
    pres := spec.PresentationSpec{
        Version: "1.0.0",
        Metadata: spec.Metadata{
            Title:  "Hello World",
            Author: "Your Name",
        },
        Slides: []spec.SlideSpec{
            {
                ID:    "title-slide",
                Type:  spec.SlideTypeTitle,
                Title: "Hello World",
            },
        },
    }

    data, _ := json.MarshalIndent(pres, "", "  ")
    fmt.Println(string(data))
}
```

### Validate Against Schema

The embedded JSON Schema can be used for validation:

```go
import "github.com/grokify/presentation-spec/schema"

schemaJSON := schema.PresentationSchemaJSON()
// Use with your preferred JSON Schema validator
```

## Rendering to HTML

Render presentations to static HTML using the CLI:

```bash
# Render to a directory with assets
go run ./cmd/render presentation.json -o output/

# Output structure
output/
├── index.html           # Full presentation
└── assets/
    ├── style.css        # Stylesheet
    └── navigation.js    # Keyboard navigation
```

Or use the renderer programmatically:

```go
import (
    "context"
    "github.com/grokify/presentation-spec/templ"
)

pres, _ := templ.LoadSpec("presentation.json")
renderer := templ.NewRenderer()
renderer.RenderToDir(context.Background(), pres, "output/")
```

The rendered HTML includes:

- Keyboard navigation (arrow keys, space, page up/down)
- URL hash navigation (#slide-id)
- Responsive CSS with theme support
- SVG charts for basic visualizations

## Converting Any HTML Deck to PDF or PNGs

`htmldeck` converts an HTML presentation — a hand-authored React/Vite app, a
plain static site, or presentation-spec's own `templ` output above — into a
PDF or a per-slide PNG sequence, using headless Chrome. Unlike
`RenderToPDF`/`HTMLToPDF` above, it doesn't require the deck to be built from
presentation-spec's own `PresentationSpec` IR: any deck that implements the
small "deck-pdf/v1" contract described in
[`docs/reference/html-deck-contract.md`](docs/reference/html-deck-contract.md)
is convertible, deterministically, without `htmldeck` knowing anything about
the deck's framework, diagram library, or fonts.

```bash
# Build the CLI once
go build -o deckpdf ./cmd/deckpdf

# Convert a built deck (e.g. a Vite dist/ directory) to PDF
./deckpdf pdf --dist ./dist -o presentation.pdf

# Or to one PNG per slide (e.g. for a video pipeline)
./deckpdf png --dist ./dist -o ./slides/

# Check the deck for patterns that often export incorrectly
./deckpdf lint --dist ./dist
```

Or use the package programmatically:

```go
import (
    "context"
    "github.com/grokify/presentation-spec/htmldeck"
)

err := htmldeck.ToPDF(context.Background(), htmldeck.Options{
    Dist: "./dist",
}, "presentation.pdf")
```

See the [contract doc](docs/reference/html-deck-contract.md) for what a deck
needs to implement, the [step-by-step guide](docs/guides/html-deck-export.md)
for a walkthrough. New in
[v0.2.0](docs/releases/v0.2.0.md).

A deck that looks correct in a browser is not guaranteed to convert
correctly — the print/export path is a different rendering context with its
own failure modes. See
[Authoring Decks for Reliable Export](docs/guides/authoring-for-export.md)
before you assume "it looks right on screen" is enough.

## Project Structure

```
presentation-spec/
├── spec/                    # Core Go types (source of truth)
│   ├── presentation.go      # PresentationSpec type
│   ├── slide.go             # SlideSpec type
│   ├── widget.go            # Widget types
│   ├── layout.go            # Layout types
│   ├── theme.go             # Theme types
│   ├── narrative.go         # Narrative types
│   ├── datasource.go        # DataSource types
│   └── export.go            # Export configuration
├── templ/                   # HTML rendering (a-h/templ)
│   ├── presentation.templ   # Main template
│   ├── slide.templ          # Slide template
│   ├── render.go            # Renderer API
│   └── widgets/             # Widget templates
├── schema/
│   ├── generate.go          # Schema generator
│   ├── embed.go             # Embedded schema
│   └── presentation.schema.json
├── htmldeck/                # Convert any HTML deck (deck-pdf/v1) to PDF/PNGs
├── cmd/
│   ├── genschema/           # Schema generation CLI
│   ├── render/              # HTML rendering CLI (PresentationSpec IR)
│   └── deckpdf/             # HTML deck -> PDF/PNGs CLI (any deck-pdf/v1 deck)
└── examples/                # Example presentations
```

## Core Concepts

### PresentationSpec

The root type containing all presentation content and configuration:

- **Metadata**: Title, author, date, description
- **Theme**: Visual styling and branding
- **Narrative**: Storyline structure and sections
- **Slides**: Ordered list of slides
- **DataSources**: External data connections
- **Exports**: Output format configuration

### Widgets

Content elements that populate slides. Widget types include:

| Type | Description |
|------|-------------|
| `metric_card` | Single metric with trend indicator |
| `content_block` | Formatted text (markdown/html) |
| `risk_list` | List of risks with severity |
| `decision_list` | Decisions requiring action |
| `checklist` | Checkbox list with status |
| `chart` | Data visualizations |
| `table` | Tabular data |
| `diagram` | Mermaid/PlantUML diagrams |
| `callout` | Highlighted information |
| `quote` | Quotations with attribution |
| `image` | Images with captions |
| `code` | Syntax-highlighted code |

### Layouts

Predefined layout templates:

- `single` - Single content region
- `two_column` - Two equal columns
- `kpi_row_content_grid` - Row of KPIs with content below
- `metric_dashboard` - Dashboard-style metric grid
- And more...

## Regenerating Generated Files

When Go types change, regenerate the JSON Schema:

```bash
go run ./cmd/genschema
```

When templ files change, regenerate the Go code:

```bash
templ generate
```

Install templ CLI with:

```bash
go install github.com/a-h/templ/cmd/templ@latest
```

## Examples

See the `examples/` directory:

- `basic/hello-world.json` - Minimal presentation
- `dashboard/launch-readiness.json` - Full dashboard example
- `executive/board-update.json` - Executive summary example

## License

MIT
