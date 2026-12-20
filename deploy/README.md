# Deploying to Google Cloud Run

The app is one small, stateless container: no database, no secrets, no
outbound calls. Cloud Run scales it to zero when idle, so at hobby or
early-launch traffic it costs about **$0/month**.

## What gets deployed

| Setting | Value | Why |
|---|---|---|
| Image | `gcr.io/distroless/static-debian12:nonroot` (pinned by digest) + one static Go binary (~10 MB) | no shell, non-root, tiny attack surface, fast cold start |
| `--min-instances` | 0 | scale to zero, pay nothing when idle |
| `--max-instances` | 3 | caps instance (CPU and memory) cost; does **not** cap request fees or egress, see below |
| `--cpu` / `--memory` | 1 / 256Mi | smallest practical size; renders are a few ms |
| `--execution-environment` | gen1 | gen2 requires at least 512Mi; gen1 starts faster and the app needs none of gen2's extras |
| `--concurrency` | 80 | one instance serves many requests |
| `--cpu-throttling` | on | CPU billed only while handling requests |
| `--allow-unauthenticated` | yes | it's a public website |
| Service account | dedicated, no roles | the app calls no Google APIs |
| Build account | dedicated `fpp-build`, deploy roles only | doesn't depend on (or widen) the project's default accounts |

## One-time project setup

Replace `my-project` and the region as needed.

```sh
export PROJECT_ID=my-project
export REGION=us-central1
gcloud config set project "$PROJECT_ID"

# 1. Enable only the APIs we need.
gcloud services enable run.googleapis.com artifactregistry.googleapis.com cloudbuild.googleapis.com \
  logging.googleapis.com pubsub.googleapis.com billingbudgets.googleapis.com

# 2. Artifact Registry repo for images, with a cleanup policy that keeps
#    only the 5 most recent images (storage stays at pennies).
gcloud artifacts repositories create web --repository-format=docker --location="$REGION" \
  --description="First Paycheck Planner images"
cat > /tmp/cleanup.json <<'JSON'
[
  {"name": "keep-recent", "action": {"type": "Keep"}, "mostRecentVersions": {"keepCount": 5}},
  {"name": "delete-old",  "action": {"type": "Delete"}, "condition": {"olderThan": "30d"}}
]
JSON
gcloud artifacts repositories set-cleanup-policies web --location="$REGION" \
  --policy=/tmp/cleanup.json --no-dry-run

# 3. Dedicated least-privilege runtime service account. It gets NO roles:
#    the app does not call any Google API. (Cloud Run writes stdout logs
#    without the app needing a role.)
gcloud iam service-accounts create fpp-runtime --display-name="First Paycheck runtime (no roles)"
export RUNTIME_SA="fpp-runtime@${PROJECT_ID}.iam.gserviceaccount.com"

# 4. Dedicated build service account: Cloud Build runs as this, deploys to
#    Cloud Run, and acts as the runtime account. Nothing else.
gcloud iam service-accounts create fpp-build --display-name="First Paycheck Cloud Build"
export BUILD_SA="fpp-build@${PROJECT_ID}.iam.gserviceaccount.com"
for role in roles/run.admin roles/artifactregistry.writer roles/logging.logWriter; do
  gcloud projects add-iam-policy-binding "$PROJECT_ID" --member="serviceAccount:${BUILD_SA}" \
    --role="$role" --condition=None
done
# Read access to the uploaded source only: the Cloud Build source bucket,
# not every bucket in the project. (`gcloud builds submit` would create this
# bucket on first use; create it now so it can be granted.)
gcloud storage buckets describe "gs://${PROJECT_ID}_cloudbuild" --format=none 2>/dev/null ||
  gcloud storage buckets create "gs://${PROJECT_ID}_cloudbuild" --location=us --uniform-bucket-level-access
gcloud storage buckets add-iam-policy-binding "gs://${PROJECT_ID}_cloudbuild" \
  --member="serviceAccount:${BUILD_SA}" --role=roles/storage.objectViewer
gcloud iam service-accounts add-iam-policy-binding "$RUNTIME_SA" \
  --member="serviceAccount:${BUILD_SA}" --role=roles/iam.serviceAccountUser
```

**Set up before this change?** Earlier versions of this step granted
`storage.objectViewer` on the whole project. Switch to the bucket grant: run
the two `gcloud storage buckets` commands above, then remove the project-wide
grant:

```sh
gcloud projects remove-iam-policy-binding "$PROJECT_ID" \
  --member="serviceAccount:${BUILD_SA}" --role=roles/storage.objectViewer --condition=None
```

