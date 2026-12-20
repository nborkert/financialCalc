# Security review: First Paycheck Planner

Date: 2026-12-19. Reviewer: security-expert agent. Code state: the working tree on that date (there are no commits yet).

## 1. Scope

- **Code:** `cmd/server`, `internal/web` (routing, middleware, params, templates, `static/app.js`), `internal/chart` (SVG renderer) and `internal/finance` (bounds and loops).
- **Deploy:** `deploy/Dockerfile`, `deploy/cloudbuild.yaml`, `deploy/deploy.sh`, `deploy/README.md`, `.dockerignore`, `.gcloudignore` and `.gitignore`.
- **Docs and agent files:** the whole working tree, including `docs/` and `.claude/`, was scanned for secrets and personal data before the public push.
- **Threat model:** an anonymous internet user against a public Cloud Run service (`--allow-unauthenticated`). There are no accounts, cookies or storage. All state is in the GET query string, and that query string is the sensitive data (salary and debt figures).

## 2. Method

1. Manual review of every place untrusted input goes in or comes out: the query parser, the `template.HTML` producers in `internal/chart`, the templates, `app.js` DOM sinks, headers and redirects.
2. Live probing of a local build on port 8383, which was stopped afterwards. The probes covered worst-case inputs, path traversal, open redirects, methods, the 414 limit, header checks and log contents.
3. A load test: 2,000 worst-case `/debts` requests at concurrency 80.
4. Tools: `go vet`, `govulncheck`, `staticcheck` and `gosec`.
5. Fuzzing. The existing fuzz test was run, and these new fuzz tests were added:
   - `internal/chart/sec_fuzz_test.go`, `FuzzSecChartLabels`. Every string field of all 6 chart types gets arbitrary bytes. The test checks that the output:
     - is strictly well-formed XML with a single `<svg>` root;
     - uses only allowlisted elements;
     - has no `on*`, `href`, `style` or `xlink` attributes;
     - has no `<script`, `<foreignObject`, `<style`, comments, CDATA or processing instructions.
   - `internal/web/sec_fuzz_test.go`:
     - `FuzzSecParseInputs` checks that `ParseInputs` never panics, keeps every numeric field finite and inside its [Min, Max] range, allows at most 8 debts, and produces labels of at most 40 runes with no control or format characters. It also checks that the canonical `Query()` parses and reaches a fixed point.
     - `FuzzSecRender` sends a fuzzed debt nickname and an unreadable `sal` value to all 8 pages, both full and `X-Fragment`. It asserts that the markers `<zq`, `"zq` and `'zq` never come back unescaped, in either element or attribute context.

## 3. Tool results

| Tool | Result |
|---|---|
| `go vet ./...` | clean |
| `go test ./...` | pass |
| `govulncheck ./...` (local Go 1.27.1) | **11 reachable standard-library vulnerabilities**, all fixed in Go 1.27.2–1.27.5 (see SEC-H1): GO-2026-7052, -7038, -6859, -6617, -6613, -6612, -6611, -6609, -6603, -6600, -6599. No third-party modules. |
| `staticcheck ./...` | No security issues. Dead code and lint only: `chart/bar.go:249` (SA4006), `web/build.go:124` (unused `last`), `web/build_emergency.go:135` (SA4010 append result unused), `finance/validate.go:89` (unused `num`), plus SA9004 const typing and test-file nits. |
| `gosec ./...` | 12 issues, all false positives or accepted. G115 at `finance/debt.go:100` and `finance/money.go:34`: inputs are clamped to `MaxCents` and the APR cap first, so neither overflows. G602 at `chart/line.go:391`: `rowsEnd` is a fixed `[3]float64` and `row` is never −1 at the index. G104 in `chart.go:427-433` and `server.go:67-69`: `hash.Write` never returns an error. |
| `FuzzSimulatePlan` (existing) | 45 s, about 700k executions, no failures |
| `FuzzSecChartLabels` (new) | 90 s, 63k executions, no failures |
| `FuzzSecParseInputs` (new) | 90 s, 836k executions, no failures. An earlier run found SEC-I1, a functional bug that is not a security issue; the test tolerates it and documents it. |
| `FuzzSecRender` (new) | 90 s, 107k executions, no failures |
| Worst-case requests | Input: 8 debts at the maximum balance and 99% APR with a $1 minimum (each runs the full 600 months), `hz=600`, `yrs=50`, ages 18 to 68 and every module flag. Every page renders in **≤ 6.2 ms**, and the largest response is 123 KB (`/debts`). |
| Load (80 concurrent × 2,000 requests) | 2,000 × 200 OK. Server RSS 26 MB, far below 256 Mi. Work per request is bounded: every loop stops at `MaxMonths`=600, debts are capped at 8 and break-even bisection runs at most 64 iterations. The 2 KB query cap bounds parsing. No quadratic behavior was found. |

