#!/usr/bin/env bash
# Deploy the automatic budget kill switch and connect it to the budget topic.
# Do the one-time setup in deploy/README.md, step 7, first.
#
#   PROJECT_ID=my-project BUDGET_ID=<budget uuid> \
#     BUILD_SA=fpp-build@my-project.iam.gserviceaccount.com deploy/deploy-killswitch.sh
#
# BUDGET_ID is the budget whose notifications may act; messages from any
# other budget on the topic are ignored. Find it with:
#   gcloud billing budgets list --billing-account=XXXXXX-XXXXXX-XXXXXX \
#     --format='table(displayName, name.basename())'
#
# Safe to run again: it rebuilds and redeploys the kill switch and updates
# the push subscription in place.
set -euo pipefail

: "${PROJECT_ID:?set PROJECT_ID}"
: "${BUDGET_ID:?set BUDGET_ID (see deploy/README.md, step 7)}"
REGION="${REGION:-us-central1}"
REPO="${REPO:-web}"
SERVICE="${SERVICE:-first-paycheck}"   # the service to protect
NAME="${NAME:-fpp-killswitch}"         # the kill switch's own service
TOPIC="${TOPIC:-fpp-budget}"
SUBSCRIPTION="${SUBSCRIPTION:-fpp-budget-killswitch}"
BUILD_SA="${BUILD_SA:-}"
KILLSWITCH_SA="${KILLSWITCH_SA:-fpp-killswitch@${PROJECT_ID}.iam.gserviceaccount.com}"
PUSH_SA="${PUSH_SA:-fpp-budget-push@${PROJECT_ID}.iam.gserviceaccount.com}"

die() { echo "deploy-killswitch.sh: $*" >&2; exit 2; }
[[ $PROJECT_ID =~ ^[a-z][a-z0-9-]{4,28}[a-z0-9]$ ]] || die "PROJECT_ID is not a valid project id: $PROJECT_ID"
SA_RE='^[a-z][a-z0-9-]{4,28}[a-z0-9]@[a-z][a-z0-9-]{4,28}[a-z0-9]\.iam\.gserviceaccount\.com$'
for v in KILLSWITCH_SA PUSH_SA; do
  [[ ${!v} =~ $SA_RE ]] || die "$v must be a user-managed service account email: ${!v}"
done
[[ -z $BUILD_SA || $BUILD_SA =~ $SA_RE ]] || die "BUILD_SA must be a user-managed service account email: $BUILD_SA"
for v in REGION REPO SERVICE NAME TOPIC SUBSCRIPTION; do
  [[ ${!v} =~ ^[a-z][a-z0-9-]{0,48}[a-z0-9]$ ]] || die "$v must match ^[a-z][a-z0-9-]*[a-z0-9]$: ${!v}"
done
[[ $BUDGET_ID =~ ^[0-9a-f-]{36}$ ]] || die "BUDGET_ID must be the budget's id (36 characters of 0-9, a-f and -): $BUDGET_ID"
[[ $NAME != "$SERVICE" ]] || die "NAME (the kill switch) must differ from SERVICE (the site)"

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

# 1. Build and deploy the private kill-switch service.
BUILD_FLAGS=()
[[ -n $BUILD_SA ]] && BUILD_FLAGS+=(--service-account="projects/${PROJECT_ID}/serviceAccounts/${BUILD_SA}")
gcloud builds submit "$ROOT" \
  --project="$PROJECT_ID" \
  --config=deploy/killswitch-cloudbuild.yaml \
  ${BUILD_FLAGS[@]+"${BUILD_FLAGS[@]}"} \
  --substitutions="_REGION=$REGION,_REPO=$REPO,_NAME=$NAME,_TARGET_SERVICE=$SERVICE,_KILLSWITCH_SA=$KILLSWITCH_SA,_BUDGET_ID=$BUDGET_ID"

URL="$(gcloud run services describe "$NAME" --project="$PROJECT_ID" --region="$REGION" --format='value(status.url)')"
[[ -n $URL ]] || die "couldn't read the URL of $NAME"

# 2. Only the push account may call it.
gcloud run services add-iam-policy-binding "$NAME" --project="$PROJECT_ID" --region="$REGION" \
  --member="serviceAccount:${PUSH_SA}" --role=roles/run.invoker --format=none

# 3. Push every budget notification to it, signed as the push account.
PUSH_FLAGS=(
  --project="$PROJECT_ID"
  --push-endpoint="$URL/"
  --push-auth-service-account="$PUSH_SA"
  --push-auth-token-audience="$URL"
  --ack-deadline=60
  --min-retry-delay=10s
  --max-retry-delay=600s
)
if gcloud pubsub subscriptions describe "$SUBSCRIPTION" --project="$PROJECT_ID" --format='value(name)' >/dev/null 2>&1; then
  gcloud pubsub subscriptions update "$SUBSCRIPTION" "${PUSH_FLAGS[@]}"
else
  gcloud pubsub subscriptions create "$SUBSCRIPTION" --topic="$TOPIC" "${PUSH_FLAGS[@]}"
fi

echo "Kill switch deployed: $URL (private)"
echo "Budget notifications on $TOPIC now go to it through $SUBSCRIPTION."
echo "When budget $BUDGET_ID's cost reaches its amount, it removes public access from $SERVICE."
echo "Undo with: PROJECT_ID=$PROJECT_ID deploy/kill-switch.sh restore"
