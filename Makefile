.PHONY: test vet build install site-dev site-build

BIN_DIR ?= $(HOME)/.local/bin

test:
	go test -count=1 ./packages/miwifi/...
	go test -count=1 ./apps/cli/...

vet:
	go vet ./packages/miwifi/...
	go vet ./apps/cli/...

build:
	go build -o bin/miwifi ./apps/cli/cmd/miwifi

install:
	mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/miwifi ./apps/cli/cmd/miwifi

site-dev:
	pnpm --dir apps/site dev

site-build:
	pnpm --dir apps/site build
