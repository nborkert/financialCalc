# PRD: First Paycheck Planner (working name)

**Status:** Draft v1 (MVP + local prototype) | **Owner:** Product | **Date:** 2026-12-19
**Audience:** Go developers, QA, security reviewers

A web-based, server-rendered (Go + Go-generated SVG) financial calculator that helps 20–30-year-olds in their first professional job see how their choices about student loans, other debt, saving and investing play out over time. Every module answers a "what if I…?" question with a chart first and a number second.

---

## 1. PM practices applied

| Practice | How it is applied here |
|---|---|
| **Outcome over output** (Cagan, *Empowered*; Seiden) | Success is measured by user behavior, such as users comparing scenarios and acting on an insight, not by features shipped. See section 7. ([SVPG](https://svpg.com/product-vs-feature-teams), [Product Talk](https://www.producttalk.org/product-outcomes/)) |
| **Opportunity Solution Tree / continuous discovery** (Torres) | One desired outcome sits at the top: "a user leaves knowing their next best dollar." Each MVP module maps to one user opportunity (section 3.3). After launch, the team talks with users weekly and revises the tree. ([Product Talk](https://www.producttalk.org/opportunity-solution-tree-origin.md)) |
| **Jobs-to-be-Done** | Requirements are framed as the progress the user is trying to make, not as demographics (section 3.2). |
| **RICE + MoSCoW** (Intercom) | RICE scores rank the candidate modules; MoSCoW sets the MVP line (section 4). Impact scale: 3, 2, 1, 0.5, 0.25. Confidence: 100%, 80% or 50%. Effort is in person-weeks. ([Intercom](https://www.intercom.com/blog/rice-prioritization)) |
| **Testable acceptance criteria** | Every module has Given/When/Then criteria with worked numbers that can be checked by hand (section 5). |

---

## 2. Research summary

### 2.1 Target-user financial realities

| Fact | Value | Product implication | Source |
|---|---|---|---|
| Average debt for a bachelor's-degree borrower | About $36k–$40k. Figures vary by source and by whether private loans are included. | Default student-loan balance is **$30,000** (conservative). | [Education Data Initiative](https://educationdata.org/average-debt-for-a-bachelors-degree), [SoFi](https://www.sofi.com/learn/content/student-debt-by-majors/) |
| Projected average starting salary, Class of 2025 bachelor's | About $68,680 (NACE projection) | Default gross salary is **$60,000**. It is a round number below the mean because the mean is skewed by engineering and CS. | [Bankrate citing NACE](https://www.bankrate.com/loans/student-loans/college-graduation-statistics), [NACE](https://naceweb.org/job-market/compensation/class-of-2025-salary-projections-mixed) |
| Federal Direct undergraduate rate | 6.39% for 2025-26, rising to 6.52% for 2026-27. Rates are fixed for the life of the loan. | Default student-loan APR is **6.39%**. | [FSA DL-25-03](https://fsapartners.ed.gov/knowledge-center/library/electronic-announcements/2025-05-30/interest-rates-direct-loans-first-disbursed-between-july-1-2025-and-june-30-2026), [Money](https://money.com/federal-student-loan-interest-rates-increase-2026/) |
| Repayment landscape | The Repayment Assistance Plan (RAP) launched 2026-07-01. Payment is 1–10% of AGI by $10k AGI tier, divided by 12, minus $50 per dependent, with a $10/month minimum. Unpaid interest is waived on on-time payments. The term runs up to 30 years. Legacy plans are being phased out by 2028-07-01. | Repayment plans are changing, which confuses users. A RAP estimate is in scope as a "Should." | [CRS IF13075](https://www.everycrsreport.com/files/2025-07-31_IF13075_d08bd35bed70265ba5facbc55c4135b864a1f534.html), [Fidelity](https://www.fidelity.com/learning-center/personal-finance/repayment-assistance-plan), [ED fact sheet](https://www.ed.gov/about/news/press-release/fact-sheet-trump-administration-simplifying-student-loan-repayment) |
| Credit-card APR on accounts assessed interest | About 22–23% through 2025 (22.83% in Q3 2025) | Default card APR is **22.83%**. Cards are the main case where paying debt first clearly wins. | [Federal Reserve G.19](https://www.federalreserve.gov/releases/g19/20251205/default.htm), [FRED](https://fred.stlouisfed.org/series/TERMCBCCINTNS) |
| Auto loan APR | About 6.35% for new cars and 11.19% for used cars (Q2 2026) | Default car APR is **7.00%**. | [Experian](https://experian.com/blogs/ask-experian/auto-loan-rates-financing) |
| 401(k) employer match | About half of matching plans match at 100%, and about 85% match at least 50% from the first dollar. A 4% median match appears in industry tables. | Default match is **100% up to 4% of pay**, and the formula is configurable. | [Vanguard, Better match formulas](https://corporate.vanguard.com/content/dam/corp/research/pdf/better_match_formulas_401k_plans.pdf), [How America Saves 2025](https://corporate.vanguard.com/content/dam/corp/research/pdf/how_america_saves_report_2025.pdf) |
| 2026 contribution limits | 401(k) employee deferral $24,500. IRA $7,500. | Inputs are validated against these limits, which are held in a single config constant. | [IRS IR-2025-111](https://www.irs.gov/newsroom/401k-limit-increases-to-24500-for-2026-ira-limit-increases-to-7500) |
| Emergency fund | The common guidance is 3–6 months of expenses, adjusted for income stability. Only about 39% of young adults report having 3 months saved. | Default target is **3 months of essential expenses**, adjustable from 1 to 12. | [Experian](https://www.experian.com/blogs/ask-experian/do-you-really-need-to-save-three-to-six-months-worth-of-expenses), [Capital One](https://www.capitalone.com/learn-grow/money-management/how-to-build-and-use-emergency-funds/), [Remitly summary of JPMC data](https://blog.remitly.com/finance/us-emergency-savings-statistics) |
| Rent burden | Half of U.S. renter households spend 30% or more of income on housing, a record. Homeownership is falling, driven by adults under 35. | The Snapshot shows rent as a share of take-home pay, with 30% as a reference line. | [Harvard JCHS 2025](https://www.jchs.harvard.edu/press-releases/new-report-highlights-unease-housing-market-amid-worsening-affordability-crisis) |
| Attitudes | 72% of Gen Z took steps to improve their finances in the past year. A lack of savings is Gen Z's top worry, and debt is millennials' top worry. 42% of respondents say they live paycheck to paycheck (2026). | Users are motivated but stretched. Every screen must work at small dollar amounts, such as $25–$100/month. | [BofA 2025](https://newsroom.bankofamerica.com/content/newsroom/press-releases/2025/07/confronted-with-higher-living-costs--72--of-young-adults-take-ac.html), [BofA 2026](https://newsroom.bankofamerica.com/content/newsroom/press-releases/2026/05/bofa-study-finds-fewer-gen-z-rely-on-family-for-financial-assist.html) |

### 2.2 Competitive landscape

| Product | Strengths | Weaknesses (our opening) |
|---|---|---|
| **StudentAid.gov Repayment Calculator** (formerly Loan Simulator) | Authoritative. Pulls real loan data and compares federal plans. ([studentaid.gov](https://studentaid.gov/articles/repayment-calculator/)) | Covers student loans only: no cards, no investing, no match. Few visuals. Plan rules are still being updated after the 2026 changes. |
| **Unbury.me** | Free, no login. Clear avalanche/snowball toggle with a payoff chart. ([review](https://debtpayofftools.pages.dev/apps/unbury-me)) | Debt only. Does not show the opportunity cost of not investing. |
| **Undebt.it** | 7+ payoff strategies, one-off "snowflake" payments, payoff charts. ([undebt.it](https://undebt.it/how-undebt.it-works.php)) | Needs an account for its full features. Dense UI. Debt only. |
| **NerdWallet / Bankrate / Credible "pay off or invest" articles** | Good framing: compare the loan rate with the expected return. ([NerdWallet](https://www.nerdwallet.com/article/save-invest-pay-off-student-loans), [Bankrate](https://www.bankrate.com/loans/student-loans/pay-off-student-loans/)) | Mostly prose. Tools are separate and single-purpose. Affiliate incentives may bias recommendations. |
| **LPL / College Investor pay-vs-invest calculators** | Account for after-tax returns. ([LPL](https://www.lpl.com/investors/investment-essentials/planning-calculators/should-you-pay-off-debt-or-invest.html)) | Answer only. No time-series chart of how net worth diverges. |
| **Investor.gov compound interest calculator (SEC)** | Neutral and trustworthy. Can compare a range of rates. ([investor.gov](https://www.investor.gov/financial-tools-calculators/calculators/compound-interest-calculator)) | Generic. Not tied to the user's debts or match. |

**Gap:** No free, neutral, no-login tool combines a young professional's whole picture (loans, card, car, match, emergency fund, investing) and shows the trade-offs between them over time. Tools are siloed by product category, which reflects how their sponsors make money.

**Value proposition:** *"Enter your situation once. See, in pictures, what your next $100 a month does to your debt-free date and your future net worth."*

---

## 3. Personas and jobs-to-be-done

### 3.1 Personas

**P1: Maya, 24, first-year analyst (primary).** Earns $60k gross and about $3,900/month take-home. Has $30k in federal loans at 6.39%, a $4k card balance from moving costs, and rent of $1,400. Contributes 2% to her 401(k) because she "didn't know what to pick." She is anxious, uses her phone, and wants a clear answer quickly.

**P2: Jordan, 28, nurse, three years in (secondary).** Earns $78k. Has $45k in loans and a $14k used-car loan at 11%. Already gets the full match. Wondering whether to throw $500/month at the loans or start a Roth IRA. Analytical and wants to change the assumptions.

**P3: Sam, 22, new grad with an offer (tertiary).** Has not started yet. Wants to know what to set up on day one: 401(k) percentage, emergency-fund target and loan plan.

### 3.2 Jobs-to-be-done

1. *When I get my first real paycheck, I want to see where it can go, so I can stop feeling like money disappears.*
2. *When I have more than one debt, I want to know which to pay first and when I'll be debt-free, so I have a finish line.*
3. *When HR asks for my 401(k) percentage, I want to know what I'm giving up by choosing low, so I don't leave free money behind.*
4. *When I have extra cash, I want to compare paying debt with investing, so I can choose with confidence.*
5. *When I think "I'll invest later," I want to see what waiting costs, so I'm motivated to start small now.*
6. *When something unexpected happens, I want a cushion, so I don't go back onto the credit card.*

### 3.3 Opportunity tree (MVP)

Outcome: **the user leaves able to name their next best dollar.** Each opportunity is solved by one module:

- "I don't see my whole picture" → **M1 Financial Snapshot**
- "No finish line on debt" → **M2 Debt Payoff Planner**
- "Leaving free money behind" → **M3 Employer Match Check**
- "Pay debt or invest?" → **M4 Pay Extra vs. Invest**
- "I'll invest later" → **M5 Cost of Waiting**
- "One emergency away from the card" → **M6 Emergency Fund Builder**
- "Which loan plan?" → **M7 Student Loan Payment Estimate** (Should)

---

## 4. Prioritized feature list

RICE scores. Reach is the estimated share of target users who need the module, on a 0–10 scale. Effort is in person-weeks.

| # | Module | Reach | Impact | Conf. | Effort | RICE | MoSCoW |
|---|---|---|---|---|---|---|---|
| M1 | Financial Snapshot (shared input, cash-flow view, next-dollar ladder) | 10 | 2 | 100% | 2 | 10.0 | **Must** |
| M3 | Employer Match Check | 7 | 3 | 100% | 1 | 21.0 | **Must** |
| M5 | Cost of Waiting | 9 | 2 | 100% | 1 | 18.0 | **Must** |
| M2 | Debt Payoff Planner (avalanche / snowball / extra) | 8 | 2 | 100% | 2 | 8.0 | **Must** |
| M4 | Pay Extra vs. Invest | 7 | 2 | 80% | 2 | 5.6 | **Must** |
| M6 | Emergency Fund Builder | 8 | 1 | 100% | 1 | 8.0 | **Must** |
| M7 | Student Loan Payment Estimate (Standard 10-yr vs. RAP) | 6 | 2 | 50% | 2 | 3.0 | **Should** |
| L1 | Rent affordability / move calculator | 5 | 1 | 80% | 1 | 4.0 | Could |
| L2 | Roth vs. traditional comparison (tax brackets) | 5 | 1 | 50% | 3 | 0.8 | Later |
| L3 | PSLF / employer student-loan-match (SECURE 2.0) estimator | 3 | 2 | 50% | 3 | 1.0 | Later |
| L4 | Refinance federal → private comparison (with loss-of-protections warning) | 4 | 1 | 50% | 2 | 1.0 | Later |
| L5 | Car purchase / lease affordability | 4 | 1 | 80% | 2 | 1.6 | Later |
| L6 | Printable / PDF scenario summary, Spanish localization | 6 | 0.5 | 80% | 2 | 1.2 | Later |
| L7 | Monte Carlo return ranges (replacing the fixed-return band) | 6 | 1 | 50% | 3 | 1.0 | Later |
| L8 | Optional saved scenarios (requires accounts and storage: out of MVP by constraint) | — | — | — | — | — | Won't (MVP) |

**MVP build order:** M1 → M5 → M3 → M2 → M4 → M6 → M7 if time allows. M1 is built first because every other module reads its data.

---

## 5. Feature requirements

### 5.0 Global conventions (apply to all modules)

**Time step.** Simulations run month by month. Month 1 is the first month after "today." Horizons are capped at 600 months (50 years).

**Debt interest.** Monthly periodic rate = APR / 12. Each month, in this order:
1. interest = round(balance × APR/12, 2)
2. balance += interest
3. payment = min(payment, balance)
4. balance −= payment

This approximates the daily-simple-interest method that federal servicers use. That simplification must be disclosed in the assumptions panel.

**Investment growth.** The user enters an expected annual return *r*, which is nominal and defaults to **7%**. The monthly rate is rm = (1 + r)^(1/12) − 1, so 7% gives 0.565415% per month. Each month, in this order:
1. value = value × (1 + rm)
2. value += contribution

Contributions are made at the end of the month. No taxes, fees or volatility apply in the MVP; this is stated in the assumptions panel.

**Inflation.** Default **3.0%**, range 0–10%. All charts show nominal dollars by default. A global toggle switches to **"today's dollars"**, where real = nominal / (1 + i)^(m/12).

**Rounding.** Money is calculated in cents (int64 cents or a decimal type is recommended), with half-up rounding. Display is whole dollars, except for monthly payments, which show cents. Test tolerance: **±$1 per $10,000, and ±1 month for dates**.

**Dates.** The "debt-free date" is today's month plus the payoff month index, shown as "Mon YYYY."

**Shared state.** All inputs are serialized to short URL query params, for example `?sal=60000&th=3900&d1=sl,30000,6.39,338.97`. This makes scenarios shareable and keeps the app stateless. There is no cookie or server-side storage of inputs. Params are validated server-side: unknown params are ignored, and out-of-range values are clamped and the user is told.

**Charts.** Every chart is SVG generated server-side and meets these requirements:
- It has `<title>` and `<desc>` elements.
- A data table with the same numbers is provided, collapsed by default.
- Color is never the only way to tell series apart; dashes or markers and direct labels are also used.
- The key insight sentence ("You'd be debt-free **14 months sooner**") appears above the chart as text.

**Assumptions panel.** Every module has a collapsible "How we calculate this" section that lists that module's formulas and defaults.

**Progressive enhancement.** All modules work with JavaScript disabled: the form posts or GETs and the server re-renders. Optional JS may re-submit on input change with debounce (300 ms) and must not be required.

### 5.1 M1: Financial Snapshot (Must)

**Purpose.** The single input that feeds every module. It shows the whole monthly picture and an educational "next dollar" order.

**Inputs**

| Name | Unit | Default | Min | Max | Notes |
|---|---|---|---|---|---|
| Gross annual salary | $ | 60,000 | 0 | 1,000,000 | Used for match and RAP |
| Monthly take-home pay | $ | 3,900 | 0 | 100,000 | User-entered. There is no tax engine in the MVP. |
| Rent + utilities | $/mo | 1,400 | 0 | 20,000 | |
| Other essentials (food, transport, insurance, phone) | $/mo | 900 | 0 | 20,000 | |
| Cash savings | $ | 1,000 | 0 | 10,000,000 | |
| Invested balance (401(k), IRA, brokerage) | $ | 0 | 0 | 10,000,000 | |
| 401(k) contribution | % of gross | 2 | 0 | 100 | Warn if annual contribution exceeds $24,500 (2026 limit, config constant) |
| Employer match rate | % | 100 | 0 | 200 | |
| Match cap | % of gross | 4 | 0 | 25 | |
| Debts (0–8 rows) | — | 3 rows shown below | — | — | Fields: type (student / card / auto / personal / other), label, balance $ (0–1,000,000), APR % (0–40), minimum payment $/mo (0–balance) |

Default debts:
- Student loan: $20,000, 6.39%, $225.98 minimum.
- Card: $4,000, 22.83%, $120 minimum.
- Auto: $3,000, 7.00%, $150 minimum.

**Validation.** If a minimum payment is at or below that debt's first-month interest, the user sees the error "This payment never pays the debt off" and the row is flagged.

**Formulas**
- Essentials = rent + other essentials
- Debt minimums = Σ minimum payments
- 401(k) contribution is pre-tax and assumed to be already netted out of take-home pay. The UI states this.
- **Free cash flow** = take-home − essentials − debt minimums
- Rent share = rent / take-home. Reference line at 30%.
- Emergency months = cash savings / essentials
- Match captured = salary × min(contribution %, cap %) × match rate
- Match available = salary × cap % × match rate
- Match missed = available − captured

**Next-dollar ladder.** Educational, general order. It is shown as a checklist with each step's status. The steps follow common guidance and are not personalized advice.
1. Pay every minimum. Status is ✓ if free cash flow is at least 0.
2. Starter emergency fund of $1,000 or 1 month of essentials, whichever is greater.
3. Capture the full employer match. Status is ✓ if match missed = 0.
4. Pay down debt with APR ≥ 8% (threshold is configurable).
5. Grow the emergency fund to the target months (M6).
6. Invest more (IRA or 401(k)) and/or prepay remaining lower-rate debt. M4 helps with this choice.

The first incomplete step is highlighted and links to its module.

**Outputs.** Free cash flow, rent share, emergency months, match missed per year, total debt, weighted-average APR, and projected debt-free date at minimums (from M2's baseline).

**Visualizations**
1. **Where your paycheck goes.** A horizontal 100% stacked bar of take-home pay split into rent, other essentials, each debt minimum and free cash. *Insight:* how much is actually free, and whether rent is above the 30% line.
2. **Debt snapshot.** Horizontal bars, one per debt, with length equal to balance, labeled with APR and sorted by APR. Bars with APR ≥ 8% are emphasized with a pattern. *Insight:* which debt is expensive, not just which is big.
3. **Ladder progress.** A 6-step stepper. *Insight:* where you are and what to do next.

**Acceptance criteria**
- **AC1.1** Given the defaults, when the Snapshot renders, then:
  - Essentials = $2,300.
  - Debt minimums = $495.98.
  - Free cash flow = **$1,104.02**.
  - Rent share = **35.9%**, and the bar shows a 30% marker.
  - Emergency months = **0.43**.
- **AC1.2** Given the defaults (salary $60,000, contribution 2%, match 100% up to 4%), then:
  - Match captured = $1,200/yr.
  - Match missed = **$1,200/yr ($100/mo)**.
  - Ladder step 3 is incomplete. Step 2 is also incomplete, because $1,000 is less than max($1,000, $2,300) = $2,300. Step 2 is the first incomplete step, so it is the one highlighted.
- **AC1.3** Given take-home of $2,500 with the other defaults, then free cash flow = −$295.98. A non-judgmental warning appears ("Your essentials and minimums exceed take-home pay"), and modules that need extra cash default the extra amount to $0.
- **AC1.4** Given any Snapshot state, when the user copies the URL and opens it in a new browser, then every input and output is identical.
- **AC1.5** Given a card debt of $4,000 at 22.83% with a $50 minimum (first-month interest is $76.10), then the row shows the "never pays off" error.

### 5.2 M2: Debt Payoff Planner (Must)

**Purpose.** Show the debt-free date and the interest cost under the user's chosen strategy and extra payment, compared with paying only the minimums.

**Inputs**
- Debts from M1, editable here.
- Extra monthly payment: $, default 200, range 0–50,000, step 25.
- Strategy: **Avalanche** (highest APR first; this is the default) or **Snowball** (lowest balance first). Ties are broken by the other rule, then by input order.
- Optional one-time lump sum: $, default 0; month: default 1.

**Formulas**
- **Baseline.** Each debt is paid at its own minimum and amortized independently, with no rollover.
- **Plan.** Monthly budget B = Σ minimums + extra. Each month:
  1. Apply interest to every open debt.
  2. Pay each open debt min(minimum, balance).
  3. Apply the remaining budget, including the minimums freed by paid-off debts (the "rollover"), to open debts in strategy order until it is used up.

  B stays constant until every debt is paid.
- Outputs per scenario: payoff month of each debt, total-debt-free month, total interest paid, and total paid.

**Visualizations**
1. **Balance over time.** A stacked area chart with one band per debt, comparing the baseline (dashed outline) and the plan (filled), with the x-axis in months/years. A vertical marker shows each debt's payoff, and a large label shows the debt-free date. *Insight:* the finish line moves closer, and shows which debt disappears first.
2. **Debt-free date slider readout.** A horizontal timeline from today to the baseline debt-free date with a plan marker. The gap is labeled "**N months sooner**." *Insight:* what each extra dollar buys in time.
3. **Interest comparison.** Two bars, baseline vs. plan total interest, with the savings labeled. *Insight:* the cost of paying slowly.
4. **Strategy comparison.** A small multiple, avalanche vs. snowball, showing the interest difference and the first-payoff month. *Insight:* snowball gives a quicker first win, avalanche costs less.

**Acceptance criteria.** Use the default debts from M1.
- **AC2.1** Given a single debt of $10,000 at 6% with a $200 minimum and $0 extra, then payoff = **58 months** and total interest = **$1,536.16** (±$1).
- **AC2.2** Given that same debt with $100 extra (total $300), then payoff = **37 months**, interest = **$966.79**, and the UI states "21 months sooner, $569 less interest."
- **AC2.3** Given the default debts at baseline (minimums only, no rollover), then the payoffs are:
  - Card: month **54**.
  - Auto: month **22**.
  - Student loan: month **120**.
  - Total interest = **$9,719.69** (±$1; corrected 2026-12-19 by independent recomputation), and the debt-free date = today + 120 months.
- **AC2.4** Given the default debts, extra $200 and avalanche, then:
  - Card is paid in month **15**, auto in month **17** and the loan in month **45**.
  - Total interest = **$3,886.44** (±$2).
  - The UI shows "75 months sooner."
- **AC2.5** Given the same inputs with snowball, then:
  - Auto is paid in month **9**, the card in month **18** and the loan in month **45**.
  - Total interest = **$4,182.55** (±$2).
  - The strategy comparison shows avalanche saving **$296.11**.
- **AC2.6** Given extra = 0 with the avalanche plan, then the plan still beats the baseline because of rollover, and the chart shows both.

### 5.3 M3: Employer Match Check (Must)

**Purpose.** Make the "free money" left on the table concrete, now and in future value.

**Inputs.** From M1: salary, contribution %, match rate, cap %. Additional inputs:
- Years to grow: default 40, range 1–50.
- Expected return: default 7%.
- Optional salary growth: default 0% in the MVP, range 0–10%. If it is above 0, salary steps up every 12 months.
- Optional vesting note: text only.

**Formulas**
- Employee contribution per year = salary × c.
- Match per year = salary × min(c, cap) × rate.
- Missed per month = (salary × cap × rate − match) / 12.
- **Future value of missed match** = FV of monthly missed contributions over N years (section 5.0 convention).
- "To get the full match, contribute **cap %**." The UI also shows the change in take-home if the contribution is raised to the cap, estimated as (cap − c) × salary / 12 × (1 − 0.22). The 22% is an assumed marginal tax rate and is labeled as an estimate; this is a configurable constant.

**Visualizations**
1. **Contribution vs. match bars.** Grouped bars at the current percentage and at the cap percentage, showing "You put in" and "Employer adds." *Insight:* raising the contribution doubles the free money.
2. **Growth of the missed match.** A line or area chart over N years of the cumulative missed match, with contributions and growth shown as separate stacked areas. The end value is labeled. *Insight:* $100/month now becomes about a quarter-million later.
3. **Match curve.** Contribution % from 0 to 10 on the x-axis and annual match $ on the y-axis. The line rises and then goes flat at the cap, with a marker at the user's position. *Insight:* every percent up to the cap is matched, and nothing above it is.

**Acceptance criteria**
- **AC3.1** Given salary $60,000, contribution 2%, and match 100% up to 4%, then:
  - Match = $1,200/yr.
  - Missed = **$1,200/yr, $100/mo**.
  - The message reads "Contribute 4% to get the full match."
- **AC3.2** Given the inputs from AC3.1, 40 years and 7%, then the FV of the missed match = **$247,154** (±$25), and total missed contributions = $48,000.
- **AC3.3** Given a contribution of 6% with a 4% cap, then missed = $0, a ✓ "You're getting the full match" appears, and chart 3 shows the marker on the flat part.
- **AC3.4** Given salary $60,000, match 50% up to 6% and contribution 3%, then match = $900/yr and missed = $900/yr.
- **AC3.5** Given a contribution that makes the employee deferral exceed $24,500, then a warning cites the 2026 IRS limit.

### 5.4 M4: Pay Extra on Loans vs. Invest the Difference (Must)

**Purpose.** For a chosen debt and a monthly extra amount, compare two otherwise identical paths. Both have the same total monthly outflow over the same horizon.

**Inputs**
- Target debt: one of the M1 debts. Default is the student loan, but M4 uses its own default of a $30,000 balance at 6.39% with a $338.97 minimum, which is the 10-year standard payment. The defaults are independent so that a tester can verify them.
- Extra per month: default $200, range 0–10,000.
- Horizon: months, default 120, range 12–600.
- Expected return: default 7%, range −5% to 15%.
- Inflation toggle.

**Formulas.** The total outflow each month is M = minimum + extra.
- **Path A, Prepay.** Pay M toward the debt. In the payoff month, invest the leftover (M − final payment). Afterwards, invest the full M each month.
- **Path B, Invest.** Pay the minimum and invest the extra each month. After the loan is paid off, invest the full M.
- **Net worth** at each month = investment value − remaining debt balance.
- **Break-even return.** Using the bisection method, find the return *r* in [−5%, 20%] at which net worth at the horizon is equal for A and B, to 0.01% precision. Display it as "Investing wins only if returns beat about X%."
- The UI must state, without recommending either path, that:
  - The prepay return is guaranteed, while investment returns are not.
  - Federal loans carry protections (such as income-driven plans and forgiveness eligibility) that refinancing would give up. This is a static note.

**Visualizations**
1. **Net worth over time, two lines** (A solid, B dashed). The area between them is shaded and labeled with which path is ahead. The month A becomes debt-free is marked on line A. *Insight:* how small or large the difference really is, and when one path overtakes the other.
2. **Return sensitivity strip.** A horizontal bar or diverging chart of horizon net-worth difference (B − A) at returns of 3%, 5%, 7% and 9%, with the break-even return marked. *Insight:* the answer depends on an uncertain return, and this shows how much.
3. **Debt balance overlay** (small): debt balance under A vs. B. *Insight:* the trade between being debt-free sooner and holding a larger portfolio.

**Acceptance criteria**
- **AC4.1** Given the M4 defaults ($30,000 at 6.39%, minimum $338.97, extra $200, 120 months, 7%), then:
  - Path A is debt-free in month **67**, with horizon net worth **$33,785** (±$10).
  - Path B has horizon net worth **$34,211** (±$10).
  - The headline says investing is ahead by about **$426**, "a small difference."
- **AC4.2** Given the same inputs with a return of 4%, then A = **$31,655** and B = **$29,340** (±$10), and prepaying is ahead by about **$2,315**.
- **AC4.3** Given the same inputs with a return of 10%, then A = **$36,040** and B = **$39,973** (±$10).
- **AC4.4** Given the defaults, then the break-even return is between 6.39% and 7.0%. Because the return compounds effectively, break-even is slightly above the APR. It displays rounded to 0.1%.
- **AC4.5** Given a target card debt at 22.83%, then the headline shows prepaying ahead for every return in the sensitivity strip, and the break-even shown is above 20% or reads "> 20%."
- **AC4.6** Given extra = $0, then the two lines are identical and the UI shows "Enter an extra amount to compare."

### 5.5 M5: Cost of Waiting to Invest (Must)

**Purpose.** Show what delaying regular investing costs, to motivate starting small.

**Inputs**
- Monthly investment: default $300, range 0–50,000.
- Current age: default 25, range 18–70.
- Target age: default 65, range up to 80, and must be greater than the current age.
- Delay: default 5 years, range 0–30.
- Expected return: default 7%.
- Starting balance: from M1, default 0.
- Inflation toggle.

**Formulas**
- *Start now:* contribute for (target − current) × 12 months.
- *Start later:* wait for delay × 12 months (the starting balance still grows during this time), then contribute for the remaining months.
- Cost of waiting = FV(now) − FV(later).
- "To catch up, you'd need **$X/month**": solve for the monthly contribution that, started after the delay, gives FV(now). This has a closed form: annuity factor ((1+rm)^n − 1)/rm.

**Visualizations**
1. **Two growth curves** (start now vs. start in N years) by age. The gap is shaded and labeled "Cost of waiting: $X." *Insight:* the gap widens because the early years compound the longest.
2. **Contributions vs. growth stacked bars** for each scenario: the amount you put in vs. the growth. *Insight:* most of the final balance comes from growth, not deposits.
3. **Delay slider small multiple.** Final balance at delays of 0, 1, 3, 5 and 10 years. *Insight:* the cost keeps growing the longer you wait, and the first year of waiting is the most expensive one.

**Acceptance criteria**
- **AC5.1** Given $300/mo, ages 25→65, delay 5 years, 7% and starting balance $0, then:
  - FV(now) = **$741,463** (±$75).
  - FV(later) = **$513,424** (±$75).
  - Cost of waiting = **$228,039**, while total contributions differ by only **$18,000** ($144,000 vs. $126,000).
- **AC5.2** Given the inputs from AC5.1 with the "today's dollars" toggle at 3% inflation, then FV(now) displays **$227,300** (±$25).
- **AC5.3** Given $100/mo, 12 months, 0% return, then FV = **$1,200.00**. At 7%, FV = **$1,238.03**.
- **AC5.4** Given delay = 0, then the curves coincide and cost = $0.
- **AC5.5** Given the inputs from AC5.1, then the catch-up amount is greater than $300, and entering it as the monthly amount for the "later" scenario gives the same FV as "now" (±$100).

### 5.6 M6: Emergency Fund Builder (Must)

**Purpose.** Set a cushion target and show when it will be reached.

**Inputs**
- Monthly essentials: from M1, $2,300.
- Target months: default 3, range 1–12.
- Current savings: from M1, $1,000.
- Monthly saving: default $250, range 0–50,000.
- Savings APY: default 0%, range 0–10%. A note says high-yield savings accounts may pay more. Monthly rate = (1+APY)^(1/12) − 1.

**Formulas**
- Target = essentials × months.
- Simulate month by month until the balance reaches the target.
- Months covered now = savings / essentials.
- If monthly saving is 0 and the target is not met, show "not reached."

**Visualizations**
1. **Progress over time.** A line or area chart of the balance with a horizontal target line, a marker at the goal month and dotted guide lines at 1, 3 and 6 months of expenses. *Insight:* this is when you are protected.
2. **Coverage gauge.** A bar from 0 to the target months, filled to the current months (not a pie). *Insight:* the user's current cushion in months.
3. **Saving-rate comparison.** Time-to-goal at $100, $250 and $500 per month. *Insight:* a little more saving each month shortens the wait a lot.

**Acceptance criteria**
- **AC6.1** Given essentials $2,500, 3 months, savings $1,000, $250/mo and 0% APY, then target = $7,500, time to goal = **26 months**, and current coverage = **0.4 months**.
- **AC6.2** Given the M1 defaults ($2,300 essentials, 3 months, $1,000, $250, 0%), then target = $6,900 and time = **24 months** (ceil(5,900/250) = 23.6 → 24).
- **AC6.3** Given savings at or above the target, then the UI shows ✓ "Target reached," and ladder step 5 in M1 is complete.
- **AC6.4** Given monthly saving = $0 and savings below the target, then the UI shows "Not reached at $0/month" and no goal marker.

### 5.7 M7: Student Loan Payment Estimate: Standard vs. RAP (Should)

**Purpose.** Give a rough idea of how an income-based payment compares with the 10-year standard payment. This is an estimate only, and it links prominently to the [StudentAid.gov Repayment Calculator](https://studentaid.gov/articles/repayment-calculator/).

**Inputs**
- Federal loan balance: from M1.
- APR: from M1.
- AGI: default equals gross salary, which is labeled "Approximate AGI."
- Dependents: default 0, range 0–10.
- Annual income growth: default 3%.

**Formulas**
- **Standard 10-year payment:** P × r / (1 − (1+r)^−120), where r = APR/12.
- **RAP estimate.** Base % is determined by the AGI tier:
  - $0–10,000: payment is $10/mo.
  - $10,001–20,000: 1%.
  - $20,001–30,000: 2%.
  - … continuing in $10k steps …
  - $90,001–100,000: 9%.
  - Above $100,000: 10%.

  The percentage applies to the **whole AGI**. Monthly payment = max($10, AGI × % / 12 − $50 × dependents). Each year, AGI grows by the income growth rate and the payment is recalculated. If the payment is less than the month's interest, the balance grows (MVP default; see §9.1). An optional "assume unpaid interest is waived" toggle models the RAP waiver. Term: 360 months maximum.
- The principal-reduction match (a minimum of up to $50/month in principal reduction) is **an open question (Q1)**. Do not implement it until it is verified against the final ED rule.
- All bracket values live in one versioned config table, with the source URL and "last verified" date shown in the UI.

**Visualizations**
1. **Monthly payment over time.** A step line for RAP (rising with income) and a flat line for Standard. *Insight:* RAP starts lower and rises as income grows.
2. **Balance over time** for both plans. *Insight:* lower payments can mean a slower payoff.
3. **Total paid** bars. *Insight:* the trade between a lower payment now and a higher total cost.

**Acceptance criteria**
- **AC7.1** Given $30,000 at 6.39%, then the standard payment = **$338.97**. Given $36,000, it is **$406.76**.
- **AC7.2** Given AGI $60,000 and 0 dependents, then the RAP payment = **$250.00/mo** (5%).
- **AC7.3** Given AGI $45,000 and 1 dependent, then RAP = 4% × 45,000/12 − 50 = **$100.00**.
- **AC7.4** Given AGI $8,000, then RAP = **$10.00**. Given AGI $25,000 and 2 dependents, RAP = max(10, 41.67 − 100) = **$10.00**.
- **AC7.5** Every RAP view shows "Estimate, rules changed July 2026; confirm at StudentAid.gov" and the date the rules were last verified.

---

## 6. Non-functional requirements

### 6.1 Performance and cost
- Server render time p95 below **150 ms** for any module, including SVG generation, on one Cloud Run vCPU. A full 600-month, 8-debt simulation must finish in under 20 ms.
- Page weight below **150 KB** compressed, including inline SVG. No web fonts beyond the system font stack. Optional JS below 15 KB.
- Lighthouse score of 90 or higher in Performance and Accessibility on mobile (emulated Moto G-class device, slow 4G).
- The service is stateless, with a single container image on Cloud Run. Minimum instances = 0, concurrency of 80 or more, and a 256 MiB memory target. Cold start below 1 s, which the small static Go binary supports.
- Target cost under $5/month at MVP traffic.
- No database, no external API calls at request time, and no third-party CDNs.

### 6.2 Accessibility (WCAG 2.1 AA)
- All inputs have visible `<label>`s. Errors are announced with `aria-describedby` and are not shown only in color.
- Charts:
  - SVG has `role="img"` with `<title>` and `<desc>`, and the desc summarizes the insight.
  - An equivalent HTML data table is provided.
  - Contrast is at least 3:1 for chart lines and fills against their neighbors, and at least 4.5:1 for text.
  - Series are distinguished by color plus pattern, dash or direct label.
- Fully keyboard operable with a visible focus ring. No information is conveyed only on hover.
- Respects `prefers-reduced-motion` (no animated transitions) and `prefers-color-scheme`. Text reflows at 200% zoom and 320 px width without horizontal scrolling.
- Plain language at about a grade 8 reading level, with a glossary popover for APR, match, vesting, AGI and so on.

### 6.3 Mobile-first and responsive
- Design at 360 px width first. Charts scale through `viewBox` and simplify on narrow screens, with fewer ticks and direct labels instead of legends.
- Touch targets of at least 44×44 px. Numeric inputs use `inputmode="decimal"`.

### 6.4 Privacy and security
- **No accounts, no PII collection, no storage of inputs.** Inputs live only in the URL and the request.
- Request logs must **not** record query strings. Only path, status and latency are logged.
- The UI warns before sharing: "Your numbers are in this link. Anyone with the link can see them."
- No third-party analytics scripts or trackers. Metrics come from first-party, aggregated, query-string-free event counts (section 7).
- Security headers:
  - Strict CSP with no inline script unless it is hashed.
  - HSTS.
  - `X-Content-Type-Options`.
  - `Referrer-Policy: no-referrer`, so that query strings do not leak through Referer.
- Server-side input validation, clamping and length limits. Debts are limited to 8, and the URL to 2 KB.
- All user-provided labels in SVG and HTML are output-escaped.

### 6.5 Disclaimer and trust
- Every page has a persistent footer: *"Educational tool only, not financial, tax, investment or legal advice. Results are estimates based on the assumptions shown and are not guarantees of future returns. Consider talking to a qualified professional."*
- Return assumptions are always visible near investment charts, with the text "Returns are not guaranteed; markets can lose value."
- No product recommendations, affiliate links or advertising in the MVP. The tool stays neutral, which sets it apart from the competitors in section 2.2.
- Each data constant (contribution limits, RAP tiers, default rates) shows its source and "last verified" date on an "About our numbers" page.

### 6.6 Quality
- Each acceptance-criteria example in section 5 becomes an automated table-driven Go test. Golden SVG snapshot tests cover each chart.
- The local prototype runs with a single command (`go run`), with no cloud dependency.

---

## 7. Success metrics and non-goals

### 7.1 Outcome metrics
These are measured without PII, using first-party aggregate counters only.

| Metric | Definition | MVP target (first 90 days) |
|---|---|---|
| **North star: insight reached** | Sessions where the user changes at least one input in a module and views the result. This is a proxy for exploring "what if." | 50% or more of sessions that start a module |
| Scenario comparison depth | Median number of input changes per session | 3 or more |
| Cross-module flow | Sessions visiting 2 or more modules after the Snapshot | 35% or more |
| Share rate | "Copy link" clicks per 100 sessions | 5 or more |
| Action intent | Optional one-tap prompt at the end of a module: "Will you change something?" (Yes / Maybe / No) | 40% or more Yes |
| Comprehension (discovery interviews, n = 5–8/month) | Users can correctly state their next-dollar step and debt-free date after use | 80% or more |
| Quality | Acceptance-criteria tests pass; p95 latency met; zero WCAG AA violations in automated (axe) checks | 100% |

### 7.2 Non-goals (MVP)
- User accounts, saved scenarios, logins and bank or account linking (Plaid and similar).
- Personalized advice, product recommendations, robo-advice and specific fund picks.
- A tax engine (federal and state brackets). Take-home pay is user-entered, and Roth vs. traditional is deferred to L2.
- Exact servicer-grade federal loan modeling, PSLF tracking, consolidation and capitalization events. StudentAid.gov remains the authority.
- Market volatility or Monte Carlo modeling (L7).
- Budgeting or transaction tracking (YNAB-style).
- Native mobile apps.
- Non-U.S. rules.

---

## 8. Open questions

1. **RAP principal match.** We need the exact rule for the government's principal reduction (up to $50/month) and how it interacts with the interest waiver. M7 waits on verification against the final ED rule and the studentaid.gov page.
2. **Take-home estimate.** Should the MVP include a rough take-home estimator (federal and FICA only), or keep take-home as user-entered? The current choice is user-entered.
3. **Default return.** Is 7% nominal with 3% inflation the right default? An alternative is to default to "today's dollars" at 5% real, which needs a legal and UX review for conservatism.
4. **Next-dollar ladder threshold.** The high-interest cutoff is 8% (configurable). This needs validation in user interviews and wording review so it reads as educational, not advice.
5. **Metric collection.** Confirm with Security that counters with no query strings, no IPs and no cookies meet the "no PII" constraint.
6. **Debt interest convention.** Monthly APR/12 vs. daily simple interest for student loans. The current choice is monthly (simpler and testable), with the difference disclosed. Confirm that is acceptable.

## 9. Decisions on open questions (tech lead, 2026-12-19)
1. **RAP principal match**: not implemented in MVP. M7 shows the standard 10-year payment and the RAP base payment (AGI tiers, −$50/dependent, $10 floor) only, with a visible note that the principal match/interest waiver are omitted pending the final rule.
2. **Take-home pay**: user-entered; no tax engine in MVP. Show helper text ("find it on your pay stub"). Rough estimator is Phase 2.
3. **Returns**: default 7% nominal, 3% inflation, with a "Show in today's dollars" toggle (off by default).
4. **High-interest threshold**: 8% APR, with educational wording ("commonly cited threshold"), not advice.
5. **Analytics**: none in MVP — no counters, no cookies, no IP logging. Simplest privacy posture.
6. **Interest convention**: APR/12 monthly with cents rounding is accepted; disclose it in the methodology note.
