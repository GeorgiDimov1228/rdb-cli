# RDB CLI

> **Radibase AI-integrated infrastructure management platform: for  cloud infrastructure management**

Schema-driven CLI for managing VMs, databases, load balancers, and 400+ cloud resources. Zero hardcoded commands - everything generated from JSON definitions.

## ✨ Features

- **🚀 Zero Configuration**: Works with minimal setup
- **🔒 Secure Authentication**: Bearer token with multiple config options
- **📱 Cross-Platform**: Linux, macOS, Windows (WSL/Git Bash)
- **📊 Multiple Formats**: Table, JSON output, and comprehensive documentation generation
- **⚡ Fast & Lightweight**: Single 15MB binary, no dependencies
- **🔧 400+ Resources**: VMs, databases, networks, DNS, and more
- **🛡️ Permission-Based Filtering**: Shows only resources you have access to
- **📦 Infrastructure as Code**: Full lifecycle management (plan, apply, import, destroy)
- **🎯 Smart Name Resolution**: Use "ubuntu-22.04" instead of image ID 1
- **♻️ Import & Generate**: Import existing resources and generate YAML configs
- **🔄 Safe Operations**: Automatic rollback, state locking, dependency ordering
- **🔍 State Management**: Track resources with automatic backups
- **📚 Documentation Generation**: Auto-generate Markdown/HTML docs for any resource
- **🌐 OpenAPI/Swagger**: Interactive API explorer with live testing
- **🤖 AI Integration**: Enhanced MCP server with 10 smart tools for Claude Desktop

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

### Documentation Features
```bash
# Generate resource documentation
rdb docs generate --resource client_vm

# Start interactive Swagger UI
rdb openapi serve

# Configure AI assistant (Claude Desktop)
# Add to ~/Library/Application Support/Claude/claude_desktop_config.json
{
  "mcpServers": {
    "rdb-cli": {
      "command": "/usr/local/bin/rdb",
      "args": ["mcp", "serve"]
    }
  }
}
```

### Infrastructure as Code (IaC)
```bash
# Plan - Preview changes without applying
rdb iac plan infrastructure.yaml

# Apply - Create infrastructure from YAML
rdb iac apply infrastructure.yaml
rdb iac apply --dry-run infrastructure.yaml  # Preview mode
rdb iac apply --no-rollback infrastructure.yaml  # Disable auto-rollback (debugging)

# Import - Bring existing resources under IaC management
rdb iac import my-vm client_vm 12345
rdb iac import my-vm client_vm 12345 --generate-config > vm.yaml  # Also generate YAML

# Destroy - Remove infrastructure resources
rdb iac destroy infrastructure.yaml
rdb iac destroy infrastructure.yaml --force  # Skip confirmation

# Validate - Check configuration syntax
rdb iac validate infrastructure.yaml
```

Example YAML configuration with name resolution:
```yaml
resources:
  # Create a VM using human-readable names (not IDs)
  web-server:
    type: client_vm
    fields:
      hostname: web-01
      cloud_provider_id: radibase  # Resolves to ID 121
      cloud_region_id: sof         # Resolves to ID 631
      vpc_id: rdb                  # Resolves to ID 2
      ssh_key_id: my-key          # Resolves to your SSH key ID
      vm_image_id: ubuntu-22.04    # Resolves to image ID
      product_id: Z1-VM1-SOF1      # Resolves to product ID

  # Resources can reference each other
  app-network:
    type: client_net
    fields:
      name: app-network
      vpc_id: rdb  # External reference to existing VPC
```

See [examples/](tests/integration/fixtures/) for more complex scenarios.

## 📚 Documentation

- **[User Guide](USER.md)** - Complete usage guide for end users
- **[Quick Reference](docs/QUICK_REFERENCE.md)** - Command cheat sheet
- **[Infrastructure as Code](docs/IAC.md)** - YAML-based infrastructure management
- **[Documentation Features](docs/DOCUMENTATION.md)** - Generate docs, Swagger UI
- **[MCP/AI Integration](docs/MCP.md)** - Claude Desktop setup and AI assistant usage
- **[Architecture](docs/ARCHITECTURE.md)** - Technical implementation details  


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
