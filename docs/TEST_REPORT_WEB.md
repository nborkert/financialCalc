# Web QA report: First Paycheck Planner (end to end)

**Date:** 2026-12-19 | **Scope:** the rendered web product: functionality, PRD acceptance criteria as the user sees them, usability, accessibility (WCAG 2.1 AA), responsive layout, chart visual quality, progressive enhancement, HTTP robustness. Finance math correctness is covered separately in `TEST_REPORT_MATH.md`; security in the security report.

**Build under test:** working tree as of 18:16 local time. Note: the code changed while testing was under way (a server started at 18:04 was running an older build). Every finding below was re-checked on a fresh build. All screenshots were retaken on that build.

## 1. Summary

The product is in good shape. Every PRD acceptance criterion with a visible number renders correctly. The JS-free form round-trips the scenario on every module. Every internal link keeps the scenario. Hostile query strings never break a page or leak markup. There is no horizontal overflow at any width from 320 to 1280 px in either theme. Focus rings are visible, every input has a label, and every chart has `role="img"`, `<title>`, `<desc>` and a data table.

I found **0 Critical, 1 High, 9 Medium and 9 Low** defects. The High one: in dark mode, the "Next:" call to action at the bottom of every module is lime on near-white (1.14:1). The main themes in the rest:

- **Chart label collisions.** Category and delta labels are crossed by the dashed comparison line and the zero axis. Line-chart end labels stack off the bottom of the plot.
- **Fixed insight copy.** Some insight sentences are fixed text that contradicts the data for some inputs (M7 by default; M5 at 0% or negative return; M1 with $0 take-home).
- **Range sliders.** A value off the slider's step, from a shared link, is changed silently. Money amounts above $2,000 can't be entered from the UI.
- **JS live updates** don't refresh field-level validation in the form.
- **Light-theme chart colors.** Several fall below the PRD's 3:1 rule.

The three suspicions given to me:

| Suspicion | Verdict |
|---|---|
| (a) At 390 px the snapshot form overflows horizontally | **Refuted.** It is a tooling artifact. `chrome --headless=new --window-size=390,…` lays the page out at a **500 px** viewport (measured `innerWidth=500`) and then crops the image to 390 px, so content looks clipped. Under true device emulation (CDP `Emulation.setDeviceMetricsOverride`), `scrollWidth == innerWidth` on every page at 320, 360, 390, 768 and 1280 px in light and dark, and no element extends past the viewport. Use CDP, not `--window-size`, for mobile screenshots. |
| (b) M5 "each year of waiting" insight still says "Every year of delay costs more than the one before it" | **Refuted** on the current build. The text reads "The cost keeps growing the longer you wait, and the first year of waiting is the most expensive one: about $51,978", which matches PRD §5.5. The phrase appears nowhere in the code or templates. That sentence is still fixed text and is false at 0% or negative return (WEB-05). |
| (c) Horizontal bar labels collide with bars or the dashed comparison line | **Confirmed** (WEB-08). |

## 2. Method

- I ran the server from a fresh `go build` on port 8282 and stopped it when done.
- **Screenshots:** headless Chrome driven over the DevTools protocol (`/private/tmp/claude-501/s/057853628592/scratchpad/tools/cdp.mjs`). It uses true device-metrics emulation, `prefers-color-scheme` emulation and optional script disabling.
  - Full pages: 9 routes × {390, 768, 1280} × {light, dark}, in `/private/tmp/claude-501/s/057853628592/scratchpad/qa-web/full-<page>-<width>-<theme>.png`.
  - Close-ups of every insight and chart at 2× DPR: `/private/tmp/claude-501/s/057853628592/scratchpad/qa-web/stack-<page>-<width>-<theme>.png`, with single crops in `/private/tmp/claude-501/s/057853628592/scratchpad/qa-web/el/`.
- **Contrast:** WCAG relative-luminance ratios computed from the actual CSS hex values (`tools/contrast.py`).
- **In-page checks run in Chrome:** horizontal overflow, heading outline, labels, duplicate ids, broken aria references, target sizes, rendered chart font size, keyboard tab order and `:focus-visible` styles, the live-update path (dispatching `input` events), and the JS-disabled render.
- **New durable tests:** `internal/web/qa_web_test.go` (black-box, `package web_test`).
  - 9 passing tests cover the acceptance criteria as rendered, the ladder, scenario links, the JS-free form round trip, the fragment contract, accessibility markup, field-level adjustments, 26 hostile queries × 7 modules, the 414/405/404 paths.
  - 7 `KnownDefect` tests reproduce WEB-01 to WEB-07. They are skipped by default so `make test` stays green; run them with `QA_KNOWN_DEFECTS=1 go test ./internal/web -run KnownDefect -v`. All 7 fail today, as expected.
  - `go test ./...` passes.

## 3. PRD traceability (rendered UI)

✓ = verified in rendered HTML (and covered by `TestQAWebAcceptanceCriteriaRendered` unless noted). ◐ = partially met. ✗ = not met.