## 4. Findings

| ID | Severity | Location | Scenario | Fix |
|---|---|---|---|---|
| SEC-H1 | **High** | `go.mod:3` (`go 1.27.1`), `deploy/Dockerfile:6` (`golang:1.27-bookworm`, floating tag) | Nothing in the repo guarantees a patched toolchain. Built with Go 1.27.1, an anonymous client can reach several of the vulnerabilities through code this app calls. **GO-2026-6859** crashes the HTTP/1 server through a `MaxBytesReader` header race, and `limits()` wraps every body in `MaxBytesReader` at `internal/web/middleware.go:43`. **GO-2026-6609** is unbounded Range header parsing in `http.FileServer` (`server.go:275`). **GO-2026-6613** is HTTP/1 desync. **GO-2026-6599 and -6600** are `html/template` context-tracking errors, which weaken the auto-escaping this app depends on. Cloud Run's front end speaks HTTP/1.1 to the container, so the h2 issues are only reachable with `--use-http2`. The HTTP/1, FileServer and template issues are reachable today. | 1) `go.mod`: change to `go 1.27.5` (or add `toolchain go1.27.5`), so an older toolchain refuses or auto-upgrades. 2) Dockerfile: `FROM golang:1.27.5-bookworm@sha256:<digest> AS build`. 3) Add `govulncheck ./...` to `make check` and CI, and re-run before each release. |
| SEC-M1 | **Medium** (privacy) | `deploy/README.md:121-130` (the exclusion is optional), footer promise at `internal/web/templates/layout.html:41`, PRD §6.4 | The app's own logs never include the query string; this was verified. Cloud Run's platform request log (`run.googleapis.com/requests`), however, stores the **full request URL with the query string**, plus `remoteIp` and `userAgent`, for 30 days by default. Every user's salary, debts and nicknames would therefore sit in Cloud Logging, which contradicts "we don't store them or log them" and PRD §6.4. | Make the exclusion mandatory and automatic. Add this to `deploy.sh` after the deploy: `gcloud logging sinks describe _Default --project="$PROJECT_ID" --format='value(exclusions.name)' \| grep -qw no-request-urls \|\| gcloud logging sinks update _Default --project="$PROJECT_ID" --add-exclusion=name=no-request-urls,filter='logName:"run.googleapis.com%2Frequests"'`. Move the README step into "One-time project setup" and mark it **required before going public**. App logs still give path, status and latency. |
| SEC-M2 | **Medium** (cost and availability) | `deploy/README.md:13,77,116` ("`--max-instances=3` is what caps the worst case"); no response compression in `internal/web` | `--max-instances` caps vCPU-seconds, but it does **not** cap per-request fees ($0.40 per million past 2M) or **internet egress**. Pages are up to 123 KB uncompressed. One client looping on `/debts` at about 2,000 rps (3 instances handle more than that, since renders take ≤ 6 ms) moves about 250 MB/s, roughly 20 TB/day. That is thousands of dollars per day in egress. A budget alert only sends email. | 1) Gzip HTML, CSS and JS in-app: `/debts` shrinks from 123 KB to 14 KB (8.6×). Add a small middleware that compresses when `Accept-Encoding` contains `gzip`, sets `Vary: Accept-Encoding`, and skips the 414 and `/healthz` responses. **BREACH does not apply**: the pages hold no secrets or CSRF tokens that an attacker could guess, and the only reflected data is the requester's own query. **Zip bombs do not apply**: the server never decompresses request bodies. 2) Add a programmatic budget action: Budget → Pub/Sub → a function that sets `--max-instances=0` or detaches billing. Or put the service behind an external HTTPS load balancer with a Cloud Armor rate-limit rule and `--ingress=internal-and-cloud-load-balancing`. 3) Correct the README claim. |
| SEC-L1 | Low | `deploy/cloudbuild.yaml:9` (`_RUNTIME_SA: ""`), used at `:40` | If someone runs `gcloud builds submit` without `_RUNTIME_SA`, the deploy runs with an empty `--service-account=`. The service then gets the Compute Engine default service account, which often holds `roles/editor`, or silently keeps whatever account it had before. The app makes no outbound calls and has no SSRF surface, so the token is reachable only through code execution. This is defense in depth. | Add a first step: `- id: preflight` / `name: gcr.io/cloud-builders/gcloud` / `entrypoint: bash` / `args: ['-c', 'test -n "${_RUNTIME_SA}" \|\| { echo "_RUNTIME_SA is required" >&2; exit 1; }']`. |
| SEC-L2 | Low | `deploy/Dockerfile:6,16`, `deploy/cloudbuild.yaml:17,29,33` | The base images (`golang:1.27-bookworm`, `distroless/static-debian12:nonroot`) and builder images (`cloud-builders/docker`, `cloud-sdk:slim`) are floating tags. The build cannot be reproduced, and an upstream tag change can alter the shipped image without review. | Pin each image to `@sha256:` digests and update them with Dependabot or Renovate (`docker` ecosystem). |
| SEC-L3 | Low | `internal/web/middleware.go:14-15` (CSP) | The CSP is already strict: no `unsafe-inline` and `script-src 'self'`. Two hardening steps remain. 1) `img-src 'self' data:` allows `data:` images, which no template or chart uses. 2) `app.js:49` assigns server HTML with `innerHTML`. That HTML is same-origin and auto-escaped, but Trusted Types would make any future DOM sink fail closed. | Change to `img-src 'self'`. Optionally add `require-trusted-types-for 'script'; trusted-types fpp`, and in `app.js` create `trustedTypes.createPolicy('fpp', {createHTML: s => s})` to use for the `innerHTML` assignment (feature-detect it). |
| SEC-L4 | Low | `deploy/deploy.sh:43`, `:60` | (a) `--substitutions="..._RUNTIME_SA=$RUNTIME_SA"` is split on commas, so a malformed `RUNTIME_SA` or `REGION` containing `,` injects extra substitutions. The person running it controls these values, so impact is low. (b) Cloud Run's front end reserves some URL paths that end in `z` (see the Cloud Run known-issues page), so `curl -fsS "$URL/healthz"` may get a front-end 404. With `set -e`, the script would then exit non-zero after a successful deploy. | (a) Validate the values: `[[ $RUNTIME_SA =~ ^[a-z0-9-]+@[a-z0-9-]+\.iam\.gserviceaccount\.com$ ]] \|\| exit 2`, and do the same for `REGION`, `REPO` and `SERVICE` with `^[a-z0-9-]+$`. (b) Probe `/` or add a `/health` route, and keep `/healthz` for local use. |
| SEC-I1 | Info (functional) | `internal/web/params.go:517-520` (`cleanLabel`) | Found by fuzzing. Spaces are collapsed before the label is cut to 40 runes, so a cut can leave a trailing space. The canonical `Query()` then changes on the next parse, and links differ by `+`. This is not a security issue. | Add `s = strings.TrimSpace(s)` after the truncation. |
| SEC-I2 | Info | `internal/web/middleware.go:84`, `server.go:237` | The request log records `r.URL.Path`, which the attacker controls. It is JSON-escaped, so there is no log injection, and it holds no user numbers because those are in the query. Template errors log `err.Error()`, which contains template positions, not values. | None needed. Optionally log `r.Pattern` (the matched route) instead of the raw path, so arbitrary 404 paths never reach logs. |
| SEC-I3 | Info | `middleware.go:25` | `Strict-Transport-Security ... includeSubDomains` has no effect on `*.run.app`. On a future custom apex domain it would force HTTPS on every sibling subdomain. | Review this when a custom domain is mapped. |

