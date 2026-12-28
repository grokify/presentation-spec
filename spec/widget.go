package spec

// Widget represents a content element on a slide.
// The Type field acts as a discriminator for the widget variant.
type Widget struct {
	// Type is the widget type discriminator.
	Type WidgetType `json:"type"`

	// ID is the unique identifier for this widget.
	ID string `json:"id,omitempty"`

	// RegionID links this widget to a layout region.
	RegionID string `json:"regionId,omitempty"`

	// DataSourceID references an external data source.
	DataSourceID string `json:"dataSourceId,omitempty"`

	// Title is the widget title.
	Title string `json:"title,omitempty"`

	// --- MetricCard fields ---

	// Value is the primary metric value (for metric_card).
	Value string `json:"value,omitempty"`

	// Unit is the unit of measurement (for metric_card).
	Unit string `json:"unit,omitempty"`

	// Trend is the trend direction (for metric_card).
	Trend Trend `json:"trend,omitempty"`

	// TrendValue is the trend percentage or delta (for metric_card).
	TrendValue string `json:"trendValue,omitempty"`

	// Status is the status indicator (for metric_card, risk_list items).
	Status Status `json:"status,omitempty"`

	// Target is the target value (for metric_card).
	Target string `json:"target,omitempty"`

	// Sparkline contains sparkline data points (for metric_card).
	Sparkline []float64 `json:"sparkline,omitempty"`

	// --- ContentBlock fields ---

	// Content is the markdown content (for content_block, callout).
	Content string `json:"content,omitempty"`

	// Format specifies the content format (for content_block).
	Format ContentFormat `json:"format,omitempty"`

	// --- List fields (risk_list, decision_list, checklist) ---

	// Items contains list items (for risk_list, decision_list, checklist).
	Items []ListItem `json:"items,omitempty"`

	// --- Chart fields ---

	// ChartType specifies the chart type (for chart).
	ChartType ChartType `json:"chartType,omitempty"`

	// Data contains chart data (for chart, table).
	Data *ChartData `json:"data,omitempty"`

	// Options contains chart rendering options (for chart).
	Options *ChartOptions `json:"options,omitempty"`

	// --- Table fields ---

	// Columns defines table columns (for table).
	Columns []TableColumn `json:"columns,omitempty"`

	// Rows contains table row data (for table).
	Rows []map[string]any `json:"rows,omitempty"`

	// --- Diagram fields ---

	// DiagramType specifies the diagram type (for diagram).
	DiagramType DiagramType `json:"diagramType,omitempty"`

	// Source is the diagram source code (for diagram).
	Source string `json:"source,omitempty"`

	// --- Callout fields ---

	// CalloutType specifies the callout style (for callout).
	CalloutType CalloutType `json:"calloutType,omitempty"`

	// --- Quote fields ---

	// Quote is the quoted text (for quote).
	Quote string `json:"quote,omitempty"`

	// Attribution is the quote attribution (for quote).
	Attribution string `json:"attribution,omitempty"`

	// --- Image fields ---

	// Src is the image source URL or path (for image).
	Src string `json:"src,omitempty"`

	// Alt is the image alt text (for image).
	Alt string `json:"alt,omitempty"`

	// Caption is the image caption (for image).
	Caption string `json:"caption,omitempty"`

	// --- Code fields ---

	// Language is the programming language (for code).
	Language string `json:"language,omitempty"`

	// Code is the code content (for code).
	Code string `json:"code,omitempty"`

	// Highlight specifies lines to highlight (for code).
	Highlight []int `json:"highlight,omitempty"`

	// --- SequenceDiagram fields ---

	// Sequence contains sequence-diagram data (for sequence_diagram).
	Sequence *SequenceSpec `json:"sequence,omitempty"`

	// SectionDivider contains section-divider data (for section_divider).
	SectionDivider *SectionDividerSpec `json:"sectionDivider,omitempty"`

	// Compare contains compare-panel data (for compare_panel).
	Compare *CompareSpec `json:"compare,omitempty"`

	// SystemDiagram contains system-diagram data (for system_diagram).
	SystemDiagram *SystemDiagramSpec `json:"systemDiagram,omitempty"`

	// Cover contains cover data (for cover).
	Cover *CoverSpec `json:"cover,omitempty"`

	// CardGrid contains card-grid data (for card_grid).
	CardGrid *CardGridSpec `json:"cardGrid,omitempty"`
}