| Criterion | Result | Evidence and notes |
|---|---|---|
| AC1.1 essentials, minimums, free cash flow, rent share, emergency months | ✓ | $1,104.02, 35.9% with a 30% marker on the Rent check chart, 0.43 mo, $2,300 |
| AC1.2 match captured and missed, step 2 highlighted | ✓ | `TestQAWebLadderHighlightsFirstIncompleteStep` |
| AC1.3 negative free cash flow, warning, extra defaults to $0 | ✓ | −$295.98. Warning shown. /debts and /pay-or-invest use $0 extra. |
| AC1.4 copy the URL and get the same state | ✓ | `TestQAWebNoJSFormRoundTripPreservesScenario`, plus `Inputs.Query()` links. Exception: off-step slider values (WEB-02). |
| AC1.5 "never pays off" row error | ✓ | Row fieldset error plus results callout, $76.10 |
| AC2.1 to AC2.6 | ✓ | Oct 2031 (58 mo). "21 months sooner, $569 less interest." 75 months sooner. Sep 2030. $3,886 / $4,183 / "Avalanche saves $296". Rollover note at $0 extra. |
| AC3.1 to AC3.5 | ✓ | AC3.5 warning cites the 2026 IRS limit. It appears three times (WEB-17). |
| AC4.1 to AC4.6 | ✓ | Break-even 6.6%. "> 20%" for the card. "Enter an extra amount to compare." |
| AC5.1 to AC5.5 | ✓ | $741,463 / $513,424 / $228,039 / $18,000. $227,300 in today's dollars. $1,200 / $1,238. $433/mo catch-up. |
| AC6.1 to AC6.4 | ✓ | Step 5 shows done on the snapshot at $7,000 cash |
| AC7.1 to AC7.5 | ✓ | $338.97, $406.76, $250.00, $100.00, $10.00 ×2. Estimate banner with the last-verified date. |
| §5.0 insight sentence above every chart | ✓ | Every figure has a `.insight` before the chart. Some sentences are wrong for some inputs (WEB-03/04/05/06). |
| §5.0 data table per chart, collapsed | ✓ | `<details class="data">` per chart. The numbers match the chart labels I spot-checked (M5 delays, M2 strategy, M4 sensitivity). |
| §5.0 out-of-range input clamped and the user told | ✓ | "We adjusted a few inputs" summary plus a message by the field with `aria-invalid` and `aria-describedby` (`TestQAWebAdjustmentsShownNextToField`). Not refreshed by live JS updates (WEB-10). |
| §5.0 "today's dollars" toggle changes numbers | ✓ | M3 $247,154 → $75,767. M4 $33,785 → $25,139 (= 33,785/1.03^10). M5 $741,463 → $227,300. Unit mixing in M5 chart 2 (WEB-06). |
| §5.0 assumptions panel | ✓ | "How we calculate this" on every module |
| §5.0 / §6 progressive enhancement | ✓ | JS disabled: the full page renders, the form GETs, and Copy link stays hidden. Without JS, slider `<output>` values don't update while dragging (WEB-13). |
| M1 viz 1 "100% stacked bar" | ◐ | Built as a waterfall. It is clear, but it isn't the specified form (product decision). |
| M1 viz 2 ≥8% APR "emphasized with a pattern" | ◐ | Shown by color plus the text "high interest". No pattern. |
| M4 viz 2 sensitivity strip "with the break-even return marked" | ✗ | No break-even marker in the SVG. It appears only in the insight text (WEB-14). |
| M6 viz 1 dotted guide lines at 1, 3 and 6 months | ◐ | Only the 1-month line and the target are drawn (WEB-19) |
| M3 viz 2 "end value labeled" | ◐ | The end labels are $199k (growth band) and $48k. The $247k total isn't labeled (WEB-16). |
| §6.2 labels for every input, errors via aria-describedby | ✓ | No unlabeled controls. No dangling aria references. No duplicate ids (all routes). |
| §6.2 SVG role, title, desc; "desc summarizes the insight" | ◐ | role, title and desc are present. The desc is an automatic data dump, not the insight (WEB-15). |
| §6.2 contrast 4.5:1 text, 3:1 chart fills | ◐ | UI text passes in both themes except WEB-01. Light chart slots 2–5 are below 3:1 (WEB-09). Input borders are below 3:1 (WEB-12). |
| §6.2 keyboard and visible focus | ✓ | Tab order: skip link → brand → nav → jump link → form. A 3px focus ring on links, sliders, the segmented radio (on its span) and summaries. |
| §6.2 reduced motion, color scheme, reflow at 320 px | ✓ | Transitions only under `no-preference`. No overflow at 320 px. |
| §6.2 glossary popovers | ◐ | APR, match, APY and AGI are wired. `g-vesting` and `g-rap` are defined but never used. |
| §6.3 44 px touch targets, `inputmode="decimal"` | ✓ | Glossary "?" buttons are 24 px with a `::after` that extends the hit area to 44 px. Every numeric field has `inputmode`. |
| §6.3 charts simplify on narrow screens | ✗ | Charts only scale down. Chart text renders at **9.6 px at 390** and **7.5 px at 320** (WEB-11). |
| §6.4 share warning | ✓ | "Your numbers are in this link. Anyone with the link can see them." |
| §6.5 persistent disclaimer; return note near investment charts | ✓ | Every page |
| §6.1 page weight < 150 KB, JS < 15 KB | ✓ | The largest page is 50.9 KB raw (11 KB gzipped), plus 21.8 KB of CSS. app.js is 2.9 KB. The server doesn't gzip; see recommendations. |

