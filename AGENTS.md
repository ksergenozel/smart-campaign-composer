# Smart Campaign Composer

Ship the shortest working demo first: brief → audience count → streamed SMS and email → edit and approve → queued mock delivery → live status. Build on it in small, testable vertical slices. The seven areas organize work; they are not sequential phases.

## Sources and non-negotiables

- Read [the case](docs/CASE.md) and [the delivery email](docs/EMAIL.md) when resolving scope or handoff questions. This file is the working brief; those documents are the source requirements.
- Use Vue.js, Go or PHP, and a Claude API integration. Use `ANTHROPIC_API_KEY` from `.env`, provide `.env.example`, and keep the demo and tests usable without a key. Test application behavior with a mock LLM at the provider boundary.
- Validate structured LLM output server-side. Interpret only supported segment rules; never run model output as SQL. Show the matching audience count. Seed a few thousand fictional users. Enforce consent per channel when sending.
- Stream SMS and email content to the UI. Support personalization such as `{{first_name}}`; enforce SMS ≤160 characters and email subject ≤80 characters. Validate edits before approval and check limits on rendered messages. Send only approved content.
- Queue sends asynchronously. Limit each channel to 100 messages/s, define bounded retries, and prevent duplicate delivery, including retries. The mock SMS/email provider must support errors, delay and 429. Never send real messages.
- Show live delivery status and expose metrics and health checks. `docker compose up` must bootstrap seed and mock provider. `make test` must run the tests in Docker without local language runtimes or an API key.

## Commands and code map

| Command | Purpose |
| --- | --- |
| `docker compose up` | Run the seeded local demo. Leave `ANTHROPIC_API_KEY` empty for keyless mode. |
| `make test` | Run Go tests against isolated PostgreSQL in Docker. |
| `make check` | Check formatting, lint, typecheck/build, and run the Go tests. |
| `make test-browser` | Run the keyless Vue-to-delivery smoke test in isolated Docker Chromium. |

- `backend/cmd/api/` wires up the API, seed, and worker. `backend/internal/` owns audience rules, Claude, draft streaming, approval, delivery, storage migrations, and the campaign workspace.
- `frontend/src/` owns the campaign editor, API clients, and step components. `tests/browser/` runs the real Compose stack without request stubs.
- Keep `DECISIONS.md` as the reviewer summary. Record detailed decisions in the owning area under `docs/`.

## Language

- Write project documentation under `docs/` in Turkish. Preserve source documents and raw session exports in their original language. Keep code, identifiers, comments, and tests in English.

## Work one slice at a time

Manage spec-driven development in the project’s `docs/<area>/` files. Do not create or recreate `.superpowers/` or a separate workflow ledger.

Use `docs/<area>/` for infra, audience, content, approval, delivery, tracking and handoff. At the start of a turn, check Git status and read only the affected area files. Use the owning area for a cross-area task; link other specs instead of duplicating the task. Follow the [document formats](docs/WORKFLOW.md). Consult the user before choosing technologies or adding dependencies.

1. **Task:** In `TASKS.md`, choose one unchecked outcome and mark it active. Keep later work short and defer bonuses until the core is verified.
2. **Spec:** In `SPEC.md`, pin observable acceptance criteria, failure behavior and what is out of scope before code. Record area decisions in the owning area’s `DECISIONS.md`; use the [decision map](docs/DECISIONS.md) for cross-area choices.
3. **Plan and TDD:** In `PLAN.md`, plan only the active slice: affected files, red test and expected failure, minimal implementation, green verification, and demo check. Run red → green → refactor. Add tests for the real application logic; keep external integrations replaceable at their boundary.
4. **Finish:** Run the relevant tests and exercise the user path when it changes. Check off the task only with evidence. Update the docs that changed, commit small meaningful steps, and leave the next task visible. Do not claim checks you did not run.

## Git and handoff

- Base branch: `master`. Use `<type>/<area>/<short-slug>` from current `master` (e.g. `feat/audience/segment-preview`). Keep one short-lived slice branch active. Integrate verified commits with `git merge --ff-only`; if histories diverge, stop and agree on how to proceed. Preserve published history: no squash, history-rewriting rebase, or force push. Use corrective commits or revert. Explain why in commit messages.
- Keep a root `README.md` for setup, architecture and known limitations. Use `docs/DECISIONS.md` as the decision index. Keep reviewed raw exports in `docs/ai-sessions/`: all tools, mask secrets and personal data, explain missing exports, and cover changes after the last export.
- Deliver within 7 days: send the GitHub/GitLab link by reply all and keep the repository public until evaluation ends. If you try real Claude, include sanitized evidence in the README. Report any unfinished core items there. Bonuses: scheduled delivery, A/B variants, content by language, CI. No bonus blocks handoff.
