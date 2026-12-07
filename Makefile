.PHONY: test
test:
	docker build --target test --tag smart-campaign-composer-test backend
	docker run --rm smart-campaign-composer-test