## 4. Defects

Severity reflects user impact. File:line references are where the fix most likely belongs.

### WEB-01 (High): dark-mode "Next:" call to action is unreadable (1.14:1)
- **Repro:** any module, for example `http://localhost:8282/`, with `prefers-color-scheme: dark`. Scroll to "Next: Debt payoff →".
- **Expected:** text at least 4.5:1.
- **Actual:** `.next-card` uses `background: var(--ink)`, which is `#f2f0fa` in dark mode. `.next-label` uses `var(--lime)` `#c6f432`, so contrast is **1.14:1** and the main forward link on every module is close to invisible. `.next-sub` (`--bg` on `--ink`) is fine.
- **Screenshot:** `/private/tmp/claude-501/s/057853628592/scratchpad/qa-web/el/next-dark-1.png`
- **Where:** `internal/web/static/style.css:339-344`. In dark mode, use a dark label color (for example `--accent-ink` `#14112b`, about 16:1) or keep the card dark.
- **Test:** `TestQAWebKnownDefectDarkNextCardContrast`

### WEB-02 (Medium): shared values off the slider step are silently changed
- **Repro:** `http://localhost:8282/debts?x=130` (or `/?k=2.25`, `/emergency-fund?sv=110`).
- **Expected:** the scenario is preserved (AC1.4).
- **Actual:** the server renders `<input type="range" step="25" value="130">`. The browser sanitizes this to **125**: measured `input.value == "125"`, while the `<output>` still says "$130". The next live update or submit sends 125, and the results quietly change. The same happens for any percent off a 0.5 step.
- **Where:** `internal/web/form.go:193-199`. Render a text input when the value isn't on the step, or use `step="any"` with keyboard steps handled differently.
- **Test:** `TestQAWebKnownDefectSliderStepSnapsSharedValues`

### WEB-03 (Medium): M7 balance insight contradicts the chart in the default scenario
- **Repro:** `http://localhost:8282/student-loans` (defaults).
- **Expected:** text that matches the data. In this scenario RAP pays more ($250 vs. $225.98) and finishes 3 yrs 7 mos sooner.
- **Actual:** "Lower payments can mean **a slower payoff**." It sits directly above a chart where RAP pays off first, and the next insight says RAP "clear[s] the loan sooner".
- **Screenshot:** `/private/tmp/claude-501/s/057853628592/scratchpad/qa-web/stack-loans-390-light.png`
- **Where:** `internal/web/build_loans.go:81-86`. There is no branch for `rap.PayoffMonth < std.PayoffMonth`.
- **Test:** `TestQAWebKnownDefectLoanInsightContradictsData`

### WEB-04 (Medium): $0 take-home renders a rent share of "0.0%" and "above the 30% line"
- **Repro:** `http://localhost:8282/?th=0`
- **Actual:** the stat reads "Rent share 0.0%", and the insight reads "Rent takes 0.0% of your take-home, $1,400 a month above the 30% line."
- **Expected:** "—" or "n/a, enter your take-home pay".
- **Where:** `internal/web/build_snapshot.go:50-51` and `:206-219`, or the `RentShare` guard in finance.
- **Test:** `TestQAWebKnownDefectRentShareZeroTakeHome`

### WEB-05 (Medium): M5 insights are fixed claims that are false at 0% or negative return
- **Repro:** `http://localhost:8282/cost-of-waiting?ret=0`. Also `?ret=-5` and `?mi=0`.
- **Actual at 0%:**
  - The headline says "Waiting 5 years costs you $18,000 …, even though you'd put in only $18,000 less."
  - "The gap keeps widening because the early years compound the longest."
  - "The first year of waiting is the most expensive one." At 0% every year costs the same $3,600.
  - At −5%, waiting costs less each year. With `mi=0` the headline says "waiting doesn't cost anything" while the insights still claim a widening gap.
- **Where:** `internal/web/build_waiting.go:36`, `:60`, `:103`. Make these conditional on return > 0 and cost > contribution gap.
- **Test:** `TestQAWebKnownDefectWaitInsightsAtZeroReturn`

### WEB-06 (Medium): "today's dollars" mixes real balances with nominal deposits (M5)
- **Repro:** `http://localhost:8282/cost-of-waiting?real=1`
- **Actual:** "If you start now, **36.6%** of the final balance is growth". Chart 2 stacks nominal "You put in" ($144,000) under a real total ($227,300). The headline's "$18,000 less" is also nominal next to a real $69,907.
- **Expected:** deflate the deposits too, or label them as nominal.
- **Where:** `internal/web/build_waiting.go:70-86`
- **Test:** `TestQAWebKnownDefectRealDollarsMixesUnits`

### WEB-07 (Medium): M5 "Contributions vs. growth" total is wrong at negative returns
- **Repro:** `http://localhost:8282/cost-of-waiting?ret=-5`
- **Actual:** the chart and its table show Start now = $144,000 (deposits, growth clamped to $0), while the stat tile says Start now = **$61,296**. The bar is 2.3× the real balance.
- **Where:** `internal/web/build_waiting.go:75-79`. Clamping negative growth to 0 inflates the total. Show a loss segment, or cap deposits at the final value with a note.
- **Test:** `TestQAWebKnownDefectSplitChartNegativeReturn`

