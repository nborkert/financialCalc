#!/usr/bin/env bash
# Deploy First Paycheck Planner to Cloud Run.
#
# Usage (from anywhere):
#   PROJECT_ID=my-project RUNTIME_SA=fpp-runtime@my-project.iam.gserviceaccount.com deploy/deploy.sh
#
# Modes:
#   MODE=build  (default) build with Cloud Build via deploy/cloudbuild.yaml, push, deploy
#   MODE=image  deploy an existing image: IMAGE=us-central1-docker.pkg.dev/.../first-paycheck:tag
#
# See deploy/README.md for the one-time project setup.
set -euo pipefail

: "${PROJECT_ID:?set PROJECT_ID}"
: "${RUNTIME_SA:?set RUNTIME_SA (dedicated runtime service account email)}"
REGION="${REGION:-us-central1}"
REPO="${REPO:-web}"
SERVICE="${SERVICE:-first-paycheck}"
MODE="${MODE:-build}"

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

COMMON_FLAGS=(
  --project="$PROJECT_ID"
  --region="$REGION"
  --platform=managed
  --service-account="$RUNTIME_SA"
  --allow-unauthenticated
  --min-instances=0
  --max-instances=3
  --cpu=1
  --memory=256Mi
  --concurrency=80
  --cpu-throttling
  --timeout=30s
  --port=8080
)

case "$MODE" in
  build)
    gcloud builds submit "$ROOT" \
      --project="$PROJECT_ID" \
      --config=deploy/cloudbuild.yaml \
      --substitutions="_REGION=$REGION,_REPO=$REPO,_SERVICE=$SERVICE,_RUNTIME_SA=$RUNTIME_SA"
    ;;
  image)
    : "${IMAGE:?set IMAGE when MODE=image}"
    gcloud run deploy "$SERVICE" --image="$IMAGE" "${COMMON_FLAGS[@]}"
    ;;
  *)
    echo "unknown MODE=$MODE (use build or image)" >&2
    exit 2
    ;;
esac

URL="$(gcloud run services describe "$SERVICE" --project="$PROJECT_ID" --region="$REGION" --format='value(status.url)')"
echo "Deployed: $URL"
if command -v curl >/dev/null 2>&1; then
  curl -fsS "$URL/healthz" && echo "Health check passed."
fi
