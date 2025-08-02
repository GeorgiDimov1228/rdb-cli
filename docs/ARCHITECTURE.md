# RDB CLI Architecture Guide

## Core Design

**Schema-Driven Meta-Programming**: Dynamically generates CLI commands from JSON form definitions. Zero hardcoded resources.

**Design Principles**:
1. JSON forms define CLI behavior
2. New resources require no code changes  
3. Meta-programming generates code from data
4. Modular architecture with clean separation

## Project Structure

```
rdb-cli/
├── VERSION                 # Single source version (build-time injection)
├── cmd/                    # CLI framework (Cobra)
├── pkg/                    # Core packages
│   ├── config/            # Multi-source config (YAML/env/defaults)
│   ├── parser/            # JSON schema parser (402 forms → Go structs)
│   ├── generator/         # Dynamic command generator (meta-programming)
│   ├── api/               # HTTP client (REST + Bearer auth)
│   ├── formatter/         # Output formatting (table/JSON)
│   ├── docs/              # Documentation generation system
│   └── fields/            # Shared field utilities and smart examples
└── modules/rdb/           # Data layer (git submodules)
    ├── rdb-common-resources/  # 68 forms
    ├── rdb-host-resources/    # 299 forms  
    └── rdb-sell-resources/    # 35 forms
```

## Implementation Flow

```
JSON Forms → Parser → Module → Command Generator → Cobra CLI → API Client → Output Formatter
                     ↘         ↘
                      Fields    Documentation
                      Utils     System
```

```mermaid
graph TD
    A[JSON Forms] --> B[Parser]
    B --> C[Module]
    C --> D[Command Generator]
    C --> L[Fields Utils]
    C --> M[Documentation System]
    D --> E[Cobra CLI]
    E --> F[API Client]
    F --> G[Output Formatter]
    G --> H[User]
    M --> N[Markdown/HTML Docs]
    
    I[Config YAML] --> C
    J[Environment] --> C
    K[CLI Flags] --> E
```


## Key Components

### 1. Configuration System (`pkg/config/`)
**Multi-source with intelligent defaults:**
- Priority: CLI flags → Environment → YAML → Defaults
- SSH auto-detection: ed25519 → ecdsa → rsa → dsa
- Cross-platform support
- Security: Separates secrets from config
- **Permission filtering priority**: `--all` flag → `RDB_MENU_FILTER_ENABLED` env → default (`true`)

### 2. Schema Parser (`pkg/parser/`)
**Transforms JSON forms into Go structs:**
- Form inheritance using `array_replace_recursive()` logic
- Graceful error handling for malformed JSON
- Schema validation with helpful errors

### 3. Command Generator (`pkg/generator/`)
**Meta-programming engine:**
- Dynamic command creation from JSON schemas
- Standard CRUD operations (list, view, create, update, delete)
- Dynamic flag generation based on field types
- Custom actions from JSON schema definitions

### 4. API Layer (`pkg/api/`)
**RESTful HTTP client:**
- Bearer token authentication
- Standard CRUD operations
- Request/response logging with token redaction

### 5. Output Formatter (`pkg/formatter/`)
**Schema-aware formatting:**
- JSON and table output modes
- Dynamic headers from schema
- Dynamic rows from API data

### 6. Documentation System (`pkg/docs/`)
**Template-based documentation generation:**
- Markdown and HTML output formats
- Smart example value generation with context awareness
- Human-readable validation descriptions
- Template engine with custom helper functions
- Comprehensive field categorization and organization

### 7. Field Utilities (`pkg/fields/`)
**Shared field processing logic:**
- Field categorization (required vs optional)
- Smart example generation based on field context
- Action confirmation handling
- Human-readable validation parsing

### 8. Module System (`pkg/modules/rdb/`)
**Domain-specific business logic:**
- Resource name transformations (`host_vms` → `vm`)
- Form definition caching
- RDB-specific naming conventions
- **Menu-based permission filtering** with API integration and caching

### 9. Permission System (`pkg/modules/rdb/menu_filter.go`)
**Menu-based resource filtering:**
- Fetches accessible menu items from `/common/menu_items/prepare_navigation` API
- Maps menu item codes to CLI resource names (`host_vms` → `vms`)
- 15-minute caching for performance optimization
- Thread-safe with mutex protection
- Graceful fallback when API calls fail
- Supports both old flat array and new grouped data formats

## Design Patterns

### Meta-Programming Pattern
CLI doesn't know specific resources. Instead it:
1. Reads schemas (JSON forms)
2. Generates commands dynamically
3. Maps CLI flags to API parameters
4. Formats responses using schema fields

### Zero Maintenance Philosophy
When schemas change, CLI automatically adapts:
- New resource → New CLI commands
- New field → New CLI flags  
- Field renamed → CLI updates automatically

### Version Management
**Build-time injection for zero runtime overhead:**
- VERSION file contains version number
- Makefile injects via ldflags during build
- No runtime file reads, compiled into binary

### Debug Configuration
**Multiple activation methods:**
- CLI flag: `--debug`
- Environment: `RDB_DEBUG=1`
- YAML config: `debug.enabled: true`

### Permission Filtering Configuration
**Multiple control methods (in priority order):**
1. CLI flag: `--all` (always shows all resources)
2. Environment: `RDB_MENU_FILTER_ENABLED=true/false`
3. Default: `true` (filtering enabled for security)

## Testing Strategy

**Current Status**: Some tests failing due to API signature changes
**Coverage by Package**:
- Config: 92.2%
- Formatter: 95.7%  
- Validation: 94.3%
- API: 86.3%
- Parser: 36.2% 

**Test Commands**:
```bash
make test                  # Run all tests
make test-coverage         # Coverage summary
make test-coverage-html    # HTML coverage report
```

## Performance Characteristics

- **Startup**: ~10ms (form caching)
- **Binary size**: ~15MB (single binary)
- **Memory**: ~20MB (cached form definitions)
- **Network**: HTTP/2 with connection pooling

## Error Handling Strategy

**Graceful degradation:**
- Forms fail → Show warning, provide basic commands
- API unreachable → Clear error with suggestions  
- Auth failure → Token setup instructions
- Missing SSH keys → Auto-generation guidance
- **Menu items API fails → Show all resources with warning, suggest `--all` flag**

## Recent Improvements

### Menu Filter Enhancements (2025)
- **Updated API endpoint**: Now uses `/common/menu_items/prepare_navigation` for better data structure
- **Improved parsing**: Supports both old flat arrays and new grouped menu data formats
- **Extended caching**: Increased from 5 to 15 minutes for better CLI session performance
- **Enhanced error handling**: Added nil pointer checks and graceful degradation
- **Comprehensive testing**: Added unit tests covering all parsing scenarios and edge cases

## Future Enhancements

### Multi-Provider Support
```
pkg/modules/
├── rdb/        # Current implementation
├── aws/        # Future AWS support
└── gcp/        # Future GCP support
```

This architecture enables **zero-maintenance scalability** - new resources require no code changes.