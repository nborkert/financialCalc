package chart

import (
	"encoding/xml"
	"html/template"
	"io"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// sampleCharts returns one representative chart of every kind, with a
// hostile label, used by the cross-cutting safety tests and the gallery.
func sampleCharts() map[string]template.HTML {
	now, wait := investNowVsWait()
	contrib, growth := contribVsGrowth()
	return map[string]template.HTML{
		"line-gap": Line(LineChart{
			Title: "Invest now vs. wait 5 years", StartAge: 25,
			Series: []Series{{Name: "Invest now", Points: now, Fill: true}, {Name: "Wait 5 years", Points: wait, Dashed: true}},
			Gap:    &Gap{A: 0, B: 1, Label: "cost of waiting"},
			Markers: []Marker{
				{X: 60, Label: "Start investing (wait)"},
				{X: millionaireMonth(now), Label: "Millionaire at " + strconv.Itoa(25+int(millionaireMonth(now))/12), Dot: true, Y: 1e6},
			},
		}),
		"line-stacked": Line(LineChart{
			Title: "Contributions vs. growth", StartYear: 2027, Stacked: true,
			Series: []Series{{Name: "Contributions", Points: contrib}, {Name: "Growth", Points: growth},
				{Name: "Wait 5 years (total)", Points: waitTotal(), Overlay: true, Dashed: true, Color: 7}},
		}),
		"line-debt": Line(LineChart{
			Title: "Student loan balance", StartYear: 2027,
			Series: []Series{
				{Name: "Minimum payment", Points: payoff(32000, 0.065, 363)},
				{Name: "+$200/mo", Points: payoff(32000, 0.065, 563)},
			},
			Gap:     &Gap{A: 0, B: 1, Label: "less debt"},
			Markers: []Marker{{X: float64(len(payoff(32000, 0.065, 563)) - 1), Label: "Debt-free: Mar 2033"}},
		}),
		"bar-stacked": Bar(BarChart{
			Title: "Total cost by strategy", Horizontal: true, Stacked: true, Compare: true,
			Categories: []string{"Minimum payments", "Avalanche", "Snowball"},
			Series: []BarSeries{
				{Name: "Principal", Values: []float64{32000, 32000, 32000}},
				{Name: "Interest", Values: []float64{11650, 6120, 6480}, Color: 2},
			},
		}),
		"bar-grouped": Bar(BarChart{
			Title: "Interest paid", Categories: []string{"2027", "2028", "2029", "2030"},
			Series: []BarSeries{
				{Name: "Avalanche", Values: []float64{2100, 1600, 900, 120}},
				{Name: "Snowball", Values: []float64{2150, 1700, 1050, 300}},
			},
		}),
		"donut": Donut(DonutChart{
			Title: "50/30/20 budget", CenterValue: "$4,200", CenterLabel: "take-home / mo",
			Slices: []Slice{{Label: "Needs", Value: 2100}, {Label: "Wants", Value: 1260}, {Label: "Savings & debt", Value: 840}},
		}),
		"progress": Progress(ProgressChart{
			Title: "Emergency fund", Label: "Emergency fund", Current: 4200, Goal: 12000,
			Milestones: []Milestone{{2000, "1 mo"}, {6000, "3 mo"}, {12000, "6 mo"}},
			Note:       "On track: 20 months to go at $390/mo",
		}),
		"timeline": Timeline(TimelineChart{
			Title: "Your milestones", StartYear: 2027, StartMonth: 1, StartAge: 24,
			Events: []Event{
				{Month: 0, Label: "Start: $32k in loans"},
				{Month: 8, Label: "Emergency fund: 1 month", Color: 3},
				{Month: 75, Label: "Debt-free", Detail: "saved $5,530 interest", Color: 6},
				{Month: 400, Label: "Millionaire", Color: 7},
			},
		}),
		"waterfall": Waterfall(WaterfallChart{
			Title: "Where your paycheck goes",
			Steps: []Step{
				{Label: "Gross pay", Value: 5000}, {Label: "Taxes", Value: -1150}, {Label: "Take-home", Total: true},
				{Label: "Rent", Value: -1500}, {Label: "Student loans", Value: -363}, {Label: "Living", Value: -1200},
				{Label: "Saved", Total: true},
			},
		}),
	}
}

func investNowVsWait() (now, wait []Point) {
	r := 0.07 / 12
	a, b := 0.0, 0.0
	for m := 0; m <= 480; m++ {
		now = append(now, Point{float64(m), a})
		wait = append(wait, Point{float64(m), b})
		a = a*(1+r) + 500
		if m >= 60 {
			b = b*(1+r) + 500
		}
	}
	return
}

func millionaireMonth(p []Point) float64 {
	for _, q := range p {
		if q.Y >= 1e6 {
			return q.X
		}
	}
	return 0
}

func contribVsGrowth() (contrib, growth []Point) {
	r := 0.07 / 12
	bal, in := 0.0, 0.0
	for m := 0; m <= 360; m++ {
		contrib = append(contrib, Point{float64(m), in})
		growth = append(growth, Point{float64(m), bal - in})
		bal = bal*(1+r) + 400
		in += 400
	}
	return
}

func payoff(bal, apr, pay float64) []Point {
	var p []Point
	r := apr / 12
	for m := 0; m <= 600; m++ {
		p = append(p, Point{float64(m), bal})
		if bal <= 0 {
			break
		}
		bal = math.Max(0, bal*(1+r)-pay)
	}
	return p
}

// wellFormed decodes the whole document with encoding/xml.
func wellFormed(t *testing.T, name string, h template.HTML) {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(string(h)))
	d.Strict = true
	depth, roots := 0, 0
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("%s: malformed XML: %v\n%s", name, err, h)
		}
		switch v := tok.(type) {
		case xml.StartElement:
			if depth == 0 {
				roots++
				if v.Name.Local != "svg" {
					t.Errorf("%s: root is %q", name, v.Name.Local)
				}
			}
			depth++
		case xml.EndElement:
			depth--
		}
	}
	if roots != 1 || depth != 0 {
		t.Errorf("%s: roots=%d depth=%d", name, roots, depth)
	}
}

