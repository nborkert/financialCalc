package chart

import (
	"html/template"
	"math"
	"sort"
	"strconv"
	"strings"
)

// XScale selects how x values are interpreted.
type XScale int

const (
	// XMonths treats x as months from "now" (0 = today) and labels the axis
	// in years (Now, 5y, 10y), ages (StartAge) or calendar years (StartYear).
	XMonths XScale = iota
	// XLinear treats x as a plain number with nice ticks.
	XLinear
)

// Point is one (x, y) observation.
type Point struct{ X, Y float64 }

// Series is one line (and optional area) in a [LineChart].
type Series struct {
	Name   string
	Points []Point
	// Color is a 1-based palette slot (1–8); 0 picks the slot from the
	// series position. Keep a series' color stable across scenarios.
	Color int
	// Fill washes the area between the line and zero. Ignored when stacked.
	Fill bool
	// Dashed draws the line dashed (e.g. a hypothetical or "wait" scenario).
	Dashed bool
	// Overlay draws this series unstacked, as a line on top of the stacked
	// areas, even when LineChart.Stacked is set (e.g. a dashed baseline
	// total over per-debt bands). It is excluded from the stack and its
	// Total. Ignored when the chart is not stacked.
	Overlay bool
}

// Gap shades the region between two series and labels the dollar
// difference at the right end, e.g. "invest now" vs "wait 5 years".
type Gap struct {
	A, B  int    // indices into LineChart.Series
	Label string // e.g. "cost of waiting"; the amount is added automatically
}

// Marker is a vertical annotation at x (e.g. "Debt-free: Mar 2031").
type Marker struct {
	X     float64
	Label string
	// Dot, when true, also draws a dot at (X, Y).
	Dot bool
	Y   float64
}

// LineChart describes a multi-series line/area chart.
type LineChart struct {
	ID     string // optional element id prefix; derived from content if empty
	Title  string // accessible name (also the first line of the tooltip)
	Desc   string // accessible summary; generated from the data if empty
	Width  int    // viewBox width (default 400)
	Height int    // viewBox height (default 260)

	X         XScale
	StartAge  int // XMonths: label ticks by age (takes precedence)
	StartYear int // XMonths: label ticks by calendar year
	XLabel    string
	Y         Format

	Series []Series
	// Stacked stacks series by point index (series must share x values),
	// e.g. contributions (bottom) + growth (top).
	Stacked bool
	Gap     *Gap
	Markers []Marker

	HideEndLabels bool
	HideLegend    bool
}

const maxPoints = 1200

type lseries struct {
	name    string
	slot    int
	pts     []Point // as drawn (stacked tops when stacked)
	base    []float64
	own     []float64 // series' own values
	fill    bool
	dashed  bool
	overlay bool // drawn unstacked on a stacked chart
}

// stacked reports whether s is part of the stack on a stacked chart.
func (s lseries) stacked(chartStacked bool) bool { return chartStacked && !s.overlay }

// lastStacked returns the index of the top stacked series, or -1.
func lastStacked(ss []lseries) int {
	for i := len(ss) - 1; i >= 0; i-- {
		if !ss[i].overlay {
			return i
		}
	}
	return -1
}

func countStacked(ss []lseries) int {
	n := 0
	for _, s := range ss {
		if !s.overlay {
			n++
		}
	}
	return n
}