### Areas checked with no findings

- **Output escaping:** `template.HTML` is produced only by `internal/chart` (`svgDoc`, `chart.go:456`). Every user string there goes through `esc` or `escLong`, which truncate first and then call `xml.EscapeText`, so `< > & ' "`, tab and CR/LF are escaped and invalid XML characters become U+FFFD. The `<title>`, `<desc>`, `<text>` and tooltip contexts, `</title>` breakout, attribute breakout and `]]>` were all fuzzed: nothing breaks out. The `ID` is sanitized to `[A-Za-z0-9_-]`. `attrs` and `kind` are package constants. The templates use no `template.JS`, `URL`, `CSS` or `HTMLAttr`. Hrefs are server-built relative paths, and `data-query` and `data-headline` are attribute-escaped.
- **`X-Fragment` partial render:** both variants send `Vary: X-Fragment` and `Cache-Control: no-store`, so there is no shared-cache poisoning. The fetch is same-origin to a server-defined `action`, and `history.replaceState` takes only a path plus the query.
- **CSRF:** not applicable. The app is GET-only and stateless, with no cookies or sessions. Other methods get 405.
- **Open redirects:** none. `/favicon.ico` redirects to a fixed target. ServeMux path cleaning (`//evil.com/` → `/evil.com/`) stays on the same origin. `/static/` traversal, dotfiles and directory listings all return 404, and the embedded FS contains only `static/`.
- **Request limits:** the query is capped at 2 KB (414), `MaxHeaderBytes` at 16 KB and bodies at 1 KB. Timeouts are `ReadHeaderTimeout` 5 s (slowloris), Read 10 s, Write 15 s and Idle 60 s. Cloud Run's front end also buffers requests.
- **Panic path:** `recoverPanics` logs the path and stack only, never the panic value or query, and returns a generic 500. Renders are buffered, so a template error never produces a partial page.
- **Logging privacy:** verified on the live server. Logs contain only method, path, status, bytes and milliseconds, with no query, IP, user agent or Referer.
- **Security headers:** CSP, `nosniff`, `Referrer-Policy: no-referrer` (plus a meta tag), `X-Frame-Options: DENY` and `frame-ancestors 'none'`, HSTS, COOP and CORP, and Permissions-Policy are sent on every response, including 404, 414 and 500. Pages are `no-store`.
- **Container:** multi-stage build to `distroless/static:nonroot` (no shell or package manager), `USER nonroot`, a static `CGO_ENABLED=0` binary with `-trimpath`. The app writes nothing to disk, so it works with a read-only filesystem. The build context excludes `.git`, `.claude`, `docs` and secrets.
- **Cloud Run and IAM:** a dedicated runtime service account with no roles, `max-instances=3`, `timeout=30s`, `cpu-throttling` and the gen1 execution environment (gen2 requires at least 512Mi). `--ingress=all` is appropriate for a public site. The Cloud Build account needs `run.admin`, because `--allow-unauthenticated` requires `setIamPolicy`, plus `artifactregistry.writer` and `serviceAccountUser` on the runtime account only. That is acceptable least privilege.
- **Secrets and PII before the public push:** a regex scan found no AWS, GCP, GitHub, Slack, Anthropic or OpenAI keys, private keys, passwords or tokens. The only email-like strings are placeholder service accounts. No local filesystem paths. The only identifier is the GitHub module path in `go.mod`, which is intended. `.claude/agents/*.md` contains only role prompts. `.gitignore` covers `bin/`, `/server`, `*.test`, `*.out`, coverage, `.env*`, `*.pem`, `*.key`, editor files and `.claude/settings.local.json`. There are no fuzz crash corpora (`testdata/fuzz`) in the tree.

