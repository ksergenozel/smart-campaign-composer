#!/bin/sh
# Verify an overdue delivery survives an API process restart without touching queue times.
set -eu
cd "$(dirname "$0")/../.."

project="scc-scheduled-restart-$$"
if [ -n "$(docker ps -aq --filter "label=com.docker.compose.project=$project")$(docker volume ls -q --filter "label=com.docker.compose.project=$project")" ]; then
  printf 'Compose project %s already exists.\n' "$project" >&2
  exit 1
fi
scratch=$(mktemp -d)
stack() {
  ANTHROPIC_API_KEY= MOCK_DELIVERY_SCENARIO=none docker compose --env-file /dev/null \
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

probe() {
  docker run --rm --network "${project}_default" \
    --volume "$PWD/tests/compose/scheduled-restart.cjs:/probe.cjs:ro" \
    node:24-alpine node /probe.cjs "$@"
}

query() {
  stack exec -T db sh -ec 'psql -X -qAt -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
}

printf 'services:\n  web:\n    ports: !reset []\n' > "$scratch/compose.yaml"
if ! stack up --build --wait > "$scratch/start.log" 2>&1; then
  tail -80 "$scratch/start.log" >&2
  exit 1
fi
db=$(stack ps -q db)
api=$(stack ps -q api)
delivery=$(probe schedule)

stack stop -t 2 api
[ -z "$(stack ps -q api)" ]
waiting=$(query <<'SQL'
SELECT scheduled_at > clock_timestamp(), count(j.id),
       count(j.id) FILTER (WHERE j.status='queued' AND j.attempts=0 AND j.next_attempt_at=d.scheduled_at), count(r.job_id)
FROM deliveries d JOIN delivery_jobs j ON j.delivery_id=d.id
LEFT JOIN provider_receipts r ON r.job_id=j.id GROUP BY d.scheduled_at;
SQL
)
if [ "$waiting" != 't|2|2|0' ]; then
  printf 'Expected a future plan with two untouched jobs, got %s\n' "$waiting" >&2
  exit 1
fi
query >/dev/null <<'SQL'
SELECT pg_sleep(GREATEST(0, EXTRACT(EPOCH FROM (scheduled_at - clock_timestamp()))) + 0.1) FROM deliveries;
SQL
[ -z "$(stack ps -q api)" ]
overdue=$(query <<'SQL'
SELECT scheduled_at < clock_timestamp(), (SELECT count(*) FROM provider_receipts),
       (SELECT count(*) FROM delivery_jobs WHERE status='queued' AND attempts=0)
FROM deliveries;
SQL
)
[ "$overdue" = 't|0|2' ]

stack up -d --no-deps --force-recreate --wait api
[ "$(stack ps -q db)" = "$db" ]
[ "$(stack ps -q api)" != "$api" ]
probe verify "$delivery"
observed=$(query <<'SQL'
SELECT (SELECT count(*) FROM deliveries), count(j.id), count(r.job_id),
       count(j.id) FILTER (WHERE j.status='sent' AND j.attempts=1),
       count(r.job_id) FILTER (WHERE r.accepted_at < d.scheduled_at),
       count(r.job_id) FILTER (WHERE j.channel='sms'), count(r.job_id) FILTER (WHERE j.channel='email')
FROM deliveries d JOIN delivery_jobs j ON j.delivery_id=d.id
LEFT JOIN provider_receipts r ON r.job_id=j.id;
SQL
)
if [ "$observed" != '1|2|2|2|0|1|1' ]; then
  printf 'Unexpected delivery/job/receipt/one-attempt/early/SMS/email counts: %s\n' "$observed" >&2
  exit 1
fi
printf '%s\n' 'Scheduled restart passed: same delivery, one SMS and one email after the due time, one attempt per job.'