Why a dedicated build account: if you don't name one, Cloud Build uses the
project's default build account. On newer projects that's the Compute Engine
default account (`PROJECT_NUMBER-compute@developer.gserviceaccount.com`),
which doesn't exist until the Compute Engine API is enabled. Without it,
`gcloud builds submit` fails with `NOT_FOUND: Unknown service account`. The
default account is also shared by the whole project and is sometimes an
Editor. The roles above are all the build needs: `logWriter` for build logs
(`cloudbuild.yaml` sets `logging: CLOUD_LOGGING_ONLY`, which a user-specified
build account requires) and `objectViewer`, on the source bucket only, to
read the uploaded source.

> **Using the default build account instead:** leave `BUILD_SA` unset when
> you deploy. Run `gcloud builds get-default-service-account` to see which
> account it is, make sure it appears in `gcloud iam service-accounts list`
> (for the compute account, enable `compute.googleapis.com` first), and grant
> it the same five roles.

### 5. Request-log exclusion (required, before any public traffic)

Cloud Run's platform request log (`run.googleapis.com/requests`) stores the
**full URL, including the query string**, with the client IP and user agent.
On this site the query string *is* the user's salary, debts and nicknames.
`deploy/deploy.sh` creates this exclusion on every run if it's missing and
refuses to deploy if it can't (the account running it needs
`roles/logging.configWriter`). To create it by hand:

```sh
gcloud logging sinks update _Default --project="$PROJECT_ID" \
  --add-exclusion=name=no-request-urls-first-paycheck,filter='resource.type="cloud_run_revision" AND log_id("run.googleapis.com/requests") AND resource.labels.service_name="first-paycheck"'
```

Check it: `gcloud logging sinks describe _Default --format='value(exclusions[].name)'`.
With it in place, the only request records kept are the app's own JSON
lines: method, path, status, size and latency. That's what the footer
promises. If you deploy with `gcloud builds submit` directly instead of
`deploy.sh`, create the exclusion first.

### 6. Budget alert and automatic action (do this before going public)

`--max-instances=3` limits instance cost, but **not** per-request fees
($0.40 per million past 2 million) or internet egress, which is the real
risk: one client looping on a page could move many GB an hour. The app
gzips HTML, CSS and JS (pages shrink about 8×), which cuts this a lot but
doesn't remove it. A budget only sends email unless you connect an action:

```sh
# Budget with alerts at 50/90/100%, published to a Pub/Sub topic.
gcloud pubsub topics create fpp-budget
gcloud billing budgets create --billing-account=XXXXXX-XXXXXX-XXXXXX \
  --display-name="first-paycheck" --budget-amount=5USD \
  --filter-projects="projects/${PROJECT_ID}" \
  --threshold-rule=percent=0.5 --threshold-rule=percent=0.9 --threshold-rule=percent=1.0 \
  --notifications-rule-pubsub-topic="projects/${PROJECT_ID}/topics/fpp-budget"
```

The action is `deploy/kill-switch.sh`. It removes public access (Google's
front end then rejects requests with a tiny 403 before any instance runs)
and drops `--max-instances` to 1. `deploy/kill-switch.sh restore` undoes it.

- **Manual (minimum):** when the 90% email arrives, run
  `PROJECT_ID=... deploy/kill-switch.sh`.
- **Automatic:** set up step 7 below.
- **Rate limiting (optional, stronger):** put the service behind an
  external HTTPS load balancer with a Cloud Armor rate-limit rule (for
  example, 300 requests a minute per IP, then ban for 10 minutes) and
  deploy with `--ingress=internal-and-cloud-load-balancing`. The load
  balancer costs about $18 a month, so it's worth it only once there is
  real traffic.

### 7. Automatic kill switch (recommended)

`cmd/killswitch` is a small private Cloud Run service. The budget publishes
a notification to `fpp-budget` several times a day. A Pub/Sub push
subscription delivers each one to the kill switch. When `costAmount` reaches
`budgetAmount`, it removes `allUsers` from the site's `roles/run.invoker`
binding: the same thing `deploy/kill-switch.sh` does, minus the
max-instances change, which doesn't matter once requests are rejected.

Accounts and what each may do:

