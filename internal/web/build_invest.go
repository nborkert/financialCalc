package web

import (
	"math"
	"strconv"

	"github.com/nborkert/financialCalc/internal/chart"
	"github.com/nborkert/financialCalc/internal/finance"
)

func breakEvenText(b finance.BreakEven) string {
	switch {
	case b.AboveMax:
		return "> 20%"
	case b.BelowMin:
		return "< −5%"
	case b.Found:
		return strconv.FormatFloat(math.Round(b.RatePct*10)/10, 'f', 1, 64) + "%"
	}
	return "—"
}

func buildInvest(s *Server, in *Inputs) *Results {
	pi := finance.DefaultPayVsInvestInput()
	isFederal := true
	if in.Target > 0 && in.Target <= len(in.Debts) {
		pi.Debt = financeDebts(in)[in.Target-1]
		isFederal = in.Debts[in.Target-1].Type == "sl"
	} else {
		pi.Debt.Label = "Example student loan"
	}
	pi.Extra = cents(in.Extra4)
	pi.Months = int(in.HorizonMonth)
	pi.ReturnPct = in.Return
	r := finance.PayVsInvest(pi)
	res := &Results{ReturnNote: true}
	engineNotices(res, r.Adjustments)
	h := r.Input.Months
	A := money(r.Prepay.Final, in.Real, in.Inflation, h)
	B := money(r.Invest.Final, in.Real, in.Inflation, h)
	diff := B - A
	be := breakEvenText(r.BreakEven)
	debt := r.Input.Debt

	switch {
	case r.NoExtra:
		res.Tone = "info"
		res.Headline = Insight{Pre: "Enter an extra amount to compare. ", Strong: "With $0 extra the two paths are identical", Post: "."}
	case r.Leader == finance.LeaderInvest:
		res.Tone = "info"
		res.Headline = Insight{Pre: "After " + fmtDuration(h) + ", investing the extra is ahead by about ", Strong: fmtMoney(math.Abs(diff)), Post: smallSuffix(r.SmallDifference)}
	case r.Leader == finance.LeaderPrepay:
		res.Tone = "info"
		res.Headline = Insight{Pre: "After " + fmtDuration(h) + ", prepaying the debt is ahead by about ", Strong: fmtMoney(math.Abs(diff)), Post: smallSuffix(r.SmallDifference)}
	default:
		res.Tone = "info"
		res.Headline = Insight{Pre: "After " + fmtDuration(h) + ", the two paths ", Strong: "end about even", Post: "."}
	}

	aFree := "Not within horizon"
	if r.Prepay.DebtFree {
		aFree = "Month " + strconv.Itoa(r.Prepay.DebtFreeMonth) + " (" + s.dateAt(r.Prepay.DebtFreeMonth) + ")"
	}
	res.Stats = []Stat{
		{Label: "Prepay path: net worth", Value: fmtMoney(A), Sub: "at month " + strconv.Itoa(h) + dollarsSuffix(in.Real)},
		{Label: "Invest path: net worth", Value: fmtMoney(B), Sub: "at month " + strconv.Itoa(h) + dollarsSuffix(in.Real)},
		{Label: "Break-even return", Value: be, Sub: "investing wins only above this"},
		{Label: "Prepay path debt-free", Value: aFree},
	}
	if !r.NoExtra {
		var t string
		switch {
		case r.BreakEven.AboveMax:
			t = "Prepaying comes out ahead even if investments returned 20% a year: at " + fmtPct(debt.APR) + " APR, paying the debt is hard to beat."
		case r.BreakEven.BelowMin:
			t = "Investing comes out ahead even at a −5% return over this horizon."
		case r.BreakEven.Found:
			t = "Investing wins only if returns beat about " + be + " a year. The debt costs " + fmtPct(debt.APR) + " APR."
		}
		if t != "" {
			res.Notices = append(res.Notices, Notice{Tone: "info", Text: t})
		}
	}
	if r.MinNeverPaysOff {
		res.Notices = append(res.Notices, Notice{Tone: "bad", Text: "The minimum on this debt never pays it off; the invest path never becomes debt-free."})
	}
	res.Notices = append(res.Notices, Notice{Tone: "info",
		Text: "Neither path is a recommendation. Prepaying earns a guaranteed return equal to the APR; investment returns are not guaranteed."})
	if isFederal {
		res.Notices = append(res.Notices, Notice{Tone: "info",
			Text: "Federal student loans carry protections, such as income-driven plans and forgiveness eligibility, that refinancing into a private loan would give up."})
	}

	res.Figures = []Figure{netWorthFigure(s, in, r), sensitivityFigure(in, r), debtOverlayFigure(s, r)}
	res.Method = []MethodItem{
		{"Same money, two paths", "Each month you spend the same total: the minimum + your extra (" + fmtMoneyCents(dollars(r.Outflow)) + ")."},
		{"Path A: prepay", "Put the whole amount toward the debt. In the payoff month, invest what's left over; after that, invest the full amount."},
		{"Path B: invest", "Pay the minimum and invest the extra. Once the debt is gone, invest the full amount."},
		{"Net worth", "Investments − remaining debt, month by month."},
		{"Break-even return", "We search returns from −5% to 20% (bisection, to 0.01%) for the one where both paths end equal."},
		{"Investment growth", "Monthly rate (1 + r)^(1/12) − 1, contributions at the end of each month, no taxes or fees."},
	}
	return res
}

