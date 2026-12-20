package chart

import (
	"html/template"
	"math"
	"sort"
	"strings"
)

// BarSeries is one set of values, one per category.
type BarSeries struct {
	Name   string
	Values []float64 // aligned with BarChart.Categories; missing values are 0
	Color  int       // 1-based palette slot; 0 = by position
}

// BarChart describes grouped or stacked bars, e.g. interest paid under
// avalanche vs snowball, or principal vs interest per strategy.
type BarChart struct {
	ID    string
	Title string
	Desc  string // generated from the data if empty
	// Summary is the insight sentence; it leads the <desc>.
	Summary string
	Width   int // viewBox width (default 340)
	Height  int // vertical charts only (default 260); horizontal height fits rows
	// Responsive emits a phone and a desktop variant (see LineChart).
	Responsive bool

	Categories []string
	Series     []BarSeries
	Stacked    bool
	// Horizontal draws one row per category with the label above the bars,
	// which reads best on narrow phones. Recommended for long labels.
	Horizontal bool
	Format     Format
	// Compare draws a dashed reference line at the first category's total
	// and labels every other category with its difference from it
	// (e.g. "−$3.1k" interest vs the minimum-payment plan).
	Compare    bool
	HideLegend bool
	// RefLines draws labeled dashed reference lines on the value axis
	// (e.g. "Budget $1,200").
	RefLines []RefLine
	// CatMarkers marks a position between categories, e.g. the break-even
	// return between the "5%" and "7%" rows.
	CatMarkers []CatMarker
}

// RefLine is a labeled reference value on a bar chart's value axis.
type RefLine struct {
	Value float64
	Label string
}

// CatMarker marks a fractional position along the category axis: 0 is the
// first category, 1 the second, 1.6 is 60% of the way from the second to
// the third. Horizontal charts draw it as a labeled dashed rule in the gap
// just before row ceil(At) (integer At: just before that row; At past the
// last category: after the last row). Vertical charts draw a dashed
// vertical line at the interpolated x.
type CatMarker struct {
	At    float64
	Label string
}

type seg struct {
	v0, v1  float64
	slot    int
	series  int
	outer   bool // outermost in its direction → rounded end
	inner   bool // not the first in its stack → leave a surface gap
	tooltip string
}

func (c BarChart) clean() ([]string, [][]float64, []int) {
	ns := len(c.Series)
	if ns > 8 {
		ns = 8
	}
	cats := c.Categories
	if len(cats) > 60 {
		cats = cats[:60]
	}
	vals := make([][]float64, ns)
	slots := make([]int, ns)
	for s := 0; s < ns; s++ {
		slots[s] = slot(c.Series[s].Color, s)
		vals[s] = make([]float64, len(cats))
		for i := range cats {
			if i < len(c.Series[s].Values) {
				vals[s][i] = clean(c.Series[s].Values[i])
			}
		}
	}
	return cats, vals, slots
}

func totals(vals [][]float64, n int) []float64 {
	t := make([]float64, n)
	for _, sv := range vals {
		for i, v := range sv {
			t[i] = clean(t[i] + v)
		}
	}
	return t
}