// WidgetType enumerates the supported widget types.
type WidgetType string

const (
	// WidgetTypeMetricCard displays a single metric with optional trend.
	WidgetTypeMetricCard WidgetType = "metric_card"

	// WidgetTypeContentBlock displays formatted text content.
	WidgetTypeContentBlock WidgetType = "content_block"

	// WidgetTypeRiskList displays a list of risks with severity.
	WidgetTypeRiskList WidgetType = "risk_list"

	// WidgetTypeDecisionList displays decisions requiring action.
	WidgetTypeDecisionList WidgetType = "decision_list"

	// WidgetTypeChecklist displays a checklist with completion status.
	WidgetTypeChecklist WidgetType = "checklist"

	// WidgetTypeChart displays data visualizations.
	WidgetTypeChart WidgetType = "chart"

	// WidgetTypeTable displays tabular data.
	WidgetTypeTable WidgetType = "table"

	// WidgetTypeDiagram displays diagrams (Mermaid, PlantUML, etc.).
	WidgetTypeDiagram WidgetType = "diagram"

	// WidgetTypeCallout displays highlighted information.
	WidgetTypeCallout WidgetType = "callout"

	// WidgetTypeQuote displays a quotation.
	WidgetTypeQuote WidgetType = "quote"

	// WidgetTypeImage displays an image.
	WidgetTypeImage WidgetType = "image"

	// WidgetTypeCode displays code with syntax highlighting.
	WidgetTypeCode WidgetType = "code"

	// WidgetTypeSequenceDiagram displays a UML-style sequence diagram of
	// actors (lanes) and ordered messages between them, colored by identity
	// role. Unlike the diagram widget (which renders opaque Mermaid/PlantUML
	// source), this is structured, themeable, token-driven data.
	WidgetTypeSequenceDiagram WidgetType = "sequence_diagram"

	// WidgetTypeSectionDivider displays a section title marker: a large index
	// number, a heading, and an optional lead. Realizes the pds- section-divider
	// component (plexusone/components).
	WidgetTypeSectionDivider WidgetType = "section_divider"

	// WidgetTypeCompare displays a side-by-side comparison of two or more
	// columns, each a titled list of statements. Realizes the pds- compare-panel
	// component (plexusone/components).
	WidgetTypeCompare WidgetType = "compare_panel"

	// WidgetTypeSystemDiagram displays a node/edge architecture diagram (SVG).
	// Realizes the pds- system-diagram component (plexusone/components).
	WidgetTypeSystemDiagram WidgetType = "system_diagram"

	// WidgetTypeCover displays a title/closing hero. Realizes the pds- cover
	// component (plexusone/components).
	WidgetTypeCover WidgetType = "cover"

	// WidgetTypeCardGrid displays a grid of themed cards (frame + HTML body).
	// Realizes a grid of the pds- card component (plexusone/components).
	WidgetTypeCardGrid WidgetType = "card_grid"
)

