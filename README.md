# First Paycheck Planner

A free, neutral, no-login financial calculator for people in their first
professional job. Enter your situation once and see, in pictures, what your
next $100 a month does to your debt-free date and your future net worth.

Seven calculators share one snapshot of your numbers:

| # | Calculator | Answers |
|---|---|---|
| 1 | Snapshot (`/`) | Where does my paycheck go? What's my next best dollar? |
| 2 | Debt payoff (`/debts`) | When will I be debt-free? Avalanche or snowball? |
| 3 | 401(k) match (`/match`) | Am I leaving free money on the table? |
| 4 | Pay or invest (`/pay-or-invest`) | Should extra money go to a loan or to investing? |
| 5 | Cost of waiting (`/cost-of-waiting`) | What does "I'll invest later" cost? |
| 6 | Emergency fund (`/emergency-fund`) | When will I have a real cushion? |
| 7 | Loan plans (`/student-loans`) | Standard 10-year plan vs. the income-based RAP |

Every result is a server-rendered SVG chart with an insight sentence above it,
a data table under it and a "How we calculate this" panel. It is an
educational tool, not financial advice.

**Private by design:** no accounts, no cookies, no analytics, no database.
Your numbers live only in the page's URL, so a scenario is shareable by link;
the server never stores or logs them (the app's logs record path, status and
latency only; in production, `deploy/deploy.sh` also enforces a Cloud Logging
exclusion for Cloud Run's platform request log, which would otherwise keep
full URLs).

## Run locally

Requires Go 1.27+. Standard library only: there are no dependencies to download.

```sh
go run ./cmd/server        # http://localhost:8080
PORT=9000 go run ./cmd/server
make run                   # same thing
```

Everything works with JavaScript disabled (the form GETs and the server
re-renders). With JavaScript, `static/app.js` (under 100 lines, no libraries)
updates results as you type and keeps the URL in sync.

## Test

```sh
make test      # go test ./...
make vet       # go vet ./...
make check     # gofmt check + vet + test + govulncheck (fetched with go run; needs network)
go test -bench . ./internal/web/   # page render benchmarks (about 1–2 ms a page)
```

Tests cover every PRD acceptance criterion with hand-checkable numbers (in
`internal/finance` and again end to end in `internal/web`), golden/structural
chart tests (`internal/chart`), hostile query strings, security headers, the
2 KB URL limit and the "no query strings in logs" rule.

## Deploy

Google Cloud Run, scaled to zero, about $0/month at early traffic. See
[deploy/README.md](deploy/README.md) for one-time GCP setup (APIs, Artifact
Registry with a cleanup policy, a no-roles runtime service account, the
required request-log exclusion, and a budget with a kill-switch action),
then:

```sh
PROJECT_ID=my-project RUNTIME_SA=fpp-runtime@my-project.iam.gserviceaccount.com \
  BUILD_SA=fpp-build@my-project.iam.gserviceaccount.com deploy/deploy.sh
```

To build and run the container locally: `make docker-run`.

Cost note: `--max-instances=3` caps instance cost only. It does not cap
per-request fees or internet egress, so a flood of requests can still cost
money. Responses are gzipped (about 8× smaller), and the budget alert drives
`deploy/kill-switch.sh`, which takes the service off the public internet.
For hard rate limits, put it behind a load balancer with Cloud Armor (see
deploy/README.md, step 6).

## Project structure

```
cmd/server/          main.go: PORT config, server timeouts, graceful shutdown, JSON logs
cmd/killswitch/      private service that removes public access when the budget is spent
internal/finance/    calculation engine (integer cents, month-by-month); no I/O
internal/chart/      accessible SVG charts (line/area, bar, waterfall, progress, timeline, donut)
internal/web/        routing, security middleware, URL parsing and clamping,
                     per-module view builders (build_*.go), templates/, static/
deploy/              Dockerfile (distroless, non-root), cloudbuild.yaml, deploy.sh,
                     kill switch (kill-switch.sh, deploy-killswitch.sh), README
docs/                PRD.md, ARCHITECTURE.md, test and security reports
.claude/agents/      the agent roles that built this
```

Dependency direction: `web → finance, chart`. `finance` and `chart` don't
know about each other or about HTTP.

### How the web layer works

1. `web.ParseInputs` reads the query string into a validated `Inputs`.
   Unknown keys are ignored; unreadable values fall back to defaults;
   out-of-range values are clamped. Every change becomes a visible
   "We adjusted a few inputs" message next to the field.
2. A module builder (`build_<module>.go`) converts inputs to the engine's
   types, calls `internal/finance`, and arranges the result as a headline,
   stat tiles, notices and figures. Each figure is an insight sentence, one or
   more `internal/chart` SVGs and their data tables.
3. `html/template` renders the page, or just the results fragment when
   `app.js` asks for it (`X-Fragment: 1`).
4. `Inputs.Query()` produces the canonical query string used by every
   internal link, so moving between calculators keeps your scenario.

Security: strict CSP (`default-src 'self'`, no inline script or style), HSTS,
`nosniff`, `Referrer-Policy: no-referrer`, `frame-ancestors 'none'`,
Permissions-Policy, GET-only calculators, a 2 KB query limit, a 1 KB body
cap, header/read/write/idle timeouts, gzip for text responses of 1 KB or
more, and panic recovery that never echoes input. Container images are
pinned by digest.

## How this was built: a team of agents

This project was built by a team of Claude Code agents, each with a role
file in [`.claude/agents/`](.claude/agents/):

| Agent | Role |
|---|---|
| `product-manager` | Researched the market and users, wrote [docs/PRD.md](docs/PRD.md) with prioritized modules and testable acceptance criteria |
| `go-developer` (three in parallel) | One built the finance engine, one the SVG chart package, one the web layer and deployment |
| `qa-tester` | Verifies the build against the PRD's acceptance criteria with independent calculations and edge cases |
| `security-expert` | Reviews for OWASP Top 10, Go-specific and container/cloud issues before release |

A tech lead agent coordinated the work, settled the PRD's open questions
(PRD §9) and set the package boundaries in
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md), so the three developers could
build against each other's exported APIs at the same time.

## Disclaimer

Educational tool only, not financial, tax, investment or legal advice.
Results are estimates based on the assumptions shown and are not guarantees
of future returns. Consider talking to a qualified professional.
