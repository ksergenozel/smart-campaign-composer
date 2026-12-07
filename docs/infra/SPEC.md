# Infra spec

- Compose starts the Vue app, backend, seed with a few thousand fictional users, and mock provider without manual setup.
- Tests run through Docker without host language runtimes or a real API key. The real Claude adapter uses `ANTHROPIC_API_KEY`; document it in `.env.example`.

## Active slice: keyless draft

Build Vue inside Docker and serve the built page and draft API from one Go service on one port. This is the first checkpoint of the campaign flow.

- With no API key and no host language runtime, run `docker compose up`, open the Vue page and submit the sample brief from [CASE.md](../CASE.md). The page shows a deterministic SMS, email subject and email body from a mock LLM.
- The Go API validates the mock output as structured JSON. An empty brief is rejected before generation. An invalid draft is rejected and the UI shows an error without presenting it as a usable draft. SMS and email subject limits apply to the draft.
- `make test` runs the backend tests in Docker without a key. It covers successful generation, invalid input and invalid provider output.

Out of scope for this slice: audience rules and seed, streaming, personalization, real Claude adapter, approval, queue, provider and tracking. These remain core work. No database or broker is needed for this slice.

**Deferred bonus:** CI pipeline.