func prepSeries(in []Series, stacked bool) []lseries {
	out := make([]lseries, 0, len(in))
	for i, s := range in {
		if i >= 8 {
			break // never cycle hues past 8
		}
		pts := make([]Point, 0, len(s.Points))
		for _, p := range s.Points {
			pts = append(pts, Point{clean(p.X), clean(p.Y)})
		}
		overlay := stacked && s.Overlay
		if !stacked || overlay {
			sort.SliceStable(pts, func(a, b int) bool { return pts[a].X < pts[b].X })
		}
		if len(pts) > maxPoints {
			stride := (len(pts) + maxPoints - 1) / maxPoints
			ds := make([]Point, 0, maxPoints+1)
			for j := 0; j < len(pts); j += stride {
				ds = append(ds, pts[j])
			}
			if ds[len(ds)-1] != pts[len(pts)-1] {
				ds = append(ds, pts[len(pts)-1])
			}
			pts = ds
		}
		ls := lseries{name: s.Name, slot: slot(s.Color, i), pts: pts, fill: s.Fill, dashed: s.Dashed, overlay: overlay}
		ls.own = make([]float64, len(pts))
		ls.base = make([]float64, len(pts))
		for j, p := range pts {
			ls.own[j] = p.Y
		}
		out = append(out, ls)
	}
	if stacked {
		prevIdx := -1
		for k := range out {
			if out[k].overlay {
				continue
			}
			if prevIdx < 0 {
				prevIdx = k
				continue
			}
			prev := out[prevIdx]
			prevIdx = k
			for j := range out[k].pts {
				if j < len(prev.pts) {
					out[k].base[j] = prev.pts[j].Y
				}
				out[k].pts[j].Y = clean(out[k].base[j] + out[k].own[j])
			}
		}
	}
	return out
}

// valueAt linearly interpolates the drawn y (and own y) at x.
func valueAt(s lseries, x float64) (top, own float64, ok bool) {
	p := s.pts
	if len(p) == 0 || x < p[0].X-1e-9 || x > p[len(p)-1].X+1e-9 {
		return 0, 0, false
	}
	i := sort.Search(len(p), func(i int) bool { return p[i].X >= x })
	if i >= len(p) {
		i = len(p) - 1
	}
	if i == 0 || p[i].X == x {
		return p[i].Y, s.own[i], true
	}
	a, b := p[i-1], p[i]
	t := (x - a.X) / (b.X - a.X)
	return a.Y + t*(b.Y-a.Y), s.own[i-1] + t*(s.own[i]-s.own[i-1]), true
}

type xtick struct {
	v     float64
	label string
}

func (c LineChart) yearOffset() (int, string) {
	switch {
	case c.StartAge > 0 && c.StartAge < 150:
		return c.StartAge, "Age"
	case c.StartYear > 1800 && c.StartYear < 3000:
		return c.StartYear, ""
	}
	return 0, ""
}

// xLabelFor describes an x value in words (tooltips, table rows).
func (c LineChart) xLabelFor(x float64) string {
	if c.X == XLinear {
		return formatFull(x, Number)
	}
	off, _ := c.yearOffset()
	m := int(math.Round(x))
	switch {
	case c.StartAge > 0 && off == c.StartAge:
		return "Age " + strconv.Itoa(off+m/12)
	case off > 0:
		return strconv.Itoa(off + m/12)
	case m == 0:
		return "Now"
	case m%12 == 0:
		return "Year " + strconv.Itoa(m/12)
	default:
		return "Month " + strconv.Itoa(m)
	}
}

func (c LineChart) xTicks(lo, hi float64, maxTicks int) []xtick {
	if maxTicks < 2 {
		maxTicks = 2
	}
	if c.X == XLinear {
		var out []xtick
		ticks := niceTicks(lo, hi, maxTicks)
		fm := tickFormatter(ticks, Number)
		for _, t := range ticks {
			if t >= lo-1e-9 && t <= hi+1e-9 {
				out = append(out, xtick{t, fm(t)})
			}
		}
		return out
	}
	span := hi - lo
	var out []xtick
	if span < 24 { // under two years: month ticks
		step := 1.0
		for _, s := range []float64{1, 2, 3, 6, 12} {
			step = s
			if span/s <= float64(maxTicks-1) {
				break
			}
		}
		for m := math.Ceil(lo/step) * step; m <= hi+1e-9; m += step {
			l := strconv.Itoa(int(m)) + "mo"
			if m == 0 {
				l = "Now"
			}
			out = append(out, xtick{m, l})
		}
		return out
	}
	off, _ := c.yearOffset()
	years := span / 12
	step := 1.0
	for _, s := range []float64{1, 2, 5, 10, 20, 25, 50, 100} {
		step = s
		if years/s <= float64(maxTicks-1) {
			break
		}
	}
	y0 := float64(off) + lo/12
	y1 := float64(off) + hi/12
	for y := math.Ceil(y0/step-1e-9) * step; y <= y1+1e-9; y += step {
		m := (y - float64(off)) * 12
		var l string
		switch {
		case off > 0:
			l = strconv.Itoa(int(y))
		case y == 0:
			l = "Now"
		default:
			l = strconv.Itoa(int(y)) + "y"
		}
		out = append(out, xtick{m, l})
	}
	return out
}

