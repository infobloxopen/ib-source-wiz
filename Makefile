.PHONY: help build test lint vet tidy clean test-coverage e2e docker-build docker-build-multiarch docker-push tag-release
.DEFAULT_GOAL := help

# Build metadata
VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "development")
GIT_HASH    ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
IMAGE_NAME  ?= ibcq-source-wiz
LDFLAGS     := -s -w -X github.com/infobloxopen/ibcq-source-wiz/plugin.Version=$(VERSION)

help: ## Show this help
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the plugin binary
	go build -trimpath -ldflags="$(LDFLAGS)" -o ibcq-source-wiz .

test: ## Run unit tests
	go test ./...

lint: ## Run go vet, go fmt check, and go fix check
	go vet ./...
	@test -z "$$(gofmt -l .)" || (echo "Files not formatted:"; gofmt -l .; exit 1)
	go fix ./...

vet: ## Run go vet
	go vet ./...

tidy: ## Tidy go modules
	go mod tidy

clean: ## Remove build artifacts and coverage files
	rm -f ibcq-source-wiz
	rm -f coverage.out coverage.html

test-coverage: ## Run tests with coverage report
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

e2e: ## Run E2E tests against live Wiz API (reads token from ~/.wiz/auth.json ephemerally)
	@test -f "$(HOME)/.wiz/auth.json" || (echo "~/.wiz/auth.json not found — run 'wizcli auth' first" && exit 1)
	@WIZ_ACCESS_TOKEN=$$(python3 -c "import json; print(json.load(open('$(HOME)/.wiz/auth.json'))['access_token'])") \
	 WIZ_ENDPOINT=$$(python3 -c "import json; dc=json.load(open('$(HOME)/.wiz/auth.json')).get('data_center','us1').lower(); print(f'https://api.{dc}.app.wiz.io/graphql')") \
	 go test -v -count=1 -timeout 10m ./test/...

docker-build: ## Build Docker image for the current platform
	docker build \
		--build-arg VERSION=$(VERSION) \
		-t $(IMAGE_NAME):$(VERSION)-$(GIT_HASH) \
		-t $(IMAGE_NAME):local \
		.

docker-build-multiarch: ## Build multi-arch Docker image (linux/amd64 + linux/arm64)
	docker buildx build \
		--platform linux/amd64,linux/arm64 \
		--build-arg VERSION=$(VERSION) \
		-t $(IMAGE_NAME):$(VERSION)-$(GIT_HASH) \
		.

tag-release: ## Create and push a release tag (usage: make tag-release RELEASE_VERSION=0.1.0)
	@test -n "$(RELEASE_VERSION)" || (echo "RELEASE_VERSION is required (e.g. make tag-release RELEASE_VERSION=0.1.0)" && exit 1)
	git tag -a v$(RELEASE_VERSION)-$(GIT_HASH) -m "Release v$(RELEASE_VERSION)-$(GIT_HASH)"
	git push origin v$(RELEASE_VERSION)-$(GIT_HASH)

docker-push: ## Push Docker image to GHCR
	docker buildx build \
		--platform linux/amd64,linux/arm64 \
		--build-arg VERSION=$(VERSION) \
		-t ghcr.io/infobloxopen/$(IMAGE_NAME):$(VERSION)-$(GIT_HASH) \
		-t ghcr.io/infobloxopen/$(IMAGE_NAME):latest \
		--push \
		.
