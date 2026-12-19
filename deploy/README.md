# Deploying to Google Cloud Run

The app is one small, stateless container: no database, no secrets, no
outbound calls. Cloud Run scales it to zero when idle, so at hobby or
early-launch traffic it costs about **$0/month**.

## What gets deployed

| Setting | Value | Why |
|---|---|---|
| Image | `gcr.io/distroless/static-debian12:nonroot` + one static Go binary (~10 MB) | no shell, non-root, tiny attack surface, fast cold start |
| `--min-instances` | 0 | scale to zero, pay nothing when idle |
| `--max-instances` | 3 | hard cap on spend if traffic spikes or someone floods it |
| `--cpu` / `--memory` | 1 / 256Mi | smallest practical size; renders are a few ms |
| `--concurrency` | 80 | one instance serves many requests |
| `--cpu-throttling` | on | CPU billed only while handling requests |
| `--allow-unauthenticated` | yes | it's a public website |
| Service account | dedicated, no roles | the app calls no Google APIs |

## One-time project setup

Replace `my-project` and the region as needed.

```sh
export PROJECT_ID=my-project
export REGION=us-central1
gcloud config set project "$PROJECT_ID"

# 1. Enable only the APIs we need.
gcloud services enable run.googleapis.com artifactregistry.googleapis.com cloudbuild.googleapis.com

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

# 4. Let Cloud Build deploy to Cloud Run and act as the runtime account.
PROJECT_NUMBER="$(gcloud projects describe "$PROJECT_ID" --format='value(projectNumber)')"
BUILD_SA="${PROJECT_NUMBER}@cloudbuild.gserviceaccount.com"
gcloud projects add-iam-policy-binding "$PROJECT_ID" --member="serviceAccount:${BUILD_SA}" --role=roles/run.admin
gcloud projects add-iam-policy-binding "$PROJECT_ID" --member="serviceAccount:${BUILD_SA}" --role=roles/artifactregistry.writer
gcloud iam service-accounts add-iam-policy-binding "$RUNTIME_SA" \
  --member="serviceAccount:${BUILD_SA}" --role=roles/iam.serviceAccountUser
```

> Newer projects may use the Compute Engine default service account for Cloud
> Build instead of `@cloudbuild.gserviceaccount.com`. Check
> **Cloud Build → Settings** and grant the same three roles to whichever
> account it shows, or pass `--service-account` to `gcloud builds submit`.

### 5. Budget alert (do this before going public)

In **Billing → Budgets & alerts**, create a budget for the project of, say,
**$5/month** with email alerts at 50%, 90% and 100%. Or:

```sh
gcloud billing budgets create --billing-account=XXXXXX-XXXXXX-XXXXXX \
  --display-name="first-paycheck" --budget-amount=5USD \
  --filter-projects="projects/${PROJECT_ID}" \
  --threshold-rule=percent=0.5 --threshold-rule=percent=0.9 --threshold-rule=percent=1.0
```

A budget alerts; it does not stop spending. `--max-instances=3` is what
caps the worst case.

## Deploy

From the repo root:

```sh
PROJECT_ID=my-project RUNTIME_SA=fpp-runtime@my-project.iam.gserviceaccount.com deploy/deploy.sh
```

This runs `deploy/cloudbuild.yaml`: build (the Dockerfile also runs `go vet`
and `go test`), push to Artifact Registry, `gcloud run deploy`. The script
prints the service URL and checks `/healthz`.

To redeploy an image you already built:

```sh
MODE=image IMAGE=us-central1-docker.pkg.dev/my-project/web/first-paycheck:TAG \
  PROJECT_ID=my-project RUNTIME_SA=... deploy/deploy.sh
```

Build locally instead: `make docker` then `docker run -p 8080:8080 first-paycheck`.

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

Costs only appear with sustained heavy traffic, and `--max-instances=3`
bounds them.

## Privacy in production

- Request logs record method, path, status, size and latency only, never the
  query string (which contains the user's numbers), the client IP or the
  user agent. Cloud Run's own request log (`run.googleapis.com/requests`)
  does record full URLs; to keep query strings out of Cloud Logging entirely,
  add a log exclusion:

  ```sh
  gcloud logging sinks update _Default --project="$PROJECT_ID" \
    --add-exclusion=name=no-request-urls,filter='logName:"run.googleapis.com%2Frequests"'
  ```
- No cookies, no analytics, no third-party requests. Pages are sent with
  `Cache-Control: no-store` and `Referrer-Policy: no-referrer`.