## 5. Verdict

- **Push to public GitHub: GO.** No secrets or personal data are in the tree.
- **Public Cloud Run deployment: GO only after the conditions below.**
  1. **SEC-H1 (blocking):** set `go 1.27.5` in `go.mod`, pin the builder image, and confirm that `govulncheck ./...` is clean.
  2. **SEC-M1 (blocking for the privacy promise):** apply the request-log exclusion before the first public deploy, or soften the footer claim.
  3. **SEC-M2 (strongly recommended before announcing the URL):** add gzip and an automatic budget cap or rate limit, and correct the README cost claim.
- The Low and Info items can follow in a later release.

No Critical findings. Application-level XSS, injection and resource-exhaustion defenses are solid.

## 6. Follow-up review: M8 "Planning for a Baby" and the budget kill switch

Date: 2026-12-20. Reviewer: security-expert agent. Code state: `HEAD` (`c7a5b51`) plus the uncommitted M8 working tree.

### 6.1 Scope

- **M8:** `internal/finance/baby.go`, `internal/web/build_baby.go`, and the M8 changes to `params.go`, `form.go`, `modules.go`, `build.go`, `server.go`, `about.go`, `templates/module.html`, `templates/partials.html` and `static/style.css`. Also the new `BarChart.Overlays` SVG primitive in `internal/chart/bar.go`, which draws hatched `<pattern>` bands with derived ids. Spec: PRD §5.8 and §6.4.
- **Kill switch and deploy:** `cmd/killswitch`, `deploy/deploy-killswitch.sh`, `deploy/killswitch-cloudbuild.yaml`, `BUILD_SA` handling in `deploy/deploy.sh`, the `CMD` build argument in `deploy/Dockerfile`, and the IAM setup in `deploy/README.md` steps 4 and 7.

