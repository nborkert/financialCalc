package chart

import (
	"html/template"
	"math"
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
	ID     string
	Title  string
	Desc   string // generated from the data if empty
	Width  int    // viewBox width (default 400)
	Height int    // vertical charts only (default 260); horizontal height fits rows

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
	W, H := dims(c.Width, c.Height, 400, 260)
	cats, vals, slots := c.clean()
	ns := len(vals)
	if len(cats) == 0 || ns == 0 {
		return emptyState("bar", W, H, c.ID, c.Title, c.Desc)
	}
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
	ticks := niceTicks(lo, hi, 5)
	vlo, vhi := ticks[0], ticks[len(ticks)-1]
	tfmt := tickFormatter(ticks, c.Format)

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
	for i := range cats {
		var d string
		if compare && i > 0 {
			diff := tot[i] - ref
			d = formatCompact(diff, c.Format)
			if diff > 0 {
				d = "+" + d
			}
			if diff == 0 {
				d = "same"
			}
		}
		if c.Stacked || ns == 1 {
			labels = append(labels, endLabel{cat: i, ser: -1, v: tot[i], text: formatCompact(tot[i], c.Format), delta: d})
		} else {
			for s := 0; s < ns; s++ {
				lab := endLabel{cat: i, ser: s, v: vals[s][i], text: formatCompact(vals[s][i], c.Format)}
				if s == ns-1 {
					lab.delta = d
				}
				labels = append(labels, lab)
			}
		}
	}
	labelW := 0.0
	for _, l := range labels {
		w := textW(l.text, fsSmall)
		if l.delta != "" {
			w += textW(l.delta, fsSmall) + 6
		}
		labelW = math.Max(labelW, w)
	}

	var b strings.Builder
	var items []legendItem
	if !c.HideLegend && ns > 1 {
		for s := 0; s < ns; s++ {
			items = append(items, legendItem{slot: slots[s], label: c.Series[s].Name})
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

	if c.Horizontal {
		left := 4.0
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
		rowLabel := 16.0
		rowGap := 12.0
		top := legendH + 2
		y := top
		bandY := make([]float64, len(cats))
		for i := range cats {
			bandY[i] = y + rowLabel
			y += rowLabel + groupT + rowGap
		}
		plotBottom := y - rowGap + 6
		H = plotBottom + 20
		// grid
		b.WriteString(`<g class="fc-grid" stroke="currentColor" stroke-opacity="0.12">`)
		for _, t := range ticks {
			if t == 0 {
				continue
			}
			b.WriteString(`<line x1="` + f(vx(t)) + `" y1="` + f(top) + `" x2="` + f(vx(t)) + `" y2="` + f(plotBottom) + `"/>`)
		}
		b.WriteString(`</g>`)
		b.WriteString(`<g font-size="` + f(fsSmall) + `" ` + attrMuted + `>`)
		for k, t := range ticks {
			anchor := "middle"
			if k == 0 && vx(t)-textW(tfmt(t), fsSmall)/2 < 0 {
				anchor = "start"
			}
			text(&b, vx(t), plotBottom+15, anchor, "", tfmt(t))
		}
		b.WriteString(`</g>`)
		if compare {
			x := vx(ref)
			b.WriteString(`<line x1="` + f(x) + `" y1="` + f(top) + `" x2="` + f(x) + `" y2="` + f(plotBottom) +
				`" stroke="currentColor" stroke-opacity="0.6" stroke-width="1.5" stroke-dasharray="6 4" class="fc-axis"/>`)
		}
		for i, cat := range cats {
			text(&b, left, bandY[i]-4, "", `font-weight="600"`, fitText(cat, fsBase, W-left-4))
			for k, sg := range segs[i] {
				o := bandY[i]
				if !c.Stacked {
					o += float64(k) * (thick + 2)
				}
				writeSeg(sg, vx(sg.v0), vx(sg.v1), o, true)
			}
		}
		// zero axis on top of bars
		b.WriteString(`<line class="fc-axis" x1="` + f(vx(0)) + `" y1="` + f(top) + `" x2="` + f(vx(0)) + `" y2="` + f(plotBottom) + `" stroke="currentColor" stroke-opacity="0.35"/>`)
		for _, l := range labels {
			o := bandY[l.cat]
			if l.ser >= 0 && !c.Stacked {
				o += float64(l.ser) * (thick + 2)
			}
			cy := o + thick/2 + 4
			end := l.v
			if c.Stacked {
				end = maxAbsEnd(segs[l.cat], l.v)
			}
			x, anchor := vx(end)+5, "start"
			if end < 0 {
				x, anchor = vx(end)-5, "end"
			}
			s := l.text
			text(&b, x, cy, anchor, `font-size="`+f(fsSmall)+`" font-weight="600" `+attrHalo, s)
			if l.delta != "" {
				dx := x + textW(s, fsSmall) + 6
				if anchor == "end" {
					dx = x - textW(s, fsSmall) - 6
				}
				text(&b, dx, cy, anchor, `font-size="`+f(fsSmall)+`" `+attrMuted, l.delta)
			}
		}
	} else {
		left := 8.0
		for _, t := range ticks {
			left = math.Max(left, textW(tfmt(t), fsSmall)+10)
		}
		right := 8.0
		top := legendH + 16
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
			b.WriteString(`<line x1="` + f(left) + `" y1="` + f(y) + `" x2="` + f(left+pw) + `" y2="` + f(y) +
				`" stroke="currentColor" stroke-opacity="0.6" stroke-width="1.5" stroke-dasharray="6 4" class="fc-axis"/>`)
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
		b.WriteString(`<line class="fc-axis" x1="` + f(left) + `" y1="` + f(vy(0)) + `" x2="` + f(left+pw) + `" y2="` + f(vy(0)) + `" stroke="currentColor" stroke-opacity="0.35"/>`)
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

	desc := c.Desc
	if desc == "" {
		desc = c.summary(cats, vals, tot)
	}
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
