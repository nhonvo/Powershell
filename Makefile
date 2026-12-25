# ==============================================================================
# Antigravity Developer Suite - Master Makefile
# ==============================================================================

SHELL := /bin/bash
INSTALL_DIR ?= $(HOME)/.local/bin
DIST_WIN ?= ./dist/windows
# agybot elevated to the TOP (#1 Flagship Controller)
# Retired apps moved to DevTools Studio Web GUI: agymobile, agydocker, agyproj, agyollama, agyreview, agygit
APPS := agybot agyswitch agyterm agyx agyport
TOOLS := agyswarm

.PHONY: all build install test test-v clean windows help $(APPS) $(TOOLS) bot agybot switch term proxy agyx port agyport swarm agyswarm

all: install

help:
	@echo "=================================================================="
	@echo "⚡ Antigravity Developer Suite (Go Engine - 5 Apps + 1 Tool)"
	@echo "=================================================================="
	@echo "Usage:"
	@echo "  make build         Build all 5 Linux binaries to ./bin/"
	@echo "  make install       Build & install all binaries to $(INSTALL_DIR)"
	@echo "  make test          Run unit test suites across all applications"
	@echo "  make windows       Cross-compile Windows .exe binaries to $(DIST_WIN)"
	@echo "  make <app>         Build & install a single app (e.g. make bot)"
	@echo ""
	@echo "Flagship Application (#1):"
	@echo "  make bot           Build agybot     (Telegram Remote Controller & Project Daemon)"
	@echo ""
	@echo "Available Suite Applications:"
	@echo "  make switch        Build agyswitch  (Vault, Quota, Sessions)"
	@echo "  make term          Build agyterm    (Fonts, Prompt Themes)"
	@echo "  make proxy         Build agyx       (Master Proxy & Orchestrator)"
	@echo "  make port          Build agyport    (Port Manager, Kill Ports & RAM Leverage)"
	@echo ""
	@echo "Standalone Tools (tools/):"
	@echo "  make swarm         Build agyswarm   (Moved to tools/agyswarm · Sunset/Legacy)"
	@echo ""
	@echo "Web-Migrated Modules (DevTools Studio -> http://127.0.0.1:3200):"
	@echo "  Workspaces (/apps), Git (/git), Docker (/docker), Ollama (/mcp), Mobile (/), Review (/skills)"
	@echo "=================================================================="

# Test all apps
test:
	@for app in $(APPS); do 		echo "🧪 Testing $$app..."; 		(cd apps/$$app && go test ./...) || exit 1; 	done
	@echo "✔ All test suites passed!"

test-v:
	@for app in $(APPS); do 		echo "🧪 Verbose testing $$app..."; 		(cd apps/$$app && go test -v ./...) || exit 1; 	done

# Build locally into bin/
build:
	@mkdir -p ./bin
	@for app in $(APPS); do 		echo "🔨 Building $$app -> ./bin/$$app"; 		(cd apps/$$app && go build -o ../../bin/$$app .) || exit 1; 	done
	@echo "✔ Built all binaries to ./bin/"

# Build and install directly to ~/.local/bin/
install:
	@mkdir -p $(INSTALL_DIR)
	@for app in $(APPS); do 		echo "🚀 Installing $$app -> $(INSTALL_DIR)/$$app"; 		(cd apps/$$app && go build -o $(INSTALL_DIR)/$$app .) || exit 1; 	done
	@echo "✔ All 5 apps installed to $(INSTALL_DIR)/"

# Single-app build & install targets
switch:
	@mkdir -p $(INSTALL_DIR)
	@echo "🚀 Building & installing agyswitch..."
	@(cd apps/agyswitch && go test ./... && go build -o $(INSTALL_DIR)/agyswitch .)
	@echo "✔ Installed $(INSTALL_DIR)/agyswitch"

term:
	@mkdir -p $(INSTALL_DIR)
	@echo "🚀 Building & installing agyterm..."
	@(cd apps/agyterm && go test ./... && go build -o $(INSTALL_DIR)/agyterm .)
	@echo "✔ Installed $(INSTALL_DIR)/agyterm"

proxy:
	@mkdir -p $(INSTALL_DIR)
	@echo "🚀 Building & installing agyx..."
	@(cd apps/agyx && go test ./... && go build -o $(INSTALL_DIR)/agyx .)
	@echo "✔ Installed $(INSTALL_DIR)/agyx"

agyx: proxy

bot:
	@mkdir -p $(INSTALL_DIR)
	@echo "🚀 Building & installing agybot..."
	@(cd apps/agybot && go test ./... && go build -o $(INSTALL_DIR)/agybot .)
	@echo "✔ Installed $(INSTALL_DIR)/agybot"

agybot: bot

port:
	@mkdir -p $(INSTALL_DIR)
	@echo "🚀 Building & installing agyport..."
	@(cd apps/agyport && go test ./... && go build -o $(INSTALL_DIR)/agyport .)
	@echo "✔ Installed $(INSTALL_DIR)/agyport"

agyport: port

swarm:
	@mkdir -p $(INSTALL_DIR)
	@echo "🚀 Building & installing agyswarm (tools/agyswarm)..."
	@(cd tools/agyswarm && go test ./... && go build -o $(INSTALL_DIR)/agyswarm .)
	@echo "✔ Installed $(INSTALL_DIR)/agyswarm"

agyswarm: swarm

# Cross-compile for Windows
windows:
	@mkdir -p $(DIST_WIN)
	@for app in $(APPS); do 		echo "🪟 Cross-compiling $$app -> $(DIST_WIN)/$$app.exe"; 		(cd apps/$$app && GOOS=windows GOARCH=amd64 go build -o ../../$(DIST_WIN)/$$app.exe .) || exit 1; 	done
	@echo "✔ All Windows .exe binaries compiled to $(DIST_WIN)/"

clean:
	@rm -rf ./bin $(DIST_WIN)
	@echo "✔ Cleaned build artifacts."
