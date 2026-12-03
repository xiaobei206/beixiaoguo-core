GO ?= go
GOMOBILE_VERSION := v0.0.0-20261202152028-1141fba19917

.PHONY: test test-go test-race lint fmt-check vet build bench install-gomobile

test: test-go

test-go:
	$(GO) test -count=1 ./...

test-race:
	$(GO) test -race -count=1 ./...

lint: fmt-check vet

fmt-check:
	@files="$(gofmt -l $(find . -type f -name '*.go' ) )"; \
	if [ -n "$$files" ]; then \
	  echo "Go files need gofmt:"; \
	  echo "$$files"; \
	  for file in $$files; do gofmt -d "$$file"; done; \
	  exit 1; \
	fi

vet:
	$(GO) vet ./...

build:
	$(GO) build ./...

bench:
	$(GO) test -run '^$$' -bench . -benchmem ./...

install-gomobile:
	$(GO) install golang.org/x/mobile/cmd/gomobile@$(GOMOBILE_VERSION)
