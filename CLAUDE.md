# CLAUDE.md - RDB CLI Development Guide

## Project Overview

**RDB CLI** is a sophisticated, schema-driven command-line interface for managing Radibase cloud infrastructure. It's designed with a **zero-maintenance philosophy** where CLI commands are dynamically generated from JSON form definitions, enabling management of 400+ cloud resources without hardcoded commands.

### Key Characteristics
- **Schema-Driven Meta-Programming**: Commands generated from JSON forms, not hardcoded
- **Zero Maintenance**: New resources automatically generate new commands
- **Permission-Based Filtering**: Shows only resources users have access to
- **Multi-Module Architecture**: 3 resource modules (common, host, sell)
- **Cross-Platform**: Single 15MB binary for Linux, macOS, Windows

## Architecture Overview

### Core Design Pattern
```
JSON Forms → Parser → Module → Command Generator → Cobra CLI → API Client → Output Formatter
```

The CLI implements **true meta-programming** - code that generates code based on data schemas.

### Project Structure
```
rdb-cli/
├── main.go                 # Application entry point
├── VERSION                 # Single-source version (1.0.1)
├── Makefile               # Build system with multi-platform support
├── cmd/                   # CLI framework (Cobra-based)
│   ├── root.go           # Root command with dynamic generation
│   ├── docs.go           # Documentation generation commands
│   ├── test.go           # Testing commands
│   └── version.go        # Version command
├── pkg/                   # Core packages
│   ├── config/           # Multi-source config (YAML/env/defaults)
│   ├── parser/           # JSON schema parser (402 forms → Go structs)
│   ├── generator/        # Dynamic command generator (meta-programming)
│   ├── api/              # HTTP client (REST + Bearer auth)
│   ├── formatter/        # Output formatting (table/JSON)
│   ├── docs/             # Documentation generation system
│   ├── fields/           # Shared field utilities and smart examples
│   ├── interactive/      # Interactive field prompting system
│   ├── validation/       # Field validation engine
│   ├── iac/              # Infrastructure as Code (YAML-based)
│   └── modules/rdb/      # RDB-specific business logic
└── modules/rdb/          # Data layer (git submodules)
    ├── rdb-common-resources/  # 68 forms: users, roles, permissions
    ├── rdb-host-resources/    # 299 forms: VMs, databases, networks
    └── rdb-sell-resources/    # 35 forms: billing, products
```

## Key Components Deep Dive

### 1. Configuration System (`pkg/config/`)
**Multi-source configuration with intelligent defaults:**

```go
type Config struct {
    API        APIConfig        // Base URL, Bearer token
    Output     OutputConfig     // Format (table/json)
    SSH        SSHConfig        // Auto-detected SSH keys
    Debug      DebugConfig      // Debug mode settings
    MenuFilter MenuFilterConfig // Permission filtering
}
```

**Priority Chain**: CLI flags → Environment → YAML → Defaults

**SSH Auto-detection**: ed25519 → ecdsa → rsa → dsa (security-first ordering)

**Key Features**:
- Cross-platform SSH key detection
- Secure token handling (environment variables preferred)
- Permission filtering control
- Debug mode with multiple activation methods

### 2. Schema Parser (`pkg/parser/`)
**Transforms JSON forms into Go structs with inheritance:**

```go
type FormDefinition struct {
    Form         FormInfo              // Basic form metadata
    URLs         URLInfo               // API endpoints
    Model        ModelInfo             // Database model info
    FilterFields map[string]Field      // Search/filter fields
    ListFields   map[string]Field      // Table display fields
    EditFields   map[string]Field      // Creation/editing fields
    ViewFields   map[string]Field      // Detail view fields
    Actions      interface{}           // Custom actions
}
```

**Form Inheritance**: Implements PHP-style `array_replace_recursive()` logic
- `client_vms` inherits from `vms`
- `user_databases` inherits from `databases`
- Child forms can override or remove parent fields