### 6.2 Method and tool results

| Check | Result |
|---|---|
| `go vet ./...`, `go test ./...` | clean, pass |
| `govulncheck ./...` (Go 1.27.5) | **No vulnerabilities found.** SEC-H1 is resolved. |
| `staticcheck ./...` | No new security issues. There is lint only, mostly from before this change. |
| `gosec` | New G115 hits at `finance/baby.go:181,247-261,408-423` are false positives. Every input is clamped to a non-negative range first (`BabyInput.Clamp`), and `mulDivRound` uses a 128-bit product and saturates at `MaxCents`. G101 at `cmd/killswitch/main.go:46` is the metadata-server URL, not a credential. |
| New `FuzzSecBabyParams` (`internal/web/sec_baby_fuzz_test.go`) | 60 s, about 43k full renders, no failures. Every M8 param plus `agi/th/rent/ess/sal/dep` gets arbitrary text, duplicates and hostile numbers, and a hostile student-loan nickname is added. Checked: M8 fields stay finite and in range; `/baby` returns 200 or 414 (full and fragment) in under 2 s; no unescaped marker appears; `<title>` contains no digits, `$` or input; the share warning is present; logs contain no query data. |
| Extended `FuzzSecChartLabels` (bar overlays) | 60 s, 32k executions, no failures. Overlays get fuzzed `ID`, labels and values, including NaN, Inf, out-of-range categories and out-of-range colors. The output stays well-formed SVG inside the element and attribute allowlist. |
| New `FuzzSecPush` (`cmd/killswitch/sec_fuzz_test.go`) | 60 s, 217k executions, no failures. It fuzzes forged or malformed push bodies and arbitrary `getIamPolicy` responses. Checked: no panic; status is only 204 or 500; a policy is written only for a decodable notification with `budgetAmount > 0` and `costAmount >= budgetAmount`; a written policy never gains a member, keeps its etag and contains no public invoker. |
| `FuzzSecParseInputs` (re-run) | 45 s, 264k executions, no failures |
| Live worst case (local server) | Input: `bby=120`, every M8 maximum, 8 debts at the maximum balance and 99% APR. `/baby` returns 200 in under 5 ms. The response is 99.6 KB, or 16 KB gzipped. The work is bounded: at most 5 plans × 13 months, plus one 600-month M2 baseline (8 debts). The timeline arrays are at most 133 entries. |
| Live privacy probe | The log line for `/baby?…` holds only method, path, status, bytes and ms. `<title>` is `Planning for a baby · First Paycheck Planner`. External links on `/baby` carry `rel="noopener noreferrer"`, and `Referrer-Policy: no-referrer` applies. |

### 6.3 Findings