### WEB-08 (Medium): horizontal-bar labels collide with the comparison line and zero axis; line end labels overflow
- **Repro and screenshot:** `/private/tmp/claude-501/s/057853628592/scratchpad/qa-web/collisions-390-light.png` (390 px, light, current build):
  1. **M5 delays** (`/cost-of-waiting`): the dashed "Start now" line runs through "−$146k" and "−$228k". In "$689k−$52k" the value and delta touch with no gap.
  2. **M2 strategy** (`/debts`): the dashed line crosses "Snowball (smallest balance first)" and sits on the "$3,886" bar end. The same happens in the months-to-first-win panel at "15".
  3. **M4 sensitivity** (`/pay-or-invest`): the zero axis and the −$4,000 gridline cross every category label ("3% return (prepay ahead)").
  4. **Line charts:** stacked end labels are only pushed downward, so equal end values ("$0" ×3–4 on M2 balance, M4 debt overlay and M7 balance) run off the bottom of the plot and over the x-axis. One is clipped, and a leader line sticks out below the chart.
- **Also:** the M4 "+$426 B − A" and M5 "+$228k cost of waiting" annotations sit on top of the curves.
- **Where:**
  - `internal/chart/bar.go:281-293`: the comparison line and zero axis are drawn after or over the category text, and the category text has no halo.
  - `bar.go:314-319`: delta x uses `textW` of bold text, which is underestimated.
  - `internal/chart/line.go:607-617`: the label de-overlap only pushes down, with no bound and no merging of equal values.
- **Suggested fix:** draw reference lines before the labels and give category and delta labels `attrHalo`. Put category labels in a left gutter, or above the bars clear of the zero line, for diverging bars. Merge equal end labels ("$0 · all") and clamp the label column to the plot height.

### WEB-09 (Medium): light-theme chart fills below the PRD's 3:1 against the card
- Measured against `#ffffff`:
  - slot 2 orange `#f47230`: **2.88**
  - slot 3 teal `#00b894`: **2.54**
  - slot 4 amber `#f2a600`: **2.05**
  - slot 5 pink `#ee7fac`: **2.54**
- Slots 1, 6, 7 and 8 pass. In dark mode all 8 pass (4.6–6.2).
- **Where these colors show up:** amber is both Rent check bars and M5 "You put in". Teal is the employer match, RAP, the emergency-fund line and "Investing ahead by". Orange is the card and interest bars.
- Direct labels and tables mitigate this, but PRD §6.2 requires 3:1.
- **Where:** `internal/chart/chart.go:100,108`. Darken those slots for light mode, or add a 1 px darker stroke to fills.

### WEB-10 (Medium): JS live updates leave form validation stale
- **Repro (JS on):** on `/`, type `abc` into take-home, or set debt 2's minimum to `50`.
- **Expected:** the field message, `aria-invalid` and the debt-row "never pays off" error appear by the field, as on a full submit.
- **Actual:** only the results area is replaced. Measured: `in-th` has no `aria-invalid` and no `in-th-msg`, and `d2-err` is absent. Earlier messages also persist after the user fixes the value. Other parts of the form that depend on the data don't refresh either:
  - the M4 "Which debt?" options
  - the blank "Add a debt" row (no new blank row appears after you fill it in)
  - the auto-opening of the collapsed snapshot section
- Screen-reader users get no error association during live editing.
- **Where:** `internal/web/static/app.js:43-52`. Return the form in the fragment too, or a small JSON of field messages, and patch it in.

### WEB-11 (Medium): chart text is too small on phones
- **Measured:** the viewBox is 400 wide, rendered at 320 px (390 viewport) or 250 px (320 viewport). The 12 px chart text renders at **9.6 px** and **7.5 px**, and timeline text at 6.9 px.
- The PRD (§6.3) asks for fewer ticks and simplified charts on narrow screens. Today the charts only scale down.
- **Where:**
  - `internal/chart/chart.go` font constants
  - `internal/web/static/style.css`: `.card` and `.wrap` padding leave only 320 px at 390
- **Suggested fix:** use a narrower viewBox (for example 320) for a mobile variant, or render text at a larger base size and reduce card padding below 480 px.

### WEB-12 (Low): input boundaries below 3:1 (WCAG 1.4.11)
- `--line-strong` borders measure **1.76:1** on the card in light mode and 1.84:1 in dark. The input fill (`--bg`) on the card is close to 1:1.
- **Where:** `internal/web/static/style.css:12,39,171-174`

### WEB-13 (Low): slider values aren't readable without JS or by a screen reader
- Without JS, the `<output>` beside a slider doesn't change while dragging, so the user can't see the value they're choosing.
- With a screen reader, the slider has no `aria-valuetext`. It announces "200" rather than "$200 a month", and "2" rather than "2%".
- **Where:** `internal/web/templates/partials.html:31`. Add `aria-valuetext` (server-rendered and updated in `syncOutput`).

### WEB-14 (Low): M4 sensitivity strip lacks the break-even marker; labels read as double negatives
- The PRD asks for the break-even return to be marked on the strip. It isn't: there's no marker element in the SVG.
- The legend says "Prepaying ahead by" while the bar labels say "−$3,082", and the desc says "Investing ahead by $0, Prepaying ahead by −$3,082".
- **Where:** `internal/web/build_invest.go:152-170`

