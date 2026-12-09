#!/bin/sh
# Benchmark the default provider in an isolated Compose project, with no host ports.
set -eu
cd "$(dirname "$0")/../.."
project="scc-throughput-$$"
if [ -n "$(docker ps -aq --filter "label=com.docker.compose.project=$project")$(docker volume ls -q --filter "label=com.docker.compose.project=$project")" ]; then
  printf 'Compose project %s already exists.\n' "$project" >&2
  exit 1
fi
scratch=$(mktemp -d)
printf 'services:\n  web:\n    ports: !reset []\n' > "$scratch/compose.yaml"
stack() {
  ANTHROPIC_API_KEY= MOCK_DELIVERY_SCENARIO=none docker compose --env-file /dev/null \
    -p "$project" -f compose.yaml -f "$scratch/compose.yaml" "$@"
}
cleanup() {
  stack down --volumes
  rm -f "$scratch/compose.yaml" "$scratch/build.log"
  rmdir "$scratch"
}
trap cleanup EXIT
query() {
  stack exec -T db sh -ec 'psql -X -qAt -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
}
stack up --build --wait > "$scratch/build.log" 2>&1 || { tail -60 "$scratch/build.log"; exit 1; }
# Use the real API for approval, enqueue and polling. Only the benchmark audience is synthetic test setup.
query <<'SQL'
INSERT INTO users (id,first_name,city,phone,email,sms_opt_in,email_opt_in,preferred_language)
SELECT 'load-'||i,'Demo','Benchmark','demo-load-'||i,'load-'||i||'@example.invalid',true,true,'tr'
FROM generate_series(1,1000) i;
INSERT INTO audience_previews (id,segment,reference_at,sms_eligible_count,email_eligible_count) VALUES
('load-preview','{"conditions":[{"field":"city","op":"eq","values":["Benchmark"]}]}',clock_timestamp(),1000,1000);
SQL

docker run --rm -i --network "${project}_default" node:24-alpine node <<'JS'
const assert = require('node:assert/strict')
const { setTimeout: wait } = require('node:timers/promises')
async function request(path, status, body) {
  const response = await fetch(`http://web${path}`, {
    ...(body && {method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify(body)}),
    signal: AbortSignal.timeout(5000),
  })
  assert.equal(response.status, status, path)
  return response.json()
}
;(async () => {
  const { approval_id } = await request('/api/approvals', 201, {
    preview_id: 'load-preview', routing: { direct_languages: ['tr'] },
    drafts: [{ language: 'tr', draft: { sms: 'Demo SMS', email_subject: 'Demo', email_body: 'Demo e-posta' } }],
  })
  const began = performance.now()
  const { delivery_id, queued } = await request('/api/deliveries', 202, { approval_id })
  assert.equal(queued, 2000)
  let result
  while (performance.now() - began < 25_000) {
    result = await request(`/api/deliveries/${delivery_id}`, 200)
    assert.equal(result.failed + result.skipped + result.uncertain, 0, JSON.stringify(result))
    if (result.sent === 2000) {
      console.log(`2,000 accepted: API start to observed completion ${((performance.now() - began) / 1000).toFixed(3)} s`)
      return
    }
    await wait(50)
  }
  assert.fail(`Delivery did not finish in 25 seconds: ${JSON.stringify(result)}`)
})().catch(error => { console.error(error); process.exitCode = 1 })
JS
observed=$(query <<'SQL'
SELECT j.channel, count(*), count(*) FILTER (WHERE j.attempts=1 AND j.status='sent'),
       round((count(*)-1)/EXTRACT(EPOCH FROM max(r.accepted_at)-min(r.accepted_at)),2),
       round(count(*)/EXTRACT(EPOCH FROM max(r.accepted_at)-min(d.started_at)),2)
FROM provider_receipts r JOIN delivery_jobs j ON j.id=r.job_id JOIN deliveries d ON d.id=j.delivery_id
GROUP BY j.channel ORDER BY j.channel;
SQL
)
printf 'channel|accepted|one attempt|accepts/s first to last receipt|accepts/s from queue start\n%s\n' "$observed"
printf '%s\n' "$observed" | awk -F '|' 'NF != 5 || $2 != 1000 || $3 != 1000 || $5 < 90 || $5 > 100 { bad=1 } END { exit (bad || NR != 2) }'
