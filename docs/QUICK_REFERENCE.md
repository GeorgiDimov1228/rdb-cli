# RDB CLI - Quick Reference

## Setup

```bash
# Configure (choose one method)
export RDB_API_BEARER_TOKEN="your-token"
export RDB_API_BASE_URL="https://your.radibase.com"

# OR config file: ~/.rdb-cli/config.yaml
api:
  base_url: https://your.radibase.com
  bearer_token: your-token
```

## Essential Commands

### Resource Operations
```bash
rdb <resource> list                    # List all
rdb <resource> list --<field> value    # Filter
rdb <resource> view <id>               # View details
rdb <resource> create --interactive    # Guided creation
rdb <resource> update <id> --<field> value
rdb <resource> delete <id>
```

### Common Resources
```bash
rdb client_vm         # Virtual machines
rdb database          # Databases
rdb vpc              # Networks
rdb ssh_key          # SSH keys
rdb user             # Users
```

### Documentation
```bash
rdb docs generate --resource <name>     # Generate docs
rdb openapi serve                       # Start Swagger UI
rdb openapi generate > api.json         # Export OpenAPI spec
rdb mcp serve                           # Start MCP for AI
```

### Discovery
```bash
rdb --help                              # Your accessible resources
rdb --all --help                        # All 400+ resources
rdb <resource> --help                   # Resource operations
rdb <resource> --help --verbose         # All fields & actions
```

## Output Formats

```bash
# Table (default)
rdb client_vm list

# JSON
rdb client_vm list --output json

# JSON with jq
rdb client_vm list -o json | jq '.data[].hostname'
```

## Filtering & Searching

```bash
# Exact match
rdb client_vm list --hostname "web-01"

# Wildcard (API-dependent)
rdb client_vm list --hostname "web-*"

# Multiple filters
rdb client_vm list --datacenter "AMS" --status "active"
```

## Interactive Mode

```bash
# Guided creation with smart matching
rdb client_vm create --interactive

# Partial matching examples:
VPC: "nether" → "RDB Netherlands"
Image: "ubuntu 24" → "Ubuntu 24.04"
```

## Documentation Features

### 1. Generate Documentation
```bash
rdb docs generate --resource client_vm
rdb docs generate --module host
rdb docs generate --all
```

### 2. Swagger UI
```bash
rdb openapi serve               # http://localhost:8080
rdb openapi serve --port 9090   # Custom port
rdb openapi generate            # Export spec
```

### 3. AI Integration
```bash
# See docs/MCP.md for Claude Desktop setup
rdb mcp serve  # Start MCP server for AI
```

## Environment Variables

```bash
RDB_API_BASE_URL          # API endpoint
RDB_API_BEARER_TOKEN      # Auth token
RDB_OUTPUT_FORMAT         # json or table
RDB_DEBUG                 # Enable debug (1 or true)
RDB_MENU_FILTER_ENABLED   # Permission filter (true/false)
RDB_SSH_KEY_PATH         # Custom SSH key path
```

## Common Workflows

### Find and manage VMs
```bash
# List all VMs
rdb client_vm list

# Find specific VM
rdb client_vm list --hostname "web-*" -o json | jq '.data[0].id'

# View details
rdb client_vm view 12345

# Start/stop
rdb client_vm start_vm 12345
rdb client_vm stop_vm 12345
```

### Create resources
```bash
# Interactive (recommended)
rdb client_vm create --interactive

# Direct with flags
rdb client_vm create \
  --hostname "web-01" \
  --cloud_provider_id 1 \
  --vpc_id 123
```

### Bulk operations
```bash
# Stop all test VMs
for id in $(rdb client_vm list --hostname "test-*" -o json | jq -r '.data[].id'); do
  rdb client_vm stop_vm $id
done
```

## Infrastructure as Code

```yaml
# infrastructure.yaml
resources:
  my-vpc:
    type: vpc
    fields:
      name: production

  web-server:
    type: client_vm
    fields:
      hostname: web-01
      vpc_id: my-vpc  # Reference
```

### Core Commands
```bash
# Validate configuration
rdb iac validate infrastructure.yaml

# Preview changes (dry-run)
rdb iac plan infrastructure.yaml

# Apply configuration (auto-imports existing resources)
rdb iac apply infrastructure.yaml

# Apply with options
rdb iac apply infrastructure.yaml --dry-run     # Preview only
rdb iac apply infrastructure.yaml --force       # Allow duplicates
rdb iac apply infrastructure.yaml --no-rollback # Disable auto-rollback
rdb iac apply infrastructure.yaml --state prod  # Named state file

# Import existing resources
rdb iac import web-server client_vm 12345
rdb iac import web-server client_vm 12345 --generate-config > imported.yaml

# Destroy resources
rdb iac destroy infrastructure.yaml
rdb iac destroy infrastructure.yaml --force  # Skip confirmation
```

### State Management
```bash
# State location: ~/.rdb-cli/state/
ls ~/.rdb-cli/state/
# infrastructure.json      # Default state
# production.json         # Named state (--state production)

# View state
cat ~/.rdb-cli/state/infrastructure.json | jq

# State is auto-created and protected from accidental deletion
```

### Lost State Recovery
```bash
# Automatic: Just run apply - detects & imports existing resources
rdb iac apply infrastructure.yaml

# Manual: Import specific resources
rdb iac import web-server client_vm 12345
```


## Debugging

```bash
# Enable debug output
export RDB_DEBUG=1
rdb client_vm list

# Debug specific command
rdb --debug client_vm list

# Check config
rdb --debug client_vm list 2>&1 | grep "Config"

# Test API connection
rdb client_vm list --limit 1
```

## Tips & Tricks

1. **Use aliases**
```bash
alias rvms='rdb client_vm list'
alias rvm='rdb client_vm'
```

2. **JSON output for scripts**
```bash
VM_ID=$(rdb client_vm list --hostname "prod-*" -o json | jq -r '.data[0].id')
```

3. **Interactive is faster**
```bash
rdb client_vm create -i  # Short flag
```

4. **Check accessible resources**
```bash
rdb --help | grep -E '^\s+\w+' | wc -l
```

5. **Quick VM management**
```bash
# Restart VM by hostname
rdb client_vm list --hostname "web-01" -o json | \
  jq -r '.data[0].id' | \
  xargs -I {} rdb client_vm restart_vm {}
```

## Version & Help

```bash
rdb version                  # Show version
rdb --help                   # General help
rdb <resource> --help        # Resource help
rdb <resource> --help -v     # Verbose with all fields
```

---
**Remember:** All features are in the single `rdb` binary - no additional services needed!