# internal/chart

Standard-library-only, server-side SVG charts for the financial calculator. Every
function returns `template.HTML` that is safe to embed directly in `html/template`:
all text is XML-escaped and truncated inside the package, numbers are sanitized
(NaN/±Inf → 0, clamped to ±1e15), and the output has no `<script>`, no event
handlers, no `style` attributes and no external references (works under
`default-src 'self'`). Output is deterministic, so it is golden-test friendly.

## Charts

| Function | Use it for |
|---|---|
| `Line(LineChart)` | balances over time; "invest now vs. wait" with a shaded, labeled gap; stacked contributions vs. growth; markers like "Debt-free: Mar 2031" |
| `Bar(BarChart)` | grouped or stacked bars, horizontal (mobile-friendly) or vertical; `Compare` labels each category's difference from the first |
| `Donut(DonutChart)` | 50/30/20 budget, where your paycheck goes (≤ 8 slices, rest folds into "Other") |
| `Progress(ProgressChart)` | emergency-fund meter with milestone ticks |
| `Timeline(TimelineChart)` | vertical milestone timeline with dates/ages and time between events |
| `Waterfall(WaterfallChart)` | gross pay → taxes → take-home → rent → loans → saved |

Every chart type has a `Table() chart.Table` method (`Caption`, `Header`, `Rows`
of plain strings). **Render it** next to the chart (e.g. in a `<details>` or a
visually-hidden block) so screen-reader users get the data. The SVG itself has
`role="img"`, `<title>` and a generated `<desc>` summary (override with `Desc`),
plus native `<title>` hover tooltips on bars, slices and yearly columns.

## Usage

```go
import "github.com/nborkert/financialCalc/internal/chart"

c := chart.LineChart{
    Title:    "Invest now vs. wait 5 years",
    StartAge: 25, // x is months from now; axis shows ages
    Series: []chart.Series{
        {Name: "Invest now", Points: now, Fill: true},
        {Name: "Wait 5 years", Points: wait, Dashed: true},
    },
    Gap:     &chart.Gap{A: 0, B: 1, Label: "cost of waiting"}, // shows "+$412k"
    Markers: []chart.Marker{{X: 60, Label: "Start investing (wait)"}},
}
data := map[string]any{"Chart": chart.Line(c), "Table": c.Table()}
```

```html
<figure>
  {{.Chart}}
  <details><summary>Show the numbers</summary>
    <table><caption>{{.Table.Caption}}</caption>
      <tr>{{range .Table.Header}}<th scope="col">{{.}}</th>{{end}}</tr>
      {{range .Table.Rows}}<tr>{{range .}}<td>{{.}}</td>{{end}}</tr>{{end}}
    </table>
  </details>
</figure>
```

Conventions: x for `XMonths` (default) is months from now (0 = now), labeled
Now/5y/10y, by age (`StartAge`) or calendar year (`StartYear`); `XLinear` is a plain
number axis. On a `Stacked` chart, a series with `Overlay: true` is drawn unstacked as a
line on top (e.g. a dashed baseline total over per-debt bands) and is excluded from the
stack and the table's Total column. `Format` is `Currency` (default), `Number` or `Percent` (values already
in percent units). Colors are palette slots 1–8 (`Color: 0` = by position); keep a
scenario's slot stable across charts.

## Theming (web layer)

Charts render acceptably unstyled (series use the light palette; text, grid and
axes use `currentColor`). For full light/dark theming, add `chart.CSS` to the site
stylesheet (it is a constant — write it into `static/` or concatenate it; it has no
inline script and no `url()`). It honours `prefers-color-scheme` and an explicit
`<html data-theme="dark|light">` toggle, and `forced-colors`.

Custom properties: `--fc-1` … `--fc-8` (categorical, CVD-validated order),
`--fc-surface` (chart background: halos, rings — **set this to your card/page
background**), `--fc-pos`, `--fc-neg` (waterfall), `--fc-good` (completed goal).

Classes: `.fc-chart` + `.fc-line|bar|donut|progress|timeline|waterfall` (root),
`.fc-f1…8` (fill), `.fc-l1…8` (stroke), `.fc-halo`, `.fc-ring`, `.fc-pos`,
`.fc-neg`, `.fc-total`, `.fc-good`, `.fc-track`, `.fc-grid`, `.fc-axis`,
`.fc-muted`, `.fc-hit` (hover targets).

The SVG uses `width="100%"` with a 400-unit-wide viewBox (legible at 360px). On
wide screens constrain the container (e.g. `max-width: 720px`) so text doesn't
grow too large.

## Visual review

```sh
CHART_GALLERY=1 go test -run TestWriteGallery ./internal/chart/
# optional: CHART_GALLERY_OUT=/path/gallery.html
```
writes an HTML page with every chart in light, dark and phone-width columns,
including hostile-input cases.