| ID | Severity | Location | Scenario | Fix |
|---|---|---|---|---|
| SEC-M3 | **Medium** (privacy) | `internal/web/templates/partials.html:197` (share warning reads only `.Module.ShareNote`), `internal/web/modules.go:58`, `internal/web/params.go:666-671` (`Query()` carries M8 keys to every page) | M8 state travels in the canonical query, so it ends up in every module's nav links, hidden inputs and the URL that "Copy link" copies (`/debts?bby=36&shr=100` was verified). The warning "This link shows that you're planning for a baby" appears **only on `/baby`**. Example: a user tries the baby page, then opens Debt payoff and shares that link with a parent, roommate or coworker to talk about their debts. The recipient sees the baby timeline, leave weeks and cost share in the URL, and opening `/baby` from the nav shows the whole plan. This conflicts with the intent of PRD §6.4 ("family planning is sensitive"). | Show the baby warning wherever M8 data is in the link. Add `func (in *Inputs) HasBabyPlan() bool`, which is true if any of `bby chc bco bhp bot lvw lvp shr bfs dcf fs` is set. Put a `ShareNote` field on `Page`, set it in `newPage` to `cur.ShareNote`, or to the baby note when `in.HasBabyPlan()`, and render `{{with .ShareNote}}` in the `share` partial. Optionally add a link on non-baby pages: "Remove baby details from this link" → `hrefQ(path, queryWithout(m8Keys))`. Add a test: `/debts?bby=36` contains the note, and plain `/debts` does not. |
| SEC-L5 | Low | `cmd/killswitch/main.go:207-221` | Every message on the subscription is trusted as long as it decodes and `costAmount >= budgetAmount > 0`. The message's `budgetId` and the envelope's `subscription` are logged but never checked. Another budget pointed at `fpp-budget`, or any principal with `pubsub.topics.publish` on the topic (for example a project-level `roles/pubsub.publisher` or Editor), can publish `{"costAmount":1,"budgetAmount":1}` and take the site private. The impact is limited to availability of this site, and the attacker already needs project IAM. | Add a required `BUDGET_ID` env var, set from the budget at deploy time, and act only when `env.Message.Attributes["budgetId"] == BUDGET_ID`. Optionally also require `env.Subscription == "projects/$PROJECT/subscriptions/$SUBSCRIPTION"`. Restrict the topic's IAM to the billing publisher. |
| SEC-L6 | Low | `deploy/killswitch-cloudbuild.yaml:59,68`, `cmd/killswitch/main.go:161` | Authentication rests entirely on Cloud Run IAM (`--no-allow-unauthenticated`), and ingress is `all`. The handler does no checks of its own. If the service is ever made public by mistake (for example `add-iam-policy-binding … allUsers` while debugging, or a deploy with `--allow-unauthenticated`), anyone on the internet can POST a forged notification and take the site private. | Defense in depth: deploy with `--ingress=internal`. Pub/Sub push from the same project counts as internal traffic for Cloud Run; confirm that delivery still works after the change. Combine this with SEC-L5's `BUDGET_ID` check. Also add a log-based alert on the kill switch's `over budget: public access removed` and `removing public access failed` messages. |
| SEC-L7 | Low (protection reliability) | `cmd/killswitch/main.go:287`, `:255` (comment) | `getIamPolicy` does not set `options.requestedPolicyVersion=3`. If the site's policy ever gains a conditional binding, the read returns a version-1 view, and the read-modify-write `setIamPolicy` can be rejected. The kill switch would then keep failing and retrying, and the site would stay public until someone reads the logs. The fail-open direction is availability, not exposure. The comment says "unconditional invoker bindings", but the code also edits conditional ones. That behavior is fine; the comment is wrong. | Call `GET …:getIamPolicy?options.requestedPolicyVersion=3`, and set `p.Version = 3` before writing when any binding has a `condition`. Fix the comment. Add a test with a conditional binding at version 3. |
| SEC-L8 | Low | `deploy/README.md:146-153` (custom role `fppKillSwitch`), README claim "It can never make the site public again" | `run.services.setIamPolicy` on the site allows rewriting the site's whole IAM policy, not only removing members. Anyone holding the `fpp-killswitch` token could add `allUsers` back, or grant an outside identity `roles/run.developer` or `roles/run.admin` on the site. Getting the token requires code execution in the kill switch or token theft. The kill switch has no SSRF surface: its only outbound URLs are constants. Deploying a new revision would still need `actAs` on `fpp-runtime`, which it doesn't have, so it cannot ship code. | Accept the risk, and reword the README: "The kill switch's code only ever removes public access." Optionally block outside principals with the org policy `iam.allowedPolicyMemberDomains`, which allows `allUsers` only via the managed constraint's exception for public services. |
| SEC-L9 | Low | `deploy/README.md:57-62` (`fpp-build` roles) | The project-level `roles/run.admin` reaches every service, including `fpp-killswitch`, whose invoker policy it could open (see SEC-L6). The project-level `roles/storage.objectViewer` can read every bucket in the project, not just the Cloud Build source bucket. Both need someone who can run builds as `fpp-build`. | Grant `objectViewer` only on `gs://${PROJECT_ID}_cloudbuild` (`gcloud storage buckets add-iam-policy-binding`). `run.admin` is still needed for `--allow-unauthenticated`. If tighter scoping is wanted, grant `roles/run.developer` project-wide plus a custom `run.services.setIamPolicy` role on the site service only. |
| SEC-I4 | Info | `internal/chart/bar.go:415-428` | The overlay `<pattern>` ids are `idToken + "-ov" + k`. `idToken` is replaced at the end with the sanitized `[A-Za-z0-9_-]` id, which is distinct for the narrow and wide variants. At most 8 overlays are drawn, and only on existing rows. Labels and tooltips go through `fitText`/`truncate` and then `esc`. `fill="url(#…)"` and `patternTransform` are presentation attributes, so they work under `style-src 'self'` with no inline style. The new `.module-disclaimer` CSS is in the static stylesheet. | None. |
| SEC-I5 | Info | `internal/web/build_baby.go:154-156`, `templates/partials.html:176` | The RAP notice href is `/student-loans?` plus `withParam(canonicalQuery, "dep", n)`. Every part comes from the server or is already URL-encoded, and `html/template` escapes it as an attribute. The `fs` adjustment message does not echo the input. Duplicate params use the first value. No `template.HTML` is introduced outside `internal/chart`. | None. |
| SEC-I6 | Info | `deploy/Dockerfile:13,20`, `deploy/deploy-killswitch.sh:23-32`, `deploy/deploy.sh:37-42` | `ARG CMD` reaches the build `RUN` as a quoted `./cmd/${CMD}`. Only the repo's Cloud Build configs set it. Both images build to distroless `nonroot`. Every value placed into `--substitutions` is validated with a regex first, which resolves the comma injection of SEC-L4(a) for both scripts. `BUILD_SA` is checked against the service-account regex and must differ from the runtime account. The kill switch caps the request body at 64 KiB, caps API responses at 1 MiB, uses 5/10/60 s server timeouts and a 20 s client timeout, and runs with `max-instances=1` and `concurrency=10`. Pub/Sub retry backoff is 10–600 s, so a failing switch costs next to nothing. Its logs hold only budget metadata. | None. |

