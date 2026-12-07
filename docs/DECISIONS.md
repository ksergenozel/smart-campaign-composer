# Decisions

## Deliver vertical slices

**Choice:** Get a keyless end-to-end demo working first, then strengthen the same path. Keep the seven areas as documentation scopes.

**Alternative:** Finish each area before integrating. That delays feedback on the user journey and hides integration gaps until late.

## Preserve readable Git history

**Choice:** Start from `master`, use short scoped branches, and fast-forward verified commits. Record reversals as new commits when needed.

**Alternative:** Squash or rewrite history before integrating. A shorter log would hide useful steps and trade-offs. Fast-forwarding requires sequential integration; resolve divergence explicitly.
