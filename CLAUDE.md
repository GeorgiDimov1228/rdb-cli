# CLAUDE.md

RDB CLI is a **schema-driven, meta-programming CLI** for managing Radibase cloud infrastructure. Commands are dynamically generated from JSON form definitions (402 forms across 3 modules), supporting all cloud resources without hardcoding.

## Initialization

```bash
git submodule update --init --recursive
```

## Project Architecture

**Dynamic Command Generation**: CLI reads JSON forms from git submodules and generates commands at runtime.

**Form Inheritance**: Client forms inherit from parent forms using `array_replace_recursive()` logic.
- `client_vms.json` inherits from `vms.json`
- Implementation: `pkg/parser/json.go`

**Three Modules**:
- `rdb-common-resources` (68 forms): Users, roles, permissions
- `rdb-host-resources` (299 forms): VMs, databases, networks  
- `rdb-sell-resources` (35 forms): Billing, products

## Essential Commands

```bash
# Development
make dev                    # Clean + build + test
make build                  # Build with version injection
make test                   # Run tests
make test-coverage          # Test coverage

# Version management  
echo "1.0.2" > VERSION      # Update version
./rdb version               # Check version

# Submodules
git submodule update --init --recursive

# Debug
./rdb --debug <command>
export RDB_DEBUG=1
```

## Core Implementation

**Entry Point**: `cmd/root.go` - Loads config, generates commands dynamically
**Command Generator**: `pkg/generator/commands.go` - Meta-programming core
**Form Parser**: `pkg/parser/json.go` - JSON to Go structs with inheritance
**API Client**: `pkg/api/client.go` - Bearer token auth
**Module System**: `pkg/modules/rdb/module.go` - Resource mapping

## Configuration

**Required**:
```bash
export RDB_API_BEARER_TOKEN="your_token_here"
```

**Optional**:
```bash
export RDB_DEBUG=1
export RDB_OUTPUT_FORMAT="json"
export RDB_SSH_PUBLIC_KEY_PATH="~/.ssh/custom_key.pub"
```

**SSH Auto-detection**: `id_ed25519.pub` > `id_ecdsa.pub` > `id_rsa.pub` > `id_dsa.pub`

## Command Structure

```bash
rdb <resource> <action> [flags]
# Examples:
rdb client_vm create --hostname demo --ram 4096
rdb client_vm list --hostname "demo-server"
rdb client_vm delete 12345
```

## Key Files

```
cmd/root.go              # CLI framework + command generation
pkg/generator/commands.go # Meta-programming engine
pkg/parser/json.go       # Form inheritance logic
pkg/api/client.go        # HTTP client with Bearer auth
pkg/modules/rdb/module.go # Resource name mapping
pkg/formatter/output.go  # Table/JSON formatting
pkg/validation/validator.go # Field validation
```

## Testing

**Current Status**: Some tests failing due to API changes
**Coverage**: Config (92.2%), Formatter (95.7%), Validation (94.3%), API (86.3%)

```bash
make test-coverage-html  # Generate coverage report
```

## Troubleshooting

**Missing commands**: Check `git submodule status` and ensure forms loaded
**Auth errors**: Verify `RDB_API_BEARER_TOKEN` set correctly  
**Debug mode**: Use `--debug` flag to see HTTP requests/responses

## Version System

VERSION file contains single version number, injected at build time via ldflags. No runtime file reads.