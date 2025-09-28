# Infrastructure as Code (IaC)

## Overview

RDB CLI provides comprehensive Infrastructure as Code capabilities for managing cloud resources through YAML definitions.

## Quick Start

### Basic Example
```yaml
# infrastructure.yaml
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
      cloud_provider_id: radibase  # Name resolution
      cloud_region_id: amsterdam    # Resolves to ID
      vpc_id: my-vpc               # References other resource
```

### Commands
```bash
# Validate configuration
rdb iac validate infrastructure.yaml

# Preview changes (dry-run)
rdb iac plan infrastructure.yaml

# Apply configuration
rdb iac apply infrastructure.yaml

# Import existing resources
rdb iac import client_vm 12345 my-vm

# Generate YAML from existing
rdb iac generate my-vm > generated.yaml

# Destroy resources
rdb iac destroy infrastructure.yaml
```

## Features

### Smart Name Resolution
Use human-readable names instead of IDs:
```yaml
resources:
  server:
    type: client_vm
    fields:
      cloud_provider_id: radibase     # Instead of: 1
      cloud_region_id: amsterdam       # Instead of: 3
      cloud_image_id: ubuntu-24.04     # Instead of: 156
      vpc_id: my-vpc                   # Reference to another resource
```

### Dependency Management
Automatic ordering based on dependencies:
```yaml
resources:
  network:           # Created first
    type: vpc
    fields:
      name: production

  database:          # Created second
    type: database
    fields:
      vpc_id: network

  app-server:        # Created third
    type: client_vm
    fields:
      vpc_id: network
      database_id: database
```

### State Management
State files are stored in `~/.rdb-cli/state/` directory:
```bash
~/.rdb-cli/state/
├── infrastructure.json    # Default state file
├── production.json        # Named state (--state production)
└── infrastructure.json.lock  # Lock file (prevents concurrent ops)
```

**Key Features:**
- Centralized location (protected from accidental deletion)
- Automatic backups before modifications
- Lock files prevent concurrent operations
- JSON format for easy inspection

### Duplicate Prevention & Auto-Import
RDB CLI automatically detects existing resources to prevent duplicates:

**Automatic Detection:**
```bash
$ rdb iac apply infrastructure.yaml
Creating web-server (type: client_vm)...
  ℹ️  Resource already exists with ID: 12345
  🔄 Auto-importing into state...
  ✓ Imported existing resource
```

**How it Works:**
1. Before creating any resource, checks if it exists by name/hostname
2. If found and not in state → **Auto-imports** it
3. If found and conflicts with state → **Shows error** with resolution steps
4. Prevents accidental duplicates when state file is lost

**Force Creation (when needed):**
```bash
# Create duplicate even if resource exists
rdb iac apply infrastructure.yaml --force
```

**Manual Import Options:**
```bash
# Import specific resources
rdb iac import web-server client_vm 12345

# Import with config generation
rdb iac import web-server client_vm 12345 --generate-config > imported.yaml
```

### Rollback on Failure
Automatic rollback if any resource fails:
```bash
$ rdb iac apply infrastructure.yaml
Creating vpc 'my-vpc'... ✓
Creating client_vm 'web-01'... ✗ (insufficient quota)
Rolling back...
Deleting vpc 'my-vpc'... ✓
Rollback complete
```

## Advanced Usage

### Import Existing Infrastructure
```bash
# Import single resource
rdb iac import client_vm 12345 web-server

# Import and generate YAML
rdb iac generate web-server > existing.yaml

# Import multiple resources
cat > import.sh << 'EOF'
#!/bin/bash
rdb iac import vpc 789 prod-vpc
rdb iac import client_vm 12345 web-01
rdb iac import client_vm 12346 web-02
rdb iac generate prod-vpc web-01 web-02 > infrastructure.yaml
EOF
```

