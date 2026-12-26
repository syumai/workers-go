SHELL := /bin/bash

GO_VERSION ?= 1.27.1
TINYGO_VERSION ?= 0.42.0

.PHONY: test
test:
	@PATH=$(CURDIR)/testdata/wasm:$$PATH GOOS=js GOARCH=wasm go test ./...

.PHONY: test-host
test-host:
	go test . ./cmd/...

.PHONY: test-e2e
test-e2e:
	@test -d e2e || { echo "e2e/ not found"; exit 1; }
	go test -tags e2e -timeout 10m -count=1 ./e2e/...

.PHONY: test-all
test-all: test test-host test-e2e

.PHONY: check-generated
check-generated:
	$(MAKE) gen-wasm-exec
	git diff --exit-code -- testdata/wasm cmd/workers-assets-gen/assets

.PHONY: build-examples
build-examples:
	set -e; for mod in ./_examples/*/go.mod; do \
		dir=$${mod%/go.mod}; \
		echo 'build:' $$dir; \
		GOOS=js GOARCH=wasm go build -C "$$dir" -o ./build/app.wasm; \
	done

.PHONY: gen-wasm-exec
gen-wasm-exec:
	cd scripts/gen-wasm-exec && pnpm run gen --go $(GO_VERSION) --tinygo $(TINYGO_VERSION)

.PHONY: gen-deno
gen-deno:
	cd scripts/gen-deno && pnpm run gen

# Refreshes the Deno API snapshot (scripts/gen-deno/deno-doc.json) consumed
# by gen-deno. Requires the deno binary.
.PHONY: gen-deno-snapshot
gen-deno-snapshot:
	cd scripts/gen-deno && pnpm run snapshot

.PHONY: gen-bindings-extract
gen-bindings-extract:
	pnpm -C scripts/gen-bindings install --frozen-lockfile && pnpm -C scripts/gen-bindings run extract

.PHONY: gen-bindings
gen-bindings: gen-bindings-extract
	go run -C scripts/gen-bindings ./cfgen -root $(CURDIR)

.PHONY: gen-bindings-check
gen-bindings-check:
	go run -C scripts/gen-bindings ./cfgen -root $(CURDIR) -check