### 3. Module System (`pkg/modules/rdb/`)
**Three-tier resource organization:**

```go
type Module struct {
    CommonFormDefinitions  map[string]*FormDefinition  // 68 forms
    HostFormDefinitions    map[string]*FormDefinition  // 299 forms
    SellFormDefinitions    map[string]*FormDefinition  // 35 forms
    MenuFilter             *MenuFilter                 // Permission system
}
```

**Resource Name Transformation**: Sophisticated pluralization logic
- `host_vms` → `vm`
- `companies` → `company`
- `client_databases` → `client_database`

### 4. Permission System (`pkg/modules/rdb/menu_filter.go`)
**Menu-based resource filtering with caching:**

- Fetches accessible menu items from `/common/menu_items/prepare_navigation`
- Maps menu codes to CLI resource names
- 15-minute intelligent caching with thread safety
- Graceful fallback when API calls fail
- Controlled via `--all` flag and `RDB_MENU_FILTER_ENABLED` environment variable

### 5. Command Generator (`pkg/generator/`)
**Meta-programming engine for dynamic command creation:**

```go
type CommandGenerator struct {
    ListGenerator    *subcommands.ListGenerator
    CreateGenerator  *subcommands.CreateGenerator
    ViewGenerator    *subcommands.ViewGenerator
    UpdateGenerator  *subcommands.UpdateGenerator
    DeleteGenerator  *subcommands.DeleteGenerator
    ActionsGenerator *subcommands.ActionsGenerator
}
```

**Dynamic Generation Process**:
1. Load form definitions from all modules
2. Transform form names to resource names
3. Generate standard CRUD subcommands
4. Add custom actions from JSON schemas
5. Apply permission filtering
6. Create help system with field introspection

### 6. API Client (`pkg/api/`)
**RESTful HTTP client with optimizations:**

```go
type Client struct {
    BaseURL     string
    BearerToken string
    HTTPClient  *http.Client
    Config      *config.Config
}
```

**Features**:
- Bearer token authentication
- HTTP/2 with connection pooling
- Request/response logging with token redaction
- Configurable timeouts (10s default)
- Debug logging with request/response details

### 7. Interactive System (`pkg/interactive/`)
**Smart field prompting with context awareness:**

- Dependent field resolution
- Smart partial matching for selections
- Real-time option fetching from APIs
- Context-aware field ordering
- Validation feedback

### 8. Documentation System (`pkg/docs/`)
**Template-based documentation generation:**

- Markdown and HTML output formats
- Smart example value generation
- Field categorization (required/optional)
- Human-readable validation descriptions
- Comprehensive resource documentation

### 9. Infrastructure as Code System (`pkg/iac/`)
**YAML-based infrastructure management:**

```go
type ResourceSpec struct {
    Type   string                 // Resource type (e.g., "client_vm")
    Name   string                 // Resource identifier
    Fields map[string]interface{} // Field values (supports name resolution)
}
```

**Key Features**:
- YAML-based infrastructure definitions
- Smart name-to-ID resolution for dependent resources
- Dependency-aware resource creation order
- Name resolution caching for performance
- Integration with existing form definitions

## Development Workflows

### Setup and Building
```bash
# Clone with submodules (essential!)
git clone https://git.radibase.com/devops/rdb-cli.git
cd rdb-cli
git submodule update --init --recursive

# Development build
make dev

# Multi-platform build
make build-all

# Version management
echo "1.0.2" > VERSION
make build  # Auto-injects version
./rdb version
```

### Testing Strategy
```bash
# Fast tests
make test

# Verbose tests
make test-verbose

# Coverage analysis
make test-coverage-html  # Generates coverage.html
```

**Test Coverage by Package**:
- API Package: 88.9%
- Config Package: 92.2%
- Formatter Package: 95.7%
- Modules/RDB Package: 92.3%
- Validation Package: 94.3%
- Parser Package: 36.2% (needs improvement)
- Generator Package: 66.2% (needs improvement)

