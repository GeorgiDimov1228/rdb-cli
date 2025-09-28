# RDB CLI Makefile

.PHONY: build clean test test-verbose test-coverage test-coverage-report test-coverage-html install help

# Read version from VERSION file
VERSION := $(shell cat VERSION)

# Build the CLI binary
build:
	go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb .

# Build for release (only platforms that get uploaded)
build-release:
	# Linux distributions
	GOOS=linux GOARCH=amd64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-linux-amd64 .
	GOOS=linux GOARCH=arm64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-linux-arm64 .
	# macOS distributions
	GOOS=darwin GOARCH=amd64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-darwin-arm64 .
	# Windows distributions
	GOOS=windows GOARCH=amd64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-windows-amd64.exe .

# Build for multiple platforms (all supported)
build-all:
	# Linux distributions
	GOOS=linux GOARCH=amd64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-linux-amd64 .
	GOOS=linux GOARCH=arm64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-linux-arm64 .
	GOOS=linux GOARCH=386 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-linux-386 .
	GOOS=linux GOARCH=arm go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-linux-arm .
	# macOS distributions
	GOOS=darwin GOARCH=amd64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-darwin-arm64 .
	# Windows distributions
	GOOS=windows GOARCH=amd64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-windows-amd64.exe .
	GOOS=windows GOARCH=arm64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-windows-arm64.exe .
	GOOS=windows GOARCH=386 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-windows-386.exe .
	# FreeBSD distributions
	GOOS=freebsd GOARCH=amd64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-freebsd-amd64 .
	GOOS=freebsd GOARCH=arm64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-freebsd-arm64 .
	# OpenBSD distributions
	GOOS=openbsd GOARCH=amd64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-openbsd-amd64 .
	GOOS=openbsd GOARCH=arm64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-openbsd-arm64 .
	# NetBSD distributions
	GOOS=netbsd GOARCH=amd64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-netbsd-amd64 .
	GOOS=netbsd GOARCH=arm64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-netbsd-arm64 .

# Clean build artifacts
clean:
	rm -f rdb rdb-* rdb-cli rdb-cli-* test_load.go
	rm -f coverage.out coverage.html
	rm -f release-*.tar.gz
	rm -rf release-v*/

# Run tests (fast, minimal output)
test:
	go test -count=1 -timeout 60s -p 1 ./pkg/...

# Run tests with verbose output
test-verbose:
	go test -count=1 -timeout 60s -v ./pkg/...

# Run tests with code coverage
test-coverage:
	go test -count=1 -timeout 60s -cover ./pkg/...

# Generate detailed coverage report
test-coverage-report:
	go test -count=1 -coverprofile=coverage.out ./pkg/...
	go tool cover -func=coverage.out

# Integration tests
integration-test:
	@echo "Running integration tests..."
	@chmod +x tests/integration/*.sh
	@cd tests/integration && ./integration_test.sh

# IaC-specific integration tests
test-iac:
	@echo "Running IaC integration tests..."
	@chmod +x tests/integration/*.sh
	@cd tests/integration && ./integration_test.sh --iac-only

# CLI integration tests
test-cli:
	@echo "Running CLI integration tests..."
	@chmod +x tests/integration/*.sh
	@cd tests/integration && ./integration_test.sh --cli-only

# Integration tests with mock server
test-with-mock:
	@echo "Running integration tests with mock server..."
	@chmod +x tests/integration/*.sh
	@cd tests/integration && ./integration_test.sh --with-mock

# Full test suite (unit + integration)
test-all: test integration-test

# Test with coverage and integration
test-full-coverage: test-coverage-report integration-test

# Generate HTML coverage report 
test-coverage-html:
	go test -count=1 -coverprofile=coverage.out ./pkg/...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Install dependencies
deps:
	go mod download
	go mod tidy

# Install the CLI to GOPATH/bin
install: build
	go install .

# Show help
help:
	@echo "Available targets:"
	@echo "  build                - Build the CLI binary"
	@echo "  build-release        - Build only platforms used in releases (5 binaries)"
	@echo "  build-all            - Build for all supported platforms (15 binaries)"
	@echo "  clean                - Clean build artifacts and coverage files"
	@echo "  test                 - Run tests (fast, minimal output)"
	@echo "  test-verbose         - Run tests with verbose output"
	@echo "  test-coverage        - Run tests with code coverage summary"
	@echo "  test-coverage-report - Run tests with detailed coverage report"
	@echo "  test-coverage-html   - Generate HTML coverage report (coverage.html)"
	@echo "  deps                 - Install and tidy dependencies"
	@echo "  install              - Install to GOPATH/bin"
	@echo "  help                 - Show this help"

# Default target
all: deps build

# Quick development cycle
dev: clean build
	./rdb test