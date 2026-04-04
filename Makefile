MODULE   := github.com/biao29/umeng-cli
VERSION  := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT   := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DATE     := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

LDFLAGS  := -s -w \
	-X $(MODULE)/internal/version.Version=$(VERSION) \
	-X $(MODULE)/internal/version.Commit=$(COMMIT) \
	-X $(MODULE)/internal/version.Date=$(DATE)

BUILD_FLAGS := -trimpath -ldflags "$(LDFLAGS)"

.PHONY: build install test vet fmt fmt-check tidy tidy-check replace-check release-check release release-dry clean sync-skill

build:
	go build $(BUILD_FLAGS) -o bin/umeng ./cmd/umeng

install:
	go install $(BUILD_FLAGS) ./cmd/umeng

test:
	go test ./... -count=1

vet:
	go vet ./...

fmt:
	gofmt -w .

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "Files need formatting:" && gofmt -l . && exit 1)

tidy:
	go mod tidy

tidy-check:
	@cp go.mod go.mod.bak && cp go.sum go.sum.bak && \
	trap 'mv -f go.mod.bak go.mod 2>/dev/null; mv -f go.sum.bak go.sum 2>/dev/null' EXIT && \
	go mod tidy && diff -q go.mod go.mod.bak > /dev/null && diff -q go.sum go.sum.bak > /dev/null || \
	(echo "go.mod/go.sum not tidy or tidy failed" && exit 1)

replace-check:
	@if grep -q '^replace' go.mod; then echo "ERROR: go.mod contains replace directives" && exit 1; fi

release-check: fmt-check vet tidy-check replace-check test

release:
	@test -n "$(V)" || (echo "Usage: make release V=v0.1.0" && exit 1)
	@scripts/release.sh $(V)

release-dry:
	goreleaser release --snapshot --clean

clean:
	rm -rf bin/

sync-skill:
	@ln -sf ../../skills/umeng/SKILL.md internal/skills/SKILL.md
	@echo "Skill synced"
