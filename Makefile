BINARY := jarvis
VERSION := $(shell rtk rg -o 'v[0-9.]+' internal/mcpsvc/server.go | head -1 | tr -d 'v')

.PHONY: build test vet fmt smoke install

build:
	go build -o $(BINARY) ./cmd/jarvis

test:
	go test ./... -count=1

race:
	go test -race ./internal/ui/ ./internal/app/ -count=1

vet:
	go vet ./...

fmt:
	gofmt -l internal cmd && echo "(empty = clean)"

smoke: build
	@JARVIS_DATA_DIR=/tmp/jarvis-smoke ./$(BINARY) seed --pack=faang-dsa --force >/dev/null && \
	 JARVIS_DATA_DIR=/tmp/jarvis-smoke ./$(BINARY) stats | head -3

install:
	go install ./cmd/jarvis
