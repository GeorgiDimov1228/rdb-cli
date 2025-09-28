# RDB CLI Infrastructure as Code (IaC) Guide

## Table of Contents
1. [Overview](#overview)
2. [Getting Started](#getting-started)
3. [YAML Schema](#yaml-schema)
4. [Best Practices](#best-practices)
5. [Security Considerations](#security-considerations)
6. [Dependency Management](#dependency-management)
7. [State Management](#state-management)
8. [Error Recovery](#error-recovery)
9. [Examples](#examples)
10. [Troubleshooting](#troubleshooting)

## Overview

The RDB CLI IaC feature allows you to define and manage your cloud infrastructure using declarative YAML files. It provides:

- **Declarative Infrastructure**: Define desired state in YAML
- **Automatic Name Resolution**: Use friendly names instead of IDs
- **Dependency Management**: Automatic ordering of resource creation
- **State Tracking**: Prevents duplicate resources and enables updates
- **Rollback Protection**: Automatic cleanup on failures
- **Security Validation**: Protection against injection attacks

## Getting Started

### Basic Commands

```bash
# Validate your infrastructure definition
rdb iac validate infrastructure.yaml

# Preview changes without applying (dry run)
rdb iac apply --dry-run infrastructure.yaml

# Apply infrastructure changes
rdb iac apply infrastructure.yaml

# Apply without rollback (dangerous - use only for debugging)
rdb iac apply --no-rollback infrastructure.yaml

# Use custom state file
rdb iac apply --state production infrastructure.yaml
```

### Your First Infrastructure File

Create a file named `infrastructure.yaml`:

```yaml
resources:
  my-vpc:
    type: vpc
    fields:
      name: my-first-vpc
      code: vpc-01
      active: true

  my-network:
    type: client_net
    fields:
      vpc_id: my-vpc  # References the VPC above
      name: web-network
      code: web-net
      cidr: 10.0.1.0/24
```

## YAML Schema

### Basic Structure

```yaml
resources:
  <resource-name>:
    type: <resource-type>
    fields:
      <field-name>: <value>
```

### Resource Naming Rules

- **Unique names**: Each resource must have a unique name within the file
- **Valid characters**: Letters, numbers, hyphens, and underscores
- **Case sensitive**: `my-vpc` and `My-VPC` are different resources
- **Meaningful names**: Use descriptive names for maintainability

### Field Types

```yaml
resources:
  example-vm:
    type: client_vm
    fields:
      # Text fields
      hostname: web-server-01

      # Numeric fields
      cpu: 4
      memory: 8192

      # Boolean fields
      active: true
      monitoring_enabled: false

      # Reference fields (to other resources)
      vpc_id: my-vpc
      subnet_id: my-subnet

      # Name resolution (automatic ID lookup)
      cloud_provider: radibase  # Resolves to provider ID
      cloud_region: amsterdam   # Resolves to region ID
```

## Best Practices

### 1. Resource Organization

**✅ DO: Group related resources together**
```yaml
# Network resources
resources:
  production-vpc:
    type: vpc
    fields:
      name: production-vpc

  production-net-web:
    type: client_net
    fields:
      vpc_id: production-vpc
      name: web-tier
      code: web-net

  production-net-db:
    type: client_net
    fields:
      vpc_id: production-vpc
      name: database-tier
      code: db-net

# Compute resources
  web-server-1:
    type: client_vm
    fields:
      net0_id: production-net-web
      hostname: web-01
```

**❌ DON'T: Mix unrelated resources randomly**
```yaml
resources:
  vpc1:
    type: vpc
  vm1:
    type: client_vm
  subnet1:
    type: subnet
  vm2:
    type: client_vm
  vpc2:
    type: vpc
```

### 2. Naming Conventions

**✅ DO: Use consistent, descriptive naming**
```yaml
resources:
  prod-eu-west-vpc:
    type: vpc
    fields:
      name: production-europe-west

  prod-eu-west-subnet-public:
    type: subnet
    fields:
      vpc_id: prod-eu-west-vpc
      name: public-subnet
```

**❌ DON'T: Use cryptic or inconsistent names**
```yaml
resources:
  vpc1:
    type: vpc
  sn_1:
    type: subnet
  VM_001:
    type: client_vm
```

### 3. Environment Separation

**✅ DO: Use separate files for different environments**
```bash
infrastructure/
├── production.yaml
├── staging.yaml
├── development.yaml
└── shared/
    └── networking.yaml
```

**✅ DO: Use clear environment prefixes**
```yaml
# production.yaml
resources:
  prod-vpc:
    type: vpc
    fields:
      name: production-vpc

# staging.yaml
resources:
  staging-vpc:
    type: vpc
    fields:
      name: staging-vpc
```

### 4. Resource Dependencies

**✅ DO: Make dependencies explicit and clear**
```yaml
resources:
  # Base infrastructure
  main-vpc:
    type: vpc
    fields:
      name: main-vpc

  # Dependent resources reference parent
  web-network:
    type: client_net
    fields:
      vpc_id: main-vpc  # Clear dependency
      name: web-network
      code: web-net

  app-server:
    type: client_vm
    fields:
      net0_id: web-network  # Clear dependency chain
      hostname: app-01
```

### 5. Field Documentation

**✅ DO: Add comments for complex configurations**
```yaml
resources:
  production-vm:
    type: client_vm
    fields:
      hostname: prod-web-01
      cpu: 8
      memory: 16384  # 16GB RAM
      disk_size: 500  # GB

      # Network configuration
      vpc_id: production-vpc
      subnet_id: production-subnet

      # Use specific image for compliance
      image_id: ubuntu-22.04-hardened

      # Enable all monitoring
      monitoring_enabled: true
      backup_enabled: true
      backup_schedule: "0 2 * * *"  # Daily at 2 AM
```

## Security Considerations

### Input Validation

The IaC system automatically validates all inputs to prevent:

- **SQL Injection**: Blocks SQL commands in field values
- **Command Injection**: Prevents shell command execution
- **Path Traversal**: Blocks directory traversal attempts
- **XSS Attacks**: Sanitizes HTML/JavaScript in values

### Dangerous Patterns Blocked

```yaml
# These will be rejected by validation
resources:
  bad-vm:
    type: client_vm
    fields:
      # SQL injection attempt - BLOCKED
      hostname: "'; DROP TABLE users; --"

      # Command injection - BLOCKED
      description: "$(rm -rf /)"

      # Path traversal - BLOCKED
      config_path: "../../../etc/passwd"

      # XSS attempt - BLOCKED
      name: "<script>alert('xss')</script>"
```

### Safe Practices

1. **Never commit secrets**:
```yaml
# ❌ WRONG - Never put secrets in YAML
resources:
  database:
    type: database
    fields:
      password: "SuperSecret123!"  # DON'T DO THIS

# ✅ RIGHT - Use environment variables or secret management
resources:
  database:
    type: database
    fields:
      password_ref: "${DB_PASSWORD}"  # Reference external secret
```

2. **Validate before applying**:
```bash
# Always validate first
rdb iac validate infrastructure.yaml

# Review the plan
rdb iac apply --dry-run infrastructure.yaml

# Then apply
rdb iac apply infrastructure.yaml
```

## Dependency Management

### Automatic Resolution

The IaC system automatically:
1. Detects dependencies between resources
2. Orders creation to satisfy dependencies
3. Validates no circular dependencies exist

### Dependency Examples

```yaml
resources:
  # Level 0: No dependencies
  my-vpc:
    type: vpc
    fields:
      name: main-vpc

  my-keypair:
    type: ssh_key
    fields:
      name: deployment-key

  # Level 1: Depends on VPC
  my-network:
    type: client_net
    fields:
      vpc_id: my-vpc  # Depends on my-vpc
      name: my-network
      code: my-net
      cidr: 10.0.1.0/24

  # Level 2: Depends on network (and transitively on VPC)
  my-vm:
    type: client_vm
    fields:
      net0_id: my-network  # Depends on my-network
      ssh_key_id: my-keypair  # Depends on my-keypair
      hostname: web-server
```

Execution order will be:
1. `my-vpc`, `my-keypair` (parallel - no dependencies)
2. `my-network` (after VPC is created)
3. `my-vm` (after network is created)

### Circular Dependencies

The system prevents circular dependencies:

```yaml
# ❌ This will be rejected
resources:
  resource-a:
    type: vpc
    fields:
      peer_vpc: resource-b  # A depends on B

  resource-b:
    type: vpc
    fields:
      peer_vpc: resource-a  # B depends on A - CIRCULAR!
```

## State Management

### State Files

State files track created resources to:
- Prevent duplicate creation
- Enable future updates (when implemented)
- Support disaster recovery

Default location: `~/.rdb-cli/state/infrastructure.state`

### State File Structure

```json
{
  "version": "1.0",
  "resources": {
    "my-vpc": {
      "type": "vpc",
      "id": "12345",
      "name": "my-vpc",
      "fields": {
        "name": "main-vpc"
      },
      "created_at": "2024-01-01T10:00:00Z",
      "status": "created"
    }
  },
  "metadata": {
    "last_modified": "2024-01-01T10:00:00Z",
    "rdb_cli_version": "1.0.3"
  }
}
```

### State Commands

```bash
# Use custom state file
rdb iac apply --state production infrastructure.yaml

# State is automatically backed up before changes
# Backups are in: ~/.rdb-cli/state/production.state.backup.<timestamp>
```

### State Locking

State files are automatically locked during operations to prevent concurrent modifications:

```bash
# If you see a lock error:
ls ~/.rdb-cli/state/*.lock

# Remove stale locks (only if you're sure no operation is running):
rm ~/.rdb-cli/state/infrastructure.state.lock
```

## Error Recovery

### Automatic Rollback

On failure, the system automatically:
1. Stops creating new resources
2. Deletes resources created in the current run
3. Preserves resources from previous successful runs

### Rollback Example

```yaml
resources:
  vpc-ok:
    type: vpc
    fields:
      name: valid-vpc

  vm-fail:
    type: client_vm
    fields:
      invalid_field: "This will fail"  # Causes error

  vm-never-created:
    type: client_vm
    fields:
      hostname: never-created  # Never attempted
```

Result:
1. `vpc-ok` is created successfully
2. `vm-fail` fails validation or creation
3. System rolls back `vpc-ok` (deletes it)
4. `vm-never-created` is never attempted
5. Infrastructure remains unchanged

### Disabling Rollback

For debugging only:

```bash
# Disable rollback to see what succeeded
rdb iac apply --no-rollback infrastructure.yaml

# Manually clean up failed resources afterward
```

## Examples

### Complete VPC with Subnets

```yaml
resources:
  # Main VPC
  production-vpc:
    type: vpc
    fields:
      name: production-vpc
      code: prod-vpc
      cidr: 10.0.0.0/16
      active: true

  # Public network for web servers
  public-network:
    type: client_net
    fields:
      vpc_id: production-vpc
      name: public-web
      code: public-net
      cidr: 10.0.1.0/24
      public: 1

  # Private network for databases
  private-network:
    type: client_net
    fields:
      vpc_id: production-vpc
      name: private-db
      code: private-net
      cidr: 10.0.10.0/24
      public: 0

  # Load balancer example (more realistic for RDB)
  web-lb:
    type: client_lb
    fields:
      net0_id: public-network
      name: web-load-balancer
```

### Real-World VM Creation

```yaml
resources:
  web-server:
    type: client_vm
    fields:
      hostname: gd-iac-test
      cloud_provider_id: radibase  # Resolves to 121
      cloud_region_id: sof         # Resolves to 631
      dc_id: SOF1                  # Resolves to 1
      product_group_id: VPS-SOF1   # Resolves to 32
      product_id: Z1-VM1-SOF1      # Resolves to 302
      vpc_id: rdb                  # Resolves to 2
      vm_image_id: ubuntu-22.04    # Resolves to 1
      ssh_key_id: georgi-runner    # Resolves to 3586
      net0_id: thouse2             # Resolves to 678
```

### Multi-Tier Application

```yaml
resources:
  # Network Layer
  app-vpc:
    type: vpc
    fields:
      name: application-vpc
      cidr: 172.16.0.0/16

  web-network:
    type: client_net
    fields:
      vpc_id: app-vpc
      name: web-tier
      code: web-tier
      cidr: 172.16.1.0/24

  app-network:
    type: client_net
    fields:
      vpc_id: app-vpc
      name: app-tier
      code: app-tier
      cidr: 172.16.2.0/24

  db-network:
    type: client_net
    fields:
      vpc_id: app-vpc
      name: db-tier
      code: db-tier
      cidr: 172.16.3.0/24

  # SSH Keys (actual RDB resource)
  deployment-key:
    type: ssh_key
    fields:
      name: deployment-key
      pub_key: "ssh-rsa AAAAB3NzaC1yc2EA..."

  # Load Balancer
  web-lb:
    type: client_lb
    fields:
      net0_id: web-network
      name: web-load-balancer
      hostname: lb-web-01

  # Web Servers
  web-server-1:
    type: client_vm
    fields:
      net0_id: web-network
      hostname: web-01
      vm_image_id: ubuntu-22.04
      product_id: Z1-VM2-SOF1
      vpc_id: app-vpc
      ssh_key_id: my-key

  web-server-2:
    type: client_vm
    fields:
      net0_id: web-network
      hostname: web-02
      vm_image_id: ubuntu-22.04
      product_id: Z1-VM2-SOF1
      vpc_id: app-vpc
      ssh_key_id: my-key

  # Application Servers
  app-server-1:
    type: client_vm
    fields:
      net0_id: app-network
      hostname: app-01
      vm_image_id: ubuntu-22.04
      product_id: Z1-VM4-SOF1
      vpc_id: app-vpc
      ssh_key_id: my-key

  # Database
  main-database:
    type: client_database
    fields:
      name: main-db
      db_type: mysql
      db_size: 100
      vpc_id: app-vpc
```

### Name Resolution Example

```yaml
resources:
  amsterdam-vm:
    type: client_vm
    fields:
      hostname: ams-web-01

      # These names are automatically resolved to IDs
      cloud_provider: radibase     # → provider_id: 1
      cloud_region: amsterdam      # → region_id: 5
      datacenter: AMS1            # → dc_id: 12

      # Product selection by name
      product_group: VPS-AMS1      # → product_group_id: 45
      product: Z1-VM2-AMS1        # → product_id: 123

      # VPC by name
      vpc: production            # → vpc_id: 789

      # Network by CIDR
      net0: 10.0.1.0/24         # → network_id: 456
```

## Troubleshooting

### Common Issues

#### 1. Resource Type Not Found
```
Error: unknown resource type 'vm'
```
**Solution**: Use the correct resource type (e.g., `client_vm` instead of `vm`)

```bash
# List available resource types
rdb --help | grep -A 10 "Available Commands"
```

#### 2. Field Validation Errors
```
Error: field 'hostname' is required
```
**Solution**: Add all required fields

```bash
# Check required fields for a resource
rdb client_vm --help --verbose
```

#### 3. Dependency Not Found
```
Error: resource 'my-subnet' depends on non-existent resource 'my-vpc'
```
**Solution**: Ensure all referenced resources are defined

#### 4. Circular Dependency
```
Error: circular dependency detected: a → b → c → a
```
**Solution**: Restructure resources to remove circular references

#### 5. State Lock Error
```
Error: state is locked by another process
```
**Solution**: Wait for other operation to complete or remove stale lock:
```bash
rm ~/.rdb-cli/state/*.lock
```

### Debug Mode

Enable debug mode for detailed output:

```bash
# Set debug environment variable
export RDB_DEBUG=1

# Or use debug flag
rdb iac apply --debug infrastructure.yaml
```

### Validation Tips

Always validate before applying:

```bash
# Step 1: Validate syntax and dependencies
rdb iac validate infrastructure.yaml

# Step 2: Dry run to see execution plan
rdb iac apply --dry-run infrastructure.yaml

# Step 3: Apply with confirmation
rdb iac apply infrastructure.yaml
```

### Recovery from Failed State

If resources were created but state wasn't saved:

1. **Check what was created**:
```bash
rdb client_vm list
rdb vpc list
```

2. **Manually update state** or **clean up resources**:
```bash
# Delete orphaned resources
rdb client_vm delete <id>
```

3. **Retry with fresh state**:
```bash
rdb iac apply --state fresh infrastructure.yaml
```

## Advanced Patterns

### Resource Templates (Future Feature)

```yaml
# templates.yaml
templates:
  standard-vm:
    type: client_vm
    fields:
      image: ubuntu-22.04
      cpu: 2
      memory: 4096
      monitoring_enabled: true

# infrastructure.yaml
resources:
  web-server:
    extends: standard-vm  # Inherit from template
    fields:
      hostname: web-01
      cpu: 4  # Override template value
```

### Conditional Resources (Future Feature)

```yaml
resources:
  production-db:
    type: database
    condition: ${ENVIRONMENT} == "production"
    fields:
      instance_class: db.r5.xlarge

  staging-db:
    type: database
    condition: ${ENVIRONMENT} == "staging"
    fields:
      instance_class: db.t3.small
```

### Resource Imports (Future Feature)

```yaml
imports:
  - ./networks.yaml
  - ./security-groups.yaml

resources:
  my-vm:
    type: client_vm
    fields:
      vpc_id: imported-vpc  # From networks.yaml
```

## Migration Guide

### From Manual CLI to IaC

1. **Import existing resources with config generation**:
```bash
# Import and generate YAML configuration
rdb iac import my-vm client_vm 12345 --generate-config > my-vm.yaml

# Edit the generated YAML to use names instead of IDs
# Then manage the resource via IaC
```

2. **Bulk import existing resources**:
```bash
# List existing resources
rdb client_vm list --output json

# Import each resource
for id in 12345 12346 12347; do
  rdb iac import vm-$id client_vm $id
done
```

3. **Create YAML for new resources similar to existing**:
```bash
# Generate config from existing resource
rdb iac import temp-import client_vm 12345 --generate-config > template.yaml

# Edit template.yaml to create similar new resources
# Remove the import, change hostname, apply
rdb iac apply template.yaml
```

## Limitations

Current limitations (v1.0.3):

1. **Only CREATE operations**: No update/modify/delete yet
2. **No state import**: Can't import existing resources
3. **No template system**: No resource inheritance
4. **No variables**: No parameterization support
5. **No remote state**: Local state files only
6. **No team features**: No state sharing/locking across teams

These features are planned for future releases.

## Best Practices Summary

1. ✅ **Always validate** before applying
2. ✅ **Use meaningful names** for resources
3. ✅ **Separate environments** into different files
4. ✅ **Document complex configurations** with comments
5. ✅ **Keep state files** in version control (without secrets)
6. ✅ **Test in staging** before production
7. ✅ **Use dry-run** to preview changes
8. ✅ **Enable rollback** (default) for safety
9. ❌ **Never hardcode secrets** in YAML
10. ❌ **Don't disable rollback** in production