var forbidden = []string{"NaN", "Inf", "<script", "javascript:", " style=", " onload", " onclick", " onerror", "href=", "<foreignObject", "<image", "@import", "url(http"}

func checkSafe(t *testing.T, name string, h template.HTML) {
	t.Helper()
	wellFormed(t, name, h)
	s := string(h)
	low := strings.ToLower(s)
	for _, bad := range forbidden {
		if strings.Contains(low, strings.ToLower(bad)) {
			t.Errorf("%s: output contains %q", name, bad)
		}
	}
	for _, want := range []string{`role="img"`, `<title id="`, `<desc id="`, `width="100%"`, `viewBox="0 0 `} {
		if !strings.Contains(s, want) {
			t.Errorf("%s: missing %s", name, want)
		}
	}
}

func TestAllChartsSafeAndWellFormed(t *testing.T) {
	for name, h := range sampleCharts() {
		checkSafe(t, name, h)
	}
}

func TestDeterministic(t *testing.T) {
	a, b := sampleCharts(), sampleCharts()
	for k := range a {
		if a[k] != b[k] {
			t.Errorf("%s: output not deterministic", k)
		}
	}
}

const evil = `<script>alert("x")</script> & ' " ]]> <!-- ` + "\x00\x07"

var badNums = []float64{math.NaN(), math.Inf(1), math.Inf(-1), 1e300, -1e300}