// SequenceSpec is the data for a sequence_diagram widget: a set of actors
// (vertical lifelines, left to right in declaration order) and ordered messages
// between them. It is a first-class design-system component — see the contract
// at plexusone/components (component: sequence-diagram). Colors are expressed as
// open-vocabulary roles that the theme resolves via --seq-color-<role>, so the
// same data restyles with the palette and each brand defines its own role names.
type SequenceSpec struct {
	// Eyebrow, Heading, Subhead render the slide header above the diagram.
	Eyebrow string `json:"eyebrow,omitempty"`
	Heading string `json:"heading,omitempty"`
	Subhead string `json:"subhead,omitempty"`

	// Actors are the lifelines, in left-to-right order. Message from/to
	// reference actor IDs; a message with from == to is a self-call.
	Actors []SequenceActor `json:"actors"`

	// Messages are the ordered interactions, top to bottom.
	Messages []SequenceMessage `json:"messages"`

	// Footnote is an optional muted caption below the diagram (e.g. a legend).
	Footnote string `json:"footnote,omitempty"`
}

// SequenceActor is one lifeline in a sequence diagram.
type SequenceActor struct {
	// ID is referenced by SequenceMessage From/To.
	ID string `json:"id"`

	// Label is the actor's display name.
	Label string `json:"label"`

	// Role selects the color slot via --seq-color-<role>. Open vocabulary:
	// any string the consuming theme binds a --seq-color-* for. Empty renders
	// in currentColor. See SequenceRole for conventional values.
	Role SequenceRole `json:"role,omitempty"`
}

// SequenceMessage is one interaction between actors (top to bottom).
type SequenceMessage struct {
	// From and To are actor IDs. From == To renders a self-call loop.
	From string `json:"from"`
	To   string `json:"to"`

	// Label is the message text.
	Label string `json:"label"`

	// Note is optional dimmed trailing text on the label.
	Note string `json:"note,omitempty"`

	// Role selects the arrow color via --seq-color-<role> (open vocabulary; see
	// SequenceRole). Empty renders in currentColor.
	Role SequenceRole `json:"role,omitempty"`

	// Dashed renders the arrow as a dashed line (e.g. conditional/optional).
	Dashed bool `json:"dashed,omitempty"`
}

// SequenceRole is an OPEN color role. The renderer maps role "X" to the CSS
// custom property var(--seq-color-X, currentColor); a theme binds --seq-color-*
// for whatever roles its data uses. It is a plain string — any value is valid.
// The constants below are the conventional identity roles (agent, human, workload), offered
// for convenience and discoverability; they are NOT an exhaustive set, and other
// brands define their own (e.g. "primary", "accent").
type SequenceRole string

const (
	SequenceRoleAgent    SequenceRole = "agent"
	SequenceRoleHuman    SequenceRole = "human"
	SequenceRoleWorkload SequenceRole = "workload"
	SequenceRoleSuccess  SequenceRole = "success"
	SequenceRoleAccent   SequenceRole = "accent"
	SequenceRoleMuted    SequenceRole = "muted"
)

// SectionDividerSpec is the data for a section_divider widget: a slide/section
// title marker. Realizes the pds- section-divider component. The number accent
// reads the shared --role-color-<kind> when Kind is set, else --sd-accent.
type SectionDividerSpec struct {
	Number string `json:"number,omitempty"`
	Title  string `json:"title"`
	Lead   string `json:"lead,omitempty"`
	// Kind is an open role for the number accent (empty → --sd-accent).
	Kind string `json:"kind,omitempty"`
}

// CompareSpec is the data for a compare_panel widget: a side-by-side comparison.
// Realizes the pds- compare-panel component. Eyebrow/Heading/Subhead render the
// optional slide header above the columns (mirrors SequenceSpec).
type CompareSpec struct {
	Eyebrow string `json:"eyebrow,omitempty"`
	Heading string `json:"heading,omitempty"`
	Subhead string `json:"subhead,omitempty"`
	// Label is the accessible name for the comparison group.
	Label string `json:"label,omitempty"`
	// Columns are the comparison columns, left to right.
	Columns []CompareColumn `json:"columns"`
	// Footnote is an optional muted caption below the columns.
	Footnote string `json:"footnote,omitempty"`
}

