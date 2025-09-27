# RDB CLI IaC Technical Reference

## Architecture Overview

The RDB CLI Infrastructure as Code (IaC) system is a sophisticated, production-ready implementation that enables declarative infrastructure management through YAML configurations.

### Core Components

1. **YAML Parser** (`pkg/iac/yaml_parser.go`)
   - Parses YAML infrastructure definitions
   - Performs name-to-ID resolution via API calls
   - Validates resource types and fields

2. **State Manager** (`pkg/iac/state.go`)
   - Tracks created resources in JSON format
   - Implements automatic backup before changes
   - Provides state locking with stale lock detection

3. **Dependency Resolver** (`pkg/iac/dependency.go`)
   - Two-phase dependency resolution
   - Distinguishes internal vs external references
   - Prevents circular dependencies

4. **Rollback Manager** (`pkg/iac/rollback.go`)
   - Automatic cleanup on failures
   - Tracks resources created in current session
   - Preserves previously created resources

5. **Validator** (`pkg/iac/validator.go`)
   - Security validation (SQL injection, XSS, etc.)
   - Field type validation
   - Required field checking

## Operations

### 1. Plan (Dry-Run)
```bash
rdb iac plan infrastructure.yaml [--state <name>] [--debug]
```

**Process:**
1. Parses YAML file
2. Validates all resources
3. Resolves dependencies
4. Performs name-to-ID resolution
5. Shows execution plan without making changes

**Output:**
- Resources to create
- Execution order
- Resolved field values

### 2. Apply (Create)
```bash
rdb iac apply infrastructure.yaml [--dry-run] [--no-rollback] [--state <name>] [--debug]
```

**Process:**
1. Performs all plan steps
2. Prompts for confirmation
3. Creates resources in dependency order
4. Records in state file
5. Rollback on failure (unless disabled)

**Features:**
- Automatic rollback on failure
- State tracking
- Name resolution
- Progress reporting

### 3. Import (Adopt Existing)
```bash
rdb iac import <name> <type> <id> [--generate-config] [--state <name>]
```

**Process:**
1. Fetches resource details from API
2. Adds to state file with status "imported"
3. Optionally generates YAML configuration

**Example:**
```bash
# Import VM and generate YAML
rdb iac import my-vm client_vm 12345 --generate-config > my-vm.yaml
```

### 4. Destroy (Remove)
```bash
rdb iac destroy infrastructure.yaml [--force] [--state <name>] [--debug]
```

**Process:**
1. Matches YAML resources with state
2. Determines deletion order (reverse dependencies)
3. Uses custom delete actions (e.g., `start_delete_vm`)
4. Updates state file

**Features:**
- Selective destruction (only resources in YAML)
- Confirmation prompt
- Custom action detection for non-admin users

### 5. Validate
```bash
rdb iac validate infrastructure.yaml
```

**Process:**
1. Syntax validation
2. Resource type checking
3. Dependency validation
4. Security validation

## Name Resolution

The system automatically resolves human-readable names to IDs.

### Resolution Process

1. **Field Detection**: Identifies fields ending with `_id`
2. **API Lookup**: Fetches available options from API
3. **Matching**: Exact string matching against name/code fields
4. **Caching**: Stores mappings for reuse

### Supported Fields

| Field | Example Value | Resolved To |
|-------|--------------|-------------|
| `cloud_provider_id` | "radibase" | 121 |
| `cloud_region_id` | "sof" | 631 |
| `dc_id` | "SOF1" | 1 |
| `vpc_id` | "rdb" | 2 |
| `product_group_id` | "VPS-SOF1" | 32 |
| `product_id` | "Z1-VM1-SOF1" | 302 |
| `vm_image_id` | "ubuntu-22.04" | 1 |
| `ssh_key_id` | "georgi-runner" | 3586 |
| `net0_id` | "thouse2" | 678 |

### API Calls for Resolution

The system makes bulk API calls with `limit=0&raw=1` for efficiency:
- `/api/host/vm_images`
- `/api/host/ssh_keys`
- `/api/host/cloud_providers`
- `/api/host/cloud_regions`
- `/api/host/vpcs`
- `/api/sell/products`
- `/api/host/nets`
- `/api/host/dcs`

## Dependency Management

### Two-Phase Resolution

**Phase 1: Resource Registration**
```go
// All resources added to graph first
for name, spec := range config.Resources {
    depGraph.AddResource(name, spec)
}
```

**Phase 2: Dependency Resolution**
```go
// Dependencies resolved after all resources known
depGraph.ResolveDependencies()
```

### Dependency Types

**Internal Dependencies** (within same YAML):
```yaml
resources:
  my-vpc:
    type: vpc
  my-vm:
    type: client_vm
    fields:
      vpc_id: my-vpc  # References resource above
```