// hostileCharts builds every chart type with hostile labels and numbers.
func hostileCharts() map[string]template.HTML {
	pts := []Point{{0, 1}, {math.NaN(), math.Inf(1)}, {12, math.Inf(-1)}, {math.Inf(1), 5}, {24, 1e300}}
	return map[string]template.HTML{
		"line": Line(LineChart{Title: evil, Desc: evil, XLabel: evil, ID: evil,
			Series:  []Series{{Name: evil, Points: pts, Fill: true}, {Name: evil, Points: pts[:2]}},
			Gap:     &Gap{A: 0, B: 1, Label: evil},
			Markers: []Marker{{X: 12, Label: evil, Dot: true, Y: math.NaN()}, {X: math.NaN(), Label: evil}}}),
		"line-stacked": Line(LineChart{Title: evil, Stacked: true, X: XLinear,
			Series: []Series{{Name: evil, Points: pts}, {Name: evil, Points: pts}}}),
		"bar": Bar(BarChart{Title: evil, Categories: []string{evil, evil}, Compare: true,
			Series: []BarSeries{{Name: evil, Values: badNums}, {Name: evil, Values: []float64{-5, math.NaN()}}}}),
		"bar-h": Bar(BarChart{Title: evil, Categories: []string{evil, evil}, Horizontal: true, Stacked: true, Compare: true,
			Series: []BarSeries{{Name: evil, Values: badNums}, {Name: evil, Values: []float64{-5, math.NaN()}}}}),
		"donut": Donut(DonutChart{Title: evil, CenterLabel: evil, CenterValue: evil,
			Slices: []Slice{{Label: evil, Value: math.NaN()}, {Label: evil, Value: math.Inf(1)}, {Label: evil, Value: 3}}}),
		"progress": Progress(ProgressChart{Title: evil, Label: evil, Note: evil, Current: math.NaN(), Goal: math.Inf(1),
			Milestones: []Milestone{{math.NaN(), evil}, {5, evil}}}),
		"timeline": Timeline(TimelineChart{Title: evil, StartYear: 2027, StartMonth: 99,
			Events: []Event{{Month: math.NaN(), Label: evil, Detail: evil}, {Month: math.Inf(1), Label: evil}}}),
		"waterfall": Waterfall(WaterfallChart{Title: evil,
			Steps: []Step{{Label: evil, Value: math.Inf(1)}, {Label: evil, Value: math.NaN()}, {Label: evil, Total: true}}}),
	}
}

func TestEscapingAndNumericSafety(t *testing.T) {
	for name, h := range hostileCharts() {
		checkSafe(t, name, h)
		s := string(h)
		if !strings.Contains(s, "&lt;script&gt;") {
			t.Errorf("%s: escaped label not found", name)
		}
		if strings.Contains(s, "\x00") || strings.Contains(s, "\x07") {
			t.Errorf("%s: control characters leaked", name)
		}
	}
}

func TestEmptyAndEdgeCases(t *testing.T) {
	cases := map[string]template.HTML{
		"line-nil":           Line(LineChart{}),
		"line-empty-series":  Line(LineChart{Series: []Series{{Name: "a"}}}),
		"line-single-point":  Line(LineChart{Series: []Series{{Name: "a", Points: []Point{{5, 100}}}}}),
		"line-all-zero":      Line(LineChart{Series: []Series{{Name: "a", Points: []Point{{0, 0}, {12, 0}}}}}),
		"line-negative":      Line(LineChart{Series: []Series{{Name: "net worth", Points: []Point{{0, -30000}, {60, -5000}, {120, 40000}}}}}),
		"line-huge":          Line(LineChart{Series: []Series{{Name: "a", Points: []Point{{0, 0}, {600, 9e14}}}}}),
		"line-short-months":  Line(LineChart{Series: []Series{{Name: "a", Points: []Point{{0, 0}, {8, 900}}}}}),
		"line-bad-gap":       Line(LineChart{Series: []Series{{Name: "a", Points: []Point{{0, 1}}}}, Gap: &Gap{A: 0, B: 7}}),
		"line-many-series":   Line(LineChart{Series: make([]Series, 12)}),
		"line-unsorted":      Line(LineChart{X: XLinear, Series: []Series{{Name: "a", Points: []Point{{3, 1}, {1, 2}, {2, 3}}}}}),
		"line-3000-points":   Line(LineChart{Series: []Series{{Name: "a", Points: make([]Point, 3000)}}}),
		"bar-nil":            Bar(BarChart{}),
		"bar-no-series":      Bar(BarChart{Categories: []string{"a"}}),
		"bar-zero":           Bar(BarChart{Categories: []string{"a", "b"}, Series: []BarSeries{{Name: "x"}}}),
		"bar-negative":       Bar(BarChart{Categories: []string{"a", "b"}, Series: []BarSeries{{Name: "x", Values: []float64{-100, 50}}}}),
		"bar-neg-h-stack":    Bar(BarChart{Horizontal: true, Stacked: true, Categories: []string{"a"}, Series: []BarSeries{{Values: []float64{-100}}, {Values: []float64{60}}}}),
		"bar-huge":           Bar(BarChart{Categories: []string{"a"}, Series: []BarSeries{{Values: []float64{9e14}}}}),
		"bar-many-cats":      Bar(BarChart{Categories: make([]string, 100), Series: []BarSeries{{Values: []float64{1, 2, 3}}}}),
		"donut-nil":          Donut(DonutChart{}),
		"donut-zero":         Donut(DonutChart{Slices: []Slice{{Label: "a"}, {Label: "b"}}}),
		"donut-one":          Donut(DonutChart{Slices: []Slice{{Label: "all", Value: 10}}}),
		"donut-negative":     Donut(DonutChart{Slices: []Slice{{Label: "a", Value: -10}, {Label: "b", Value: 10}}}),
		"donut-tiny":         Donut(DonutChart{Slices: []Slice{{Label: "a", Value: 1e-9}, {Label: "b", Value: 10}}}),
		"donut-12":           Donut(DonutChart{Slices: make([]Slice, 12)}),
		"progress-nil":       Progress(ProgressChart{}),
		"progress-done":      Progress(ProgressChart{Current: 15000, Goal: 12000}),
		"progress-no-goal":   Progress(ProgressChart{Current: 500}),
		"progress-negative":  Progress(ProgressChart{Current: -500, Goal: 1000}),
		"timeline-nil":       Timeline(TimelineChart{}),
		"timeline-same":      Timeline(TimelineChart{Events: []Event{{Month: 5, Label: "a"}, {Month: 5, Label: "b"}}}),
		"timeline-negative":  Timeline(TimelineChart{Events: []Event{{Month: -5, Label: "a"}}}),
		"waterfall-nil":      Waterfall(WaterfallChart{}),
		"waterfall-zero":     Waterfall(WaterfallChart{Steps: []Step{{Label: "a"}}}),
		"waterfall-negative": Waterfall(WaterfallChart{Steps: []Step{{Label: "a", Value: -100}, {Label: "b", Value: 30}, {Label: "c", Total: true}}}),
	}
	for name, h := range cases {
		checkSafe(t, name, h)
	}
}

