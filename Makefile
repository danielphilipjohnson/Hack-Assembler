.PHONY: test build lint

BIN_DIR := bin
BIN := $(BIN_DIR)/hack-assembler

test:
	go test -v ./...

build:
	mkdir -p $(BIN_DIR)
	GOOS=$(shell go env GOOS) GOARCH=$(shell go env GOARCH) go build -o $(BIN) ./

lint:
	@fmt_files=$$(gofmt -l .); \
	if [ -n "$$fmt_files" ]; then \
		echo "gofmt found files needing formatting:"; \
		echo "$$fmt_files"; \
		exit 1; \
	fi
	go vet ./...