// Line renders a multi-series line/area chart.
func Line(c LineChart) template.HTML {
	W, H := dims(c.Width, c.Height, 400, 260)
	ss := prepSeries(c.Series, c.Stacked)
	xmin, xmax := math.Inf(1), math.Inf(-1)
	ymin, ymax := 0.0, 0.0
	n := 0
	for _, s := range ss {
		for j, p := range s.pts {
			n++
			xmin, xmax = math.Min(xmin, p.X), math.Max(xmax, p.X)
			ymin, ymax = math.Min(ymin, p.Y), math.Max(ymax, p.Y)
			ymin, ymax = math.Min(ymin, s.base[j]), math.Max(ymax, s.base[j])
		}
	}
	if n == 0 {
		return emptyState("line", W, H, c.ID, c.Title, c.Desc)
	}
	for _, m := range c.Markers {
		if m.Dot {
			y := clean(m.Y)
			ymin, ymax = math.Min(ymin, y), math.Max(ymax, y)
		}
	}
	if xmin == xmax {
		if c.X == XMonths {
			xmax = xmin + 12
		} else {
			xmax = xmin + 1
		}
	}
	yt := niceTicks(ymin, ymax, 5)
	ylo, yhi := yt[0], yt[len(yt)-1]
	yfmt := tickFormatter(yt, c.Y)

	// Layout.
	var legendItems []legendItem
	if !c.HideLegend && len(ss) > 1 {
		for _, s := range ss {
			legendItems = append(legendItems, legendItem{slot: s.slot, label: s.name, line: !s.stacked(c.Stacked), dash: s.dashed})
		}
	}
	var lg strings.Builder
	legendH := legend(&lg, legendItems, 0, 4, W)
	if legendH > 0 {
		legendH += 6
	}
	left := 8.0
	for _, t := range yt {
		left = math.Max(left, textW(yfmt(t), fsSmall)+10)
	}
	right := 10.0
	endLabels := make([]string, len(ss))
	if !c.HideEndLabels {
		for i, s := range ss {
			if len(s.pts) > 0 {
				endLabels[i] = formatCompact(s.own[len(s.own)-1], c.Y)
				right = math.Max(right, textW(endLabels[i], fsSmall)+16)
			}
		}
	}
	right = math.Min(right, W*0.25)

	// Marker label rows (stagger to avoid overlaps).
	type mk struct {
		x, y   float64
		label  string
		row    int
		anchor string
		lx     float64
		dot    bool
	}
	pw := W - left - right
	px := func(x float64) float64 { return left + (clean(x)-xmin)/(xmax-xmin)*pw }
	var marks []mk
	rowsEnd := [3]float64{-1e9, -1e9, -1e9}
	maxRow := -1
	for _, m := range c.Markers {
		x := clean(m.X)
		if x < xmin-1e-9 || x > xmax+1e-9 {
			continue
		}
		label := truncate(m.Label, 40)
		X := px(x)
		tw := textW(label, fsSmall)
		anchor, lx0 := "start", X-3
		if X > left+pw/2 {
			anchor, lx0 = "end", X+3-tw
		}
		lx1 := lx0 + tw
		row := -1
		for r := range rowsEnd {
			if lx0 > rowsEnd[r]+6 {
				row = r
				break
			}
		}
		if row < 0 {
			row = len(rowsEnd) - 1
		}
		rowsEnd[row] = lx1
		if row > maxRow {
			maxRow = row
		}
		lx := X - 3
		if anchor == "end" {
			lx = X + 3
		}
		marks = append(marks, mk{x: X, y: clean(m.Y), label: label, row: row, anchor: anchor, lx: lx, dot: m.Dot})
	}
	markH := float64(maxRow+1) * 14
	top := legendH + markH + 8
	bottom := 22.0
	if c.XLabel != "" || (c.X == XMonths && c.StartAge > 0) {
		bottom += 14
	}
	ph := H - top - bottom
	if ph < 60 {
		H += 60 - ph
		ph = 60
	}
	py := func(y float64) float64 { return top + (yhi-clean(y))/(yhi-ylo)*ph }
	pr := left + pw

	var b strings.Builder
	b.WriteString(lg.String())

	// Grid + y labels.
	b.WriteString(`<g class="fc-grid" stroke="currentColor" stroke-opacity="0.12" stroke-width="1">`)
	for _, t := range yt {
		if t == 0 {
			continue
		}
		y := py(t)
		b.WriteString(`<line x1="` + f(left) + `" y1="` + f(y) + `" x2="` + f(pr) + `" y2="` + f(y) + `"/>`)
	}
	b.WriteString(`</g><g font-size="` + f(fsSmall) + `" ` + attrMuted + `>`)
	for _, t := range yt {
		text(&b, left-6, py(t)+4, "end", "", yfmt(t))
	}
	xts := c.xTicks(xmin, xmax, int(pw/56)+1)
	for _, t := range xts {
		x := px(t.v)
		anchor := "middle"
		if x-left < 10 {
			anchor = "start"
		} else if pr-x < 10 {
			anchor = "end"
		}
		text(&b, x, top+ph+15, anchor, "", t.label)
	}
	xl := c.XLabel
	if xl == "" && c.X == XMonths && c.StartAge > 0 {
		xl = "Age"
	}
	if xl != "" {
		text(&b, left+pw/2, top+ph+30, "middle", "", xl)
	}
	b.WriteString(`</g>`)
	// Zero baseline.
	b.WriteString(`<line class="fc-axis" x1="` + f(left) + `" y1="` + f(py(0)) + `" x2="` + f(pr) + `" y2="` + f(py(0)) + `" stroke="currentColor" stroke-opacity="0.35"/>`)

	// Gap shading.
	var defs string
	gapAmount, gapOK := 0.0, false
	var gapLabelY, gapYA, gapYB float64
	if g := c.Gap; g != nil && g.A >= 0 && g.B >= 0 && g.A < len(ss) && g.B < len(ss) && g.A != g.B &&
		len(ss[g.A].pts) > 0 && len(ss[g.B].pts) > 0 {
		a, bb := ss[g.A], ss[g.B]
		gapOK = true
		la, lb := a.pts[len(a.pts)-1].Y, bb.pts[len(bb.pts)-1].Y
		gapAmount = la - lb
		gs := a.slot
		if lb > la {
			gs = bb.slot
		}
		defs = `<pattern id="` + idToken + `-hatch" width="6" height="6" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">` +
			`<line x1="0" y1="0" x2="0" y2="6" ` + strokeAttr(gs) + ` stroke-width="1.5" stroke-opacity="0.45"/></pattern>`
		var p strings.Builder
		for j, pt := range a.pts {
			if j == 0 {
				p.WriteString("M")
			} else {
				p.WriteString("L")
			}
			p.WriteString(f(px(pt.X)) + " " + f(py(pt.Y)))
		}
		for j := len(bb.pts) - 1; j >= 0; j-- {
			p.WriteString("L" + f(px(bb.pts[j].X)) + " " + f(py(bb.pts[j].Y)))
		}
		p.WriteString("Z")
		tip := truncate(a.name, 30) + " vs " + truncate(bb.name, 30) + ": " + formatFull(math.Abs(gapAmount), c.Y) + " difference"
		b.WriteString(`<path d="` + p.String() + `" ` + fillAttr(gs) + ` fill-opacity="0.10"/>`)
		b.WriteString(`<path d="` + p.String() + `" fill="url(#` + idToken + `-hatch)">` + tooltip(tip) + `</path>`)
		gapYA, gapYB = py(la), py(lb)
		gapLabelY = (gapYA + gapYB) / 2
	}

	// Areas.
	for _, s := range ss {
		if len(s.pts) == 0 || (!c.Stacked && !s.fill) || s.overlay {
			continue
		}
		var p strings.Builder
		for j, pt := range s.pts {
			if j == 0 {
				p.WriteString("M")
			} else {
				p.WriteString("L")
			}
			p.WriteString(f(px(pt.X)) + " " + f(py(pt.Y)))
		}
		op := "0.12"
		if c.Stacked {
			op = "0.38"
			for j := len(s.pts) - 1; j >= 0; j-- {
				p.WriteString("L" + f(px(s.pts[j].X)) + " " + f(py(s.base[j])))
			}
		} else {
			p.WriteString("L" + f(px(s.pts[len(s.pts)-1].X)) + " " + f(py(0)) + "L" + f(px(s.pts[0].X)) + " " + f(py(0)))
		}
		p.WriteString("Z")
		b.WriteString(`<path d="` + p.String() + `" ` + fillAttr(s.slot) + ` fill-opacity="` + op + `"/>`)
	}

	// Lines (overlays last, so they sit on top of the stack).
	order := make([]lseries, 0, len(ss))
	for _, s := range ss {
		if !s.overlay {
			order = append(order, s)
		}
	}
	for _, s := range ss {
		if s.overlay {
			order = append(order, s)
		}
	}
	for _, s := range order {
		if len(s.pts) == 0 {
			continue
		}
		dash := ""
		if s.dashed {
			dash = ` stroke-dasharray="6 4"`
		}
		if len(s.pts) == 1 {
			continue // drawn as a dot below
		}
		var p strings.Builder
		for j, pt := range s.pts {
			if j == 0 {
				p.WriteString("M")
			} else {
				p.WriteString("L")
			}
			p.WriteString(f(px(pt.X)) + " " + f(py(pt.Y)))
		}
		b.WriteString(`<path d="` + p.String() + `" fill="none" ` + strokeAttr(s.slot) +
			` stroke-width="2" stroke-linejoin="round" stroke-linecap="round"` + dash + `/>`)
	}

	// Markers.
	for _, m := range marks {
		b.WriteString(`<line x1="` + f(m.x) + `" y1="` + f(top-2) + `" x2="` + f(m.x) + `" y2="` + f(top+ph) +
			`" stroke="currentColor" stroke-opacity="0.55" stroke-width="1.5" stroke-dasharray="6 4" class="fc-axis"/>`)
		ly := legendH + float64(m.row)*14 + 11
		text(&b, m.lx, ly, m.anchor, `font-size="`+f(fsSmall)+`" font-weight="600"`, m.label)
		if m.dot {
			b.WriteString(`<circle cx="` + f(m.x) + `" cy="` + f(py(m.y)) + `" r="4.5" fill="currentColor" class="fc-ring" stroke="#ffffff" stroke-width="2"/>`)
		}
	}

	// Gap annotation.
	if gapOK && math.Abs(gapYA-gapYB) >= 1 {
		bx := pr + 4
		y0, y1 := math.Min(gapYA, gapYB), math.Max(gapYA, gapYB)
		b.WriteString(`<path d="M` + f(bx-2) + " " + f(y0) + "H" + f(bx) + "V" + f(y1) + "H" + f(bx-2) +
			`" fill="none" stroke="currentColor" stroke-opacity="0.6" stroke-width="1.2" class="fc-axis"/>`)
		amt := formatCompact(math.Abs(gapAmount), c.Y)
		if gapAmount > 0 || gapAmount < 0 {
			amt = "+" + amt
		}
		label := truncate(c.Gap.Label, 32)
		ty := gapLabelY
		if y1-y0 < 30 { // too thin: place above the upper line
			ty = y0 - 18
			if ty < top+12 {
				ty = y1 + 16
			}
		}
		text(&b, pr-8, ty, "end", `font-size="`+f(fsBig)+`" font-weight="700" `+attrHalo, amt)
		if label != "" {
			text(&b, pr-8, ty+14, "end", `font-size="`+f(fsSmall)+`" font-weight="600" `+attrHalo, label)
		}
	}

	// End dots and labels.
	type el struct {
		y, ly float64
		s     string
	}
	var els []el
	for i, s := range ss {
		if len(s.pts) == 0 {
			continue
		}
		last := s.pts[len(s.pts)-1]
		x, y := px(last.X), py(last.Y)
		b.WriteString(`<circle cx="` + f(x) + `" cy="` + f(y) + `" r="4" class="fc-f` + strconv.Itoa(s.slot) +
			` fc-ring" fill="` + PaletteLight[s.slot-1] + `" stroke="#ffffff" stroke-width="2"/>`)
		if endLabels[i] != "" {
			ly := y
			if s.stacked(c.Stacked) {
				ly = (py(s.base[len(s.base)-1]) + y) / 2
			}
			els = append(els, el{y: y, ly: ly, s: endLabels[i]})
		}
	}
	sort.SliceStable(els, func(a, b int) bool { return els[a].ly < els[b].ly })
	for i := 1; i < len(els); i++ {
		if els[i].ly-els[i-1].ly < 13 {
			els[i].ly = els[i-1].ly + 13
		}
	}
	for _, e := range els {
		lx := pr + 10
		if math.Abs(e.ly-e.y) > 3 {
			b.WriteString(`<line x1="` + f(pr+4) + `" y1="` + f(e.y) + `" x2="` + f(lx-2) + `" y2="` + f(e.ly-4) +
				`" stroke="currentColor" stroke-opacity="0.4" class="fc-axis"/>`)
		}
		text(&b, lx, e.ly+4, "", `font-size="`+f(fsSmall)+`" font-weight="600"`, e.s)
	}

	// Hover columns with native tooltips.
	cols := c.sampleXs(ss, xmin, xmax)
	if len(cols) > 0 {
		b.WriteString(`<g class="fc-hit" fill="#000000" fill-opacity="0">`)
		for i, x := range cols {
			x0 := left
			if i > 0 {
				x0 = (px(cols[i-1]) + px(x)) / 2
			}
			x1 := pr
			if i < len(cols)-1 {
				x1 = (px(cols[i+1]) + px(x)) / 2
			}
			var tip strings.Builder
			tip.WriteString(c.xLabelFor(x))
			for _, s := range ss {
				if _, own, ok := valueAt(s, x); ok {
					tip.WriteString(" · " + truncate(s.name, 24) + " " + formatFull(own, c.Y))
				}
			}
			b.WriteString(`<rect x="` + f(x0) + `" y="` + f(top) + `" width="` + f(math.Max(x1-x0, 0.1)) + `" height="` + f(ph) + `">` +
				"<title>" + escLong(tip.String()) + "</title></rect>")
		}
		b.WriteString(`</g>`)
	}

	body := b.String()
	desc := c.Desc
	if desc == "" {
		desc = c.summary(ss, gapOK, gapAmount)
	}
	return svgDoc("line", W, H, c.ID, c.Title, desc, defs, body)
}