func TestManySeriesCappedAtEight(t *testing.T) {
	ss := make([]Series, 12)
	for i := range ss {
		ss[i] = Series{Name: "s", Points: []Point{{0, float64(i)}, {12, float64(i + 1)}}}
	}
	s := string(Line(LineChart{Series: ss, HideEndLabels: true}))
	if strings.Contains(s, "fc-l9") || strings.Count(s, `fill="none" class="fc-l`) != 8 {
		t.Errorf("expected exactly 8 series lines")
	}
}

func TestNiceTicks(t *testing.T) {
	tests := []struct {
		lo, hi float64
		n      int
		want   []float64
	}{
		{0, 100000, 5, []float64{0, 25000, 50000, 75000, 100000}},
		{0, 98000, 5, []float64{0, 25000, 50000, 75000, 100000}},
		{0, 1, 5, []float64{0, 0.25, 0.5, 0.75, 1}},
		{0, 0, 5, []float64{0, 0.25, 0.5, 0.75, 1}},
		{-30000, 40000, 5, []float64{-40000, -20000, 0, 20000, 40000}},
		{0, 1.2e6, 5, []float64{0, 500000, 1e6, 1.5e6}},
		{5, 5, 5, []float64{0, 2, 4, 6}},
		{-5, -5, 5, []float64{-6, -4, -2, 0}},
		{math.NaN(), math.Inf(1), 5, []float64{0, 0.25, 0.5, 0.75, 1}}, // non-finite → 0
		{0, 1e300, 5, []float64{0, 2.5e14, 5e14, 7.5e14, 1e15}},        // clamped
		{100, 0, 3, []float64{0, 50, 100}},
	}
	for _, tt := range tests {
		got := niceTicks(tt.lo, tt.hi, tt.n)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("niceTicks(%v,%v,%d) = %v, want %v", tt.lo, tt.hi, tt.n, got, tt.want)
		}
	}
}

