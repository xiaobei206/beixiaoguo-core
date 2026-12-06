GO ?= go
GOMOBILE_VERSION := v0.0.0-20261202152028-1141fba19917

.PHONY: test test-go test-sign-v3-golden test-race test-release-preflight check-dependency-license-inventory test-dependency-license-inventory check-public-api-baseline test-public-api-baseline build-third-party-notices test-third-party-notices lint fmt-check vet build bench install-gomobile mobile-bind-android mobile-bind-ios

test: test-go

test-go: test-sign-v3-golden
	$(GO) test -count=1 ./...

test-sign-v3-golden:
	python3 internal/v103sign/testdata/sign_v3_golden.py --check

test-release-preflight:
	bash scripts/release-preflight-test.sh

check-dependency-license-inventory:
	bash scripts/check-dependency-license-inventory.sh

test-dependency-license-inventory:
	bash scripts/check-dependency-license-inventory-test.sh

check-public-api-baseline:
	bash scripts/check-public-api-baseline.sh $(API_FILE)

test-public-api-baseline:
	bash scripts/check-public-api-baseline-test.sh

build-third-party-notices:
	bash scripts/build-third-party-notices.sh build/THIRD_PARTY_NOTICES.txt

test-third-party-notices:
	bash scripts/build-third-party-notices-test.sh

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
	$(GO) mod download
	$(GO) mod verify
	$(GO) list golang.org/x/mobile/bind
	$(GO) install golang.org/x/mobile/cmd/gomobile@$(GOMOBILE_VERSION)
	$(GO) install golang.org/x/mobile/cmd/gobind@$(GOMOBILE_VERSION)

mobile-bind-android:
	mkdir -p build
	gomobile bind -target=android/arm,android/arm64 -androidapi 21 -javapkg com.xiaobei206.beixiaoguo -o build/beixiaoguo-core.aar ./bindings/mobile

mobile-bind-ios:
	mkdir -p build
	gomobile bind -target=ios -iosversion 13.0 -o build/BeixiaoguoCore.xcframework ./bindings/mobile