// CompareColumn is one column of a compare_panel.
type CompareColumn struct {
	Title string `json:"title,omitempty"`
	// Kind is an open role for the column accent (heading, border, tint).
	Kind  string        `json:"kind,omitempty"`
	Items []CompareItem `json:"items,omitempty"`
}

// CompareItem is one row in a compare column. A row with no Label is a plain
// statement.
type CompareItem struct {
	Label string `json:"label,omitempty"`
	Value string `json:"value"`
}

// SystemDiagramSpec is the data for a system_diagram widget: a node/edge
// architecture diagram (SVG). Realizes the pds- system-diagram component. Nodes
// are positioned in the ViewBox space; edges auto-clip to node borders.
type SystemDiagramSpec struct {
	Eyebrow string       `json:"eyebrow,omitempty"`
	Heading string       `json:"heading,omitempty"`
	Subhead string       `json:"subhead,omitempty"`
	ViewBox string       `json:"viewBox,omitempty"`
	Label   string       `json:"label,omitempty"`
	Nodes   []SystemNode `json:"nodes"`
	Edges   []SystemEdge `json:"edges"`
}

// SystemNode is one box in a system_diagram.
type SystemNode struct {
	ID       string  `json:"id"`
	Label    string  `json:"label"`
	Sublabel string  `json:"sublabel,omitempty"`
	Role     string  `json:"role,omitempty"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	W        float64 `json:"w"`
	H        float64 `json:"h"`
	Dashed   bool    `json:"dashed,omitempty"`
}

// SystemEdge is one connection in a system_diagram (auto-clipped to borders).
type SystemEdge struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Label  string `json:"label,omitempty"`
	Dashed bool   `json:"dashed,omitempty"`
}

// CoverSpec is the data for a cover widget: a title/closing hero. Realizes the
// pds- cover component. Body is authored HTML (wordmark/heading/lead/footer) that
// the widget lays out and styles via .pds-cover-* classes.
type CoverSpec struct {
	Align string `json:"align,omitempty"` // "left" (default) or "center"
	Body  string `json:"body,omitempty"`  // authored hero markup
}

// CardGridSpec is the data for a card_grid widget: an optional slide header, a
// grid of themed cards, and optional trailing content. Realizes a grid of the
// pds- card component.
type CardGridSpec struct {
	Eyebrow  string     `json:"eyebrow,omitempty"`
	Heading  string     `json:"heading,omitempty"`
	Subhead  string     `json:"subhead,omitempty"`
	Cols     int        `json:"cols,omitempty"` // grid columns (default = len(Cards))
	Cards    []CardSpec `json:"cards"`
	After    string     `json:"after,omitempty"` // optional HTML below the grid (legend, lead, …)
	Footnote string     `json:"footnote,omitempty"`
}

// CardSpec is one card in a card_grid: a themed frame (Kind → --role-color) with
// an authored HTML body.
type CardSpec struct {
	Kind    string `json:"kind,omitempty"`
	Variant string `json:"variant,omitempty"` // "default" or "row"
	Body    string `json:"body,omitempty"`    // authored card body markup
}

// Status represents a status indicator value.
type Status string

const (
	StatusGood     Status = "good"
	StatusWarning  Status = "warning"
	StatusCritical Status = "critical"
	StatusNeutral  Status = "neutral"
)

// Trend represents a trend direction.
type Trend string

const (
	TrendUp   Trend = "up"
	TrendDown Trend = "down"
	TrendFlat Trend = "flat"
)

// ContentFormat specifies the format of content.
type ContentFormat string

const (
	ContentFormatMarkdown ContentFormat = "markdown"
	ContentFormatHTML     ContentFormat = "html"
	ContentFormatPlain    ContentFormat = "plain"
)

// ListItem represents an item in a list widget.
type ListItem struct {
	// Text is the item text.
	Text string `json:"text"`

	// Severity is the risk severity (for risk_list).
	Severity Severity `json:"severity,omitempty"`

	// Status is the item status.
	Status Status `json:"status,omitempty"`

	// Mitigation is the risk mitigation (for risk_list).
	Mitigation string `json:"mitigation,omitempty"`

	// Owner is the responsible party (for risk_list, decision_list).
	Owner string `json:"owner,omitempty"`

	// Deadline is the due date (for decision_list).
	Deadline string `json:"deadline,omitempty"`

	// Checked indicates completion status (for checklist).
	Checked bool `json:"checked,omitempty"`

	// Description provides additional detail.
	Description string `json:"description,omitempty"`
}

// Severity represents risk severity levels.
type Severity string

const (
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

// ChartType specifies the type of chart.
type ChartType string

const (
	ChartTypeBar         ChartType = "bar"
	ChartTypeLine        ChartType = "line"
	ChartTypePie         ChartType = "pie"
	ChartTypeDonut       ChartType = "donut"
	ChartTypeArea        ChartType = "area"
	ChartTypeScatter     ChartType = "scatter"
	ChartTypeRadar       ChartType = "radar"
	ChartTypeGauge       ChartType = "gauge"
	ChartTypeHeatmap     ChartType = "heatmap"
	ChartTypeTreemap     ChartType = "treemap"
	ChartTypeSankey      ChartType = "sankey"
	ChartTypeWaterfall   ChartType = "waterfall"
	ChartTypeFunnel      ChartType = "funnel"
	ChartTypeCandlestick ChartType = "candlestick"
)

// ChartData contains data for chart rendering.
type ChartData struct {
	// Labels are the data labels (x-axis for most charts).
	Labels []string `json:"labels,omitempty"`

	// Series contains the data series.
	Series []ChartSeries `json:"series,omitempty"`
}

// ChartSeries represents a single data series in a chart.
type ChartSeries struct {
	// Name is the series name.
	Name string `json:"name,omitempty"`

	// Values are the data values.
	Values []float64 `json:"values"`

	// Color is the series color (optional).
	Color string `json:"color,omitempty"`
}

// ChartOptions contains chart rendering options.
type ChartOptions struct {
	// ShowLegend controls legend visibility.
	ShowLegend bool `json:"showLegend,omitempty"`

	// ShowGrid controls grid visibility.
	ShowGrid bool `json:"showGrid,omitempty"`

	// ShowLabels controls data label visibility.
	ShowLabels bool `json:"showLabels,omitempty"`

	// Stacked enables stacked chart mode.
	Stacked bool `json:"stacked,omitempty"`

	// XAxisLabel is the x-axis label.
	XAxisLabel string `json:"xAxisLabel,omitempty"`

	// YAxisLabel is the y-axis label.
	YAxisLabel string `json:"yAxisLabel,omitempty"`
}

// TableColumn defines a table column.
type TableColumn struct {
	// Key is the column key (matches row data keys).
	Key string `json:"key"`

	// Header is the column header text.
	Header string `json:"header"`

	// Width is the column width (e.g., "100px", "20%").
	Width string `json:"width,omitempty"`

	// Align is the text alignment.
	Align Alignment `json:"align,omitempty"`
}

// Alignment specifies text alignment.
type Alignment string

const (
	AlignLeft   Alignment = "left"
	AlignCenter Alignment = "center"
	AlignRight  Alignment = "right"
)

// DiagramType specifies the diagram format.
type DiagramType string

const (
	DiagramTypeMermaid  DiagramType = "mermaid"
	DiagramTypePlantUML DiagramType = "plantuml"
	DiagramTypeGraphviz DiagramType = "graphviz"
	DiagramTypeD2       DiagramType = "d2"
)

// CalloutType specifies the callout style.
type CalloutType string

const (
	CalloutTypeInfo    CalloutType = "info"
	CalloutTypeWarning CalloutType = "warning"
	CalloutTypeError   CalloutType = "error"
	CalloutTypeSuccess CalloutType = "success"
	CalloutTypeTip     CalloutType = "tip"
)
