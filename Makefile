# The recipes (clean's rm -rf too) name paths relative to the working
# folder, so they run only in this project's own, known by its go.mod: run
# from another one (make -f path/to/Makefile) they would act there. make -C
# works. go.mod is read relative to the working folder, so a path with
# spaces (or a symlinked Makefile) changes nothing.
ifneq ($(shell sed -n 's/^module //p' go.mod 2>/dev/null),github.com/duxweb/aula-starter)
  $(error run make in the project's folder (make -C path/to/aula-starter), not in $(CURDIR))
endif

# A tag may hold $, ( or `, which the shell lines below would run: the
# version keeps only what a version is spelled with.
VERSION ?= $(or $(shell git describe --tags --always --dirty 2>/dev/null | tr -cd 'A-Za-z0-9._+-'),dev)
# -s -w drop the symbol table and DWARF, trimpath keeps the build machine's
# paths out of the binary. main declares no version variable yet: once it
# does, stamp it here with -X main.version=$(VERSION).
LDFLAGS = -s -w
# Everything is pure Go, so every target cross-compiles.
TARGETS = darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64 windows/arm64
BIN     = aula-starter

.PHONY: build install run test cover fmt fmt-check vet release docker mysql postgres clean

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o $(BIN) .

install:
	CGO_ENABLED=0 go install -trimpath -ldflags="$(LDFLAGS)" .

# The app reads config/ and storage/ from AULA_ROOT (default: the working
# folder), so run it here: the installer writes config/database.toml and
# storage/aula.sqlite. AULA_ADDR sets the listen address (default :8080).
run:
	go run .

# What CI runs (.github/workflows/ci.yml), with the race detector.
test:
	go vet ./... && go test -race -count=1 ./...

cover:
	go test -count=1 -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out | tail -1

fmt:
	gofmt -w .

# CI fails on unformatted files rather than rewriting them.
fmt-check:
	@unformatted=$$(gofmt -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "Go files need formatting:" >&2; \
		echo "$$unformatted" >&2; \
		exit 1; \
	fi

vet:
	go vet ./...

# One static binary per target in dist/; Windows gets .exe.
release:
	@mkdir -p dist
	@for t in $(TARGETS); do \
		os=$${t%/*}; arch=$${t#*/}; ext=""; [ $$os = windows ] && ext=.exe; \
		echo "  $$os/$$arch"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags="$(LDFLAGS)" -o dist/$(BIN)-$$os-$$arch$$ext . || exit 1; \
	done

docker:
	docker build -t $(BIN):$(VERSION) .

# Start only the optional MySQL 8 container
mysql:
	docker compose --profile mysql up -d mysql

# Start only the optional PostgreSQL 16 container
postgres:
	docker compose --profile postgres up -d postgres

clean:
	rm -rf $(BIN) dist coverage.out
