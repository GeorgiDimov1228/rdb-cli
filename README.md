# RDB CLI

> **Command-line interface for Radibase cloud infrastructure management**

Schema-driven CLI for managing VMs, databases, load balancers, and 400+ cloud resources. Zero hardcoded commands - everything generated from JSON definitions.

## ✨ Features

- **🚀 Zero Configuration**: Works with minimal setup
- **🔒 Secure Authentication**: Bearer token with multiple config options
- **📱 Cross-Platform**: Linux, macOS, Windows (WSL/Git Bash)
- **📊 Multiple Formats**: Table, JSON output, and comprehensive documentation generation
- **⚡ Fast & Lightweight**: Single 15MB binary, no dependencies
- **🔧 400+ Resources**: VMs, databases, networks, DNS, and more
- **🛡️ Permission-Based Filtering**: Shows only resources you have access to

## 🚀 Quick Start

### Installation
```bash
# Download binary
curl -L https://git.radibase.com/devops/rdb-cli/-/releases -o rdb
chmod +x rdb && sudo mv rdb /usr/local/bin/

# Build from source
git clone https://git.radibase.com/devops/rdb-cli.git
git submodule update --init --recursive  # Essential for command generation
cd rdb-cli && make build
```

### Basic Usage
```bash
# Authentication
export RDB_API_BEARER_TOKEN="your_token_here"

# List resources
rdb vm list
rdb database list

# Create resources
rdb vm create --interactive
```

## 📚 Documentation

- **[User Guide](USER.md)** - Complete usage guide for end users
- **[Architecture](docs/ARCHITECTURE.md)** - Technical implementation details  
- **[Performance Optimization](PERFORMANCE_OPTIMIZATION.md)** - Performance analysis and improvements

## 🔧 For Developers

### Development Setup
```bash
git clone https://git.radibase.com/devops/rdb-cli.git
cd rdb-cli
git submodule update --init --recursive  # Essential for command generation
make dev
```

### Build Commands
```bash
make build                  # Build with version injection
make build-all             # Multi-platform builds
make test                  # Run tests
make test-coverage         # Coverage summary  
make test-coverage-html    # HTML coverage report
make clean                 # Clean artifacts
```

### Environment Variables
```bash
# Required
export RDB_API_BEARER_TOKEN="your_token_here"

# Optional (Development) # they have defualt values
export RDB_API_BASE_URL="https://custom.radibase.com"
export RDB_OUTPUT_FORMAT="json"
export RDB_DEBUG=1
export RDB_MENU_FILTER_ENABLED=false  # Show all resources
```

### Common Issues
```bash
# Commands missing after git pull
git submodule update --init --recursive && make build

# Debug API issues
rdb --debug vm list  # See full HTTP request/response

# Performance testing
export RDB_MENU_FILTER_ENABLED=false        # Skip permission checks
```

## 🏗️ Architecture

**Schema-Driven Meta-Programming**: CLI commands are dynamically generated from 403 JSON form definitions across 3 modules:

- `rdb-common-resources` (68 forms): Users, roles, permissions
- `rdb-host-resources` (299 forms): VMs, databases, networks  
- `rdb-sell-resources` (35 forms): Billing, products

**Zero Maintenance Philosophy**: New cloud resources automatically generate new CLI commands without code changes.

**Key Design Patterns**:
- Meta-programming: Code generates code from data schemas
- Permission-based filtering: Shows only accessible resources
- Form inheritance: Complex JSON merging for resource variants
- Build-time optimizations: Version injection and form caching

For detailed technical implementation, see **[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)**.

## 🚀 Performance

Current performance characteristics:
- **Startup time**: ~1-2 seconds (form parsing + API calls)
- **Binary size**: ~15MB (single binary, no dependencies)
- **Memory usage**: ~20MB (cached form definitions)

For optimization strategies and performance analysis, see **[PERFORMANCE_OPTIMIZATION.md](PERFORMANCE_OPTIMIZATION.md)**.

## 📋 Testing

```bash
make test                    # Run all tests
make test-coverage          # Coverage summary
make test-coverage-html     # HTML coverage report
```

**Test Structure**:
- Unit tests: `pkg/*/test.go`
- Integration tests: `pkg/generator/integration_test.go`
- Comprehensive tests: `pkg/*/*comprehensive_test.go`

## 🤝 Contributing

1. **Prerequisites**: Go 1.24+, git submodules initialized
2. **Development**: Use `make dev` for quick development cycle
3. **Testing**: Ensure `make test` passes before submitting
4. **Architecture**: Follow existing patterns in `pkg/` structure

The codebase uses sophisticated meta-programming - see **[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)** to understand the design before contributing.
