# PRD: First Paycheck Planner (working name)

**Status:** Draft v1.1 (MVP + local prototype; v1.1 adds M8 Planning for a Baby) | **Owner:** Product | **Date:** 2026-12-19, M8 added 2026-12-20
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

### 2.3 Starting a family: financial realities (for M8, researched 2026-12-20)

| Fact | Value | Product implication | Source |
|---|---|---|---|
| Who is deciding | Mean age of mothers at first birth was 27.5 in 2023 (26.6 in 2016), which is squarely inside our 20–30 audience. Among adults under 50 without children who say they are unlikely to have them, 36% cite not being able to afford it. | Affordability is a real, recurring decision for our users. M8 answers "can I, and when?" with numbers instead of a vague $300k headline. | [CDC NCHS, Jun 2025](https://www.cdc.gov/nchs/blog/posts/2025/06/the-rising-age-of-motherhood-in-the-united-states.html), [Pew, Jul 2024](https://www.pewresearch.org/social-trends/2024/07/25/the-experiences-of-u-s-adults-who-dont-have-children/), [Axios summary of Pew](https://www.axios.com/2024/07/25/adults-no-children-why-pew-data) |
| Lifetime cost headline | LendingTree estimates $303,418 to raise a child to 18 (2026 study), up from $297,674 (2025). The USDA's last estimate ($233,610, 2015 data) is no longer updated. | Big lifetime totals are not actionable for a first-job budget. M8 models the **first year** and the **monthly** cost instead. | [Fortune on LendingTree, Apr 2026](https://fortune.com/2026/04/12/cost-of-raising-child-in-us-2026/), [LendingTree 2025](https://www.lendingtree.com/debt-consolidation/raising-a-child-study/) |
| Childcare is the largest cost | National average price $13,184/yr in 2025 (all ages and settings). Full-time infant care in a center averages about $15,000–$15,700/yr, ranging by state from $6,492 (MS) to $27,067 (MA). | Default childcare is **$1,250/mo** ($15,000/yr). It is the first, most prominent input, with help text saying local prices vary several-fold. | [Child Care Aware 2025 Price & Supply, May 2026](https://info.childcareaware.org/price-and-supply-2025), [DOL National Database of Childcare Prices](https://www.dol.gov/agencies/wb/topics/childcare) |
| Birth costs with employer insurance | Pregnancy, birth and postpartum care average $20,416 total, of which $2,743 is out of pocket. Newborn care (first 3 months) adds $475 out of pocket. Claims from 2021–2023. | Default one-time medical cost is **$3,200** ($2,743 + $475, rounded). Help text says the plan's out-of-pocket maximum is the realistic ceiling. | [Peterson-KFF, Sep 2025](https://www.kff.org/health-costs/health-costs-associated-with-pregnancy-childbirth-and-postpartum-care/) |
| Adding a child to health insurance | 2024 average employee contribution: $1,789/yr for single coverage and $4,707/yr for employee-plus-one (an employee plus spouse **or** child). The difference is $2,918/yr. KFF 2025 averages are $1,440 (single) and $6,850 (family). | Default added premium is **$243/mo** (2,918 ÷ 12). | [AHRQ MEPS-IC 2024](https://meps.ahrq.gov/mepsweb/data_files/publications/rf54/rf54.shtml), [KFF EHBS 2025](https://www.kff.org/health-costs/2025-employer-health-benefits-survey/) |
| Other baby costs | BabyCenter's 2025 first-year list totals $20,384 excluding birth, of which about $10,107 is childcare and $1,352 is nursery. Reported monthly averages are diapers and wipes $86, clothing $68 and formula $222. | Default other costs are **$500/mo**. Default nursery and gear is **$1,350**, one time. (These figures come from secondary reporting of BabyCenter; see Q10.) | [ConsumerAffairs on BabyCenter, Feb 2025](https://www.consumeraffairs.com/news/a-baby-now-costs-more-than-20000-in-the-first-year-research-says-021925.html), [Fox 5 on BabyCenter](https://www.fox5dc.com/news/heres-what-moms-spending-babies-first-year), [Deseret News](https://www.deseret.com/family/2025/03/06/babies-cost-more-first-year-diapers-formula-child-care) |
| Leave is often unpaid, and new hires may lack job protection | FMLA gives 12 weeks of **unpaid**, job-protected leave, but only after 12 months and 1,250 hours with an employer of 50 or more employees nearby. About 56% of employees are eligible. In March 2023, 27% of civilian workers had access to paid family leave. (BLS changed this series and has published no comparable figure for 2024–2025.) 13 states and DC have enacted paid family and medical leave programs, and Delaware and Minnesota began paying benefits in 2026. | Default leave is **12 weeks at 0% pay** (conservative). The module shows an FMLA-eligibility notice, which matters most to someone in a first job, and a paid-leave notice. A state program picker is deferred (Q8). | [DOL FMLA fact sheet](https://www.dol.gov/agencies/whd/fact-sheets/28-FMLA), [DOL/Abt 2018 FMLA survey](https://www.abtglobal.com/files/Projects/PDFs/2020/whd_fmla2018pb1whoiseligible_studybrief_aug2020.pdf), [BLS fact sheet](https://www.bls.gov/ebs/factsheets/family-leave-benefits-fact-sheet.htm), [Thomson Reuters, 2026](https://tax.thomsonreuters.com/news/state-pfml-changes-pressure-payroll-in-2026/), [New America](https://www.newamerica.org/insights/explainer-paid-leave-benefits-and-funding-in-the-united-states/) |
| Child Tax Credit (2026) | $2,200 per child under 17, of which up to $1,700 is refundable (15% of earned income over $2,500). The credit phases out by $50 per $1,000 of AGI over $200,000 (single) or $400,000 (joint). It requires SSNs. For 2027 the amounts are $2,300 and $1,800. | Credit amounts are config constants with a verified date. The MVP assumes the full $2,200 can be used and shows a notice at low AGI. | [Kiplinger, 2026](https://www.kiplinger.com/taxes/child-tax-credit-faqs), [IRS tax credits](https://www.irs.gov/node/155566), [Credit Karma](https://www.creditkarma.com/tax/library/tax-credits/how-much-is-the-child-tax-credit/) |
| Child and Dependent Care Credit (2026, changed by the 2025 law) | The credit is nonrefundable, on up to $3,000 of expenses for one child. The rate is 50% at AGI up to $15,000, minus 1 point per $2,000 (to a 35% floor), then held at 35% until AGI reaches $75,000 (single) or $150,000 (joint). It then falls by 1 point per $2,000 (single) or $4,000 (joint) to 20%, which applies above $103,000 (single) or $206,000 (joint). | Implement this exact schedule (§5.8 F5). At the $60k default the rate is 35%, so the credit is **$1,050/yr**. | [ThinkAdvisor, Aug 2025](https://www.thinkadvisor.com/tax-facts/2025/08/07/obbb-enhances-child-and-dependent-care-tax-credit/), [IRS draft 2026 Form 2441 instructions](https://www.irs.gov/pub/irs-prior/i2441--2026.pdf), [Kiplinger via Yahoo](https://finance.yahoo.com/economy/policy/articles/kiplinger-2026-tax-letter-dependent-163414796.html) |
| Dependent Care FSA (2026) | The limit rose from $5,000 to **$7,500** per household ($3,750 if married filing separately) from 2026. Employers may keep a lower limit. The same dollars can't also count toward the credit. | The FSA is a toggle, off by default because not every employer offers it. The module always shows the FSA vs. credit comparison as a notice. | [National Law Review](https://natlawreview.com/article/dependent-care-fsa-limit-increased-7500-2026), [Lockton](https://global.lockton.com/us/en/news-insights/lockton-findings-working-families-should-evaluate-dependent-care-fsas), [SHRM](https://shrm.org/topics-tools/news/benefits-compensation/annual-dependent-care-fsa-limit-increase-2026) |
| Trump Accounts | A one-time $1,000 federal deposit for U.S.-citizen children with SSNs born 2025–2028. The parent must elect it on IRS Form 4547. | Shown as an info notice only. The money goes to the child's investment account, not the parent's cash flow, so it is not counted. | [IRS Trump Accounts FAQ](https://www.irs.gov/faqs/trump-accounts-frequently-asked-questions) |
| Interaction with existing modules | RAP lowers the payment by $50/month per dependent (§5.7). Debts paid off before the baby arrives free up cash (§5.2 baseline). | M8 links to M7 with the dependent count + 1, and it uses the M2 baseline payoff schedule, so a later arrival shows the cash freed by paid-off debts. | §5.2, §5.7 |

### 2.4 Competitive landscape: baby-cost calculators

| Product | Strengths | Weaknesses (our opening) |
|---|---|---|
| **BabyCenter First-Year Baby Costs Calculator** | Detailed item list, updated each year, well known. ([ConsumerAffairs](https://www.consumeraffairs.com/news/a-baby-now-costs-more-than-20000-in-the-first-year-research-says-021925.html)) | Produces a shopping-list total. Leaves out the birth itself, lost pay during leave and tax benefits, and is not tied to the user's income or debts. Ad- and retail-supported. |
| **NerdWallet baby budget / cost of baby calculator** | Good framing for new parents, and suggests getting local childcare quotes. ([NerdWallet](https://nerdwallet.com/finance/learn/baby-budget-new-parents)) | Separate from its debt and investing tools. No leave or cash-timeline view. Affiliate model. |
| **Mommyhood101 / Cradlewise / The Bump calculators** | State-level cost presets, with tiers for feeding, diapers and childcare. ([Mommyhood101](https://mommyhood101.com/baby-budget-calculator), [Cradlewise](https://cradlewise.com/how-much-does-a-baby-cost)) | Only list spending. They don't answer "how much must I save, and by when?" Product-sales funnels. |
| **LendingTree / USDA "cost to raise a child" estimates** | Credible lifetime headline numbers. | A $300k total is scary and not actionable for someone earning $60k. No personalization. |

**Gap:** No neutral tool connects a young professional's existing budget (debts, loans, free cash flow) to the **first year with a baby**, including unpaid leave, the first year of childcare and 2026 tax benefits, and turns that into a savings target and a timeline comparison.

---

## 3. Personas and jobs-to-be-done

### 3.1 Personas

**P1: Maya, 24, first-year analyst (primary).** Earns $60k gross and about $3,900/month take-home. Has $30k in federal loans at 6.39%, a $4k card balance from moving costs, and rent of $1,400. Contributes 2% to her 401(k) because she "didn't know what to pick." She is anxious, uses her phone, and wants a clear answer quickly.

**P2: Jordan, 28, nurse, three years in (secondary).** Earns $78k. Has $45k in loans and a $14k used-car loan at 11%. Already gets the full match. Wondering whether to throw $500/month at the loans or start a Roth IRA. Analytical and wants to change the assumptions.

**P3: Sam, 22, new grad with an offer (tertiary).** Has not started yet. Wants to know what to set up on day one: 401(k) percentage, emergency-fund target and loan plan.

**P4: Alex, 27, two years into a first professional job, considering a first baby (M8).** Has the same budget as the M1 defaults: $3,900/month take-home and student, card and car debt. Alex's partner works and would split baby costs about evenly. Alex's employer offers no paid parental leave, and Alex isn't sure whether the employer offers a dependent care FSA. Alex is asking, "Can we afford this in two years, or should we wait until the car is paid off?" Alex is privacy-sensitive about the plans and doesn't want to sign up anywhere to find out.

### 3.2 Jobs-to-be-done

1. *When I get my first real paycheck, I want to see where it can go, so I can stop feeling like money disappears.*
2. *When I have more than one debt, I want to know which to pay first and when I'll be debt-free, so I have a finish line.*
3. *When HR asks for my 401(k) percentage, I want to know what I'm giving up by choosing low, so I don't leave free money behind.*
4. *When I have extra cash, I want to compare paying debt with investing, so I can choose with confidence.*
5. *When I think "I'll invest later," I want to see what waiting costs, so I'm motivated to start small now.*
6. *When something unexpected happens, I want a cushion, so I don't go back onto the credit card.*
7. *When I'm thinking about having a child, I want to see what a baby does to my monthly budget and how much to save before the baby arrives, so I can choose a timeline with confidence instead of guessing or putting it off out of fear.*

### 3.3 Opportunity tree (MVP)

Outcome: **the user leaves able to name their next best dollar.** Each opportunity is solved by one module:

- "I don't see my whole picture" → **M1 Financial Snapshot**
- "No finish line on debt" → **M2 Debt Payoff Planner**
- "Leaving free money behind" → **M3 Employer Match Check**
- "Pay debt or invest?" → **M4 Pay Extra vs. Invest**
- "I'll invest later" → **M5 Cost of Waiting**
- "One emergency away from the card" → **M6 Emergency Fund Builder**
- "Which loan plan?" → **M7 Student Loan Payment Estimate** (Should)
- "Can I afford a baby, and when?" → **M8 Planning for a Baby** (Should). The solution sub-opportunities are: what a typical month looks like after the baby arrives, surviving unpaid leave, and how much later is enough.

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
| M8 | Planning for a Baby (budget after baby, baby-ready fund, timing comparison) | 4 | 2 | 80% | 2 | 3.2 | **Should** |
| L1 | Rent affordability / move calculator | 5 | 1 | 80% | 1 | 4.0 | Could |
| L2 | Roth vs. traditional comparison (tax brackets) | 5 | 1 | 50% | 3 | 0.8 | Later |
| L3 | PSLF / employer student-loan-match (SECURE 2.0) estimator | 3 | 2 | 50% | 3 | 1.0 | Later |
| L4 | Refinance federal → private comparison (with loss-of-protections warning) | 4 | 1 | 50% | 2 | 1.0 | Later |
| L5 | Car purchase / lease affordability | 4 | 1 | 80% | 2 | 1.6 | Later |
| L6 | Printable / PDF scenario summary, Spanish localization | 6 | 0.5 | 80% | 2 | 1.2 | Later |
| L7 | Monte Carlo return ranges (replacing the fixed-return band) | 6 | 1 | 50% | 3 | 1.0 | Later |
| L9 | College / Trump Account savings projection for a child (follows M8) | 3 | 1 | 50% | 2 | 0.75 | Later |
| L8 | Optional saved scenarios (requires accounts and storage: out of MVP by constraint) | — | — | — | — | — | Won't (MVP) |

**MVP build order:** M1 → M5 → M3 → M2 → M4 → M6 → M7 if time allows. M1 is built first because every other module reads its data. **M8** comes after M7. It reuses the M1 snapshot, the M2 baseline payoff schedule and the M7 `agi` input.

M8's reach is 4 because only part of the audience is planning a child within 0–10 years. Its impact is 2 because the decision is large and hard to reverse, and the module catches the pitfall of unpaid leave. Confidence is 80% because the tax rules are verified but cost data varies widely by location.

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

### 5.8 M8: Planning for a Baby (Should)

**Purpose.** For someone considering a first child in the next 0–10 years, M8 shows three things:
1. What a typical month looks like after the baby arrives and leave ends.
2. The cash needed to get through birth, unpaid or partly paid leave and the first year without going onto a credit card. This is the **baby-ready fund**.
3. How the arrival date changes the monthly saving needed. A later date can mean more months to save, and debts already paid off.

The page question is *"What would a baby do to my budget, and how much should I save first?"* Module registration: ID `baby`, number 8, path `/baby`, nav label "Baby budget", title "Planning for a baby".

**Scope.** One child, 2026 U.S. federal rules, the saving period before arrival plus the first 12 months after it. The wording is inclusive: "when the baby arrives" covers birth and adoption, and leave is the user's own leave, whichever parent the user is.

**Inputs.** From M1: `th`, `rent`, `ess` and the debts. From M7: `agi`, which defaults to `sal` as it does today. Primary fields go at the top of the form. The fields marked "More" go in a collapsed "More assumptions" group.

| Name | Param | Unit | Default | Min | Max | Notes and source (§2.3) |
|---|---|---|---|---|---|---|
| Baby arrives in | `bby` | months from now | 24 | 0 | 120 | Slider with step 1. 0 means arriving this month, with no saving period. |
| Childcare | `chc` | $/mo | 1,250 | 0 | 10,000 | Full-time infant center care, about $15,000/yr (Child Care Aware 2025). Help text: "Prices vary a lot by area. Use a local quote, or 0 if a parent or relative will provide care." |
| Other baby costs | `bco` | $/mo | 500 | 0 | 5,000 | Diapers, formula or food, clothing and supplies (BabyCenter 2025). |
| Added health insurance | `bhp` | $/mo | 243 | 0 | 3,000 | Moving from single to employee-plus-one coverage (MEPS-IC 2024: (4,707 − 1,789) ÷ 12). Help text: "Check your plan's premium for adding a child." |
| One-time costs | `bot` | $ | 4,550 | 0 | 100,000 | Birth out of pocket $3,200 (Peterson-KFF) plus nursery and gear $1,350 (BabyCenter). Help text: "Your plan's out-of-pocket maximum is a realistic ceiling for the birth." |
| Your weeks of leave | `lvw` | weeks | 12 | 0 | 52 | 12 is the FMLA length. |
| Pay during leave | `lvp` | % of take-home | 0 | 0 | 100 | Step 5. Help text: "From your employer, short-term disability or a state program. 0% means unpaid." |
| Your share of baby costs | `shr` | % | 50 | 0 | 100 | Step 5. Help text: "50% if you split costs evenly with a partner, 100% if you'd cover them alone." It applies to every baby cost and every tax benefit. It does not apply to your lost pay during leave. |
| Already set aside for the baby (More) | `bfs` | $ | 0 | 0 | 1,000,000 | Separate from the emergency fund (M6). |
| Employer offers a Dependent Care FSA (More) | `dcf` | toggle `1`/`0` | 0 | — | — | Parsed like `wv`. |
| Tax filing status (More) | `fs` | enum `s` (single or head of household) / `j` (married filing jointly) | `s` | — | — | Any other value falls back to `s` with an adjustment message. Only the tax-credit thresholds use it. |
| Approximate AGI (More) | `agi` | $ | = `sal` | — | — | Shared with M7. Help text adds: "Use household AGI if you file jointly." |

Parameter keys are checked against `debtKeyIndex`: none of them is `d` followed by digits. `real`, `ret` and `inf` are not shown on this page. All values are held at today's prices (see F10).

**Config constants.** Each goes in one versioned table with its source URL and "last verified 2026-12-20," and each is listed on "About our numbers."

| Constant | Value |
|---|---|
| `CTC2026` | $2,200 per child |
| `ACTCMax2026` | $1,700 (used in a notice only) |
| CTC phase-out | $50 per $1,000 (or fraction) of AGI over $200,000 (`s`) or $400,000 (`j`) |
| `CDCCExpenseLimit1` | $3,000 |
| CDCC rate schedule | F5 below |
| `DCFSALimit2026` | $7,500 |
| `FICARate` | 7.65% |
| `AssumedMarginalTaxPct` | 22%. This already exists for M3. |

**Formulas.** Money is in cents, and round() is half-up to the cent (§5.0). Notation:
- s = `shr`/100
- N = `bby`
- L = `lvw` × 12 / 52, the leave length in months (12 weeks gives 2.7692)
- Months 1…N are the saving period. The one-time costs are paid at the end of month N. Months N+1…N+12 are year one, and k = 1…12 indexes them (month m = N + k).

- **F1. Leave fraction.** f_k = clamp(L − (k − 1), 0, 1). With 12 weeks: f₁ = 1, f₂ = 1, f₃ = 10/13 ≈ 0.7692, and f₄ onward = 0.
- **F2. Lost pay.** lost_k = round(`th` × (1 − `lvp`/100) × f_k).
- **F3. Free cash flow by month.** FCF_m = `th` − `rent` − `ess` − debtPay_m.
  - debtPay_m is the total of the **M2 baseline** payments due in month m (minimums only, no rollover; in a debt's payoff month this is its final, smaller payment). Use the existing engine.
  - As a result, debts paid off before the arrival free up cash. With the defaults, the car loan is paid in month 22 and the card in month 54 (AC2.3).
  - "Free cash today" = FCF₁.
- **F4. Baby costs, your share.** baby_k = round(`chc` × (1 − f_k) × s) + round(`bco` × s) + round(`bhp` × s). No childcare is paid while you are on leave.
- **F5. Tax help, your share.** Each item is computed as an annual amount and spread evenly over every month after arrival. That includes month A when A > N + 12, because these credits recur every year (ruling P-1, 2026-12-20). The UI notes that in reality credits arrive at tax time.
  - **Child Tax Credit:** CTC = max(0, 2,200 − 50 × ceil(max(0, `agi` − T)/1,000)), where T = 200,000 (`s`) or 400,000 (`j`). Monthly: ctc_m = round(CTC × s / 12).
  - **Credit rate:** rate(`agi`, `fs`) is computed in whole percentage points.
    1. If `agi` ≤ 15,000, the rate is 50.
    2. Otherwise, the rate is max(35, 50 − ceil((`agi` − 15,000)/2,000)).
    3. Then, if `agi` > U, the rate becomes max(20, 35 − ceil((`agi` − U)/step)). U is 75,000 (`s`) or 150,000 (`j`). step is 2,000 (`s`) or 4,000 (`j`).
  - **Dependent Care FSA:** if `dcf` = 1, FSA = min(7,500, 12 × `chc`) and fsaSave = round(FSA × (22% + 7.65%)). Otherwise FSA = 0 and fsaSave = 0.
  - **Child and Dependent Care Credit:** CDCC = round(rate/100 × max(0, min(12 × `chc`, 3,000) − FSA)). FSA dollars can't also count toward the credit.
  - **Child-care tax help, monthly:** care_m = round((fsaSave + CDCC) × s / 12).
  - **Comparison notice values:** always compute both options, fsaAlt = round(min(7,500, 12×`chc`) × 29.65%) and cdccAlt = round(rate/100 × min(12×`chc`, 3,000)).
- **F6. Net cash, year-one month k.** net_k = FCF_{N+k} − lost_k − baby_k + ctc_m + care_m.
- **F7. Baby-ready fund.**
  - C₀ = −round(`bot` × s), and C_k = C_{k−1} + net_k for k = 1…12.
  - **Target** = max(0, −min over k = 0…12 of C_k). This is the cash you need on hand at arrival so that year one never dips below $0.
  - The low point is the earliest k* that reaches the minimum, shown as the date N + k*.
- **F8. Monthly saving needed.** For N ≥ 1: save = ceil(max(0, Target − `bfs`) / N) to the cent, computed as an integer ceiling division in cents. For N = 0, the page shows "needed now" = max(0, Target − `bfs`) instead.
- **F9. After-leave month.** A = N + ceil(L) + 1, the first full month back at work. "Free cash after leave" = net at month A. Simulate through month A even if A > N + 12, which happens when `lvw` = 52. If that value is below 0, the budget has an **ongoing shortfall**.
- **F10. Assumptions.** Prices, pay and taxes are held at today's levels. There are no raises or inflation, the fund earns no interest, there is one child, and federal rules only. The assumptions panel says so.
- **F11. Timing comparison.** Recompute F3–F9 for N ∈ {12, 24, 36, 60}, plus the user's N if it is not already in the set. This gives at most 5 runs, each under 75 months, which is well inside the §6.1 budget.

**Outputs (stat tiles).**
- Baby-ready fund (whole dollars).
- Save per month (with cents), with "until Mon YYYY" as the subtext.
- Free cash after leave per month, with "vs. $X today" as the subtext.
- Pay lost during leave (Σ lost_k, whole dollars).

**Headline.** Choose the first case that matches:
1. FCF₁ < 0: warn "Your essentials and minimums already exceed take-home pay by **$X** a month (X = |FCF₁|). Start with the Snapshot." Link to M1. If N ≥ 1 and save > 0, insert after the first sentence: "So there's no room yet to save the **$S a month** this plan needs." (ruling P-3)
2. Ongoing shortfall: warn "After leave, your budget would run **$X short every month**." The target is then labeled "covers year one only."
3. Target = 0: good "**Your budget covers year one** without a baby fund." (ruling P-5)
4. Target > 0 and `bfs` ≥ Target: good "**You've already set aside enough** for year one."
5. N = 0: "You'd need **$X set aside now** to get through year one."
6. Otherwise: "Save **$S a month for N months** to build a $T baby-ready fund."

**Notices** (§5.0 notice component; each is shown only when its condition holds)
- **FMLA**, always shown: "FMLA job protection usually requires 12 months and 1,250 hours with your employer, at a site with 50+ employees, and the leave is unpaid. Check with HR, especially if you're new in your job."
- **Paid leave**, when `lvp` = 0: "In 2023 only 27% of workers had paid family leave through work. 13 states and DC have state programs that replace part of your pay. Check your state and your employer's policy."
- **FSA vs. credit**, when `chc` > 0:
  - If `dcf` = 0: "If your employer offers a Dependent Care FSA (up to $7,500 in 2026), it could save about $fsaAlt a year, compared with a $cdccAlt credit. You can't use both on the same dollars."
  - If `dcf` = 1: the same sentence, phrased as the chosen option.
- **RAP link**, when any debt has type `sl`: "On the RAP plan, each dependent lowers your payment by $50/month." This links to `/student-loans` with the current query and `dep` = current value + 1. It does not change this page's numbers.
- **Match**, when the headline is an ongoing shortfall and M1's match missed = 0: "If you lower your 401(k) below the match cap to make room, you'd give up up to $Y a year in employer match." Y = the match available (§5.1). This links to M3.
- **Low income**, when `agi` < 35,000: "At lower incomes the Child Tax Credit may be limited to its refundable part (up to $1,700), and the care credit doesn't refund. These estimates may be high."
- **Saving vs. free cash** (ruling P-3), shown only when **N ≥ 1 and FCF₁ ≥ 0 and save > FCF₁**. It is never shown when N = 0, because the headline already says "needed now". It is never shown when FCF₁ < 0, because headline case 1 carries the message. Warn "That's more than your free cash today ($X). A later date, lower costs or paid leave would close the gap."
- **Trump Account**, an info notice: "Children born 2025–2028 who are U.S. citizens with an SSN may get a one-time $1,000 federal deposit in a Trump Account (elect it on IRS Form 4547). It goes to the child's account, so it isn't counted here." This links to the IRS FAQ.
- **Emergency fund**, an info notice: "This fund is on top of your emergency fund." This links to M6.

**Visualizations**
1. **Your month: today vs. after leave.** A stacked horizontal `BarChart` with 2 rows.
   - The "Today" row has segments for rent, other essentials, debt minimums (debtPay₁) and free cash (FCF₁). It sums to `th`.
   - The "After leave (Mon YYYY)" row is month A. It has segments for rent, other essentials, debt payments (debtPay_A), childcare, other baby costs + insurance, and free cash. It sums to `th` + ctc + care, and the row label says "take-home + $Z tax help."
   - If free cash is negative, draw a "Shortfall" segment with a hatched pattern beyond the take-home total.
   - *Insight:* "Free cash drops from **$1,104 to $393** a month," or "…turns into a **$468 shortfall**." The point is how much room the baby takes, using the user's own budget.
2. **Year-one cash timeline.** A `LineChart` over months 0…N+12, with two series:
   - (a) "Saving $S/month" (solid, filled): start at `bfs`, add `save` in months 1…N, subtract the one-time cost at month N, then add net_k.
   - (b) "With no baby fund" (dashed): start at `bfs`, add no saving, then apply the same one-time cost and net_k.

   Markers go at arrival (month N), at leave end (month N + ceil(L)) and at the low point of (b), labeled "−$X (Mon YYYY)". A $0 reference line is included. *Insight:* "Without a fund you'd be **$10,165 short by Mon YYYY**, most likely on a credit card," or, for (a), "the fund carries you through leave." The point is that unpaid leave, not diapers, is the cash crunch.
3. **What the baby-ready fund covers.** A `WaterfallChart` summing through the low point k*. The steps are:
   - +one-time costs (your share)
   - +pay lost during leave (Σ lost_k)
   - +baby costs during this period (Σ baby_k)
   - The free-cash step, F = Σ FCF_{N+k} (ruling P-4). If F ≥ 0, the label is "Your usual free cash" and the value is −F. If F < 0, the label is "Your budget shortfall" and the value is +|F|.
   - −tax help (Σ (ctc_m + care_m))
   - = Target, as a total bar

   Each sum runs over k = 1…k*. When k* = 0, only the one-time step and the total are drawn. If Target = 0, show the text "No fund needed: your budget covers year one" instead of the chart. *Insight:* "**Unpaid leave is the biggest piece: $10,800.**" The sentence names the largest positive step.
4. **When should the baby arrive?** A horizontal grouped `BarChart` with one row per timing from F11: "In 1 year", "In 2 years (you)" and so on. It has two series, "Save per month" and "Free cash after leave", plus a `RefLine` at FCF₁ labeled "Free cash today." The point is that time helps twice: more months to save, and fewer debts.

   - **Insight (ruling P-2).** The insight always compares the **12-month and 36-month rows**, which are always present in F11.
     - The first sentence is "Waiting from 1 to 3 years cuts the monthly saving from **$S₁₂ to $S₃₆**."
     - Let A₁₂ and A₃₆ be the after-leave months (F9) of those two runs. Let D = debtPay at A₁₂ − debtPay at A₃₆, and let P be the set of debts whose M2 baseline payoff month p satisfies A₁₂ ≤ p < A₃₆.
     - If D ≥ $1 and P is not empty, append a second sentence. With exactly one debt in P, it reads "Paying off your {lower(debt name)} first adds **$D/month** of room." With more than one, it reads "Debts paid off by then add **$D/month** of room."
     - Otherwise there is no second sentence. This is correct behavior: for example, with `lvw` = 52 the car loan is already gone at A₁₂ = 25.
     - If the 12-month row has no saving (Target − `bfs` ≤ 0 in both runs), drop the first sentence and use "Time to save matters less here: your plan is already covered."
   - **The user's row when N = 0 (QA-M8-02, confirmed).** The row is labeled "Now (you)". It draws **no** "Save per month" bar; it is omitted, not drawn as a $0 bar. The row label carries the amount: "Now (you): **$X needed now**," where X = max(0, Target − `bfs`) in whole dollars. The "Free cash after leave" bar is drawn as usual. In the data table, the save cell reads "— ($X needed now)."

Every chart follows §5.0 and §6.2: title and desc, a data table with every line item (including ctc_m, care_m and lost_k per month for chart 2), and responsive variants.

**Assumptions panel ("How we calculate this").** It covers F1–F11 in plain language. It also says:
- Leave pay is applied to take-home pay as an approximation; state programs pay a percentage of gross wages.
- Credits are spread monthly.
- The CDCC is nonrefundable, and the estimate assumes you owe enough federal tax to use it.
- Costs and pay are in today's prices.
- Every constant is shown with its source.

**Acceptance criteria.** Unless stated otherwise, these use the M1 defaults (take-home $3,900, rent $1,400, other essentials $900, the three default debts, salary and AGI $60,000) and the M8 defaults (N = 24, childcare $1,250, other $500, insurance $243, one-time $4,550, 12 weeks at 0%, share 50%, saved $0, no FSA, single). Tolerance: ±$0.01 for monthly lines, and §5.0 tolerance for totals.
- **AC8.1 Tax help.** Given the defaults, then:
  - The credit rate is 35% and the CDCC is $1,050/yr.
  - The CTC is $2,200/yr.
  - ctc_m = **$91.67**, care_m = **$43.75**, and tax help = **$135.42/mo**.
- **AC8.2 Credit rate schedule.** Given `fs`=`s`, then rate(15,000) = 50, rate(16,000) = 49, rate(43,000) = 36, rate(43,001) = 35, rate(75,000) = 35, rate(80,000) = 32, rate(103,000) = 21 and rate(103,001) = 20. Given `fs`=`j`, then rate(80,000) = 35, rate(160,000) = 32 and rate(206,001) = 20.
- **AC8.3 CTC phase-out.** Given AGI $210,000 and `s`, then CTC = $1,700. Given AGI $210,000 and `j`, then CTC = $2,200.
- **AC8.4 Year-one months.** Given the defaults, then:
  - FCF₁ = $1,104.02. FCF in months 25–36 = **$1,254.02**, because the car loan was paid off in month 22.
  - Lost pay is $3,900.00, $3,900.00 and **$3,000.00** in months 25, 26 and 27, for a total of **$10,800**.
  - Childcare in month 27 = **$144.23**.
  - net₁ = net₂ = **−$2,882.06** and net₃ = **−$2,126.29**.
  - Months 28–36 have net = **$392.94**.
- **AC8.5 Baby-ready fund.** Given the defaults, then:
  - C₀ = −$2,275.00, and the low point is month 27.
  - Target = **$10,165.41**, displayed as $10,165.
  - Save per month = **$423.56** for 24 months.
  - The headline reads "Save $423.56 a month for 24 months to build a $10,165 baby-ready fund."
- **AC8.6 Chart 1.** Given the defaults, then:
  - The Today row is $1,400 / $900 / $495.98 / $1,104.02.
  - The After-leave row (month 28) is $1,400 / $900 / $345.98 / $625.00 / $371.50 / **$392.94**, which totals $4,035.42 = $3,900 + $135.42.
  - The insight reads "Free cash drops from $1,104 to $393 a month."
- **AC8.7 Chart 2.** Given the defaults, then:
  - Series (b) reaches **−$10,165.41** at month 27.
  - Series (a) peaks at $10,165.44 in month 24, before the one-time cost, and bottoms at **$0.03** in month 27.
  - Series (a) ends at **$3,536.49** in month 36 ($0.03 + 9 × $392.94).
- **AC8.8 Chart 3.** Given the defaults, then the waterfall steps are +$2,275.00, +$10,800.00, +$1,258.73, −$3,762.06 and −$406.26, and the total bar is **$10,165.41**. The insight names unpaid leave, $10,800.
- **AC8.9 Timing (chart 4).** Given the defaults, then:

  | Arrives | Target | Save per month | Free cash after leave |
  |---|---|---|---|
  | 1 yr | $10,615.41 | **$884.62** | $242.94 |
  | 2 yrs (you) | $10,165.41 | **$423.56** | $392.94 |
  | 3 yrs | $10,165.41 | **$282.38** | $392.94 |
  | 5 yrs | $9,805.41 | **$163.43** | **$512.94** |

  The reference line is at $1,104.02. A₁₂ = 16 and A₃₆ = 40. The car loan's payoff month (22) is in [16, 40), and D = $495.98 − $345.98 = $150. The insight reads exactly: "Waiting from 1 to 3 years cuts the monthly saving from $884.62 to $282.38. Paying off your car loan first adds $150/month of room."
- **AC8.10 Solo costs.** Given `shr` = 100, then:
  - Tax help = $270.83 and free cash after leave = **−$468.15**.
  - The headline is the ongoing-shortfall warning with "$468.15 short every month."
  - Target = **$17,506.26**, labeled as covering year one only, and save = **$729.43**.
- **AC8.11 Paid leave.** Given `lvp` = 100, then lost pay = $0, every net_k > 0, Target = **$2,275.00** (one-time costs only) and save = **$94.80**. The paid-leave notice is hidden.
- **AC8.12 No leave.** Given `lvw` = 0, then childcare is $625.00 from month 25 and Target = $2,275.00.
- **AC8.13 FSA.** Given `dcf` = 1, then:
  - FSA = $7,500, fsaSave = **$2,223.75**/yr, CDCC = $0, care_m = **$92.66** and free cash after leave = **$441.85**.
  - Given `dcf` = 0, the FSA notice reads "about $2,224 a year, compared with a $1,050 credit."
- **AC8.14 Arriving now.** Given `bby` = 0, then:
  - There is no saving period.
  - Target = **$10,615.41**, because the car loan is still being paid in months 1–3.
  - The headline reads "You'd need $10,615 set aside now."
  - Chart 2 starts at month 0 at −$2,275.00 for both series.
- **AC8.15 Already saved.** Given `bfs` = 12,000, then save = $0.00, and the headline is "You've already set aside enough for year one."
- **AC8.16 No childcare.** Given `chc` = 0, then CDCC = $0, care_m = $0, the FSA notice is hidden and childcare is $0 in every month.
- **AC8.17 Year of leave.** Given `lvw` = 52, then L = 12. Every year-one month has f = 1 and childcare $0. A = N + 13, the simulation includes month 37, and free cash after leave is taken from month 37.
  - Free cash after leave = **$392.94**. It includes tax help (P-1); without it, the value would be $257.52.
  - In chart 4, A₁₂ = 25 and the car loan (paid in month 22) is not in [25, 49), so the insight has **no** debt sentence.
- **AC8.18 Links and state.**
  - With the default debts, the RAP notice links to `/student-loans?…&dep=1` and the M8 query is preserved.
  - With no `sl` debt, the RAP notice is hidden.
  - Copying the URL reproduces every input and output (as in AC1.4).
  - Out-of-range values are clamped with a message, for example `bby=200` becomes 120, and `fs=x` gives an adjustment message and uses `s`.
- **AC8.19 Disclaimer and privacy.** The M8 disclaimer below and the M8 share warning (§6.4) are present on every render, including with JS disabled.
- **AC8.20 Overspent today (P-3).** Given `th` = 2,500 with the other defaults (N = 24), then:
  - FCF₁ = −$295.98.
  - The headline reads "Your essentials and minimums already exceed take-home pay by $295.98 a month," followed by "So there's no room yet to save the $S a month this plan needs."
  - The "Saving vs. free cash" notice is **absent**.
  - Given `bby` = 0 with the default `th`, that notice is also absent.
  - Given the defaults with `chc` = 3,000, it is absent if save ≤ $1,104.02 and present otherwise.
- **AC8.21 Waterfall shortfall label (P-4).** Given `th` = 2,500 and `bby` = 0, then:
  - k* = 12 and Target = **$21,352.03**.
  - The steps are:
    - +$2,275.00 one-time costs
    - +$6,923.08 lost pay
    - +$10,227.23 baby costs
    - **+$3,551.76 "Your budget shortfall"** (12 × $295.98)
    - −$1,625.04 tax help
    - = $21,352.03
  - Given the defaults, the same step is labeled "Your usual free cash" at −$3,762.06 (AC8.8).
- **AC8.22 Covered vs. already saved (P-5).** Given `lvp` = 100 and `bot` = 0, then Target = $0.00, the headline is "Your budget covers year one without a baby fund," and chart 3 shows "No fund needed: your budget covers year one." Given `bfs` = 12,000 (Target $10,165.41 > 0), the headline is "You've already set aside enough for year one" (AC8.15).
- **AC8.23 Timing row when arriving now (QA-M8-02).** Given `bby` = 0, then:
  - Chart 4 has a row labeled "Now (you): $10,615 needed now" with no "Save per month" bar, and its "Free cash after leave" bar is drawn.
  - The table cell reads "— ($10,615 needed now)."
  - The insight still compares the 12-month and 36-month rows ($884.62 to $282.38).

**Edge cases** (covered above unless noted)
- Negative free cash today (AC1.3 inputs): the headline warns, and the target is still computed.
- No debts (`dx=1`): debtPay = 0.
- `shr` = 0: only lost pay and the user's own essentials count.
- AGI = 0: rate = 50, and the low-income notice appears.
- A debt payoff month that falls inside year one uses that month's final payment (F3).
- N + 13 > 600 cannot happen, because N ≤ 120.

**Non-goals (M8)**
- Medical, fertility, pregnancy or adoption advice. The tool gives no guidance on health choices or on feeding choices (formula vs. breastfeeding). Users enter their own costs.
- A college-savings (529) projection. It runs 18 years, it competes with the user's own retirement saving, which the ladder (§5.1) puts first, and it would make the module twice as large. It is deferred to the Later list (L9).
- Second or later children, twins, and the costs of years 2–17. The page states "for one child, first year."
- State taxes, state child tax credits, a state paid-leave benefit calculator (Q8), the employer-insurance plan choice, life-insurance needs and housing moves.
- Writing the dependent into other modules automatically. M7 is reached only through the link.
- Eligibility determinations. The page does not say "you qualify" for FMLA, state leave or any credit. It says "may" and links to the authority.

**Disclaimer (M8, shown above the results in addition to the §6.5 footer).** *"Planning estimate only. This is not medical, tax, legal or financial advice. Costs vary widely by location, insurance plan and family. Leave, FSA and tax-credit eligibility depend on your employer, your state and IRS rules (2026 figures, last verified 2026-12-20). Check with HR, your state's paid-leave program and IRS.gov before deciding."*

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
- **M8 (family planning is sensitive):** the share warning on `/baby` adds "This link shows that you're planning for a baby." The page `<title>` stays generic ("Planning for a baby"), with no amounts in it. As everywhere, query strings are never logged; only the path `/baby`, status and latency are.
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
- Each data constant (contribution limits, RAP tiers, default rates, and the M8 tax constants and cost defaults) shows its source and "last verified" date on an "About our numbers" page.
- M8 also shows its own disclaimer above its results (§5.8).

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
| M8 comprehension (interviews with users considering a child) | After using M8, the user can state (a) their baby-ready fund target, (b) that leave pay is the largest driver when leave is unpaid, and (c) one lever that changes it (arrival date, leave pay, FSA, childcare choice) | 80% or more |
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
- Medical, fertility or eligibility advice (M8). College-savings projections are deferred to **L9, a 529 / Trump Account projection (Later)**.

---

## 8. Open questions

1. **RAP principal match.** We need the exact rule for the government's principal reduction (up to $50/month) and how it interacts with the interest waiver. M7 waits on verification against the final ED rule and the studentaid.gov page.
2. **Take-home estimate.** Should the MVP include a rough take-home estimator (federal and FICA only), or keep take-home as user-entered? The current choice is user-entered.
3. **Default return.** Is 7% nominal with 3% inflation the right default? An alternative is to default to "today's dollars" at 5% real, which needs a legal and UX review for conservatism.
4. **Next-dollar ladder threshold.** The high-interest cutoff is 8% (configurable). This needs validation in user interviews and wording review so it reads as educational, not advice.
5. **Metric collection.** Confirm with Security that counters with no query strings, no IPs and no cookies meet the "no PII" constraint.
6. **Debt interest convention.** Monthly APR/12 vs. daily simple interest for student loans. The current choice is monthly (simpler and testable), with the difference disclosed. Confirm that is acceptable.

**M8 open questions (added 2026-12-20).** Each has a recommended default. Development proceeds on the default unless the tech lead or Product overrules it.

7. **Default cost share.** Should the default be 50% (a partner splits costs) or 100% (solo)? **Default: 50%.** Most first births are to partnered parents, and 100% is one tap away (AC8.10). Validate in interviews with P4-like users.
8. **Leave pay default.** Should the default be 0% (conservative; FMLA is unpaid) or a state program's replacement rate? **Default: 0%**, with the paid-leave notice. A state picker with each program's replacement formula is deferred to Later. The rules differ by state, change often and depend on gross pay, which we don't collect.
9. **Tax rate for FSA savings.** **Default: reuse `AssumedMarginalTaxPct` (22%) + 7.65% FICA**, labeled as an estimate. At $60k single, the true federal marginal rate may be 12%, which would overstate FSA savings by about $750/yr. Revisit if the take-home estimator (Q2) is built.
10. **Cost defaults from secondary reporting.** The $500/mo other costs and $1,350 gear defaults come from secondary reporting of BabyCenter's 2025 survey. **Default: ship them as labeled planning numbers.** Product will verify against the primary BabyCenter page or a government source before launch. Childcare, birth and insurance defaults are from primary sources.
11. **Inflation over the wait.** **Default: hold everything at today's prices** (F10). Pay and costs are both flat, so the comparison stays consistent. Childcare inflation has been running above CPI, so the assumptions panel says so.
12. **Dependents in M7.** Should M8 set `dep` for M7 automatically? **Default: no.** M8 links to M7 with `dep` + 1, which keeps each module's inputs independent and testable.
13. **When credits arrive.** **Default: spread the CTC and care help evenly over year one** (F5), with a note that they actually arrive at tax time unless withholding is adjusted (Form W-4). An alternative would be a lump sum in the April after arrival, which is more accurate but makes the low point depend on the calendar month. We can revisit after interviews.

## 9. Decisions on open questions (tech lead, 2026-12-19)
1. **RAP principal match**: not implemented in MVP. M7 shows the standard 10-year payment and the RAP base payment (AGI tiers, −$50/dependent, $10 floor) only, with a visible note that the principal match/interest waiver are omitted pending the final rule.
2. **Take-home pay**: user-entered; no tax engine in MVP. Show helper text ("find it on your pay stub"). Rough estimator is Phase 2.
3. **Returns**: default 7% nominal, 3% inflation, with a "Show in today's dollars" toggle (off by default).
4. **High-interest threshold**: 8% APR, with educational wording ("commonly cited threshold"), not advice.
5. **Analytics**: none in MVP — no counters, no cookies, no IP logging. Simplest privacy posture.
6. **Interest convention**: APR/12 monthly with cents rounding is accepted; disclose it in the methodology note.