| Account | Permissions | On |
|---|---|---|
| `fpp-killswitch` (runs the kill switch) | custom role `fppKillSwitch`: `run.services.getIamPolicy`, `run.services.setIamPolicy` only | the `first-paycheck` service only |
| `fpp-budget-push` (signs Pub/Sub's requests) | `roles/run.invoker` | the `fpp-killswitch` service only |
| `fpp-build` | `iam.serviceAccountUser` | the `fpp-killswitch` account only |

Nobody else can call the kill switch: it is deployed with
`--no-allow-unauthenticated`. It acts only on notifications from the budget
you name with `BUDGET_ID` and ignores (logs and acknowledges) all others.

The kill switch's code only ever removes public access; it never adds a
member. Be aware that the permission it holds, `run.services.setIamPolicy`
on the site, technically allows rewriting the site's whole IAM policy, so
anyone who stole the kill switch's token could also grant access. That
would take code execution in the kill switch or token theft, and it still
couldn't deploy code (it can't act as `fpp-runtime`). This is an accepted
risk; an org policy such as `iam.allowedPolicyMemberDomains` narrows it.

One-time setup (after steps 1–6 and a first deploy of the site):

```sh
export PROJECT_ID=my-project
export REGION=us-central1
export BUILD_SA="fpp-build@${PROJECT_ID}.iam.gserviceaccount.com"
export KILLSWITCH_SA="fpp-killswitch@${PROJECT_ID}.iam.gserviceaccount.com"
export PUSH_SA="fpp-budget-push@${PROJECT_ID}.iam.gserviceaccount.com"
PROJECT_NUMBER="$(gcloud projects describe "$PROJECT_ID" --format='value(projectNumber)')"

gcloud iam service-accounts create fpp-killswitch --display-name="First Paycheck kill switch"
gcloud iam service-accounts create fpp-budget-push --display-name="First Paycheck budget push"
gcloud iam roles create fppKillSwitch --project="$PROJECT_ID" --title="First Paycheck kill switch" \
  --permissions=run.services.getIamPolicy,run.services.setIamPolicy --stage=GA
sleep 20

gcloud run services add-iam-policy-binding first-paycheck --region="$REGION" \
  --member="serviceAccount:${KILLSWITCH_SA}" --role="projects/${PROJECT_ID}/roles/fppKillSwitch"
gcloud iam service-accounts add-iam-policy-binding "$KILLSWITCH_SA" \
  --member="serviceAccount:${BUILD_SA}" --role=roles/iam.serviceAccountUser
gcloud iam service-accounts add-iam-policy-binding "$PUSH_SA" \
  --member="serviceAccount:service-${PROJECT_NUMBER}@gcp-sa-pubsub.iam.gserviceaccount.com" \
  --role=roles/iam.serviceAccountTokenCreator
```

The last binding lets Pub/Sub sign push requests as `fpp-budget-push`. Only
projects created before April 2021 need it, but it's harmless on newer ones.

Find your budget's id (the last part of its resource name, a UUID):

```sh
gcloud billing budgets list --billing-account=XXXXXX-XXXXXX-XXXXXX \
  --format='table(displayName, name.basename())'
```

Then deploy it with that id. Run this again after any change to
`cmd/killswitch`:

```sh
PROJECT_ID=my-project BUDGET_ID=<budget id> \
  BUILD_SA=fpp-build@my-project.iam.gserviceaccount.com deploy/deploy-killswitch.sh
```

`BUDGET_ID` is required. The script checks that it looks like a budget id
(36 characters of `0-9`, `a-f` and `-`) and sets it on the kill switch;
messages whose `budgetId` attribute differs are logged as `ignoring
notification from another budget` and do nothing.

The script builds and deploys `fpp-killswitch` with Cloud Build, gives
`fpp-budget-push` permission to call it, and creates or updates the
`fpp-budget-killswitch` push subscription on `fpp-budget`.

**Check it.** The budget's next notification, within a few hours, logs
`under budget; no action`:

```sh
gcloud logging read 'resource.type="cloud_run_revision" AND resource.labels.service_name="fpp-killswitch"' \
  --limit=10 --format='value(timestamp,jsonPayload.message,jsonPayload.cost,jsonPayload.budgetAmount)'
```

**Things to know**

- **Budget data lags actual usage by hours.** This is a backstop, not a
  real-time limit.
- **Turning the site back on:** `deploy/kill-switch.sh restore`. In the same
  month the budget is still spent, so the next notification takes the site
  down again. Raise the budget first:
  `gcloud billing budgets update BUDGET_ID --billing-account=... --budget-amount=10USD`.
- **Redeploying the site with `deploy.sh` turns public access back on**
  (`--allow-unauthenticated`), the same as `restore`.
- **Other budgets on the topic:** the kill switch acts only on `BUDGET_ID`.
  If you replace the budget, redeploy with the new id, or the new budget's
  notifications are ignored.