// Bar renders a bar chart.
func Bar(c BarChart) template.HTML {
	if c.Responsive {
		n, w := c, c
		n.Responsive, w.Responsive = false, false
		n.Width, w.Width = narrowW, wideW
		if c.ID != "" { // distinct element ids for the two variants
			w.ID = c.ID + "-w"
		}
		return responsive(Bar(n), Bar(w))
	}
	W, H := dims(c.Width, c.Height, defaultW, 260)
	cats, vals, slots := c.clean()
	ns := len(vals)
	if len(cats) == 0 || ns == 0 {
		return emptyState("bar", W, H, c.ID, c.Title, joinDesc(c.Summary, c.Desc, func() string { return "" }))
	}
	refs := c.refLines()
	cms := c.catMarkers(len(cats))
	tot := totals(vals, len(cats))

	// Segments per category and the value domain.
	segs := make([][]seg, len(cats))
	lo, hi := 0.0, 0.0
	for i := range cats {
		pos, neg := 0.0, 0.0
		lastPos, lastNeg := -1, -1
		for s := 0; s < ns; s++ {
			v := vals[s][i]
			tip := truncate(cats[i], 40) + " · " + truncate(c.Series[s].Name, 40) + ": " + formatFull(v, c.Format)
			sg := seg{slot: slots[s], series: s, tooltip: tip}
			if c.Stacked {
				if v >= 0 {
					sg.v0, sg.v1 = pos, clean(pos+v)
					sg.inner = pos != 0
					pos = sg.v1
					if v > 0 {
						lastPos = len(segs[i])
					}
				} else {
					sg.v0, sg.v1 = neg, clean(neg+v)
					sg.inner = neg != 0
					neg = sg.v1
					lastNeg = len(segs[i])
				}
			} else {
				sg.v0, sg.v1, sg.outer = 0, v, true
			}
			segs[i] = append(segs[i], sg)
			lo, hi = math.Min(lo, math.Min(sg.v0, sg.v1)), math.Max(hi, math.Max(sg.v0, sg.v1))
		}
		if c.Stacked {
			if lastPos >= 0 {
				segs[i][lastPos].outer = true
			}
			if lastNeg >= 0 {
				segs[i][lastNeg].outer = true
			}
		}
	}
	for _, r := range refs {
		lo, hi = math.Min(lo, r.Value), math.Max(hi, r.Value)
	}
	// Pick the densest tick set whose labels fit side by side (horizontal
	// value axis) — narrow charts get fewer ticks rather than overlaps.
	ticks := niceTicks(lo, hi, 5)
	if c.Horizontal {
		for nt := 5; nt >= 2; nt-- {
			ticks = niceTicks(lo, hi, nt)
			tf := tickFormatter(ticks, c.Format)
			widest := 0.0
			for _, t := range ticks {
				widest = math.Max(widest, textW(tf(t), fsSmall))
			}
			if (W*0.72)/float64(len(ticks)-1) >= widest+10 {
				break
			}
		}
	}
	vlo, vhi := ticks[0], ticks[len(ticks)-1]
	tfmt := tickFormatter(ticks, c.Format)
	cf := compactScheme([]float64{lo, hi}, c.Format) // one label style per chart

	// End labels: one number per bar (grouped) or per stack (stacked).
	type endLabel struct {
		cat, ser int
		v        float64
		text     string
		delta    string
	}
	var labels []endLabel
	compare := c.Compare && len(cats) > 1
	ref := 0.0
	if compare {
		ref = tot[0]
	}
	deltas := make([]string, len(cats))
	for i := range cats {
		if compare && i > 0 {
			diff := tot[i] - ref
			d := cf(diff)
			if diff > 0 {
				d = "+" + d
			}
			if diff == 0 {
				d = "same"
			}
			deltas[i] = d
		}
		if c.Stacked || ns == 1 {
			labels = append(labels, endLabel{cat: i, ser: -1, v: tot[i], text: cf(tot[i]), delta: deltas[i]})
		} else {
			for s := 0; s < ns; s++ {
				lab := endLabel{cat: i, ser: s, v: vals[s][i], text: cf(vals[s][i])}
				if s == ns-1 {
					lab.delta = deltas[i]
				}
				labels = append(labels, lab)
			}
		}
	}
	labelW := 0.0
	for _, l := range labels {
		labelW = math.Max(labelW, textWB(l.text, fsSmall))
	}

	var b strings.Builder
	var items []legendItem
	if !c.HideLegend && ns > 1 {
		for s := 0; s < ns; s++ {
			items = append(items, legendItem{slot: slots[s], label: c.Series[s].Name})
		}
	}
	if !c.Horizontal { // vertical charts name reference lines in the legend
		for _, r := range refs {
			if r.Label != "" {
				items = append(items, legendItem{ref: true, label: truncate(r.Label, 24) + " " + cf(r.Value)})
			}
		}
	}
	legendH := legend(&b, items, 0, 4, W)
	if legendH > 0 {
		legendH += 6
	}

	thick := 24.0
	if !c.Stacked && ns > 1 {
		thick = math.Max(8, math.Min(18, 48/float64(ns)))
	}
	groupT := thick
	if !c.Stacked {
		groupT = float64(ns)*thick + float64(ns-1)*2
	}

	writeSeg := func(sg seg, a, z, o float64, horiz bool) {
		// a, z: value-axis coordinates of v0, v1; o: band offset.
		if math.Abs(z-a) < 0.5 {
			return
		}
		if sg.inner {
			if z > a {
				a += 2
			} else {
				a -= 2
			}
			if math.Abs(z-a) < 0.5 {
				return
			}
		}
		r := 0.0
		if sg.outer {
			r = 4
		}
		var d string
		if horiz {
			dir := byte('r')
			if z < a {
				dir = 'l'
			}
			d = barPath(math.Min(a, z), o, math.Abs(z-a), thick, r, dir)
		} else {
			dir := byte('d')
			if z < a { // smaller y = higher value
				dir = 'u'
			}
			d = barPath(o, math.Min(a, z), thick, math.Abs(z-a), r, dir)
		}
		if d == "" {
			return
		}
		b.WriteString(`<path d="` + d + `" ` + fillAttr(sg.slot) + `>` + tooltip(sg.tooltip) + `</path>`)
	}

	const (
		attrRef  = `stroke="currentColor" stroke-opacity="0.6" stroke-width="1.5" stroke-dasharray="6 4" class="fc-axis"`
		attrZero = `stroke="currentColor" stroke-opacity="0.35" class="fc-axis"`
	)

	if c.Horizontal {
		// Layout: each row is a label lane (category name left, delta right)
		// above its bars. Vertical rules (grid, zero, compare, reference)
		// are drawn only across the bar bands, never through a lane.
		left := 2.0
		if vlo < 0 {
			left = math.Max(left, labelW+8)
		}
		right := math.Max(labelW+10, 16)
		pw := W - left - right
		if pw < 80 {
			pw = 80
			right = W - left - pw
		}
		vx := func(v float64) float64 { return left + (clean(v)-vlo)/(vhi-vlo)*pw }
		const rowLabel, rowGap, markGap = 19.0, 12.0, 22.0
		top := legendH + 2
		if len(refs) > 0 {
			top += 16
		}
		// markers before each row (index n = after the last row)
		before := make([][]CatMarker, len(cats)+1)
		for _, m := range cms {
			g := int(math.Ceil(m.At - 1e-9))
			g = max(0, min(g, len(cats)))
			before[g] = append(before[g], m)
		}
		y := top
		bandY := make([]float64, len(cats))
		type mline struct {
			y     float64
			label string
		}
		var mlines []mline
		addMarks := func(g int) {
			for _, m := range before[g] {
				mlines = append(mlines, mline{y + 15, m.Label})
				y += markGap
			}
		}
		for i := range cats {
			addMarks(i)
			bandY[i] = y + rowLabel
			y += rowLabel + groupT + rowGap
		}
		y -= rowGap
		if len(before[len(cats)]) > 0 {
			y += 6
			addMarks(len(cats))
		}
		plotBottom := y + 6
		H = plotBottom + 20
		bands := func(x float64, attrs string) {
			if x < left-0.5 || x > left+pw+0.5 {
				return
			}
			for i := range cats {
				b.WriteString(`<line x1="` + f(x) + `" y1="` + f(bandY[i]-1) + `" x2="` + f(x) + `" y2="` + f(bandY[i]+groupT+3) + `" ` + attrs + `/>`)
			}
		}
		b.WriteString(`<g class="fc-grid" stroke="currentColor" stroke-opacity="0.12">`)
		for _, t := range ticks {
			if t != 0 {
				bands(vx(t), "")
			}
		}
		b.WriteString(`</g>`)
		b.WriteString(`<g font-size="` + f(fsSmall) + `" ` + attrMuted + `>`)
		for k, t := range ticks {
			anchor := "middle"
			tw := textW(tfmt(t), fsSmall)
			if k == 0 && vx(t)-tw/2 < 0 {
				anchor = "start"
			} else if k == len(ticks)-1 && vx(t)+tw/2 > W {
				anchor = "end"
			}
			text(&b, vx(t), plotBottom+15, anchor, "", tfmt(t))
		}
		b.WriteString(`</g>`)
		for i := range cats {
			for k, sg := range segs[i] {
				o := bandY[i]
				if !c.Stacked {
					o += float64(k) * (thick + 2)
				}
				writeSeg(sg, vx(sg.v0), vx(sg.v1), o, true)
			}
		}
		bands(vx(0), attrZero)
		var obstacles []float64
		if compare {
			bands(vx(ref), attrRef)
			obstacles = append(obstacles, vx(ref))
		}
		for _, r := range refs {
			x := vx(r.Value)
			bands(x, attrRef)
			obstacles = append(obstacles, x)
			if r.Label != "" {
				lab := fitText(r.Label, fsSmall, W*0.6)
				tw := textWB(lab, fsSmall)
				anchor, tx := "middle", x
				if x-tw/2 < 0 {
					anchor, tx = "start", math.Max(0, x-6)
				} else if x+tw/2 > W {
					anchor, tx = "end", math.Min(W, x+6)
				}
				text(&b, tx, legendH+14, anchor, `font-size="`+f(fsSmall)+`" font-weight="600"`, lab)
				b.WriteString(`<line x1="` + f(x) + `" y1="` + f(legendH+17) + `" x2="` + f(x) + `" y2="` + f(top+rowLabel-3) + `" ` + attrRef + `/>`)
			}
		}
		for _, m := range mlines {
			b.WriteString(`<line x1="0" y1="` + f(m.y) + `" x2="` + f(W) + `" y2="` + f(m.y) + `" ` + attrRef + `/>`)
			if m.label != "" {
				text(&b, 0, m.y-4, "", `font-size="`+f(fsSmall)+`" font-weight="600" `+attrHalo, fitText(m.label, fsSmall, W*0.9))
			}
		}
		// Label lanes: category on the left, delta (vs. the first row) on the right.
		for i, cat := range cats {
			ly := bandY[i] - 5
			d := deltas[i]
			if compare && i == 0 {
				d = "baseline"
			}
			dw := 0.0
			if d != "" {
				dw = textW(d, fsSmall) + 10
				text(&b, W, ly, "end", `font-size="`+f(fsSmall)+`" `+attrMuted, d)
			}
			text(&b, 0, ly, "", `font-weight="600"`, fitText(cat, fsBase*1.1, W-dw))
		}
		// Value labels at the bar ends, moved clear of any dashed rule.
		for _, l := range labels {
			o := bandY[l.cat]
			if l.ser >= 0 && !c.Stacked {
				o += float64(l.ser) * (thick + 2)
			}
			cy := o + thick/2 + 4.5
			end := l.v
			if c.Stacked {
				end = maxAbsEnd(segs[l.cat], l.v)
			}
			tw := textWB(l.text, fsSmall)
			neg := end < 0
			x0 := vx(end) + 5 // label span [x0, x0+tw] for positive bars
			if neg {
				x0 = vx(end) - 5 - tw
			}
			hits := func(x0 float64) (float64, bool) {
				for _, ox := range obstacles {
					if ox > x0-3 && ox < x0+tw+3 {
						return ox, true
					}
				}
				return 0, false
			}
			for tries := 0; tries < 4; tries++ {
				ox, hit := hits(x0)
				if !hit {
					break
				}
				if neg {
					x0 = ox - 5 - tw
				} else {
					x0 = ox + 5
				}
			}
			x0 = math.Max(0, math.Min(x0, W-tw))
			text(&b, x0, cy, "", `font-size="`+f(fsSmall)+`" font-weight="600" `+attrHalo, l.text)
		}
	} else {
		left := 8.0
		for _, t := range ticks {
			left = math.Max(left, textW(tfmt(t), fsSmall)+10)
		}
		right := 8.0
		top := legendH + 16
		if len(cms) > 0 {
			top += 6
		}
		bottom := 22.0
		ph := H - top - bottom
		if ph < 80 {
			H += 80 - ph
			ph = 80
		}
		pw := W - left - right
		band := pw / float64(len(cats))
		if groupT > band*0.8 {
			groupT = band * 0.8
			if c.Stacked {
				thick = groupT
			} else {
				thick = math.Max(1, (groupT-float64(ns-1)*2)/float64(ns))
			}
		}
		vy := func(v float64) float64 { return top + (vhi-clean(v))/(vhi-vlo)*ph }
		b.WriteString(`<g class="fc-grid" stroke="currentColor" stroke-opacity="0.12">`)
		for _, t := range ticks {
			if t == 0 {
				continue
			}
			b.WriteString(`<line x1="` + f(left) + `" y1="` + f(vy(t)) + `" x2="` + f(left+pw) + `" y2="` + f(vy(t)) + `"/>`)
		}
		b.WriteString(`</g><g font-size="` + f(fsSmall) + `" ` + attrMuted + `>`)
		for _, t := range ticks {
			text(&b, left-6, vy(t)+4, "end", "", tfmt(t))
		}
		b.WriteString(`</g>`)
		if compare {
			y := vy(ref)
			b.WriteString(`<line x1="` + f(left) + `" y1="` + f(y) + `" x2="` + f(left+pw) + `" y2="` + f(y) + `" ` + attrRef + `/>`)
		}
		for _, r := range refs {
			y := vy(r.Value)
			b.WriteString(`<line x1="` + f(left) + `" y1="` + f(y) + `" x2="` + f(left+pw) + `" y2="` + f(y) + `" ` + attrRef + `/>`)
		}
		for _, m := range cms {
			x := left + band*(m.At+0.5)
			x = math.Max(left, math.Min(left+pw, x))
			b.WriteString(`<line x1="` + f(x) + `" y1="` + f(top-4) + `" x2="` + f(x) + `" y2="` + f(top+ph) + `" ` + attrRef + `/>`)
			if m.Label != "" {
				lab := fitText(m.Label, fsSmall, W*0.6)
				anchor := "middle"
				if x-textWB(lab, fsSmall)/2 < 0 {
					anchor = "start"
				} else if x+textWB(lab, fsSmall)/2 > W {
					anchor = "end"
				}
				text(&b, x, top-7, anchor, `font-size="`+f(fsSmall)+`" font-weight="600" `+attrHalo, lab)
			}
		}
		for i, cat := range cats {
			o0 := left + band*float64(i) + (band-groupT)/2
			for k, sg := range segs[i] {
				o := o0
				if !c.Stacked {
					o += float64(k) * (thick + 2)
				}
				writeSeg(sg, vy(sg.v0), vy(sg.v1), o, false)
			}
			text(&b, left+band*(float64(i)+0.5), top+ph+15, "middle", `font-size="`+f(fsSmall)+`"`, fitText(cat, fsSmall, band-4))
		}
		b.WriteString(`<line x1="` + f(left) + `" y1="` + f(vy(0)) + `" x2="` + f(left+pw) + `" y2="` + f(vy(0)) + `" ` + attrZero + `/>`)
		for _, l := range labels {
			o := left + band*float64(l.cat) + (band-groupT)/2
			w := groupT
			if l.ser >= 0 && !c.Stacked {
				o += float64(l.ser) * (thick + 2)
				w = thick
			}
			if textW(l.text, fsSmall) > w+6 && l.ser >= 0 && ns > 1 {
				continue // would collide with the neighbor; table/tooltip carry it
			}
			end := l.v
			if c.Stacked {
				end = maxAbsEnd(segs[l.cat], l.v)
			}
			y := vy(end) - 5
			if end < 0 {
				y = vy(end) + 14
			}
			text(&b, o+w/2, y, "middle", `font-size="`+f(fsSmall)+`" font-weight="600" `+attrHalo, l.text)
			if l.delta != "" {
				dy := y - 13
				if end < 0 {
					dy = y + 13
				}
				text(&b, o+w/2, dy, "middle", `font-size="`+f(fsSmall)+`" `+attrMuted, l.delta)
			}
		}
	}

	desc := joinDesc(c.Summary, c.Desc, func() string { return c.summary(cats, vals, tot) })
	return svgDoc("bar", W, H, c.ID, c.Title, desc, "", b.String())
}

