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
	@test -z "`find . -type f -name '*.go' -exec gofmt -l {} +`" || { echo "Go files need gofmt"; find . -type f -name '*.go' -exec gofmt -d {} +; exit 1; }

vet:
	$(GO) vet ./...

build:
	$(GO) build ./...

bench:
	$(GO) test -run '^$$' -bench . -benchmem ./...

install-gomobile:
	$(GO) install golang.org/x/mobile/cmd/gomobile@$(GOMOBILE_VERSION)
