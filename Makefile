SHELL := /bin/sh
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
BUILD_TIME ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w -X github.com/all3n/alcor-learn/server/internal/buildinfo.Version=$(VERSION) -X github.com/all3n/alcor-learn/server/internal/buildinfo.Commit=$(COMMIT) -X github.com/all3n/alcor-learn/server/internal/buildinfo.BuildTime=$(BUILD_TIME)

# `go run pkg@version` does not inherit the module toolchain, so GOTOOLCHAIN pins it explicitly.
GOFMT := $$(go env GOROOT)/bin/gofmt
GOLANGCI_LINT ?= GOTOOLCHAIN=$$(go env GOVERSION) go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
GOVULNCHECK ?= GOTOOLCHAIN=$$(go env GOVERSION) go run golang.org/x/vuln/cmd/govulncheck@latest

.PHONY: gen test test-web lint vulncheck build clean dev-server dev-web deploy vendor-datasets

gen:
	pnpm -C web gen:api

test: gen
	cd server && go test ./...
	$(MAKE) test-web

test-web:
	pnpm -C web typecheck
	pnpm -C web test:dashboard
	pnpm -C web test:profile-age
	pnpm -C web test:ai-report
	pnpm -C web test:knowledge
	pnpm -C web test:study-plan
	pnpm -C web test:pronunciation
	pnpm -C web test:vocab-books
	pnpm -C web test:textbooks
	pnpm -C web test:english-1000h

lint:
	cd server && go vet ./...
	cd server && out=$$($(GOFMT) -l .); test -z "$$out" || { echo "gofmt required: $$out"; exit 1; }
	cd server && $(GOLANGCI_LINT) run ./...

vulncheck:
	cd server && $(GOVULNCHECK) ./...

build: clean
	pnpm -C web install --frozen-lockfile
	pnpm -C web build
	mkdir -p server/internal/webui/dist bin
	cp -R web/dist/. server/internal/webui/dist/
	cd server && CGO_ENABLED=0 go build -trimpath -ldflags '$(LDFLAGS)' -o ../bin/alcor ./cmd/alcor

clean:
	rm -rf bin web/dist server/internal/webui/dist
	mkdir -p server/internal/webui/dist
	touch server/internal/webui/dist/.keep

dev-server:
	cd server && go run ./cmd/alcor serve

dev-web:
	pnpm -C web dev

deploy:
	./scripts/deploy.sh

vendor-datasets:
	./scripts/sync-vendor-datasets.sh
