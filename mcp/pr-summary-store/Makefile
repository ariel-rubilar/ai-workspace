BIN     := pr-summary-store
BINDIR  := $(or $(HOME),$(CURDIR))/.local/bin

.DEFAULT_GOAL := help

.PHONY: run test build install clean help

help:           ## show available targets
	@grep -E '^[a-zA-Z_-]+:.*##' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  %-12s %s\n", $$1, $$2}'

run:            ## run the server locally (stdio)
	go run .

test:           ## run tests
	go test ./...

build:          ## build binary in the repo
	go build -o $(BIN) .

install:        ## build and copy binary to bin directory
	mkdir -p $(BINDIR)
	go build -o $(BINDIR)/$(BIN) .

clean:          ## remove local and installed binaries
	rm -f $(BIN) $(BINDIR)/$(BIN)
