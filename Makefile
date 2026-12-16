# Bleacher Buzz api's gate and its workstation targets.

BIN := $(CURDIR)/bin
GOLANGCI_LINT_VERSION ?= v2.16.0
GOLANGCI_LINT ?= $(shell command -v golangci-lint 2>/dev/null || echo $(BIN)/golangci-lint)
GOVULNCHECK_VERSION ?= v1.11.0

# The workstation's own data and passcodes, for make run alone: never an environment's. The binary has no defaults.
DATA_DIR ?= $(CURDIR)/.data
DEV_PARENT_PASSCODE ?= devonly-parent
DEV_COACH_PASSCODE ?= devonly-coach

.PHONY: all build run test lint vulncheck harness descriptor verify tidy clean

all: build

build: ## Build bin/bleacher-buzz-api.
	go build -trimpath -o $(BIN)/bleacher-buzz-api ./cmd/bleacher-buzz-api

run: ## Run the api on :8080 against .data/ (invented data only), with devonly- passcodes; the web app's npm run dev proxies to it.
	mkdir -p '$(DATA_DIR)'
	DATA_DIR='$(DATA_DIR)' PARENT_PASSCODE='$(DEV_PARENT_PASSCODE)' COACH_PASSCODE='$(DEV_COACH_PASSCODE)' \
		go run ./cmd/bleacher-buzz-api

test: ## Run the Go tests: no cluster, no network; the store's run in a temporary directory.
	go test -count=1 ./...

$(BIN)/golangci-lint:
	GOBIN=$(BIN) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

lint: $(if $(filter $(BIN)/golangci-lint,$(GOLANGCI_LINT)),$(BIN)/golangci-lint) ## Run golangci-lint, installed into bin/ when it is not on PATH.
	$(GOLANGCI_LINT) run ./...

# govulncheck exits 3 when the code calls a known vulnerable function, in a module or in the standard library of the
# Go that builds it (go.mod's toolchain line). A finding in a package or module the code does not call is printed and
# passes.
vulncheck: ## Fail on a known vulnerability the code reaches (govulncheck).
	go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

harness: ## Check the agent harness: its manifest, paths and vendored files (ADR 0019).
	node .infrared/bin/infrared-harness.mjs validate

# The image's build descriptor keeps .git: the Go order's Paketo Git buildpack runs `git rev-parse HEAD` whenever .git
# exists, and kpack's exclude deletes files but keeps directories, so an excluded .git is an empty tree that fails the
# build (project.toml says more). DESCRIPTOR is for testing the check on another file.
DESCRIPTOR ?= project.toml
descriptor: ## Check project.toml leaves .git in the build, which the Go order's Git buildpack reads.
	@if grep -E '^[[:space:]]*exclude[[:space:]]*=' '$(DESCRIPTOR)' | grep -q -E '"/?\.git/?"'; then \
		echo '$(DESCRIPTOR): exclude names .git: the image build fails in the Git buildpack (see the comment in project.toml)'; \
		exit 1; \
	fi

verify: ## The gate: build, vet, golangci-lint, the build descriptor, the tests, the harness and govulncheck. It needs Go and Node 22 or newer.
	go build ./...
	go vet ./...
	$(MAKE) lint descriptor test harness vulncheck

tidy: ## Tidy go.mod and go.sum.
	go mod tidy

clean: ## Remove what make build leaves in bin/ (never .data/, which may hold a workstation's test roster).
	rm -f $(BIN)/bleacher-buzz-api
