# Thin wrappers over the standard Go toolchain (see CLAUDE.md §7).
# `make test` is the everyday command — the `run_go_test` alias points here.

.PHONY: test build vet fmt fmt-check race fuzz cover tidy

# The full verification gate: build, vet, formatting check, then race-tested suite.
test: build vet fmt-check race

build:
	go build ./...

vet:
	go vet ./...

# Auto-format the tree in place.
fmt:
	gofmt -w .

# Fail if anything is mis-formatted (prints offending files). Used by `make test`.
fmt-check:
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "gofmt needed on:"; echo "$$out"; exit 1; fi

# Fresh, race-checked run (-count=1 defeats the test cache).
race:
	go test -race -count=1 ./...

# Property/fuzz testing for a focused target, e.g.: make fuzz PKG=./internal/mathutil FUZZ=FuzzIsPrime
fuzz:
	go test -run=^$$ -fuzz=$(FUZZ) $(PKG)

cover:
	go test -cover ./...

tidy:
	go mod tidy