### Configuration Management
```bash
# Environment variables (recommended)
export RDB_API_BEARER_TOKEN="your_token_here"
export RDB_API_BASE_URL="https://custom.radibase.com"
export RDB_OUTPUT_FORMAT="json"
export RDB_DEBUG=1
export RDB_MENU_FILTER_ENABLED=false

# Config file locations (priority order)
./config.yaml                      # Current directory
~/.rdb-cli/config.yaml             # User home (recommended)
```

### Adding New Resources
**Zero code changes required!** Just add JSON form definitions:

1. Create `new_resource.json` in appropriate module directory
2. Define form structure with fields and actions
3. Run `make build` - commands auto-generate
4. Test with `./rdb new_resource --help`

## Form Definition Schema

### Basic Structure
```json
{
    "form": {
        "code": "host_vms",
        "title": "Virtual Machines"
    },
    "item": {
        "code": "vm",
        "title": "Virtual Machine"
    },
    "urls": {
        "base": "/host/vms"
    },
    "edit_fields": {
        "hostname": {
            "code": "hostname",
            "title": "Host Name",
            "type": "text",
            "validation": "required|min:3|max:64"
        }
    },
    "actions": {
        "start_vm": {
            "code": "start_vm",
            "title": "Start VM",
            "type": "action",
            "confirm_string": "Are you sure you want to start this VM?"
        }
    }
}
```

### Field Types Supported
- `text`: Text input fields
- `textarea`: Multi-line text
- `email`: Email validation
- `url`: URL validation
- `number`: Numeric input
- `checkbox`: Boolean fields
- `select`: Dropdown selections
- `password`: Secure input

### Validation Rules
- `required`: Field is mandatory
- `min:n`: Minimum length/value
- `max:n`: Maximum length/value
- `email`: Email format validation
- `url`: URL format validation
- `numeric`: Numeric value validation

## Permission System

### Menu-Based Filtering
```bash
# Show only accessible resources (default, secure)
rdb --help

# Show all resources (bypass permissions)
rdb --all --help

# Control via environment
export RDB_MENU_FILTER_ENABLED=false  # Disable
export RDB_MENU_FILTER_ENABLED=true   # Enable
```

### Debug Permission Loading
```bash
rdb --debug --help  # Shows detailed permission API calls
```

## CLI Usage Patterns

### Discovery
```bash
rdb --help                     # Filtered by permissions
rdb --all --help               # All 400+ resources
rdb client_vm --help           # VM operations
rdb client_vm --help --verbose # All actions & fields
rdb docs generate --resource vm # Comprehensive docs
```

### Resource Management
```bash
# List (ID is always first column)
rdb client_vm list
rdb client_vm list --hostname "web-01"

# Operations (use ID from first column)
rdb client_vm view 34643
rdb client_vm update 34643 --hostname "new-name"
rdb client_vm start_vm 34643
```

### Interactive Creation
```bash
# Guided prompts with smart matching
rdb client_vm create --interactive

# Smart partial matching examples:
# VPC: "netherlands" → matches "RDB Netherlands"
# Image: "ubuntu 24" → matches "Ubuntu 24.04"
# Region: "amsterdam" → matches first Amsterdam option
```

### Automation & Scripting
```bash
# JSON output for automation
rdb client_vm list --output json

# Store ID for reuse
VM_ID=$(rdb client_vm list --hostname "web-01" --output json | jq -r '.data[].id')
rdb client_vm start_vm $VM_ID
```

### Infrastructure as Code (IaC)
```bash
# Define infrastructure in YAML
cat > infrastructure.yaml << 'EOF'
resources:
  my-vpc:
    type: vpc
    fields:
      name: production-vpc
      code: prod-vpc
      active: true
      
  web-server:
    type: client_vm
    fields:
      hostname: web-01
      cloud_provider_id: radibase  # Uses name resolution
      cloud_region_id: sof         # Resolves to actual ID
      vpc_id: my-vpc              # References other resource
EOF

# Validate and deploy infrastructure
rdb iac validate infrastructure.yaml
rdb iac apply infrastructure.yaml

# Check examples directory for more complex scenarios
ls examples/
```

