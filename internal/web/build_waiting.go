package web

import (
	"strconv"

	"github.com/nborkert/financialCalc/internal/chart"
	"github.com/nborkert/financialCalc/internal/finance"
)

func buildWaiting(s *Server, in *Inputs) *Results {
	r := finance.CostOfWaiting(finance.WaitInput{
		Monthly: cents(in.MonthlyInvest), CurrentAge: int(in.Age), TargetAge: int(in.TargetAge),
		DelayYears: int(in.Delay), ReturnPct: in.Return, StartBalance: cents(in.Invested),
	})
	res := &Results{ReturnNote: true}
	engineNotices(res, r.Adjustments)
	n := r.Months
	wi := r.Input
	re, inf := in.Real, in.Inflation
	fvNow, fvLater := money(r.FVNow, re, inf, n), money(r.FVLater, re, inf, n)
	cost := fvNow - fvLater
	contribGap := dollars(r.ContribNow - r.ContribLater)
	wait := "Wait " + plural(wi.DelayYears, "year", "years")
	byAge := " by age " + strconv.Itoa(wi.TargetAge)

	switch {
	case wi.DelayYears == 0:
		res.Tone = "good"
		res.Headline = Insight{Pre: "Starting now grows to ", Strong: fmtMoney(fvNow) + byAge, Post: dollarsSuffix(re) + ". No waiting, no cost."}
	case cost <= 0:
		res.Tone = "info"
		res.Headline = Insight{Pre: "With these numbers, waiting ", Strong: "doesn't cost anything", Post: "."}
	default:
		res.Tone = "warn"
		res.Headline = Insight{Pre: "Waiting " + plural(wi.DelayYears, "year", "years") + " costs you ", Strong: fmtMoney(cost) + byAge,
			Post: dollarsSuffix(re) + ", even though you'd put in only " + fmtMoney(contribGap) + " less."}
	}
	res.Stats = []Stat{
		{Label: "Start now", Value: fmtMoney(fvNow), Sub: byAge[1:] + dollarsSuffix(re), Tone: "good"},
		{Label: wait, Value: fmtMoney(fvLater), Sub: byAge[1:] + dollarsSuffix(re)},
		{Label: "Cost of waiting", Value: fmtMoney(cost), Tone: map[bool]string{true: "bad", false: ""}[cost > 0]},
	}
	if wi.DelayYears > 0 {
		cu := Stat{Label: "To catch up after waiting", Value: fmtMoney(dollars(r.CatchUpMonthly)) + "/mo", Sub: "instead of " + fmtMoney(dollars(wi.Monthly)) + "/mo"}
		if !r.CatchUpPossible {
			cu.Value, cu.Sub = "Not possible", "no years left to invest"
		}
		res.Stats = append(res.Stats, cu)
	}

	// 1. Two growth curves by age, gap shaded.
	now := monthly(r.Now.Balance, re, inf)
	later := monthly(r.Later.Balance, re, inf)
	lc := chart.LineChart{ID: "wait-curves", Title: "Start now vs. " + lowerFirst(wait) + dollarsSuffix(re), StartAge: wi.CurrentAge,
		Series: []chart.Series{{Name: "Start now", Points: now, Color: 1, Fill: true}, {Name: wait, Points: later, Color: 2, Dashed: true}}}
	if wi.DelayYears > 0 {
		lc.Gap = &chart.Gap{A: 0, B: 1, Label: "cost of waiting"}
		lc.Markers = []chart.Marker{{X: float64(wi.DelayYears * 12), Label: "Start (age " + strconv.Itoa(wi.CurrentAge+wi.DelayYears) + ")"}}
	}
	ins1 := Insight{Pre: "The gap keeps widening because ", Strong: "the early years compound the longest", Post: "."}
	if wi.DelayYears == 0 {
		ins1 = Insight{Pre: "With no delay, ", Strong: "the two curves are the same", Post: "."}
	}
	res.Figures = append(res.Figures, fig("fig-curves", "Two growth curves", ins1, chart.Line(lc), lc.Table()))

	// 2. Contributions vs growth.
	cats := []string{"Start now"}
	put := []float64{money(r.ContribNow, false, 0, 0)}
	grow := []float64{fvNow - money(r.ContribNow, false, 0, 0)}
	if wi.DelayYears > 0 {
		cats = append(cats, wait)
		put = append(put, money(r.ContribLater, false, 0, 0))
		grow = append(grow, fvLater-money(r.ContribLater, false, 0, 0))
	}
	for i := range grow {
		if grow[i] < 0 {
			grow[i] = 0
		}
	}
	bc := chart.BarChart{ID: "wait-split", Title: "What you put in vs. what growth adds" + dollarsSuffix(re), Categories: cats,
		Series: []chart.BarSeries{{Name: "You put in", Values: put, Color: 4}, {Name: "Growth", Values: grow, Color: 1}}, Stacked: true, Horizontal: true}
	share := 0.0
	if fvNow > 0 {
		share = grow[0] / fvNow * 100
	}
	ins2 := Insight{Pre: "If you start now, ", Strong: fmtPct1(share) + " of the final balance is growth", Post: ", not deposits."}
	res.Figures = append(res.Figures, fig("fig-split", "Contributions vs. growth", ins2, chart.Bar(bc), bc.Table()))

	// 3. Delay small multiple.
	if len(r.DelayCurve) > 1 {
		var dc []string
		var vals []float64
		for _, p := range r.DelayCurve {
			if p.DelayYears == 0 {
				dc = append(dc, "Start now")
			} else {
				dc = append(dc, "Wait "+plural(p.DelayYears, "yr", "yrs"))
			}
			vals = append(vals, money(p.FinalBalance, re, inf, n))
		}
		dcChart := chart.BarChart{ID: "wait-delays", Title: "Final balance by years of delay" + dollarsSuffix(re), Categories: dc,
			Series: []chart.BarSeries{{Name: "Balance" + byAge, Values: vals, Color: 1}}, Compare: true, HideLegend: true, Horizontal: true}
		ins3 := Insight{Pre: "The cost keeps growing the longer you wait, and ", Strong: "the first year of waiting is the most expensive one", Post: "."}
		if r.DelayCurve[1].DelayYears == 1 {
			first := money(r.DelayCurve[0].FinalBalance-r.DelayCurve[1].FinalBalance, re, inf, n)
			ins3.Post = ": about " + fmtMoney(first) + "."
		}
		res.Figures = append(res.Figures, fig("fig-delays", "How much each year of waiting costs", ins3, chart.Bar(dcChart), dcChart.Table()))
	}

	res.Method = []MethodItem{
		{"Start now", "Invest the monthly amount for every month from now until your stop age."},
		{"Start later", "Your starting balance still grows while you wait; contributions begin after the delay."},
		{"Growth", "Monthly rate (1 + r)^(1/12) − 1 (7% a year ≈ 0.565% a month); contributions land at the end of each month. No taxes, fees or market swings."},
		{"Catch-up amount", "The monthly amount that, started after the delay, reaches the start-now balance: (target − grown start balance) ÷ ((1 + rm)^n − 1) ÷ rm."},
		{"Today's dollars", "When on, each amount is divided by (1 + inflation) for each year from now."},
	}
	return res
}

func lowerFirst(s string) string { return lower(s) }
