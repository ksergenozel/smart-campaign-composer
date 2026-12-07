# Decisions

## Deliver vertical slices

**Choice:** Get a keyless end-to-end demo working first, then strengthen the same path. Keep the seven areas as documentation scopes.

**Alternative:** Finish each area before integrating. That delays feedback on the user journey and hides integration gaps until late.

## Preserve readable Git history

**Choice:** Start from `master`, use short scoped branches, and fast-forward verified commits. Record reversals as new commits when needed.

**Alternative:** Squash or rewrite history before integrating. A shorter log would hide useful steps and trade-offs. Fast-forwarding requires sequential integration; resolve divergence explicitly.

## Serve the first Vue slice from Go

**Choice:** Build Vue inside Docker and serve the built page and API from one Go service. Reviewers get one port and the page can call the API on the same origin. Use a mock LLM at the provider boundary, with backend validation shared by provider implementations.

**Alternative:** Run independent Go and Vue services. A dedicated frontend development service offers hot reload, but it adds another runtime service and API routing setup to the first slice. Revisit only if frontend iteration needs it.
