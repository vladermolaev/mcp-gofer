BINARY  := mcp-gofer
BINDIR  ?= $(HOME)/.local/bin

.PHONY: build install uninstall clean

build:
	go build -ldflags="-s -w" -o $(BINARY) .

install: build
	install -m 755 $(BINARY) $(BINDIR)/$(BINARY)
	@echo "Installed to $(BINDIR)/$(BINARY)"
	@echo "Update ~/.claude/mcp.json to use: $(BINDIR)/$(BINARY)"

uninstall:
	rm -f $(BINDIR)/$(BINARY)

clean:
	rm -f $(BINARY)