### WEB-15 (Low): SVG `<desc>` is a data dump, not the insight (PRD §6.2)
- Example (M2 balance): "Student loan ends at $0 (2029); Credit card ends at $0 (2029); … total $0". Example (M3 curve): "ends at $2,400 (10)".
- `aria-labelledby` reads title plus desc, so screen-reader users hear the dump instead of the sentence.
- **Where:** `internal/chart/*` `desc()` builders. Let callers pass the insight text as the desc, and keep the data in the table.

### WEB-16 (Low): M3 growth chart labels the band, not the total
- The top end label reads "$199k" at the point that represents $247,154.
- **Where:** `internal/web/build_match.go`, the stacked line end labels

### WEB-17 (Low): M3 401(k) limit warning appears three times and sits under "We adjusted a few inputs"
- **Repro:** `/match?k=50`
- The warning appears in the adjustment summary, in a separate callout and by the field. Nothing was actually adjusted.
- **Where:** `internal/web/params.go`, the `in.adjust("k", …)` near the end of `ParseInputs`. Use a field note, not an adjustment.

### WEB-18 (Low): M4 with $0 extra reads awkwardly
- **Repro:** `/pay-or-invest?px=0`
- "Break-even: about **—**." and "Prepaying is debt-free **0 months sooner**; investing trades that for a bigger portfolio along the way."
- **Where:** `internal/web/build_invest.go:171` and the debt-overlay insight

### WEB-19 (Low): minor chart and layout issues
1. **M6 guide lines:** only 1 month is drawn. PRD asks for 1, 3 and 6 (`build_emergency.go`).
2. **M7 payment chart:**
   - The final partial payment is plotted as a dot ($391), below the last step ($418).
   - The "$391" label sits at the right edge, far from its dot.
   - The x-axis has no 2026 label.
3. **Debt snapshot labels:** mixed formats ("$20k" next to "$4,000").
4. **Headline card circle:** the decorative lime circle (`.headline-card::after`) overlaps headline text at 390 px (light) and 1280 px (dark, where it renders as an olive blob behind the text).
5. **Over-long links:** a URL over 2 KB (reachable from the UI with 3 or more debts with 40-character non-ASCII nicknames: 8 such debts make 3,167 bytes) returns a plain-text 414. app.js then silently keeps stale results, because `if (!res.ok) return` shows no feedback (`app.js:47`).
6. **Unused glossary popovers:** `g-vesting` and `g-rap` are defined but never referenced (`layout.html`, `partials.html:2-7`).

## 5. JS progressive enhancement review (`static/app.js`)

| Check | Result |
|---|---|
| CSP compliance | ✓ No inline handlers, inline script, inline style or `eval`. Popovers use the HTML `popovertarget` attribute, so no JS is needed. |
| Debounce 300 ms | ✓ A single timer is reset on each `input` event (`app.js:66-68`) |
| Request racing | ✓ AbortController cancels the previous fetch. Minor: the aborted request's `finally` removes `is-loading` while the newer request is still in flight (`app.js:56-58`). |
| history.replaceState | ✓ The URL and every `data-keep-query` link (nav, brand, about) are updated from the server's canonical `data-query`. Verified in Chrome: moving the slider to 500 updated the address bar, the nav hrefs, the headline and the live region. |
| Graceful failure | ◐ Network errors and non-OK responses leave the old results in place, with no message (see WEB-19.5) |
| Fragment contract | ✓ `X-Fragment: 1` returns only `.results-inner` with `data-query` and `data-headline`, and `Vary: X-Fragment` is set (`TestQAWebFragmentContract`) |
| Copy link | ✓ Hidden without the Clipboard API. Status text is in a `role=status` region. |
| Size | ✓ 2.9 KB |
| Gaps | The form isn't refreshed (WEB-10). The live region re-announces the full headline on every debounced keystroke, which is acceptable but chatty. The results `role="status"` callout is re-inserted on each update and may be announced again. |

## 6. Robustness through HTTP (all passing; `TestQAWebHostileQueries`)

These 26 hostile or edge queries were run on all 7 modules:

- `NaN`, `Infinity`, `1e308`, hex, malformed `%ZZ`, a 1,500-digit number, duplicate keys
- XSS in nicknames (`<script>`, `"><svg onload>`), RTL override and control characters
- all eight debts at the bounds, plus a ninth debt row
- empty forms, `dx=1` with no debts, zero take-home, salary and essentials
- impossible ages and delays, negative and huge rates, horizons and dependents

Results:

- Every response is 200 with a results block.
- No unescaped markup appears, and no `NaN`, `Inf`, `%!` or `<no value>` shows in visible text outside the echoed adjustment message.
- Each render takes under 5 ms.
- More than 2 KB returns 414. POST, PUT and DELETE return 405. An unknown path returns a styled 404.

Minor gaps:

- `th=%ZZ` and duplicate keys fall back to defaults without a notice.
- Debt keys `d13` and above are ignored silently (only d9–d12 trigger the "up to 8" message).

## 7. UX recommendations, ranked by impact

