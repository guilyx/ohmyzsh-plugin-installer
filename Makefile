.PHONY: build test install install-go uninstall run clean

BINARY := omzpi
# User-local install (default). Override: make install PREFIX=/usr/local
PREFIX ?= $(HOME)/.local
BINDIR := $(abspath $(PREFIX)/bin)

build:
	@mkdir -p bin
	go build -o bin/$(BINARY) ./cmd/omzpi

test:
	go test ./...

# Install to ~/.local/bin (or $(PREFIX)/bin) so the command is on PATH.
install: build
	@mkdir -p $(BINDIR)
	install -m 755 bin/$(BINARY) $(BINDIR)/$(BINARY)
	@echo "Installed $(BINARY) -> $(BINDIR)/$(BINARY)"
	@command -v $(BINARY) >/dev/null 2>&1 && echo "$(BINARY) is available in PATH." || \
		echo "Add to PATH: export PATH=\"$(BINDIR):\$$PATH\""

# Go toolchain install ( lands in $$(go env GOPATH)/bin — often not on PATH ).
install-go:
	go install ./cmd/omzpi
	@echo "Installed via go install -> $$(go env GOPATH)/bin/$(BINARY)"
	@echo "If not found, add: export PATH=\"$$(go env GOPATH)/bin:\$$PATH\""

uninstall:
	rm -f $(BINDIR)/$(BINARY)
	@echo "Removed $(BINDIR)/$(BINARY)"

run: build
	./bin/$(BINARY)

clean:
	rm -rf bin/