**Status of earlier findings:**
- SEC-H1 is resolved: `go 1.27.5`, the builder is pinned by digest, and `govulncheck` is clean.
- SEC-M1 is resolved: `deploy.sh` creates the request-log exclusion and refuses to deploy without it.
- SEC-M2 is resolved: responses are gzipped, and the kill switch is now available. Budget data lags actual usage by hours, as documented.
- SEC-L1 and SEC-L2 are resolved: there is a preflight step, and images are pinned.
- SEC-L3 (`img-src` part) is resolved.
- SEC-L4 is resolved: values are validated and the health check uses `/health`.

**Not security, for dev:** the shortfall overlay tooltip reads "…Shortfall $468: $468" (the label already contains the amount), and the "After leave" category is truncated in tooltips ("take-home + $27…").

### 6.4 Verdict

**No Critical or High findings. M8 and the kill switch do not block release.**

- **SEC-M3 is strongly recommended before announcing M8.** It is a small change, and without it, links shared from other pages reveal baby plans without the warning.
- SEC-L5 and SEC-L6 (the `BUDGET_ID` check and internal ingress) are cheap hardening for the kill switch and worth doing in the same pass.
- SEC-L7 through SEC-L9 can follow in a later release.

### 6.5 Re-verification of the fix pass (2026-12-20)

Code state: the uncommitted working tree after the developer's fix pass. This pass changed tests and docs only; no production code.

| ID | Status | Evidence |
|---|---|---|
| SEC-M3 | **Resolved** | `params.go:640-657`: `babyKeys`, `HasBabyPlan()` and `QueryWithoutBaby()`, which uses the same canonical encoder with a key filter. `server.go:171-190`: a page-level `ShareNote` and `ShareRemoveHref`. Live checks: `/debts?bby=36&…` and `/match?fs=j` show the warning and an unhidden "Remove baby details" link pointing to the same path with the M8 keys removed. Plain `/debts` shows neither. On `/baby` the warning is always shown, and the link stays hidden until a baby key is set. A hostile nickname in the stripped href comes back URL-encoded and attribute-escaped (`%22%3E%3Cx`). **`app.js:26-30` DOM-XSS check:** `q` is the server's canonical `data-query`, the keys come from the server constant `data-strip`, and the href is built only as `location.pathname + '?' + URLSearchParams`. That is a same-origin relative path written with `setAttribute`. A `//host` path never renders, because ServeMux answers non-clean paths with a same-host 307. No URL data reaches `innerHTML`, which still receives only same-origin, server-escaped HTML. The CSP is unchanged and there are no inline scripts or styles. |
| SEC-L5 | **Resolved** | `cmd/killswitch/main.go:225-229`: when `BUDGET_ID` is set, a `budgetId` attribute that is missing or different is logged, answered with 204, and causes no token fetch or IAM read (`TestBudgetIDFilter`). `BUDGET_ID` is validated as `^[0-9a-f-]{36}$` at startup. `deploy-killswitch.sh` requires it and validates it with the same regex before it goes into `--substitutions`, so no comma injection is possible. The Cloud Build preflight also checks it before the `--set-env-vars` step runs. See SEC-I7 and SEC-I8 for residual notes. |
| SEC-L6 | **Accepted, documented** | README "Optional hardening" covers `--ingress=internal` with a delivery check and the log-based alert. See SEC-L10. |
| SEC-L7 | **Resolved** | The read uses `:getIamPolicy?options.requestedPolicyVersion=3`, and the write sets `version: 3` when any binding has a non-null condition. Etag, `auditConfigs` and conditions round-trip (`TestPolicyVersion3`, `TestHasCondition`). The `removePublic` comment is corrected. |
| SEC-L8 | **Resolved (wording)** | README step 7 now says the code only ever removes public access, and that the `setIamPolicy` permission could rewrite the policy if the token were stolen. |
| SEC-L9 | **Resolved** | README step 4 grants `roles/storage.objectViewer` only on `gs://${PROJECT_ID}_cloudbuild`, and gives a migration command that removes the old project-wide grant. The commands are correct: `gcloud storage buckets add-iam-policy-binding … --role=roles/storage.objectViewer`, and the bucket is created with uniform bucket-level access. `run.admin` stays, because `--allow-unauthenticated` needs it. |

