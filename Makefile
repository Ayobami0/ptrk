PROJECT_NAME := ptrk

PREFIX ?= $(HOME)/.local
BIN_DIR := $(PREFIX)/bin
SHARE_DIR := $(PREFIX)/share/ptrk
CONFIG_DIR := $(HOME)/.ptrk

STORE_FILE := store.json
MAIN_GO_PKG := ./main.go

.PHONY: all build install clean

all: install

build: $(BIN_DIR)/$(PROJECT_NAME)

install: build $(CONFIG_DIR) $(SHARE_DIR)
	@echo "Installing config files..."
	@if [ ! -f "$(CONFIG_DIR)/config.toml" ]; then \
		cp .example.toml $(CONFIG_DIR)/config.toml; \
		echo "✔ Installed default config.toml"; \
	else \
		echo "✔ config.toml already exists, skipping"; \
	fi

	@cp stdlib.sh $(CONFIG_DIR)/stdlib.sh

	@if [ ! -f "$(SHARE_DIR)/$(STORE_FILE)" ]; then \
		touch $(SHARE_DIR)/$(STORE_FILE); \
		echo "✔ Created store file"; \
	else \
		echo "✔ Store file already exists, skipping"; \
	fi

	@echo ""
	@echo "✔ Installation complete"
	@echo ""
	@echo "Add this to your shell config:"
	@echo "  source $(CONFIG_DIR)/stdlib.sh"

$(BIN_DIR)/$(PROJECT_NAME): $(shell find . -name "*.go")
	@echo "Building Go executable..."
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(PROJECT_NAME) $(MAIN_GO_PKG)
	@echo "✔ Installed $(BIN_DIR)/$(PROJECT_NAME)"

$(SHARE_DIR):
	@mkdir -p $(SHARE_DIR)

$(CONFIG_DIR):
	@mkdir -p $(CONFIG_DIR)

clean:
	@echo "Cleaning build artifacts..."
	@rm -f $(BIN_DIR)/$(PROJECT_NAME)

