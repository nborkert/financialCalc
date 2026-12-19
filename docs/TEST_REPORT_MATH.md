# Test Report: Calculation Engine (internal/finance), M1–M7

**Date:** 2026-12-19 | **Scope:** `internal/finance` math correctness only. The web UI is covered by a separate QA pass. | **Build:** Go 1.27.1

## 1. Summary

- **82 new black-box tests** (`package finance_test`) were added in `internal/finance/qa_*_test.go`. They cover every engine-owned PRD acceptance criterion, financial invariants, cross-module consistency, differential tests against an independent reference model, metamorphic properties and adversarial inputs.
- **Results:** `go test ./internal/finance/...` and `go test -race ./internal/finance/...` both pass. `go test ./...` passes too. Five tests are skipped on purpose, one for each defect below (`DEFECT-n`).
- **Every PRD §5 worked number reproduces.** That includes the corrected §5.2 debt figures, which I recomputed on my own and which match to the cent: baseline interest $9,719.69; avalanche $3,886.44 (15/17/45); snowball $4,182.55 (9/18/45); difference $296.11.
- **Independent oracle.** `qa_ref_test.go` re-implements the PRD §5.0/§5.2 debt rules from the PRD text alone, with exact `math/big` interest and its own sort and rollover logic. It was checked against the PRD numbers first (`TestQA_RefModelSelfCheck`). On 400 random 1–8-debt portfolios (baseline), on 400 portfolios × 2 strategies including lump sums (plan), and on 20,000 interest calls, the engine and the reference agree **to the cent** on interest, total paid, payoff months, remaining balances and debt-free status. An independent Python script (closed forms plus simulation) gave the same M3/M4/M5 figures.
- **Defects found: 5.** None is high or critical. One is Medium (M7 standard plan reported as not paid off) and four are Low.