// sampleXs picks the x positions used for hover columns and table rows:
// yearly for month charts (bounded), otherwise up to 40 evenly spread points.
func (c LineChart) sampleXs(ss []lseries, xmin, xmax float64) []float64 {
	if math.IsInf(xmin, 0) || math.IsInf(xmax, 0) {
		return nil
	}
	var xs []float64
	if c.X == XMonths && xmax-xmin >= 24 {
		stepM := 12.0
		for (xmax-xmin)/stepM > 60 {
			stepM += 12
		}
		for m := math.Ceil(xmin/stepM) * stepM; m <= xmax+1e-9; m += stepM {
			xs = append(xs, m)
		}
		if len(xs) == 0 || xs[len(xs)-1] < xmax-1e-9 {
			xs = append(xs, xmax)
		}
		return xs
	}
	seen := map[float64]bool{}
	for _, s := range ss {
		for _, p := range s.pts {
			seen[p.X] = true
		}
	}
	for x := range seen {
		xs = append(xs, x)
	}
	sort.Float64s(xs)
	if len(xs) > 40 {
		out := make([]float64, 0, 41)
		stride := float64(len(xs)-1) / 39
		for i := 0; i < 40; i++ {
			out = append(out, xs[int(math.Round(float64(i)*stride))])
		}
		xs = out
	}
	return xs
}

