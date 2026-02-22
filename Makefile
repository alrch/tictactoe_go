# === config ===
PROJ_NAME := tictactoe
BUILD_DIR := ./build
BINARY := $(BUILD_DIR)/$(PROJ_NAME)
COVER_PROFILE := coverage.out
COVER_HTML := coverage.html
TXT_PROJECT := project.txt

.PHONY: all build run test test_cover test_cover_html fmt vet check clean help

# === goals ===
all: build

build: $(BINARY)

$(BINARY):
	@mkdir -p $(BUILD_DIR)
	@go build -trimpath -ldflags="-s -w" -o $@ ./cmd
	@echo "Built: $@"

run: build
	@echo "Running $(PROJ_NAME):"
	@$(BINARY)

rebuild: clean run

test:
	@echo "Running tests:"
	@go test -v -race ./...

test_cover: $(COVER_PROFILE)

$(COVER_PROFILE):
	@echo "Generating coverage report:"
	@go test -v -race -covermode=atomic -coverprofile=$(COVER_PROFILE) ./...

test_cover_html: $(COVER_PROFILE)
	@go tool cover -html=$(COVER_PROFILE) -o $(COVER_HTML)
	@echo "Coverage report: file://$(shell pwd)/$(COVER_HTML)"

txt:
	@find . -type f \( \
		-name "*.go" -o -name "go.mod" -o -name "go.sum" -o -name "README.md" \
	\) \
		! -name ".*" \
		! -path "./.git/*" \
		! -path "./vendor/*" \
	| LC_ALL=C sort \
	| xargs -I{} sh -c 'printf "=== %s ===\n" "$$0"; cat "$$0"; printf "\n"' {} \
	> $(TXT_PROJECT)

clean:
	@rm -rf $(BUILD_DIR) $(COVER_PROFILE) $(COVER_HTML) $(TXT_PROJECT)
	@echo "Cleaned"

# === extra for Go ===
# checks before commit (Go-idiomatic)
check: fmt vet

fmt:
	@echo "Checking gofmt:"
	@test -z "$$(gofmt -s -l . | grep -v vendor/)" || \
		(echo "gofmt errors found. Run: gofmt -s -w ."; exit 1)
	@echo "gofmt: OK"

vet:
	@go vet ./...
	@echo "go vet done"

# === help ===
help:
	@echo "  Available targets:"
	@echo "  all               — alias for 'build'"
	@echo "  build             — compile binary to $(BINARY)"
	@echo "  run               — build + run"
	@echo "  test              — run tests with race detector"
	@echo "  test_cover        — generate coverage profile"
	@echo "  test_cover_html   — generate HTML for coverage report"
	@echo "  check             — fmt + vet"
	@echo "  fmt               — check code formatting (gofmt)"
	@echo "  vet               — run 'go vet'"
	@echo "  clean             — remove build artifacts"
