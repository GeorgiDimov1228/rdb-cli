# RDB CLI Makefile

.PHONY: build clean test test-verbose test-coverage test-coverage-report test-coverage-html install help

# Read version from VERSION file
VERSION := $(shell cat VERSION)

# Build the CLI binary
build:
	go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb .

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-linux-amd64 .
	GOOS=linux GOARCH=arm64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-linux-arm64 .
	GOOS=darwin GOARCH=amd64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-darwin-arm64 .
	GOOS=windows GOARCH=amd64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-windows-amd64.exe .
	GOOS=windows GOARCH=arm64 go build -ldflags "-X rdb-cli/cmd.version=$(VERSION)" -o rdb-windows-arm64.exe .

# Clean build artifacts
clean:
	rm -f rdb rdb-* rdb-cli rdb-cli-* test_load.go
	rm -f coverage.out coverage.html

# Run tests (fast, minimal output)
test:
	go test -count=1 ./pkg/...

# Run tests with verbose output
test-verbose:
	go test -count=1 -v ./pkg/...

# Run tests with code coverage
test-coverage:
	go test -count=1 -cover ./pkg/...

# Generate detailed coverage report
test-coverage-report:
	go test -count=1 -coverprofile=coverage.out ./pkg/...
	go tool cover -func=coverage.out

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
	@echo "  build-all            - Build for multiple platforms"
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