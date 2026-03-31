MODULE   := github.com/aspect-build/umeng-cli
VERSION  := $(shell git describe --tags --always 2>/dev/null || echo "dev")
COMMIT   := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DATE     := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

LDFLAGS  := -s -w \
	-X $(MODULE)/internal/version.Version=$(VERSION) \
	-X $(MODULE)/internal/version.Commit=$(COMMIT) \
	-X $(MODULE)/internal/version.Date=$(DATE)

.PHONY: build install test vet clean release-dry tag sync-skill

build:
	go build -ldflags "$(LDFLAGS)" -o bin/umeng ./cmd/umeng

install:
	go install -ldflags "$(LDFLAGS)" ./cmd/umeng

test:
	go test ./...

vet:
	go vet ./...

clean:
	rm -rf bin/

release-dry:
	goreleaser release --snapshot --clean

tag:
	@test -n "$(V)" || (echo "Usage: make tag V=0.1.0" && exit 1)
	git tag -a "v$(V)" -m "Release v$(V)"
	git push origin "v$(V)"

sync-skill:
	@ln -sf ../../skills/umeng/SKILL.md internal/skills/SKILL.md
	@echo "Skill synced"