1. **Fix WEB-01 first.** The forward path between modules is the product's cross-module flow metric (§7.1), and in dark mode it's close to invisible.
2. **Make insight sentences data-driven everywhere** (WEB-03/04/05/06/18). The insight is the product's main promise ("chart first, number second"). A sentence that contradicts its chart damages trust more than a missing one. Add a rule in review: every `Insight{}` literal needs a condition.
3. **Let people type money amounts.** Sliders cap at $2,000 with $25 steps (`x`, `px`, `mi`, `sv`), so Jordan's (P2) "$2,500 a month" or an exact "$130" can't be entered without editing the URL. Pair each money slider with a text box, or switch to a text input above the slider max. This also fixes WEB-02.
4. **Make mobile charts legible** (WEB-11, WEB-08). Use a larger chart font at narrow widths, put labels in a gutter, merge "$0" end labels, and give reference lines a halo. The 390 px view is the primary persona's (Maya, phone) only view.
5. **Make "Start over" less destructive.** On every module it links to the bare path, which wipes the whole snapshot (salary, debts) without confirmation. Reset only the module's own fields, or label the link "Clear all my numbers".
6. **Mobile navigation takes about 190 px:** seven pills over three rows before the title. Use a horizontally scrollable single row, or a "Calculator 2 of 7 ▾" menu.
7. **Avoid the nested scroll on desktop.** The form panel is sticky with its own scrollbar (`max-height: 100vh`), so on the snapshot the 401(k) sliders and all debts sit below the fold of an inner scroller that's easy to miss. Consider a non-sticky form, or sticky only the Update bar.
8. **Refresh form validation on live updates** (WEB-10), and show a small "Couldn't update; press Update my results" message when the fetch fails.
9. **Use consistent units in stat tiles and headlines.** M2 shows "75 months sooner" in the headline and "6 yrs 3 mos" in the tile. M4 says "Month 67 (Jul 2032)". Pick one form per page.
10. **Turn on gzip/br**, either in the server or behind Cloud Run's front end. Pages are about 4.5× smaller compressed, which matters on the PRD's slow-4G target. Optional, since the budget is already met uncompressed.

## 8. Files

- **Tests:** `internal/web/qa_web_test.go`
- **Screenshots:** `/private/tmp/claude-501/s/057853628592/scratchpad/qa-web/` (54 full-page shots, per-page chart stacks, `collisions-390-light.png`, `stack-focus.png`, `stack-kb.png`)
- **Tools:**
  - `/private/tmp/claude-501/s/057853628592/scratchpad/tools/cdp.mjs`: CDP screenshot and in-page audit runner; jobs are in `j*.json`
  - `/private/tmp/claude-501/s/057853628592/scratchpad/tools/contrast.py`

---

## M8: Planning for a Baby (web QA, 2026-12-20)

**Method.** We drove the real handler (httptest) and a live server on a spare port. We rendered at 375 px and 320 px dark using Chrome CDP `Emulation.setDeviceMetricsOverride` (not `--window-size`), and at 1280 px. Expected values come from the PRD and from QA's independent reference model (see TEST_REPORT_MATH.md §M8). We also ran an HTTP differential of 900 random scenarios with 0 mismatches.

**Zero input.** The headline is exactly "Save $423.56 a month for 24 months to build a $10,165 baby-ready fund."

### Traceability (rendered)

| AC | Test (`internal/web/qa_baby_test.go`) | Result |
|---|---|---|
| AC8.1, 8.4–8.17 (rendered text, tables, insights) | `TestQAWebBabyAcceptanceCriteria` | Pass |
| AC8.5 headline at zero input | `TestQAWebBabyZeroInputHeadline` | Pass |
| AC8.6 insight, AC8.7 low-point text, AC8.8 insight, AC8.9 table and RefLine | `TestQAWebBabyAcceptanceCriteria` | Pass |
| AC8.18 RAP link (dep+1, query kept), hidden with no `sl` debt | `TestQAWebBabyRAPLink`, `…AcceptanceCriteria` | Pass |
| AC8.18 clamp messages (`bby=200` gives 120, `fs=x`) | `…AcceptanceCriteria`, `TestQAWebBabyHostileParams` | Pass |
| AC8.18 URL reproduces state (no-JS form round trip, links from all 8 modules) | `TestQAWebBabyStateRoundTrip` | Pass |
| AC8.19 disclaimer and share warning on every render, fragment included; generic `<title>` | `TestQAWebBabyDisclaimerShareWarningTitle` | Pass |
| §6.2 charts: role=img, title/desc ids, desc leads with insight, collapsed table, narrow and wide variants, hatched shortfall | `TestQAWebBabyChartAccessibility` | Pass |
| Notices: FMLA, paid leave, FSA (both phrasings), RAP, match, low income (<$35k), save > FCF₁, Trump, EF | `…AcceptanceCriteria` | Pass (see QA-M8-04) |
| Reference model through HTTP (10 random scenarios with debts) | `TestQAWebBabyReferenceModel` | Pass |
| Hostile, duplicated, NaN, exponent, `fs`/`dcf` junk, every limit ±1, all 3 render paths | `TestQAWebBabyHostileParams` | Pass |
| Other modules unaffected by M8 params; About page lists M8 constants | `TestQAWebBabyOtherModulesUnaffected` | Pass |
| §6.4 logs record path only | Manual check: the server log had 0 query strings after more than 900 requests (also `TestBabyLogsPathOnly`) | Pass |
| §6.3 375 px / 320 px | Manual: `scrollWidth` = `innerWidth` (no page overflow); wide tables scroll inside `<details>` | Pass (see QA-M8-06) |

