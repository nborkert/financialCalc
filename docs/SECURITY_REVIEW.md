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