func TestTickFormatter(t *testing.T) {
	tests := []struct {
		ticks []float64
		fm    Format
		want  []string
	}{
		{[]float64{0, 25000, 50000, 75000, 100000}, Currency, []string{"$0", "$25k", "$50k", "$75k", "$100k"}},
		{[]float64{0, 500000, 1e6, 1.5e6}, Currency, []string{"$0", "$0.5M", "$1M", "$1.5M"}},
		{[]float64{0, 2500, 5000, 7500}, Currency, []string{"$0", "$2,500", "$5,000", "$7,500"}},
		{[]float64{-20000, 0, 20000}, Currency, []string{"−$20k", "$0", "$20k"}},
		{[]float64{0, 12500, 25000}, Currency, []string{"$0", "$12.5k", "$25k"}},
		{[]float64{0, 0.25, 0.5}, Currency, []string{"$0", "$0.25", "$0.50"}},
		{[]float64{0, 25, 50}, Percent, []string{"0%", "25%", "50%"}},
		{[]float64{0, 2e9, 4e9}, Number, []string{"0", "2B", "4B"}},
	}
	for _, tt := range tests {
		fm := tickFormatter(tt.ticks, tt.fm)
		var got []string
		for _, v := range tt.ticks {
			got = append(got, fm(v))
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("tickFormatter(%v) = %v, want %v", tt.ticks, got, tt.want)
		}
	}
}

func TestFormatting(t *testing.T) {
	tests := []struct {
		v       float64
		fm      Format
		full, c string
	}{
		{0, Currency, "$0", "$0"},
		{1234.4, Currency, "$1,234", "$1,234"},
		{45.5, Currency, "$45.50", "$46"},
		{-1150, Currency, "−$1,150", "−$1,150"},
		{142345, Currency, "$142,345", "$142k"},
		{12500, Currency, "$12,500", "$12.5k"},
		{1234567, Currency, "$1,234,567", "$1.2M"},
		{999960, Currency, "$999,960", "$1M"},
		{-0.001, Currency, "$0", "$0"},
		{math.NaN(), Currency, "$0", "$0"},
		{math.Inf(1), Currency, "$0", "$0"},
		{1e300, Currency, "$1,000,000,000,000,000", "$1000T"},
		{12.34, Percent, "12.3%", "12.3%"},
		{1e6, Number, "1,000,000", "1M"},
	}
	for _, tt := range tests {
		if got := formatFull(tt.v, tt.fm); got != tt.full {
			t.Errorf("formatFull(%v) = %q, want %q", tt.v, got, tt.full)
		}
		if got := formatCompact(tt.v, tt.fm); got != tt.c {
			t.Errorf("formatCompact(%v) = %q, want %q", tt.v, got, tt.c)
		}
	}
}

func TestMonthAxisTicks(t *testing.T) {
	tests := []struct {
		c      LineChart
		lo, hi float64
		want   []string
	}{
		{LineChart{}, 0, 480, []string{"Now", "10y", "20y", "30y", "40y"}},
		{LineChart{StartAge: 25}, 0, 480, []string{"30", "40", "50", "60"}},
		{LineChart{StartYear: 2027}, 0, 120, []string{"2028", "2030", "2032", "2034", "2036"}},
		{LineChart{}, 0, 8, []string{"Now", "2mo", "4mo", "6mo", "8mo"}},
	}
	for _, tt := range tests {
		var got []string
		for _, x := range tt.c.xTicks(tt.lo, tt.hi, 6) {
			got = append(got, x.label)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("xTicks(%+v) = %v, want %v", tt.c, got, tt.want)
		}
	}
}

func TestLineFeatures(t *testing.T) {
	charts := sampleCharts()
	gap := string(charts["line-gap"])
	for _, want := range []string{"cost of waiting", "Millionaire at 61", "-hatch", `stroke-dasharray="6 4"`, "<title>Age 30 ·"} {
		if !strings.Contains(gap, want) {
			t.Errorf("line-gap missing %q", want)
		}
	}
	if !strings.Contains(string(charts["line-stacked"]), `fill-opacity="0.38"`) {
		t.Error("stacked areas missing")
	}
	// Gap label shows the dollar difference at the end.
	now, wait := investNowVsWait()
	diff := now[len(now)-1].Y - wait[len(wait)-1].Y
	if !strings.Contains(gap, "+"+formatCompact(diff, Currency)) {
		t.Errorf("gap amount %s not labeled", formatCompact(diff, Currency))
	}
}