### Defects found in the first pass (all six fixed; see "Re-verification" below)

- **QA-M8-01 (Low, pre-existing in M7):** `agi=abc` shows "We couldn't read "abc" for approximate AGI, so we used $0." The results actually use the salary ($60,000; the headline is the default). Cause: `params.go` reports `f.Def` (0) and line ~357 substitutes `Salary`.
- **QA-M8-02 (Low):** with `bby=0`, chart 4's user row "Now (you)" draws a $0 "Save per month" bar (desc: "Save per month $0"), but $10,615 is needed now. The table is correct. Source: `build_baby.go` `babyTimingFigure`.
- **QA-M8-03 (Low):** chart 1's insight says "…as debts paid off before then make room" whenever free cash rises. With `dx=1&chc=0&bco=0&bhp=0&lvw=0` there are no debts, and the rise is the $91.67 tax help. Source: `build_baby.go:218`.
- **QA-M8-04 (Low; also PRD P-3):** the "Saving vs. free cash" notice is suppressed whenever FCF₁ < 0 (`build_baby.go:123`, `!r.Overspent`). The PRD shows it whenever save > FCF₁. For example, `th=2500` gives save $814.67 against −$295.98, and the notice is hidden.
- **QA-M8-05 (Low):** at `dep=10` (the M7 max) the RAP link still says "with one more dependent", but it keeps `dep=10` (`build_baby.go:153`).
- **QA-M8-06 (Low, mobile):** on the narrow chart 1 the after-leave row label is cut to "After leave (Apr 2029): take-home + $…". The PRD's "take-home + $Z tax help" is lost on phones. The note below the chart does state it. Narrow waterfall labels are also cut ("Pay lost duri…", "Your usual fr…", "Baby-ready fu…").

### Observations (not defects)

- The `dcf` checkbox input is 22×22, but its whole label is the tap target. Glossary buttons are 24×24, which is pre-existing (WEB-12 family).
- On narrow screens the chart 2 marker labels ("Baby arrives", "Leave ends", low point) stack at the top of the plot rather than at their points. They are legible.
- The fragment (`X-Fragment: 1`) carries the disclaimer. The share warning is page chrome outside the swapped region, so it stays on screen during JS updates.

### Re-verification after the fix pass (2026-12-20)

**Result: pass.** QA-M8-01 to 06 are fixed. QA found two new Low defects (QA-M8-07, QA-M8-08), and neither blocks release.

| Item | Check | Result |
|---|---|---|
| QA-M8-01 | `agi=abc` reports "so we used your salary, $60,000." The same message appears on M7 (`/student-loans?agi=abc&sal=48000` reports $48,000). | Fixed |
| QA-M8-02 / AC8.23 | Both chart 4 variants label the user's row "Now (you): $10,615 needed now". No save bar, tooltip or desc entry is drawn for it, while the free-cash bar is. The table reads "— ($10,615 needed now)". The insight still compares 12 vs. 36 months. | Fixed |
| QA-M8-03 | With no debts, the insight reads "…thanks to $92 of tax help." | Fixed |
| QA-M8-04 / AC8.20 | PM ruling P-3 re-ruled this as a PRD fix. The save notice is hidden when FCF₁ < 0 and when N = 0. The overspent headline names the gap ($295.98) and the saving ($814.67). It drops the second sentence when N = 0. | Pass |
| QA-M8-05 | At `dep=10` the link reads "See your loan estimate with your 10 dependents" and keeps `dep=10`. At `dep=9` it goes to `dep=10` with "one more dependent". | Fixed |
| QA-M8-06 | The narrow chart 1 label wraps to "After leave (Apr 2029):" / "take-home + $135 tax help". This is checked on drawn `<text>` only, so the tooltip can't mask it. It is still cut in some scenarios: see QA-M8-07. | Fixed (defaults) |
| AC8.9, 8.17, 8.20–8.23 | `TestQAWebBabyRulings`, `TestQA_AC8_21_WaterfallShortfall`, `TestQA_AC8_9_17_TimingNote`. All values were re-derived by hand or with the reference model. Examples: AC8.21's Σ FCF = 12 × (2,500 − 2,300 − 495.98) = −3,551.76, and lost pay = 2,500 × 36/13 = 6,923.08. | Pass |
| Reference model | Rerun with the new logic added to the model: headline text, P-2 timing insight (one-debt, multi-debt and "covered" branches), P-4 waterfall label, P-3 notice, AC8.23 row. We ran 900 random scenarios through HTTP, 50% with random debts. | **0 mismatches** |
| SEC-M3 | All 8 modules show the baby note and the "Remove baby details from this link" link whenever any one of the 11 baby keys is in the link. The link drops exactly `bby chc bco bhp bot lvw lvp shr bfs dcf fs` and keeps `agi`, `dep`, the debts and every other key. Following it removes both note and link. Without baby keys, or with only `agi`/`dep`, neither appears. Test: `TestQAWebBabyShareNoteAndRemovalLink`. | Pass |
| Developer edits to QA tests | Legitimate, not weakened. The AC8.20 headline text follows the PM ruling, the leak check now enforces SEC-M3 in both directions, and the round-trip skip is limited to the exact `data-strip` link href (that link is covered by the SEC-M3 test). The oracle tables are unchanged. QA also tightened the fixed-defect tests to assert the new behavior, not only the absence of the old one. | OK |
| New chart options | `WrapLabels`, `LabelLane` and `Missing` are used only by M8. The overlay tooltip reads "… · Shortfall $468" (no duplicate). The global `tooltip()` change (XML escaping, 200-rune cap) leaves all other modules' golden SVG tests green. Hostile debt labels stay escaped. | Pass |
| app.js live update | Tested in headless Chrome over CDP. Typing in a field, moving a slider, the `dcf` checkbox and the `fs` radio each re-render after the debounce. `history.replaceState` updates the URL. Nav links and the strip link are rewritten. Focus stays in the field. A Debts edit keeps the baby keys, and the strip link then goes to the right stripped URL. No console errors. One `net::ERR_ADDRESS_INVALID` fetch occurred in the first run; it did not reproduce in 7 retries and the next update recovered. | Pass (see QA-M8-08) |
| Mobile 375 / 320 dark | `scrollWidth` equals `innerWidth`. The waterfall label lane shows full labels. Chart 4 wraps the "Now (you)" label. | Pass (see QA-M8-07) |
| Performance and logs | /baby p50 2.4 ms and p95 3.8 ms over 1,196 renders. The log holds 0 query strings. | Pass |
| Other modules | All M1–M7 AC, golden and regression tests pass. M8 params don't change their headlines or stats. | Pass |