**External References** (existing infrastructure):
```yaml
resources:
  my-vm:
    type: client_vm
    fields:
      vpc_id: rdb  # References existing VPC
```

### Execution Ordering

Uses Kahn's algorithm for topological sorting:
1. Calculate in-degrees for each resource
2. Process resources with no dependencies first
3. Update dependent resources as dependencies are satisfied
4. Detect cycles if not all resources can be ordered

## State Management

### State File Structure
```json
{
  "version": "1.0",
  "resources": {
    "resource-name": {
      "type": "client_vm",
      "id": "12345",
      "name": "resource-name",
      "fields": { ... },
      "created_at": "2025-09-27T10:00:00Z",
      "updated_at": "2025-09-27T10:00:00Z",
      "status": "created|imported"
    }
  },
  "metadata": {
    "last_modified": "2025-09-27T10:00:00Z",
    "rdb_cli_version": "1.0.3"
  }
}
```

### State Location
- Default: `~/.rdb-cli/state/infrastructure.state`
- Custom: `~/.rdb-cli/state/<name>.state`
- Backup: `~/.rdb-cli/state/<name>.state.backup.<timestamp>`

### State Locking

**Lock File**: `<state-file>.lock`

**Stale Lock Detection**:
```go
if time.Since(info.ModTime()) > 5*time.Minute {
    os.Remove(lockFile)
    fmt.Printf("⚠️  Removed stale lock file")
}
```

## Security Features

### Input Validation

Blocks dangerous patterns:
- SQL injection: `'; DROP TABLE`
- Command injection: `$(rm -rf /)`
- Path traversal: `../../../etc/passwd`
- XSS: `<script>alert()</script>`

### Custom Delete Actions

For non-admin users, uses custom actions instead of DELETE method:
```go
// Detects custom delete action
if strings.Contains(actionCode, "delete") {
    endpoint := fmt.Sprintf("%s/%s/%s", base, id, actionCode)
    apiClient.Create(endpoint, map[string]interface{}{})
}
```

Example: `POST /api/host/client_vms/12345/start_delete_vm`

## Performance Characteristics

- **Startup**: <100ms
- **YAML Parsing**: <10ms for 100 resources
- **Name Resolution**: ~1-2s per API call (10-15s total)
- **Dependency Resolution**: <10ms for 100 resources
- **State Operations**: <50ms
- **Resource Creation**: ~2-5s per resource

## Error Handling

### Rollback Mechanism

On failure:
1. Stop creating new resources
2. Delete resources created in current session
3. Preserve previously created resources
4. Restore state file from backup

### Error Types

1. **Validation Errors**: Caught before any changes
2. **API Errors**: Trigger rollback
3. **State Errors**: Prevent operation start
4. **Dependency Errors**: Caught during planning

## Testing

### Unit Tests
- Coverage: >80% for critical paths
- Files: `pkg/iac/*_test.go`

### Integration Tests
- Real API testing
- State management verification
- Rollback testing
- Import/export validation

## Limitations

### Current (v1.0.3)
1. **No Updates**: Must destroy and recreate
2. **Single Import**: One resource at a time
3. **Local State Only**: No remote backends
4. **No Variables**: No parameterization
5. **No Templates**: No resource inheritance

### By Design
1. **Updates via Recreate**: Intentional for safety
2. **Explicit Dependencies**: No auto-discovery
3. **Synchronous Operations**: No parallel creation

## File Structure

```
pkg/iac/
├── cli_command.go       # Main IaC commands
├── yaml_parser.go       # YAML parsing and name resolution
├── state.go            # State management
├── dependency.go       # Dependency resolution
├── rollback.go         # Rollback mechanism
├── validator.go        # Input validation
├── *_test.go          # Unit tests
```

## Debug Mode

Enable with:
- Environment: `export RDB_DEBUG=1`
- Flag: `--debug`

Shows:
- API requests/responses (token redacted)
- Name resolution details
- State operations
- Dependency calculations

## Best Practices

1. **Always use dry-run first**: `rdb iac plan`
2. **Keep state in version control** (without secrets)
3. **Use descriptive resource names**
4. **Separate environments** into different files
5. **Document complex configurations**
6. **Test in staging** before production
7. **Enable rollback** (default)
8. **Review state changes** before committing

## Migration Path

### Manual to IaC
1. Import existing: `rdb iac import name type id`
2. Generate config: `--generate-config`
3. Convert IDs to names in YAML
4. Manage via IaC going forward

### Bulk Import Script
```bash
#!/bin/bash
for vm in $(rdb client_vm list --output json | jq -r '.data[].id'); do
  rdb iac import vm-$vm client_vm $vm
done
```

## Future Enhancements

Planned features:
- Update operations
- Parallel resource creation
- Remote state backends
- Variable support
- Template system
- Resource graphs
- Drift detection