func TestTables(t *testing.T) {
	now, wait := investNowVsWait()
	lt := LineChart{Title: "x", StartAge: 25, Series: []Series{{Name: "Now", Points: now}, {Name: "Wait", Points: wait}}}.Table()
	if len(lt.Header) != 3 || len(lt.Rows) != 41 || lt.Rows[0][0] != "Age 25" || lt.Rows[40][0] != "Age 65" {
		t.Errorf("line table: header=%v rows=%d first=%v", lt.Header, len(lt.Rows), lt.Rows[0])
	}
	st := LineChart{Stacked: true, Series: []Series{{Name: "a", Points: []Point{{0, 1}, {12, 2}}}, {Name: "b", Points: []Point{{0, 3}, {12, 4}}}}}.Table()
	if got := st.Rows[len(st.Rows)-1]; !reflect.DeepEqual(got, []string{"Year 1", "$2", "$4", "$6"}) {
		t.Errorf("stacked table last row = %v", got)
	}
	bt := BarChart{Categories: []string{"A", "B"}, Series: []BarSeries{{Name: "P", Values: []float64{1, 2}}, {Name: "I", Values: []float64{3}}}}.Table()
	if !reflect.DeepEqual(bt.Rows, [][]string{{"A", "$1", "$3", "$4"}, {"B", "$2", "$0", "$2"}}) {
		t.Errorf("bar table = %v", bt.Rows)
	}
	dt := DonutChart{Slices: []Slice{{Label: "a", Value: 1}, {Label: "b", Value: 3}}}.Table()
	if !reflect.DeepEqual(dt.Rows, [][]string{{"a", "$1", "25%"}, {"b", "$3", "75%"}, {"Total", "$4", "100%"}}) {
		t.Errorf("donut table = %v", dt.Rows)
	}
	wt := WaterfallChart{Steps: []Step{{Label: "Pay", Value: 100}, {Label: "Tax", Value: -20}, {Label: "Net", Total: true}}}.Table()
	if !reflect.DeepEqual(wt.Rows, [][]string{{"Pay", "$100", "$100"}, {"Tax", "−$20", "$80"}, {"Net", "—", "$80"}}) {
		t.Errorf("waterfall table = %v", wt.Rows)
	}
	tt := TimelineChart{StartYear: 2027, StartMonth: 11, Events: []Event{{Month: 14, Label: "b"}, {Month: 2, Label: "a"}}}.Table()
	if tt.Rows[0][0] != "Jan 2028" || tt.Rows[1][0] != "Jan 2029" {
		t.Errorf("timeline table = %v", tt.Rows)
	}
	pt := ProgressChart{Current: 5, Goal: 10, Milestones: []Milestone{{5, "half"}}}.Table()
	if !reflect.DeepEqual(pt.Rows, [][]string{{"Current", "$5", ""}, {"half", "$5", "Yes"}, {"Goal", "$10", "No"}}) {
		t.Errorf("progress table = %v", pt.Rows)
	}
}

func TestDonutFoldsOther(t *testing.T) {
	var sl []Slice
	for i := 0; i < 10; i++ {
		sl = append(sl, Slice{Label: string(rune('a' + i)), Value: float64(10 - i)})
	}
	tb := DonutChart{Slices: sl}.Table()
	if len(tb.Rows) != 9 || tb.Rows[7][0] != "Other" || tb.Rows[7][1] != "$6" {
		t.Errorf("fold: %v", tb.Rows)
	}
}

func TestLabelTruncation(t *testing.T) {
	long := strings.Repeat("a", 500)
	s := string(Bar(BarChart{Title: long, Categories: []string{long}, Series: []BarSeries{{Name: long, Values: []float64{1}}}}))
	if strings.Contains(s, strings.Repeat("a", maxLabelRunes+1)) {
		t.Error("label not truncated")
	}
}

func TestCustomIDSanitized(t *testing.T) {
	s := string(Donut(DonutChart{ID: `a" onload="x`, Slices: []Slice{{Label: "a", Value: 1}}}))
	if !strings.Contains(s, `id="fc-aonloadx-t"`) {
		t.Errorf("id not sanitized: %.300s", s)
	}
}

func TestCSSHasAllSlots(t *testing.T) {
	for i := 1; i <= 8; i++ {
		n := string(rune('0' + i))
		for _, want := range []string{"--fc-" + n + ":", ".fc-f" + n + "{", ".fc-l" + n + "{"} {
			if !strings.Contains(CSS, want) {
				t.Errorf("CSS missing %s", want)
			}
		}
	}
	if strings.Contains(CSS, "url(") || strings.Contains(CSS, "@import") {
		t.Error("CSS must not reference external resources")
	}
}

