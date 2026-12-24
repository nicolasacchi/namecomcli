BINARY := namectl
MODULE := github.com/nicolasacchi/namecomcli
VERSION ?= dev
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE    := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)

.PHONY: build install test lint clean vet docs completions release snapshot

build:
	go build -ldflags '$(LDFLAGS)' -o $(BINARY) ./cmd/namectl

install:
	go install -ldflags '$(LDFLAGS)' ./cmd/namectl

test:
	go test ./... -v

test-integration:
	NAMECTL_INTEGRATION_TEST=1 go test ./... -v -tags integration

lint:
	golangci-lint run ./...

vet:
	go vet ./...

clean:
	rm -f $(BINARY)

docs:
	go run scripts/generate-docs.go

completions:
	@mkdir -p completions
	./$(BINARY) completion bash > completions/namectl.bash
	./$(BINARY) completion zsh > completions/_namectl
	./$(BINARY) completion fish > completions/namectl.fish

release:
	goreleaser release --clean

snapshot:
	goreleaser release --snapshot --clean