**Optional hardening**

- **Internal ingress.** The kill switch is deployed with `--ingress=all`
  and relies on Cloud Run IAM alone. To also block traffic from outside
  Google Cloud, redeploy it with `--ingress=internal` (Pub/Sub push from the
  same project counts as internal). Then confirm delivery still works: the
  next notification should log `under budget; no action`. If it doesn't,
  switch back to `--ingress=all`.
- **Alert when it acts.** Add a log-based alert on the kill switch's
  `over budget: public access removed` and `removing public access failed`
  messages, so you hear about it without reading logs:

  ```sh
  gcloud logging metrics create fpp-killswitch-acted \
    --log-filter='resource.type="cloud_run_revision" AND resource.labels.service_name="fpp-killswitch" AND (jsonPayload.message="over budget: public access removed" OR jsonPayload.message:"removing public access failed")'
  ```

  Then create an alerting policy on that metric in Cloud Monitoring with
  an email notification channel.

## Deploy

From the repo root:

```sh
PROJECT_ID=my-project \
  RUNTIME_SA=fpp-runtime@my-project.iam.gserviceaccount.com \
  BUILD_SA=fpp-build@my-project.iam.gserviceaccount.com \
  deploy/deploy.sh
```

`my-project` is a placeholder: use your own project ID (`gcloud projects
list`, PROJECT_ID column). `BUILD_SA` is optional; without it Cloud Build uses
the project's default build account (see step 4).

The script validates its inputs, makes sure the request-log exclusion
exists (step 5), then runs `deploy/cloudbuild.yaml` as `BUILD_SA` if set: a preflight that fails
if `_RUNTIME_SA` is empty or is the default compute account, build (the
Dockerfile also runs `go vet` and `go test`), push to Artifact Registry,
`gcloud run deploy`. It prints the service URL and checks `/health`. (Cloud
Run's front end reserves some paths ending in `z`, so `/healthz` is for
local use only.)

To redeploy an image you already built:

```sh
MODE=image IMAGE=us-central1-docker.pkg.dev/my-project/web/first-paycheck:TAG \
  PROJECT_ID=my-project RUNTIME_SA=... deploy/deploy.sh
```

Build locally instead: `make docker` then `docker run -p 8080:8080 first-paycheck`.

### Updating pinned images

The Dockerfile and `cloudbuild.yaml` pin every image by `@sha256:` digest
so builds are reproducible. To move to a new version, look up the
multi-arch index digest and replace it:

```sh
# Docker Hub (golang)
TOKEN=$(curl -fsS "https://auth.docker.io/token?service=registry.docker.io&scope=repository:library/golang:pull" | sed 's/.*"token":"\([^"]*\)".*/\1/')
curl -fsSI -H "Authorization: Bearer $TOKEN" \
  -H "Accept: application/vnd.oci.image.index.v1+json" \
  https://registry-1.docker.io/v2/library/golang/manifests/1.27.5-bookworm | grep -i docker-content-digest
# gcr.io (distroless, cloud-builders, cloud-sdk)
curl -fsSI -H "Accept: application/vnd.oci.image.index.v1+json" \
  https://gcr.io/v2/distroless/static-debian12/manifests/nonroot | grep -i docker-content-digest
```

Or let Dependabot or Renovate (`docker` ecosystem) open the update PRs.

## Expected cost

Cloud Run's always-free tier (per billing account, per month): 2 million
requests, 180,000 vCPU-seconds, 360,000 GiB-seconds. One page render takes a
few milliseconds, and CPU is billed only during requests, so even ~100k page
views a month stays far inside it.

| Item | Expected monthly cost |
|---|---|
| Cloud Run | $0 (free tier) |
| Artifact Registry (5 images × ~10 MB, 0.5 GB free) | $0 |
| Cloud Build (120 free build-minutes/day) | $0 |
| Cloud Logging (50 GiB free) | $0 |
| **Total** | **~$0** |

Costs only appear with sustained heavy traffic. `--max-instances=3` bounds
instance cost, but not request fees or egress; the budget action in step 6
is the backstop for those.

## Privacy in production

- The app's logs record method, path, status, size and latency only, never
  the query string (which contains the user's numbers), the client IP or the
  user agent. Cloud Run's own request log does record full URLs, which is
  why the exclusion in step 5 is required and `deploy.sh` enforces it.
- No cookies, no analytics, no third-party requests. Pages are sent with
  `Cache-Control: no-store` and `Referrer-Policy: no-referrer`.
