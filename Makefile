# Makefile - Wrapper for Taskfile.yml
# Use 'task' directly for full features, this provides common make targets

.PHONY: help dev-setup dev build test lint security ci clean kind-create kind-delete release

# Default target
help:
	@echo "Aegis - WAF-as-Code for Cloud-Native"
	@echo ""
	@echo "Primary tool: task (https://taskfile.dev)"
	@echo "Available make targets:"
	@echo "  make dev-setup      - Create kind cluster and load images"
	@echo "  make dev            - Start hot-reload dev loop"
	@echo "  make build          - Build all components"
	@echo "  make test           - Run all tests"
	@echo "  make lint           - Run all linters"
	@echo "  make security       - Run security scans"
	@echo "  make ci             - Full CI pipeline"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make kind-create    - Create kind cluster"
	@echo "  make kind-delete    - Delete kind cluster"
	@echo "  make release        - Build, sign, and publish release"

dev-setup:
	task dev-setup

dev:
	task dev

build:
	task build

test:
	task test

lint:
	task go-lint rust-clippy cel-lint

security:
	task security

ci:
	task ci

clean:
	task clean

kind-create:
	task kind-create

kind-delete:
	task kind-delete

release:
	task release

# Quick aliases
up: dev-setup
down: kind-delete
logs: 
	task dev-logs
shell:
	task dev-shell
bench:
	task bench