### Complex Dependencies
```yaml
resources:
  # Base infrastructure
  main-vpc:
    type: vpc
    fields:
      name: production

  # Database cluster
  db-primary:
    type: database
    fields:
      vpc_id: main-vpc
      name: primary-db

  db-replica:
    type: database
    fields:
      vpc_id: main-vpc
      name: replica-db
      master_id: db-primary  # Depends on primary

  # Load balancer
  lb:
    type: load_balancer
    fields:
      vpc_id: main-vpc

  # Application servers
  web-01:
    type: client_vm
    fields:
      vpc_id: main-vpc
      database_id: db-primary
      load_balancer_id: lb
```

### Conditional Resources
```yaml
resources:
  staging-vm:
    type: client_vm
    when: ${ENVIRONMENT} == "staging"  # Future feature
    fields:
      hostname: staging-server

  prod-vm:
    type: client_vm
    when: ${ENVIRONMENT} == "production"  # Future feature
    fields:
      hostname: production-server
```

## Testing Infrastructure

### Validation
```bash
# Syntax validation
rdb iac validate infrastructure.yaml

# Dry run (shows what would happen)
rdb iac plan infrastructure.yaml
```

### Test Fixtures
```yaml
# test-infrastructure.yaml
resources:
  test-vpc:
    type: vpc
    fields:
      name: test-environment
      code: test

  test-vm:
    type: client_vm
    fields:
      hostname: test-server
      vpc_id: test-vpc
      cloud_provider_id: radibase
```

### Cleanup
```bash
# Destroy test resources
rdb iac destroy test-infrastructure.yaml

# Force destroy (no confirmation)
rdb iac destroy test-infrastructure.yaml --force
```

## Best Practices

1. **Use Version Control**
```bash
git add infrastructure.yaml
git commit -m "Add production infrastructure"
```

2. **Separate Environments**
```bash
infrastructure/
├── production.yaml
├── staging.yaml
└── development.yaml
```

3. **Use Name Resolution**
```yaml
# Good - uses names
cloud_provider_id: radibase
cloud_region_id: amsterdam

# Avoid - uses IDs
cloud_provider_id: 1
cloud_region_id: 3
```

4. **Plan Before Apply**
```bash
rdb iac plan infrastructure.yaml
# Review changes
rdb iac apply infrastructure.yaml
```

5. **Backup State**
```bash
cp .rdb-state/current.yaml backups/$(date +%Y%m%d).yaml
```

## Troubleshooting

### Lost State File Recovery
When you lose your state file, RDB CLI automatically prevents duplicates:

**Scenario 1: State file deleted/lost**
```bash
# Just run apply - existing resources are auto-imported
$ rdb iac apply infrastructure.yaml
Creating web-server (type: client_vm)...
  ℹ️  Resource already exists with ID: 12345
  🔄 Auto-importing into state...
  ✓ Imported existing resource
```

**Scenario 2: Moving to new machine**
```bash
# Copy your YAML files to new machine
# Run apply - it will detect and import existing resources
rdb iac apply infrastructure.yaml
```

**Scenario 3: Manual recovery**
```bash
# List existing resources
rdb client_vm list --output json

# Import each one
rdb iac import web-server client_vm 12345
rdb iac import db-server client_vm 12346

# Or use --force to create duplicates if needed
rdb iac apply infrastructure.yaml --force
```

### Lock File Issues
```bash
# If operation was interrupted, stale lock is auto-removed
# Manual removal if needed:
rm ~/.rdb-cli/state/infrastructure.json.lock
```

### Name Resolution Failures
```bash
# Debug name resolution
RDB_DEBUG=1 rdb iac plan infrastructure.yaml

# Show available options for a field
rdb client_vm create --help --verbose
```

### State Conflicts
```bash
# View current state
cat ~/.rdb-cli/state/infrastructure.json | jq

# Reset state completely (careful!)
rm ~/.rdb-cli/state/infrastructure.json

# Rebuild from existing resources
rdb iac apply infrastructure.yaml  # Auto-imports existing
```

## Examples

See [examples/](../examples/) directory for:
- `simple-vm.yaml` - Basic VM creation
- `complex-infrastructure.yaml` - Multi-tier application
- `import-existing.yaml` - Importing existing resources