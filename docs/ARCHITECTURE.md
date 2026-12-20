# Architecture — Financial Calculator

## Goals
- Everything in Go. Single static binary, standard library only (no third‑party modules) → tiny
  attack surface, no supply‑chain risk, fast cold starts.
- Cheapest viable hosting on Google Cloud: **Cloud Run**, `min-instances=0` (scale to zero),
  small instance (`--cpu=1 --memory=256Mi`), request-based billing. At hobby/early traffic this
  sits inside Cloud Run's monthly free tier (2M requests, 180k vCPU‑s, 360k GiB‑s), so expected
  cost is ~$0. No database, no accounts, no stored PII. Container image in Artifact Registry
  (pennies/month; keep only recent images with a cleanup policy).
- Stateless: all inputs live in the form / URL query string, so scenarios are shareable by link and
  nothing about the user is stored server-side.

## Stack
| Concern | Choice | Why |
|---|---|---|
| HTTP | `net/http` with Go 1.22+ pattern routing | stdlib, no deps |
| HTML | `html/template` + `embed` | contextual auto-escaping, single binary |
| Charts | Hand-written Go SVG generator (`internal/chart`) | "graphics everywhere" without JS chart libs; server-rendered, accessible, crisp on mobile |
| Interactivity | Plain HTML forms (work with JS disabled) + a tiny progressive-enhancement script (`static/app.js`, <100 lines) that re-requests a results fragment as sliders move | The only non-Go code; no frameworks, no CDN |
| Styling | One hand-written CSS file, mobile-first, light/dark via `prefers-color-scheme` | |
| Container | Multi-stage Dockerfile → `gcr.io/distroless/static-debian12:nonroot` | ~10 MB image, non-root, no shell |
| CI/CD | `cloudbuild.yaml` (build → push → `gcloud run deploy`) | pay-per-build-minute, free tier 120 min/day |

## Layout
```
cmd/server/          main.go — config from env (PORT), timeouts, graceful shutdown
cmd/killswitch/      budget kill switch: Pub/Sub push → remove public invoker from the site
internal/finance/    pure calculation engine; no I/O; exhaustively unit tested
internal/chart/      SVG chart primitives (line/area, stacked bar, bar, donut, timeline annotations)
internal/web/        handlers, input parsing/validation, templates/, static/, security headers
deploy/              Dockerfile, cloudbuild.yaml, deploy.sh, kill-switch files, README for GCP
docs/                PRD.md, ARCHITECTURE.md, TEST_REPORT.md, SECURITY_REVIEW.md
```
Dependency direction: `web → finance, chart`; `finance` and `chart` are independent leaves.

## Cross-cutting rules
- Money is `finance.Cents` (int64 cents) in every engine input/result, with half-up rounding;
  investment growth is computed in float64 and rounded to cents when emitted. Simulations run
  monthly and are capped (max horizon 50 years = 600 months) so no request can loop unboundedly.
- All inputs parsed server-side with explicit min/max clamps from the PRD; invalid input → friendly
  field error, never a 500.
- Security headers on every response: strict CSP (`default-src 'self'`, no inline script),
  `X-Content-Type-Options`, `Referrer-Policy`, `frame-ancestors 'none'`, HSTS when behind TLS.
- Server timeouts (read header/read/write/idle) and `http.MaxBytesReader` on bodies.
- Charts are SVG strings produced only from numbers and escaped labels; the one place we emit
  `template.HTML` is the chart package's output, whose text is XML-escaped internally.
