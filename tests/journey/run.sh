#!/bin/sh
# Rebuilds the README journey: docs/assets/journey.gif and six screenshots.
#
# Usage: make journey
#
# Needs Docker and an Anthropic key (ANTHROPIC_API_KEY in the environment or
# .env). It starts a temporary Compose project without host ports, creates
# demo campaigns through the real UI with Claude, records the main flow and
# turns it into a GIF. Existing images change only if every step succeeds.
# Each run makes a few cheap Claude calls, so the copy differs slightly.
set -eu
cd "$(dirname "$0")/../.."

# Compose gives an exported variable precedence over .env; check the same value.
if [ -z "${ANTHROPIC_API_KEY+set}" ] && [ -f .env ]; then
  ANTHROPIC_API_KEY=$(sed -n 's/^ANTHROPIC_API_KEY=//p' .env | tail -n 1 | tr -d "\"'")
fi
if [ -z "${ANTHROPIC_API_KEY:-}" ]; then
  echo 'journey: ANTHROPIC_API_KEY is empty. The journey is recorded with Claude; set the key in .env.' >&2
  exit 1
fi
export ANTHROPIC_API_KEY

project="scc-journey-$$"
scratch=$(mktemp -d)
mkdir "$scratch/out"
stack() {
  MOCK_DELIVERY_SCENARIO=none docker compose --env-file "$(test -f .env && echo .env || echo /dev/null)" \
    -p "$project" -f compose.yaml -f "$scratch/compose.yaml" "$@"
}
cleanup() {
  stack down --volumes >/dev/null 2>&1 || true
  rm -rf "$scratch"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

printf 'services:\n  web:\n    ports: !reset []\n' > "$scratch/compose.yaml"
echo 'journey: starting a temporary stack with Claude…'
if ! stack up --build --wait > "$scratch/start.log" 2>&1; then
  tail -60 "$scratch/start.log" >&2
  exit 1
fi

echo 'journey: creating campaigns and recording the flow…'
docker run --rm --network "${project}_default" \
  --volume "$PWD/tests/journey/capture.cjs:/tmp/capture.cjs:ro" \
  --volume "$scratch/out:/out" \
  mcr.microsoft.com/playwright:v1.62.0-noble sh -ec '
    cd /tmp
    npm --no-update-notifier install --no-audit --no-fund --loglevel=error @playwright/test@1.62.0 >/dev/null
    node capture.cjs
  '

# The API must have called Claude, and the key must not reach the logs.
stack logs --no-color --no-log-prefix api > "$scratch/api.log"
calls=$(grep -c '"msg":"claude_call"' "$scratch/api.log" || true)
failed=$(grep '"msg":"claude_call"' "$scratch/api.log" | grep -vc '"outcome":"ok"' || true)
if [ "$calls" -eq 0 ] || [ "$failed" -ne 0 ]; then
  echo "journey: expected only successful Claude calls; found $calls calls, $failed not ok." >&2
  grep '"claude_call"' "$scratch/api.log" | tail -5 >&2
  exit 1
fi
if grep -qF "$ANTHROPIC_API_KEY" "$scratch/api.log"; then
  echo 'journey: the API key appeared in the logs; stopping.' >&2
  exit 1
fi

echo 'journey: encoding the GIF…'
# Keep the entire take and use one playback speed to fit the README. The
# frames are lossless, so a full 256-colour palette without dithering keeps
# text sharp and badge colours true. The GIF keeps the window's own 1280 px
# so nothing is resampled; the 10 MB check below still guards GitHub's limit.
gif_seconds=$(docker run --rm --volume "$scratch/out:/out" node:24-alpine sh -ec '
  apk add --no-cache ffmpeg >/dev/null
  cd /out
  duration=$(cat duration.txt)
  speed=$(awk -v d="$duration" "BEGIN { if (d <= 0) exit 1; print (d > 28 ? d / 28 : 1) }")
  ffmpeg -loglevel error -f concat -safe 0 -i frames.txt -filter_complex "setpts=PTS/$speed,fps=10,split[a][b];[a]palettegen=reserve_transparent=0:stats_mode=full[p];[b][p]paletteuse=dither=none:diff_mode=rectangle" -loop 0 journey.gif
  check() {
    dimensions=$(ffprobe -v error -select_streams v:0 -show_entries stream=width,height -of csv=p=0:s=x "$1")
    if [ "$dimensions" != "$2" ]; then
      echo "journey: $1 measures $dimensions, expected $2." >&2
      exit 1
    fi
  }
  check journey.gif 1280x800
  for still in list segment drafts preview delivery summary; do check "$still.png" 2560x1600; done
  echo "journey: full recording ${duration}s at ${speed}x" >&2
  ffprobe -v error -show_entries format=duration -of csv=p=0 journey.gif
')
if ! awk -v s="$gif_seconds" 'BEGIN { exit !(s > 0 && s <= 30) }'; then
  echo "journey: GIF lasts $gif_seconds s; expected at most 30." >&2
  exit 1
fi

gif_bytes=$(wc -c < "$scratch/out/journey.gif")
if [ "$gif_bytes" -ge 10000000 ]; then
  echo "journey: GIF is $gif_bytes bytes; GitHub shows images up to 10 MB." >&2
  exit 1
fi

mkdir -p docs/assets
for name in journey.gif list.png segment.png drafts.png preview.png delivery.png summary.png; do
  cp "$scratch/out/$name" "docs/assets/$name"
done
echo "journey: updated docs/assets ($calls Claude calls, GIF $((gif_bytes / 1024)) KiB, $gif_seconds s)."