func (c LineChart) summary(ss []lseries, gapOK bool, gap float64) string {
	var parts []string
	for _, s := range ss {
		if len(s.own) == 0 {
			continue
		}
		parts = append(parts, truncate(s.name, 40)+" ends at "+formatFull(s.own[len(s.own)-1], c.Y)+
			" ("+c.xLabelFor(s.pts[len(s.pts)-1].X)+")")
	}
	if top := lastStacked(ss); c.Stacked && top >= 0 && len(ss[top].pts) > 0 {
		t := ss[top].pts
		parts = append(parts, "total "+formatFull(t[len(t)-1].Y, c.Y))
	}
	if gapOK {
		l := "difference"
		if c.Gap.Label != "" {
			l = truncate(c.Gap.Label, 40)
		}
		parts = append(parts, l+": "+formatFull(math.Abs(gap), c.Y))
	}
	for _, m := range c.Markers {
		if m.Label != "" {
			parts = append(parts, truncate(m.Label, 40))
		}
	}
	if len(parts) == 0 {
		return "Line chart."
	}
	return "Line chart. " + strings.Join(parts, "; ") + "."
}

// Table returns the chart's data sampled at the same x positions used for
// tooltips (yearly for month axes).
func (c LineChart) Table() Table {
	ss := prepSeries(c.Series, c.Stacked)
	t := Table{Caption: c.Title}
	h := c.XLabel
	if h == "" {
		h = "When"
		if c.X == XLinear {
			h = "X"
		}
	}
	t.Header = append(t.Header, h)
	xmin, xmax := math.Inf(1), math.Inf(-1)
	for _, s := range ss {
		t.Header = append(t.Header, truncate(s.name, maxLabelRunes))
		for _, p := range s.pts {
			xmin, xmax = math.Min(xmin, p.X), math.Max(xmax, p.X)
		}
	}
	withTotal := c.Stacked && countStacked(ss) > 1
	if withTotal {
		t.Header = append(t.Header, "Total")
	}
	for _, x := range c.sampleXs(ss, xmin, xmax) {
		row := []string{c.xLabelFor(x)}
		total := 0.0
		for k, s := range ss {
			if top, own, ok := valueAt(s, x); ok {
				row = append(row, formatFull(own, c.Y))
				if k == lastStacked(ss) {
					total = top
				}
			} else {
				row = append(row, "—")
			}
		}
		if withTotal {
			row = append(row, formatFull(total, c.Y))
		}
		t.Rows = append(t.Rows, row)
	}
	return t
}
