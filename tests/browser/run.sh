#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."

project="scc-browser-$$"
# Only this temporary Compose project may be stopped or have its volume removed.
if [ -n "$(docker ps -aq --filter "label=com.docker.compose.project=$project")$(docker volume ls -q --filter "label=com.docker.compose.project=$project")" ]; then
  printf 'Compose project %s already exists; stopping the test.\n' "$project" >&2
  exit 1
fi
scratch=$(mktemp -d)
stack() {
  ANTHROPIC_API_KEY= MOCK_DELIVERY_SCENARIO= docker compose --env-file /dev/null \
    -p "$project" -f compose.yaml -f "$scratch/compose.yaml" "$@"
}
cleanup() {
  stack down --volumes
  rm -f "$scratch/compose.yaml" "$scratch/start.log"
  rmdir "$scratch"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

printf 'services:\n  web:\n    ports: !reset []\n' > "$scratch/compose.yaml"
if ! stack up --build --wait > "$scratch/start.log" 2>&1; then
  tail -80 "$scratch/start.log" >&2
  exit 1
fi

docker run --rm --network "${project}_default" \
  --volume "$PWD/tests/browser/smoke.cjs:/tmp/smoke.cjs:ro" \
  mcr.microsoft.com/playwright:v1.62.0-noble sh -ec '
    cd /tmp
    npm --no-update-notifier install --no-audit --no-fund --loglevel=error @playwright/test@1.62.0 >/dev/null
    node smoke.cjs
  '
