# Infra spec

- Compose starts the Vue app, backend, seed with a few thousand fictional users, and mock provider without manual setup.
- Tests run through Docker without host language runtimes or a real API key. The real Claude adapter uses `ANTHROPIC_API_KEY`; document it in `.env.example`.

**Bonus:** CI pipeline.