// TestWriteGallery writes an HTML page with every chart for visual review.
// Run with CHART_GALLERY=1 (optionally CHART_GALLERY_OUT=path).
func TestWriteGallery(t *testing.T) {
	if os.Getenv("CHART_GALLERY") != "1" {
		t.Skip("set CHART_GALLERY=1 to write the gallery")
	}
	out := os.Getenv("CHART_GALLERY_OUT")
	if out == "" {
		out = "/private/tmp/claude-501/s/057853628592/scratchpad/chart-gallery.html"
	}
	charts := sampleCharts()
	for k, v := range hostileCharts() {
		charts["hostile-"+k] = v
	}
	names := make([]string, 0, len(charts))
	for k := range charts {
		names = append(names, k)
	}
	sortStrings(names)
	var b strings.Builder
	b.WriteString("<!doctype html><meta charset=utf-8><title>chart gallery</title><style>" + CSS +
		`body{font-family:system-ui;margin:0;background:#f9f9f9;color:#191919}
.cols{display:flex;gap:16px;flex-wrap:wrap;padding:16px}
.col{flex:1;min-width:300px}.dark{background:#0b0b0b;color:#efefef}
.dark .fc-chart{--fc-1:#338ced;--fc-2:#e76624;--fc-3:#00a888;--fc-4:#d28e05;--fc-5:#e24d8b;--fc-6:#0aac23;--fc-7:#9887ef;--fc-8:#eb6263;--fc-surface:#191919;--fc-good:#0aac23}
figure{margin:0 0 16px;padding:12px;border-radius:12px;background:#fff}.dark figure{background:#191919}
.m figure{width:336px}figcaption{font-size:13px;opacity:.7;margin-bottom:6px}</style><div class=cols>`)
	for _, cls := range []string{"col", "col dark", "col m"} {
		b.WriteString(`<div class="` + cls + `"><h2>` + cls + `</h2>`)
		for _, n := range names {
			b.WriteString("<figure><figcaption>" + template.HTMLEscapeString(n) + "</figcaption>" + string(charts[n]) + "</figure>")
		}
		b.WriteString("</div>")
	}
	b.WriteString("</div>")
	if err := os.WriteFile(out, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s", out)
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

func TestStackedOverlay(t *testing.T) {
	c := LineChart{Stacked: true, Series: []Series{
		{Name: "Card", Points: []Point{{0, 1000}, {12, 500}, {24, 0}}},
		{Name: "Baseline total", Points: []Point{{24, 2500}, {0, 3000}, {12, 2800}}, Overlay: true, Dashed: true},
		{Name: "Loan", Points: []Point{{0, 2000}, {12, 1500}, {24, 1000}}},
	}}
	ss := prepSeries(c.Series, true)
	// Loan stacks on Card, skipping the overlay; the overlay is unstacked and sorted.
	if got := ss[2].pts[0].Y; got != 3000 {
		t.Errorf("loan top = %v, want 3000", got)
	}
	if ss[1].pts[0] != (Point{0, 3000}) || ss[1].base[0] != 0 {
		t.Errorf("overlay = %v base %v", ss[1].pts, ss[1].base)
	}
	h := Line(c)
	checkSafe(t, "overlay", h)
	s := string(h)
	if strings.Count(s, `fill-opacity="0.38"`) != 2 {
		t.Error("expected 2 stacked areas (overlay must not be filled)")
	}
	if !strings.Contains(s, `stroke-dasharray="4 3"`) {
		t.Error("overlay should have a dashed line legend key")
	}
	tb := c.Table()
	if !reflect.DeepEqual(tb.Header, []string{"When", "Card", "Baseline total", "Loan", "Total"}) {
		t.Errorf("header = %v", tb.Header)
	}
	if last := tb.Rows[len(tb.Rows)-1]; !reflect.DeepEqual(last, []string{"Year 2", "$0", "$2,500", "$1,000", "$1,000"}) {
		t.Errorf("last row = %v", last)
	}
	// Overlay on a non-stacked chart is a no-op.
	if prepSeries(c.Series, false)[1].overlay {
		t.Error("overlay flag must be ignored when not stacked")
	}
}

func waitTotal() []Point {
	r := 0.07 / 12
	bal := 0.0
	var p []Point
	for m := 0; m <= 360; m++ {
		p = append(p, Point{float64(m), bal})
		if m >= 60 {
			bal = bal*(1+r) + 400
		}
	}
	return p
}
