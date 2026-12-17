BINARY := jarvis
VERSION := $(shell cat VERSION)

.PHONY: build test vet fmt smoke install

build:
	go build -trimpath -ldflags "-X main.version=$(VERSION)" -o $(BINARY) ./cmd/jarvis

test:
	go test ./... -count=1

race:
	go test -race ./internal/ui/ ./internal/app/ -count=1

vet:
	go vet ./...

fmt:
	gofmt -l internal cmd && echo "(empty = clean)"

smoke: build
	@set -eu; data=$$(mktemp -d); trap 'rm -rf -- "$$data"' EXIT; \
	 JARVIS_DATA_DIR="$$data" ./$(BINARY) seed --pack=faang-dsa --force >/dev/null; \
	 JARVIS_DATA_DIR="$$data" ./$(BINARY) stats

install:
	go install ./cmd/jarvis
