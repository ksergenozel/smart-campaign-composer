.PHONY: test test-browser journey test-frontend lint typecheck format format-check check frontend-tools backend-tools eval

go_build_cache = $(if $(GO_BUILD_CACHE_VOLUME),--volume "$(GO_BUILD_CACHE_VOLUME):/root/.cache/go-build")

eval: backend-tools
	@mkdir -p eval/results
	@set -eu; set -- --env-file /dev/null; \
		if [ "$${YES:-}" = 1 ]; then \
			if [ -f .env ]; then set -- --env-file .env; fi; \
		else export ANTHROPIC_API_KEY=; fi; \
		YES="$${YES:-0}" docker compose "$$@" -p scc-eval -f compose.eval.yaml run --rm --no-deps eval

test: backend-tools test-frontend
	@set -eu; project="scc-test-$$$$"; \
	compose() { docker compose -f compose.test.yaml -p "$$project" "$$@"; }; \
	trap 'compose down --volumes' EXIT; \
	compose up --wait db; \
	compose run --rm --no-deps $(go_build_cache) test

test-browser:
	sh tests/browser/run.sh

# Rebuilds the README images with Claude; needs ANTHROPIC_API_KEY.
journey:
	sh tests/journey/run.sh

test-frontend: frontend-tools
	docker run --rm smart-campaign-composer-frontend-tools npm test

lint: frontend-tools backend-tools
	docker run --rm smart-campaign-composer-frontend-tools npm run lint
	docker run --rm $(go_build_cache) smart-campaign-composer-test go vet ./...

typecheck: frontend-tools backend-tools
	docker run --rm smart-campaign-composer-frontend-tools npm run typecheck
	docker run --rm $(go_build_cache) smart-campaign-composer-test go build ./...

format: frontend-tools backend-tools
	docker run --rm -v "$(CURDIR)/frontend:/source" -w /source smart-campaign-composer-frontend-tools sh -ec 'PATH=/app/node_modules/.bin:$$PATH npm run format'
	docker run --rm -v "$(CURDIR)/backend:/app" smart-campaign-composer-test gofmt -w .

format-check: frontend-tools backend-tools
	docker run --rm smart-campaign-composer-frontend-tools npm run format:check
	docker run --rm smart-campaign-composer-test sh -ec 'files=$$(gofmt -l .); test -z "$$files" || { printf "%s\n" "$$files"; exit 1; }'

check: format-check lint typecheck test

frontend-tools:
	docker build --target source --tag smart-campaign-composer-frontend-tools frontend

backend-tools:
	docker build --target test --tag smart-campaign-composer-test backend