// maxAbsEnd returns the outer end of a stack whose total is t: the positive
// stack top when t >= 0, else the negative stack bottom.
func maxAbsEnd(segs []seg, t float64) float64 {
	end := 0.0
	for _, s := range segs {
		if t >= 0 {
			end = math.Max(end, s.v1)
		} else {
			end = math.Min(end, s.v1)
		}
	}
	return end
}

func (c BarChart) summary(cats []string, vals [][]float64, tot []float64) string {
	var parts []string
	for i, cat := range cats {
		var sp []string
		for s := range vals {
			sp = append(sp, truncate(c.Series[s].Name, 30)+" "+formatFull(vals[s][i], c.Format))
		}
		p := truncate(cat, 40) + ": " + strings.Join(sp, ", ")
		if len(vals) > 1 && c.Stacked {
			p += " (total " + formatFull(tot[i], c.Format) + ")"
		}
		parts = append(parts, p)
	}
	if c.Compare && len(cats) > 1 {
		for i := 1; i < len(cats); i++ {
			d := tot[i] - tot[0]
			word := "more than"
			if d < 0 {
				word = "less than"
			}
			parts = append(parts, truncate(cats[i], 40)+" is "+formatFull(math.Abs(d), c.Format)+" "+word+" "+truncate(cats[0], 40))
		}
	}
	return "Bar chart. " + strings.Join(parts, "; ") + "."
}

