BINARY_NAME := transit-efa-mcp
INSTALL_DIR := $(HOME)/.local/bin

.PHONY: all build install uninstall clean mcp-install

all: build

build:
	go build -o $(BINARY_NAME) .

install: build
	@mkdir -p $(INSTALL_DIR)
	cp $(BINARY_NAME) $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "Installed $(BINARY_NAME) to $(INSTALL_DIR)"

uninstall:
	rm -f $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "Removed $(BINARY_NAME) from $(INSTALL_DIR)"

clean:
	rm -f $(BINARY_NAME)

mcp-install: install
	@echo ""
	@echo "To add transit-efa to Claude Code, add this to your ~/.claude.json:"
	@echo ""
	@echo '  "mcpServers": {'
	@echo '    "transit-efa": {'
	@echo '      "command": "$(INSTALL_DIR)/$(BINARY_NAME)"'
	@echo '    }'
	@echo '  }'
	@echo ""
	@echo "Or run: claude mcp add transit-efa $(INSTALL_DIR)/$(BINARY_NAME)"
	@echo ""
