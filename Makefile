# First Paycheck Planner: common tasks. Standard library only; needs Go 1.27+.
IMAGE ?= first-paycheck
PORT  ?= 8080

.PHONY: run test vet fmt fmt-check check build docker docker-run clean

run: ## Run locally at http://localhost:$(PORT)
	PORT=$(PORT) go run ./cmd/server

test: ## Run all tests
	go test ./...

vet: ## Static checks
	go vet ./...

fmt: ## Format all Go code
	gofmt -w cmd internal

fmt-check: ## Fail if any file needs gofmt
	@out="$$(gofmt -l cmd internal)"; if [ -n "$$out" ]; then echo "needs gofmt:"; echo "$$out"; exit 1; fi

check: fmt-check vet test ## Everything CI runs

build: ## Build a static, stripped binary into bin/server
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o bin/server ./cmd/server

docker: ## Build the container image
	docker build -f deploy/Dockerfile -t $(IMAGE) .

docker-run: docker ## Run the container locally
	docker run --rm -p $(PORT):8080 $(IMAGE)

clean: ## Remove build output
	go clean
	rm -f bin/server
