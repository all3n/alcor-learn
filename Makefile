SHELL := /bin/sh
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
BUILD_TIME ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w -X github.com/all3n/alcor-learn/server/internal/buildinfo.Version=$(VERSION) -X github.com/all3n/alcor-learn/server/internal/buildinfo.Commit=$(COMMIT) -X github.com/all3n/alcor-learn/server/internal/buildinfo.BuildTime=$(BUILD_TIME)

.PHONY: gen test build clean dev-server dev-web deploy vendor-datasets

gen:
	pnpm -C web gen:api

test: gen
	cd server && go test ./...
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