| ID | Severity | Module | One-line |
|---|---|---|---|
| DEFECT-1 | **Medium** | M7 | The 10-year Standard plan is "not paid off" after 120 months for about 53% of loans (including the PRD's own $36,000 example), leaving a $0.01–$0.99 residual |
| DEFECT-2 | Low | M5 | Catch-up shows $0.01/month when the monthly amount is $0 and there is nothing to catch up |
| DEFECT-3 | Low | M4 | When the debt balance is $0 (both paths identical), the break-even is reported as Found at −5% |
| DEFECT-4 | Low | M1 | With take-home $0 and rent > 0, rent share is 0% and the 30% flag is off |
| DEFECT-5 | Low | M2 | `MaxCents` saturation is reachable with clamped inputs; totals then stop matching the per-debt sums |

## 2. Method

1. **Expected values were derived independently**, never by reading the engine's output:
   - Closed forms: the amortization payment P·r/(1−(1+r)^−n), the annuity FV ((1+rm)^n−1)/rm, the catch-up FV/AF, the deflator (1+i)^(m/12), ceil(gap/saving) for M6, and the RAP tier formula.
   - A Python reference (Decimal half-up cents) for M2 schedules, M4 paths and bisection, and RAP schedules.
   - The Go reference model in `qa_ref_test.go`.
2. **Invariants and metamorphic relations** were checked on seeded random inputs (PCG, so runs are reproducible).
3. **Adversarial inputs:** NaN, ±Inf, ±1e308, −0, MinInt64/MaxInt64 cents, MaxCents+1, 9 debts, unknown enum values, control characters in labels, payment < interest, 0% APR, 0% and negative returns, delay ≥ horizon, target age ≤ current age, and malformed dollar strings.

## 3. PRD acceptance-criterion traceability

Criteria marked "UI" have parts that live in the web layer (wording, markers, links). Only their engine-computable part is tested here.

| Criterion | Test(s) | Result |
|---|---|---|
| AC1.1 essentials 2,300 / minimums 495.98 / FCF 1,104.02 / rent 35.9% + 30% flag / emergency 0.43 | `TestQA_AC1_1_SnapshotDefaults` | Pass |
| AC1.2 match captured 1,200, missed 1,200/yr = 100/mo; steps 2 and 3 todo; step 2 highlighted | `TestQA_AC1_2_SnapshotMatchAndLadder`, `TestQA_Ladder` | Pass |
| AC1.3 take-home 2,500 → FCF −295.98, warning flag | `TestQA_AC1_3_SnapshotOverspent` | Pass (warning text and "extra defaults to $0" are UI) |
| AC1.4 URL round-trip identical | `TestQA_AC1_4_Deterministic` (engine determinism only) | Pass; URL part is UI |
| AC1.5 $4,000 @ 22.83%, $50 min → interest 76.10, "never pays off" | `TestQA_AC1_5_NeverPaysOff` (incl. = interest and interest+1¢ boundaries) | Pass |
| AC2.1 $10k @ 6%, $200 → 58 mo, $1,536.16 | `TestQA_AC2_1_SingleDebtMinimum`, `TestQA_RefModelSelfCheck` | Pass |
| AC2.2 +$100 → 37 mo, $966.79, "21 months sooner, $569 less" | `TestQA_AC2_2_SingleDebtExtra` | Pass |
| AC2.3 baseline card 54 / auto 22 / loan 120; $9,719.69 (corrected); today + 120 | `TestQA_AC2_3_DefaultBaseline` (also equals the reference to the cent) | Pass, and the correction is confirmed |
| AC2.4 avalanche 15/17/45, $3,886.44, 75 months sooner | `TestQA_AC2_4_DefaultAvalanche` | Pass (exact to the cent) |
| AC2.5 snowball 9/18/45, $4,182.55, avalanche saves $296.11 | `TestQA_AC2_5_DefaultSnowball` | Pass (exact) |
| AC2.6 extra 0 avalanche beats baseline via rollover | `TestQA_AC2_6_RolloverBeatsBaseline` (68 mo / $6,694.27 per reference) | Pass |
| AC3.1 match 1,200, missed 1,200/100, "Contribute 4%" | `TestQA_AC3_1_MatchMissed` | Pass |
| AC3.2 FV missed $247,154 ± 25, contributions $48,000 | `TestQA_AC3_2_MatchFutureValue` (closed form 247,154.20) | Pass |
| AC3.3 6% vs 4% cap → missed 0, full match, marker on flat | `TestQA_AC3_3_FullMatch` | Pass |
| AC3.4 50% up to 6%, c = 3% → 900/900 | `TestQA_AC3_4_HalfMatch` | Pass |
| AC3.5 deferral > $24,500 warning | `TestQA_AC3_5_Over401kLimit` (boundary: exactly $24,500 is not over) | Pass (citation text is UI) |
| AC4.1 A debt-free 67, A $33,785, B $34,211, invest +$426 "small" | `TestQA_AC4_1_PayVsInvestDefaults` (Python: 33,784.61 / 34,210.75) | Pass |
| AC4.2 4% → A 31,655, B 29,340, prepay +2,315 | `TestQA_AC4_2_Return4` | Pass |
| AC4.3 10% → A 36,040, B 39,973 | `TestQA_AC4_3_Return10` | Pass |
| AC4.4 break-even in (6.39%, 7.0%) | `TestQA_AC4_4_BreakEven` (independent bisection 6.5806%; sign change ±0.01%) | Pass |
| AC4.5 card 22.83% → prepay ahead at 3/5/7/9%, break-even "> 20%" | `TestQA_AC4_5_CardDebtPrepayWins` | Pass |
| AC4.6 extra 0 → identical lines | `TestQA_AC4_6_NoExtra` | Pass (message is UI) |
| AC5.1 FV now 741,463 / later 513,424 / cost 228,039; contributions 144k vs 126k | `TestQA_AC5_1_CostOfWaiting` (closed form ±$1) | Pass |
| AC5.2 today's dollars 227,300 | `TestQA_AC5_2_TodaysDollars` | Pass |
| AC5.3 $100 × 12 → 1,200.00 at 0%, 1,238.03 at 7% | `TestQA_AC5_3_SmallFV` | Pass |
| AC5.4 delay 0 → coincide, cost 0 | `TestQA_AC5_4_NoDelay` | Pass |
| AC5.5 catch-up > $300 and reaches FV(now) | `TestQA_AC5_5_CatchUp` (closed form 433.2457 → $433.25), `TestQA_Inv_CatchUpMinimal` | Pass |
| AC6.1 target 7,500, 26 months, 0.4 coverage | `TestQA_AC6_1_Emergency` | Pass |
| AC6.2 target 6,900, 24 months | `TestQA_AC6_2_EmergencyDefaults` | Pass |
| AC6.3 savings ≥ target → reached; M1 step 5 complete | `TestQA_AC6_3_AlreadyReached` | Pass |
| AC6.4 $0/month → not reached, no goal marker | `TestQA_AC6_4_NotReachedAtZero` (also with 10% APY) | Pass |
| AC7.1 standard $338.97 ($30k), $406.76 ($36k) | `TestQA_AC7_1_StandardPayment` | Pass. **But see DEFECT-1:** the $36k schedule does not reach $0 |
| AC7.2 AGI 60k → $250 (5%) | `TestQA_AC7_2_RAP60k` | Pass |
| AC7.3 AGI 45k, 1 dep → $100 | `TestQA_AC7_3_RAPDependent` | Pass |
| AC7.4 AGI 8k → $10; 25k, 2 deps → $10 | `TestQA_AC7_4_RAPFloor` | Pass |
| AC7.5 rules version, source, last-verified | `TestQA_AC7_5_RulesMetadata` | Pass (banner is UI) |
| §5.0 interest = round(bal × APR/12) half-up | `TestQA_Diff_MonthlyInterestVsExact` (20k random) | Pass |
| §5.0 rm = (1+r)^(1/12) − 1, end-of-month contributions | `TestQA_Diff_FutureValueClosedForm` (2k random) | Pass |
| §5.0 600-month cap | `TestQA_Adv_EightMaxDebtsPerformanceAndCap`, `TestQA_Adv_TargetAgeNotAfterCurrent`, `TestQA_Adv_PayVsInvestEdges` | Pass |
| §5.0 inflation 0–10%, real = nominal/(1+i)^(m/12) | `TestQA_Inv_RealSeries`, `TestQA_Adv_InflationClamp` | Pass |
| §5.0 out-of-range clamped and user told | `TestQA_Adv_ClampReportsAndIsIdempotent`, `TestQA_Adv_NaNInfEverywhere` | Pass |
| §5.1 debts 0–8 | `TestQA_Adv_ClampReportsAndIsIdempotent`, `TestQA_Adv_EightMaxDebtsPerformanceAndCap` | Pass |
| §5.1 ladder steps 2 and 4 (max($1k, 1 month), APR ≥ 8%, configurable) | `TestQA_Ladder` | Pass |
| §5.2 tie-break / strategy order | `TestQA_Diff_PlanVsReference`, `TestQA_Meta_PermutationInvariance` | Pass |
| §5.7 RAP tiers ($10,000.01 → 1% … > $100k → 10%) | `TestQA_Inv_RAPPaymentMonotone` | Pass |
| §6.1 600-month, 8-debt simulation < 20 ms | `TestQA_Adv_EightMaxDebtsPerformanceAndCap` (about 0.7 ms for 3 schedules) | Pass |

### Invariants and cross-module checks (all pass unless noted)

| Property | Test |
|---|---|
| Conservation: start + interest = paid + remaining (per debt and total); Σ series = totals; no negative balances | `TestQA_Inv_ConservationAndSeries`, `TestQA_Inv_LoanPlanConservation` |
| Plan (any strategy, extra ≥ 0) never costs more or finishes later than the baseline | `TestQA_Inv_PlanDominatesBaseline` |
| More extra never increases interest or payoff time (single debt; multi-debt avalanche) | `TestQA_Inv_MoreExtraSingleDebt`, `TestQA_Inv_MoreExtraMultiDebtAvalanche` |
| Avalanche interest ≤ snowball interest | `TestQA_Inv_AvalancheNotWorseThanSnowball` (0 violations in 1,000 random portfolios) |
| Plan with extra e on one debt = baseline with minimum + e | `TestQA_Meta_ExtraEqualsHigherMinimum` |
| Lump sum never increases interest | `TestQA_Inv_LumpSumHelps` |
| Standard payment pays the loan off in exactly N months | `TestQA_Inv_StandardPaysOffIn120`: **DEFECT-1** |
| Higher return never lowers FV; FV(later) ≤ FV(now); M3 FV = closed form at every return | `TestQA_Inv_FVMonotoneInReturn` |
| Delay curve monotone; first year of waiting is the most expensive | `TestQA_Inv_DelayCurveMonotone` |
| Catch-up minimal and sufficient, equal to the closed form | `TestQA_Inv_CatchUpMinimal` |
| Deflated ≤ nominal for i > 0; equal at i = 0 and m = 0; monotone in i | `TestQA_Inv_RealSeries` |
| M4: debt payments + investments = M × n on both paths; NW = inv − debt; prepay never debt-free later | `TestQA_Inv_PayVsInvestOutflowConservation` |
| M4: B − A non-decreasing in return; sensitivity strip = direct runs | `TestQA_Inv_PayVsInvestDifferenceMonotoneInReturn` |
| M6: months = ceil(gap/saving) at 0% APY; APY or more saving never slower | `TestQA_Inv_EmergencyClosedFormAndMonotone` |
| M3: missed non-increasing in contribution, 0 at or above the cap; salary growth steps at month 13 | `TestQA_Inv_MatchMonotone` |
| RAP waiver: balance never grows; never worse than no waiver | `TestQA_Inv_LoanPlanConservation` |
| M1 match missed = M3 (300 random formulas) and equals the PRD formula | `TestQA_Cross_SnapshotMatchEqualsM3` |
| M1 debt-free month = M2 baseline (200 random portfolios); total debt and weighted APR | `TestQA_Cross_SnapshotDebtFreeEqualsM2Baseline` |
| M4 min = M7 standard payment; M6 defaults = M1; M4 path B = M2 baseline; M4 path A = M2 plan; FutureValue = M5 | `TestQA_Cross_DefaultsAgree` |
| Paycheck slices sum to 100% (incl. overspent and $0 take-home) | `TestQA_PaycheckSlicesSumToWhole` |

## 4. Defects

### DEFECT-1 (Medium): M7 Standard 10-year plan is not paid off in 120 months for about half of all loans
- **Where:** `internal/finance/studentloan.go:144`. `CompareLoanPlans` runs `amortize(..., StandardTermMonths, ...)` with the level payment rounded half-up (`StandardPayment`, `studentloan.go:120`), and the loop in `amortize` stops at `term` (`studentloan.go:167`).
- **Repro:** `CompareLoanPlans(LoanPlanInput{Balance: 36_000_00, APR: 6.39, AGI: 60_000_00, IncomeGrowthPct: 3}).Standard`. This is the PRD's own AC7.1 example.
- **Expected:** The "10-year standard" plan is paid off at month 120: `PaidOff = true`, `PayoffMonth = 120`, `Remaining = $0`. Servicers adjust the final payment to absorb rounding.
- **Actual:** `PaidOff = false`, `PayoffMonth = 0`, `Remaining = $0.15`, and the balance series ends at $0.15. When the closed-form payment rounds down, which happens in **475 of 903** grid cases ($1k–$100k × 9 APRs), a residual of $0.01–$0.99 is left. My reference model reproduces the same residual, which confirms the cause is payment rounding, not the simulation. A UI that reads `PaidOff` would say the standard plan never finishes, and the RAP-vs-standard comparison inherits a wrong flag.
- **Suggested fix (dev's call):** Let the final (120th) payment be min(balance, payment + residual), or run until the balance is zero with a small tolerance.
- **Test:** `TestQA_Inv_StandardPaysOffIn120` (skipped as DEFECT-1).

### DEFECT-2 (Low): M5 catch-up of $0.01/month when there is nothing to catch up
- **Where:** `internal/finance/wait.go:103–113`. `need = FVNow − startGrown`, where `FVNow` comes from the month-by-month float loop (rounded to cents) and `startGrown` from `math.Pow`. Floating-point and rounding noise makes `need` slightly positive, and the round-up at `:113` turns it into 1¢.
- **Repro:** `CostOfWaiting(WaitInput{Monthly: 0, CurrentAge: 25, TargetAge: 65, DelayYears: 5, ReturnPct: -5, StartBalance: 550_041_40})` gives `CatchUpMonthly = $0.01`. 31 of 96 probed cases (start balances × returns of −5…12%) show this.
- **Expected:** `CatchUpMonthly = 0`, since `CostOfWaiting = 0` in all of these cases.
- **Actual:** $0.01. The UI could read "To catch up, you'd need $0.01/month."
- **Test:** `TestQA_Adv_CatchUpZeroMonthly`.

### DEFECT-3 (Low): M4 reports a break-even of −5% when the paths are identical
- **Where:** `internal/finance/payvsinvest.go:182–183`. When f(−5%) = 0 and f(20%) = 0, the function returns `Found: true, RatePct: −5`.
- **Repro:** `PayVsInvest(PayVsInvestInput{Debt: Debt{Balance: 0, APR: 6.39}, Extra: 200_00, Months: 120, ReturnPct: 7})`. The target debt is already paid, so both paths invest M every month.
- **Expected:** No break-even (B − A = 0 at every return). Report "not applicable", or at least not `Found`.
- **Actual:** `BreakEven{Found: true, RatePct: -5}`, which would display as "Investing wins only if returns beat about −5.0%."
- **Test:** `TestQA_Adv_PayVsInvestEdges`.

### DEFECT-4 (Low): M1 rent share is 0% when take-home is $0
- **Where:** `internal/finance/snapshot.go:163–164` (`ratio` returns 0 when the divisor is 0).
- **Repro:** `Snapshot` with defaults and `TakeHome = 0`.
- **Expected:** The rent-over-30% flag is set, or the share is marked undefined. Rent of $1,400 against $0 income is not "0% of take-home."
- **Actual:** `RentShare = 0` and `RentOverReference = false`. `Overspent` is correctly true, so the overall warning still appears.
- **Test:** `TestQA_Adv_SnapshotZeroTakeHome`.

### DEFECT-5 (Low): MaxCents saturation is reachable with clamped PRD inputs
- **Where:** The claim in `internal/finance/money.go:16` and `doc.go`, plus the saturating `addSat` in `internal/finance/debt.go:281,298`.
- **Repro:** `SimulateBaseline` with 8 × `{Balance: $1,000,000, APR: 40, MinPayment: 0}`. Every field is inside the PRD limits.
- **Expected:** Per the package doc, MaxCents "is far above anything clamped PRD inputs can reach." Totals should equal the sums of the per-debt values.
- **Actual:** Each debt grows to about $3.5e14, so the total is about $2.8e15 (2.8e17 cents), more than `MaxCents` (1e17). `TotalBalance[600]` and `TotalInterest` saturate at 1e17 while the per-debt values sum to 2.8e17, which breaks conservation. There is no overflow or panic. It only affects absurd scenarios, but the doc's safety argument is wrong by about 3×.
- **Test:** `TestQA_Adv_MaxCentsSaturationOnClampedInputs`.

### Observations (not counted as defects)
- **OBS-1:** The exported `SimulatePlan(..., lumpMonth = 0)` silently ignores the lump sum, while `PlanPayoff` maps month 0 to 1 (`debt.go:195` vs. `PayoffInput.Clamp`). This is an API inconsistency for direct callers (`TestQA_Adv_LumpSumMonthZeroDirect` logs it).
- **OBS-2:** `AnnuityFactor(MonthlyRate(1e308), 600)` returns `+Inf`. It is reachable only by calling the exported helper directly with an unclamped rate; every module clamps first.
- **OBS-3:** M5 caps the target age at current + 50 years (the 600-month rule), so age 18 → 80 becomes 68. This is consistent with §5.0 but stricter than the §5.5 "up to 80" wording. The UI should explain it (the adjustment is reported).
- **OBS-4:** Avalanche ≤ snowball is not a theorem under rollover and cent rounding. The test tolerates ≤ $1 and saw 0 violations.

## 5. Residual risks
- **APR precision.** The engine quantizes APR to 0.001%. The PRD rounds `balance × APR/12` with no quantization step. These agree for inputs with ≤ 3 decimals (all random tests used 2). An APR such as 6.3949 would differ from the PRD formula by a cent now and then.
- **Investment rounding.** M3/M4/M5 accumulate investments in float64 and round only on output. This matches the PRD, which specifies no per-month rounding. A cents-per-month implementation would differ by cents.
- **RAP schedule rules** (annual AGI step at months 13, 25, …; waiver semantics; 360-month term) were checked for conservation and against my own simulation. The PRD gives no worked RAP schedule numbers, and §9.1 notes that the ED rule is not final.
- **UI-only parts of criteria** (AC1.3 extra defaulting to $0, AC1.4 URL round-trip, message wording, markers, AC7.5 banner) are not covered here. They belong to the web QA pass.
- **Random-test coverage** uses seeded PCG streams. Fuzzing (`go test -fuzz`) of `ParseDollars` and the debt simulators would widen it.
- **Timing.** The performance assertion (< 20 ms) is skipped under `-race`. Measured on a developer machine, not on a Cloud Run vCPU.

## 6. Files
- `internal/finance/qa_ref_test.go`: the independent reference model (exact interest, baseline, rollover plan, FV, standard payment, RAP) and its PRD self-check.
- `internal/finance/qa_acceptance_test.go`: AC1.1–AC7.5.
- `internal/finance/qa_invariants_test.go`: differential, invariant, metamorphic and cross-module tests.
- `internal/finance/qa_adversarial_test.go`: NaN/Inf/extremes, clamps, caps, performance, parsing, and DEFECT-2 through DEFECT-5.
- `internal/finance/qa_race_on_test.go`, `qa_race_off_test.go`: a build-tag constant so the timing check is skipped under `-race`.