**New defects (skipped tests; run them with `QA_DEFECTS=1 go test ./internal/web -run KnownDefect`):**

- **QA-M8-07 (Low, mobile):** the narrow chart 1 after-leave label is still cut when both rows carry a shortfall overlay.
  - Example: `/baby?th=2500&bby=0` gives "take-home + $135 tax h…".
  - Frequency: 95 of 250 sampled scenarios, all with FCF₁ < 0.
  - Cause: `wrapText` (`internal/chart/bar.go:672`) allows only 2 lines and fits the second to `avail`, which `bar.go:388-390` shrinks by the right-lane "Shortfall $X" label.
  - Expected: the full "take-home + $Z tax help". The note under the chart does carry the amount.
  - Test: `TestQAWebBabyKnownDefectNarrowRowLabelTruncatedWithShortfall`.
  - **Fixed (2026-12-20):** the right-lane label now sits beside the first label line, and `wrapText` fits the second line to the full chart width. The test runs by default. Re-check: 300 random scenarios (600 chart-1 SVGs), 0 truncated labels; 375 px screenshots with CDP emulation show the full label and no overflow.
- **QA-M8-08 (Low, JS):** `app.js:28` builds the strip link as `location.pathname + (p.size ? '?' + p : '')`.
  - Browsers without `URLSearchParams.size` (Safari < 17, Chrome < 113, Firefox < 112) always get `p.size` undefined. After any live update, "Remove baby details from this link" then points to the bare path and wipes the whole scenario.
  - Repro: in Chrome, with `size` overridden to undefined, open `/debts?bby=12&x=200&th=4000` and edit Extra. The href goes from `/debts?th=4000&x=200` to `/debts`.
  - Suggested fix: `const s = p.toString(); … (s ? '?' + s : '')`.
  - No Go test, because this is browser-only. Repro: headless Chrome over CDP, with `URLSearchParams.prototype.size` overridden to `undefined`, open `/debts?bby=12&x=200&th=4000` and edit Extra. Fixed after sign-off: `app.js` now uses `String(p)`, re-checked the same way.

**Observations:**
- On `/baby` the removal link leads to the default /baby page, which still shows the module's baby note. This is harmless.
- `/about` has no share box but its links carry the baby keys.

**Kill switch (`cmd/killswitch`, `qa_killswitch_test.go`): pass.**

These are black-box tests through `newMux` against a QA-owned fake that records every request to the metadata server and the Admin API.

- **Ignored messages make no Google call at all** (no token, no IAM read) and return 204. This covers: another budget's id, a missing `budgetId` attribute, no attributes object, an empty id, a padded id, an upper-case id and a 35-character prefix.
- **A matching budget that is under budget, or has a $0 budget amount, makes no call either.**
- **A matching budget at cost = budget acts once.** The calls are, in order: one token fetch, one `getIamPolicy?options.requestedPolicyVersion=3`, then one `setIamPolicy`. The written policy keeps the etag, drops only the public members, and keeps other members.
- **Policy v3:**
  - A conditional public binding is removed.
  - A remaining conditional binding forces `version: 3`, even when the server reported v1.
  - When no conditions remain, the version is 1 or 3, never anything else.
  - Etags round-trip.
- **`BUDGET_ID` validation:** an empty value, which means no filter, is accepted. A lowercase UUID is accepted. Upper case, 35 or 37 characters, a full resource name, or a non-hex character is rejected at startup.
- **Malformed and oversize bodies** (more than 64 KiB) return 204 with no calls. Non-POST methods are not 2xx.
- `deploy-killswitch.sh` and the Cloud Build file require and validate `BUDGET_ID` with the same pattern.
