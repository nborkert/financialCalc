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

---

## M8: Planning for a Baby (QA pass 2026-12-20)

**Scope.** `internal/finance/baby.go` (`PlanBaby`, `BabyRules`), checked against PRD §5.8 F1–F11, §5.0 and §8 Q7–Q13.

**Method.** QA wrote its own exact-decimal reference model (Python `Decimal`, half-up) from the PRD text alone. It covers the M2 minimums-only baseline, F1–F11, and the 1/2/3/5-year timing runs. We then:
- hand-derived every AC8.x figure;
- checked the PRD's own numbers against its formulas;
- ran a differential of 900 random scenarios through HTTP against the model, comparing target, save, free cash after leave and lost pay for the user's N and all four timing rows. There were **0 mismatches**.

43 of those scenarios are frozen as `qaBabyOracle` in `internal/finance/qa_baby_test.go`. They include 16 random scenarios with debts paid off inside the saving period and inside year one.

**PRD self-consistency.** Every number in AC8.1–AC8.17 matches the PRD's own formulas. These include C₀ = −2,275.00, the C_k path to −10,165.41 at k = 3, save = ceil(1,016,541/24) = 42,356¢, and the AC8.9 table. We found no arithmetic errors. Wording and ambiguity issues are listed below as P-1 to P-5.

**2026 tax rules (verified as the PRD states them).**
- **CTC:** $2,200, less $50 per $1,000 or fraction over $200k (s) or $400k (j). For example, $200,000.01 gives $2,150 and $243,000.01 gives $0.
- **CDCC:** 50% at AGI ≤ $15k, then −1 point per $2k down to 35%, then above $75k (s) / $150k (j) −1 point per $2k (s) / $4k (j) down to 20%. Every breakpoint was tested ±1¢.
- **Expense limit and FSA:** the $3,000 one-child limit applies. DCFSA = min($7,500, 12·chc) and is excluded from the CDCC base. FSA savings use 22% + 7.65%.
- **Share %:** it applies to one-time costs, all monthly costs, ctc_m and care_m, and never to lost pay. We confirmed this with `shr` = 0 (target $7,037.94, which is one-time $0 plus lost pay − FCF) and with `shr` = 33/67.

### Traceability (engine)

| AC | Test (`internal/finance/qa_baby_test.go`) | Result |
|---|---|---|
| AC8.1 | `TestQA_AC8_1_TaxHelp` | Pass |
| AC8.2 (+16 boundary points) | `TestQA_AC8_2_CreditRateSchedule` | Pass |
| AC8.3 (+11 points) | `TestQA_AC8_3_ChildTaxCreditPhaseOut` | Pass |
| AC8.4 | `TestQA_AC8_4_YearOneMonths` | Pass |
| AC8.5 | `TestQA_AC8_5_Fund` | Pass |
| AC8.6 (engine) | `TestQA_AC8_6_AfterLeaveRow` | Pass |
| AC8.7 | `TestQA_AC8_7_Timeline` | Pass |
| AC8.8 | `TestQA_AC8_8_Waterfall` | Pass |
| AC8.9 | `TestQA_AC8_9_Timing` | Pass |
| AC8.10 | `TestQA_AC8_10_Solo` | Pass |
| AC8.11 | `TestQA_AC8_11_PaidLeave` | Pass |
| AC8.12 | `TestQA_AC8_12_NoLeave` | Pass |
| AC8.13 | `TestQA_AC8_13_FSA` | Pass |
| AC8.14 | `TestQA_AC8_14_ArrivingNow` | Pass |
| AC8.15 (±1¢ at target) | `TestQA_AC8_15_AlreadySaved` | Pass |
| AC8.16 | `TestQA_AC8_16_NoChildcare` | Pass |
| AC8.17 | `TestQA_AC8_17_YearOfLeave` | Pass |
| Clamps (AC8.18 engine side) | `TestQA_M8_EngineClamp` | Pass |
| F6–F8 invariants, and "saving the fund never dips below $0" | `TestQA_M8_Invariants` | Pass |
| Reference model, 43 scenarios | `TestQA_M8_ReferenceModel` | Pass |

**Engine defects: none found.**

### PRD issues (for Product)

- **P-1 (F9 / AC8.17):** when `lvw` = 52, A = N + 13 is outside year one. F5 spreads tax help over "every year-one month", so it is ambiguous whether net₁₃ includes ctc_m + care_m. The engine includes them ($392.94). If it excluded them, the result would be $257.52.
- **P-2 (chart 4 insight):** the PRD says the debt sentence appears "when a debt payoff falls between the two compared arrival dates". AC8.9 says "between 1 and 2 years", but the insight compares 1 and 3 years. The engine compares the after-leave months, so with `lvw` = 52 the car payoff in month 22 is not mentioned, even though it falls between arrivals 12 and 36.
- **P-3 ("Saving vs. free cash" notice):** "save > FCF₁" is always true when FCF₁ < 0, and it is undefined for N = 0. The PRD should say whether to show the notice under the overspent headline. See web QA-M8-04.
- **P-4 (chart 3):** when free cash is negative, "−your usual free cash" becomes a *positive* step labeled "Your usual free cash". For example, `th` = 2,500, `bby` = 0 gives +$3.6k. Suggested label: "Budget shortfall".
- **P-5 (headline case 3):** with Target = 0 and `bfs` = 0, the page reads "You've already set aside enough". Suggested wording: "Your budget covers year one".

### Re-verification after the fix pass (2026-12-20)

- **PRD rulings P-1 to P-5 are adopted in §5.8.**
  - QA re-derived the changed ACs. AC8.9's exact sentence: A₁₂ = 16, A₃₆ = 40, car payoff 22 ∈ [16, 40), D = $150.
  - AC8.17: $392.94 with tax help (P-1); A₁₂ = 25, so there is no debt sentence.
  - AC8.21: k* = 12, target $21,352.03; steps +2,275.00, +6,923.08, +10,227.23, +3,551.76 "Your budget shortfall", −1,625.04.
  - AC8.22 and AC8.23 as stated.
  - The PRD's numbers agree with its formulas.
- **New engine tests:** `TestQA_AC8_21_WaterfallShortfall` and `TestQA_AC8_9_17_TimingNote` (freed debt = car, D = $150; none at `lvw` = 52; `Covered` with `bfs` = 12,000). Both pass.
- **Reference model:** extended with the P-2 timing rule (debts with baseline payoff p ∈ [A₁₂, A₃₆) and D ≥ $1), P-3 headline/notice and P-4 labels. 900 random HTTP scenarios gave **0 mismatches**: 309 one-debt sentences, 49 multi-debt and 247 "covered" insights.
- The 43-row `qaBabyOracle` is unchanged and passes.
- **Engine defects: still none.**