## Architecture Patterns

### Meta-Programming Pattern
The CLI doesn't know specific resources. Instead:
1. Reads schemas (JSON forms)
2. Generates commands dynamically
3. Maps CLI flags to API parameters
4. Formats responses using schema fields

### Zero Maintenance Philosophy
When schemas change, CLI automatically adapts:
- New resource → New CLI commands
- New field → New CLI flags
- Field renamed → CLI updates automatically

### Strategy Pattern Implementation
```go
// Output formatting
type OutputFormatter interface {
    Format(data interface{}) error
}

// Multiple implementations
type TableFormatter struct{}
type JSONFormatter struct{}
```

### Chain of Responsibility
```go
// Configuration loading
config := getDefaults()
config = applyYAMLConfig(config)
config = applyEnvironmentConfig(config)
config = applyCLIFlags(config)
```

## Performance Characteristics

- **Startup Time**: ~10ms (form caching)
- **Binary Size**: ~15MB (single binary)
- **Memory Usage**: ~20MB (cached form definitions)
- **Network**: HTTP/2 with connection pooling
- **Form Caching**: 15-minute intelligent cache with modification time validation

## Error Handling Strategy

**Graceful degradation approach**:
- Forms fail → Show warning, provide basic commands
- API unreachable → Clear error with suggestions
- Auth failure → Token setup instructions
- Missing SSH keys → Auto-generation guidance
- Menu items API fails → Show all resources with warning

## Future Architecture Considerations

### Multi-Provider Support
```
pkg/modules/
├── rdb/        # Current implementation
├── aws/        # Future AWS support
└── gcp/        # Future GCP support
```

### Lazy Loading Enhancement
- On-demand form loading for specific resources
- Reduced startup time for large form sets
- Intelligent preloading based on usage patterns

## Common Development Tasks

### Adding Field Validation
1. Update JSON form definition with validation rules
2. Add validation logic in `pkg/validation/validator.go`
3. Update field processing in `pkg/fields/validation.go`

### Adding New Action Types
1. Define action in JSON form
2. Add handler in `pkg/generator/subcommands/actions.go`
3. Update API client methods if needed

### Improving Help System
1. Update templates in `pkg/docs/templates/`
2. Modify help generator in `pkg/generator/help/`
3. Add field categorization logic in `pkg/fields/`

### Debugging Tips
```bash
# Full debug mode
export RDB_DEBUG=1
rdb --debug client_vm list

# Test form parsing
rdb client_vm --verbose  # Shows all fields and actions

# Check permissions
rdb --debug --help  # Shows permission loading details

# Debug IaC operations
rdb iac validate infrastructure.yaml --debug  # Shows name resolution
rdb iac apply infrastructure.yaml --debug     # Shows creation order
```

## Security Considerations

- **Token Security**: Always use environment variables for bearer tokens
- **Permission Filtering**: Enabled by default, requires `--all` to bypass
- **Request Logging**: Tokens are redacted in debug output
- **SSH Key Auto-detection**: Prefers newer, more secure key types (ed25519)

## Contributing Guidelines

1. **Zero Hardcoding**: Never hardcode resource-specific logic
2. **Schema-First**: Changes should be driven by JSON form definitions
3. **Backward Compatibility**: Maintain support for existing form structures
4. **Test Coverage**: Aim for >90% coverage on new code
5. **Documentation**: Update help templates for user-facing changes

This architecture enables **zero-maintenance scalability** - new resources require no code changes, only JSON form definitions. The meta-programming approach ensures the CLI evolves automatically as the API and resource schemas evolve.