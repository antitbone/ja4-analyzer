# Top-level Makefile for JA3/JA4 Analyzer

.PHONY: all build test clean install rpm docs

# Default target
all: build

# Build the application
build:
	go build -o ja4-analyzer ./cmd/ja4-analyzer/

# Run tests
test:
	go test ./...

# Run tests with verbose output
test-verbose:
	go test -v ./...

# Build for different platforms using scripts
build-amd64:
	./scripts/build_amd64.sh

build-native:
	./scripts/build_native.sh

build-multi:
	./scripts/build.sh

# Build RPM package
build-rpm:
	cd deployments/rpm && make rpm

# Install development dependencies
install-deps:
	go mod tidy

# Clean build artifacts
clean:
	rm -rf bin/
	go clean

# Run vulnerability scan
vuln-scan:
	go install golang.org/x/vuln/cmd/govulncheck@latest
	$(GOPATH)/bin/govulncheck ./...

# Run all tests
check: test build

# Install the binary locally (for development)
install:
	go install ./cmd/ja4-analyzer/

help:
	@echo "Available targets:"
	@echo "  all          - Build the application (default)"
	@echo "  build        - Build the application"
	@echo "  test         - Run all tests"
	@echo "  test-verbose - Run all tests with verbose output"
	@echo "  build-amd64  - Build for AMD64 Linux"
	@echo "  build-native - Build for native architecture"
	@echo "  build-multi  - Build for multiple platforms"
	@echo "  build-rpm    - Build RPM package"
	@echo "  install-deps - Install dependencies"
	@echo "  clean        - Clean build artifacts"
	@echo "  vuln-scan    - Run vulnerability scan"
	@echo "  check        - Run tests and build"
	@echo "  install      - Install binary locally"
	@echo "  help         - Show this help"