// Table returns one row per category and one column per series.
func (c BarChart) Table() Table {
	cats, vals, _ := c.clean()
	t := Table{Caption: c.Title, Header: []string{""}}
	for s := range vals {
		t.Header = append(t.Header, truncate(c.Series[s].Name, maxLabelRunes))
	}
	tot := totals(vals, len(cats))
	if len(vals) > 1 {
		t.Header = append(t.Header, "Total")
	}
	for i, cat := range cats {
		row := []string{truncate(cat, maxLabelRunes)}
		for s := range vals {
			row = append(row, formatFull(vals[s][i], c.Format))
		}
		if len(vals) > 1 {
			row = append(row, formatFull(tot[i], c.Format))
		}
		t.Rows = append(t.Rows, row)
	}
	return t
}

func (c BarChart) refLines() []RefLine {
	var out []RefLine
	for i, r := range c.RefLines {
		if i >= 8 {
			break
		}
		out = append(out, RefLine{Value: clean(r.Value), Label: r.Label})
	}
	return out
}

func (c BarChart) catMarkers(n int) []CatMarker {
	var out []CatMarker
	for i, m := range c.CatMarkers {
		if i >= 8 {
			break
		}
		at := clean(m.At)
		at = math.Max(-0.5, math.Min(at, float64(n)-0.5))
		out = append(out, CatMarker{At: at, Label: m.Label})
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].At < out[b].At })
	return out
}