func smallSuffix(small bool) string {
	if small {
		return ", a small difference."
	}
	return "."
}

func netWorthFigure(s *Server, in *Inputs, r finance.PayVsInvestResult) Figure {
	y, _ := startOfMonth(s.now())
	a := monthly(r.Prepay.NetWorth, in.Real, in.Inflation)
	b := monthly(r.Invest.NetWorth, in.Real, in.Inflation)
	c := chart.LineChart{ID: "networth", Title: "Net worth: prepay vs. invest" + dollarsSuffix(in.Real), StartYear: y,
		Series: []chart.Series{
			{Name: "A: Prepay the debt", Points: a, Color: 1},
			{Name: "B: Invest the extra", Points: b, Color: 3, Dashed: true},
		}}
	if !r.NoExtra {
		c.Gap = &chart.Gap{A: 1, B: 0, Label: "B − A"}
	}
	if r.Prepay.DebtFree {
		m := r.Prepay.DebtFreeMonth
		c.Markers = []chart.Marker{{X: float64(m), Label: "A debt-free", Dot: true, Y: money(r.Prepay.NetWorth[min(m, len(r.Prepay.NetWorth)-1)], in.Real, in.Inflation, m)}}
	}
	var ins Insight
	switch {
	case r.NoExtra:
		ins = Insight{Pre: "With no extra money, ", Strong: "the lines are identical", Post: "."}
	case len(r.LeadChanges) > 0 && r.Leader != finance.LeaderTie:
		lead := map[finance.Leader]string{finance.LeaderInvest: "investing", finance.LeaderPrepay: "prepaying"}[r.Leader]
		ins = Insight{Pre: "The lead changes hands; by the end ", Strong: lead + " is ahead", Post: ", by " + fmtMoney(math.Abs(money(r.Difference, in.Real, in.Inflation, r.Input.Months))) + "."}
	default:
		ins = Insight{Pre: "The gap at the end is ", Strong: fmtMoney(math.Abs(money(r.Difference, in.Real, in.Inflation, r.Input.Months))), Post: ", which is " + pctOfLarger(r) + " of the bigger balance."}
	}
	return fig("fig-networth", "Net worth over time", ins, chart.Line(c), c.Table())
}

func pctOfLarger(r finance.PayVsInvestResult) string {
	big := math.Max(math.Abs(dollars(r.Prepay.Final)), math.Abs(dollars(r.Invest.Final)))
	if big == 0 {
		return "0%"
	}
	return fmtPct1(math.Abs(dollars(r.Difference)) / big * 100)
}

func sensitivityFigure(in *Inputs, r finance.PayVsInvestResult) Figure {
	var cats []string
	invest := chart.BarSeries{Name: "Investing ahead by", Color: 3}
	prepay := chart.BarSeries{Name: "Prepaying ahead by", Color: 1}
	h := r.Input.Months
	for _, p := range r.Sensitivity {
		d := money(p.Difference, in.Real, in.Inflation, h)
		label := fmtPct(p.ReturnPct) + " return"
		if d >= 0 {
			label += " (invest ahead)"
			invest.Values = append(invest.Values, d)
			prepay.Values = append(prepay.Values, 0)
		} else {
			label += " (prepay ahead)"
			invest.Values = append(invest.Values, 0)
			prepay.Values = append(prepay.Values, d)
		}
		cats = append(cats, label)
	}
	c := chart.BarChart{ID: "sensitivity", Title: "Invest minus prepay at different returns" + dollarsSuffix(in.Real), Categories: cats,
		Series: []chart.BarSeries{invest, prepay}, Stacked: true, Horizontal: true}
	ins := Insight{Pre: "The answer depends on a return nobody can promise. ", Strong: "Break-even: about " + breakEvenText(r.BreakEven), Post: "."}
	if r.BreakEven.AboveMax {
		ins = Insight{Pre: "At every return shown, ", Strong: "prepaying comes out ahead", Post: " (break-even is above 20%)."}
	}
	return fig("fig-sensitivity", "Return sensitivity", ins, chart.Bar(c), c.Table())
}

func debtOverlayFigure(s *Server, r finance.PayVsInvestResult) Figure {
	y, _ := startOfMonth(s.now())
	c := chart.LineChart{ID: "debt-overlay", Title: "Debt balance under each path", StartYear: y, Height: 200,
		Series: []chart.Series{
			{Name: "A: Prepay", Points: monthly(r.Prepay.Debt, false, 0), Color: 1, Fill: true},
			{Name: "B: Invest", Points: monthly(r.Invest.Debt, false, 0), Color: 3, Dashed: true},
		}}
	ins := Insight{Pre: "Prepaying clears the debt sooner; investing keeps it longer but ", Strong: "builds a bigger portfolio", Post: " meanwhile."}
	if r.Prepay.DebtFree && r.Invest.DebtFree {
		ins = Insight{Pre: "Prepaying is debt-free ", Strong: plural(r.Invest.DebtFreeMonth-r.Prepay.DebtFreeMonth, "month", "months") + " sooner", Post: "; investing trades that for a bigger portfolio along the way."}
	}
	return fig("fig-debt-overlay", "Debt-free sooner vs. a bigger portfolio", ins, chart.Line(c), c.Table())
}