**New code reviewed:**
- `BarChart.WrapLabels` (`wrapText`, `bar.go:672`): rune-safe and capped at 200 runes. Every line goes through `text()` → `esc()`.
- `WaterfallChart.LabelLane`: the same `text()`/`fitText` path.
- `BarSeries.Missing`: only omits elements.
- Tooltips: now `truncate(200)` plus `xml.EscapeText`, which escapes as before and replaces invalid characters with U+FFFD.
- Description category cap: `truncate(cat, 80)` into `escLong`.

No new attributes or elements were introduced. `FuzzSecChartLabels` now also covers `WrapLabels`, `Missing`, `RefLines` and `LabelLane` at default and 340 px widths. `FuzzSecPush` now runs half its cases with `BUDGET_ID` set, and asserts that no write happens for another budget.

**Tool results:**
- `govulncheck ./...`: no vulnerabilities.
- `go vet ./...`, `go test ./...`: pass.
- Fuzzing, each with no failures: `FuzzSecPush` 45 s, `FuzzSecBabyParams` 45 s, `FuzzSecChartLabels` 45 s, `FuzzSecRender` 30 s.

**New findings:**

| ID | Severity | Location | Scenario | Fix |
|---|---|---|---|---|
| SEC-L10 | Low | `deploy/killswitch-cloudbuild.yaml` (`--ingress=all` hard-coded), README "Optional hardening" | The README suggests switching the kill switch to `--ingress=internal`. The next `deploy-killswitch.sh` run silently puts it back to `all`, so the hardening doesn't stick. | Add an `_INGRESS` substitution (default `all`; validate with `^(all\|internal)$`), passed from `INGRESS` in the script. Alternatively, note in the README that redeploys reset ingress. |
| SEC-I7 | Info | `cmd/killswitch/main.go:122` | The filter is optional in code: an empty `BUDGET_ID` acts on any budget, which is the old behavior. Both supported deploy paths require it, so only a hand-run `gcloud run deploy` would leave it empty. | Optionally log a startup warning when `BUDGET_ID` is empty, or require it. |
| SEC-I8 | Info | `deploy/killswitch-cloudbuild.yaml:31-34` | The preflight puts `${_BUDGET_ID}` inside single quotes in a bash script, and `grep -x` passes if *any line* matches. A hand-supplied substitution containing `'` or a newline could therefore run shell commands in the preflight container, or get past the check. `_KILLSWITCH_SA` has had the same pattern since the first version. Only someone who can already submit builds as `fpp-build` controls substitutions, and `deploy-killswitch.sh` validates the value first, so this is not a privilege boundary. | Optionally use `env: ['ID=${_BUDGET_ID}']` with `[[ $$ID =~ ^[0-9a-f-]{36}$ ]]`. |
| SEC-I9 | Info | `app.js:28` | `URLSearchParams.size` is undefined on older browsers (before Chrome 113, Safari 17 and Firefox 112). There, the "Remove baby details" link drops *all* params. That fails safe for privacy but loses the user's other numbers. `/about` carries baby keys in its links but has no share section. `fs` alone, which only M8 uses, triggers the warning. | Optionally use `[...p].length` or `p.toString()`. The rest needs no action. |

**Sign-off:** all Medium and Low findings from §6.3 are resolved or accepted with documentation. The new items are Low or Info and don't block release. **Security signs off on releasing M8 and the kill switch.**
