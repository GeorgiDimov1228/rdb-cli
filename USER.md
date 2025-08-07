# RDB CLI User Guide

> **Quick start guide for managing your cloud infrastructure**

## Installation & Setup

```bash
# Download and install
curl -L https://git.radibase.com/devops/rdb-cli/-/releases -o rdb
chmod +x rdb && sudo mv rdb /usr/local/bin/

# Set authentication token (required)
export RDB_API_BEARER_TOKEN="your_token_here"

# Verify setup
rdb --help
```

## Basic Commands

### Discovery
```bash
rdb --help                 # Show your available resources
rdb --all --help           # Show all resources (admin view)
rdb vm --help              # Show VM operations
rdb vm --help --verbose    # Show all fields and actions
```

### Resource Management
```bash
# List resources (ID is always first column)
rdb vm list
rdb database list
rdb lb list

# View details
rdb vm view 12345          # Use ID from list command

# Create resources
rdb vm create --interactive     # Guided creation (recommended)
rdb vm create --hostname "web" --ram 4096  # Direct creation

# Manage lifecycle
rdb vm start 12345
rdb vm stop 12345
rdb database backup 67890

# Update resources
rdb vm update 12345 --hostname "new-name"

# Delete resources
rdb vm delete 12345
```

## Environment Variables

### Required
```bash
export RDB_API_BEARER_TOKEN="your_token_here"
```

### Optional since they have default values
```bash
# API endpoint (default: https://box.radibase.com/api)
export RDB_API_BASE_URL="https://custom.radibase.com/api"

# Output format (default: table)
export RDB_OUTPUT_FORMAT="json"

# Debug mode
export RDB_DEBUG=1

# Show all resources (bypass permissions)
export RDB_MENU_FILTER_ENABLED=false
```

### For Automation
```bash
# Show all resources (bypass permission filtering)
export RDB_MENU_FILTER_ENABLED=false
```

## Output Formats

### Table (Default)
```bash
rdb vm list
# ┌─────┬──────────┬────────┐
# │ ID  │ Hostname │ Status │
# ├─────┼──────────┼────────┤
# │ 123 │ web-01   │ active │
# └─────┴──────────┴────────┘
```

### JSON (For Scripts)
```bash
rdb vm list --output json
# {"data": [{"id": 123, "hostname": "web-01", "status": "active"}]}

# Example: Get VM ID for automation
VM_ID=$(rdb vm list --hostname "web-01" --output json | jq -r '.data[0].id')
rdb vm start $VM_ID
```

## Interactive Mode

For complex resources, use interactive creation:
```bash
rdb vm create --interactive

# Smart partial matching:
# VPC: type "netherlands" → matches "RDB Netherlands"
# Image: type "ubuntu 24" → matches "Ubuntu 24.04"
# SSH Key: type "devops" → matches your DevOps key
```

## Infrastructure as Code (IaC)

### YAML-Based Infrastructure Management
Define your infrastructure using human-readable YAML files:

```yaml
# infrastructure.yaml
---
resources:
  # Virtual Machine
  web-server:
    type: client_vm
    fields:
      hostname: web-server-01
      cloud_provider_id: radibase
      cloud_region_id: sof
      dc_id: SOF1
      product_group_id: VPS-SOF1
      product_id: Z1-VM4-SOF1
      vpc_id: rdb
      vm_image_id: ubuntu-22.04
      ssh_key_id: my-ssh-key
      
  # Network
  app-network:
    type: client_net
    fields:
      name: application-network
      code: app-net-001
      vpc_id: rdb
```

### IaC Commands
```bash
# Validate infrastructure definition
rdb iac validate infrastructure.yaml

# Deploy infrastructure  
rdb iac apply infrastructure.yaml
```

### Key Features
- **Human-friendly names**: Use `vpc_id: rdb` instead of `vpc_id: 2`
- **Automatic ID resolution**: Names are resolved to IDs automatically
- **Multi-resource support**: Define entire environments in one file
- **Validation**: Check infrastructure before deployment
- **Any resource type**: Supports all 400+ resource types

### Understanding Field Types
Fields ending with `_id` reference other resources and accept human-readable names:

```yaml
fields:
  # Reference fields (ending with _id) - use human names
  vpc_id: rdb                    # Resolves "rdb" → VPC ID 2
  cloud_provider_id: radibase    # Resolves "radibase" → Provider ID 121
  ssh_key_id: my-ssh-key        # Resolves "my-ssh-key" → SSH Key ID 3586
  product_id: Z1-VM4-SOF1       # Resolves "Z1-VM4-SOF1" → Product ID 331
  
  # Direct value fields (no _id suffix) - use values directly
  hostname: web-server-01       # Used as-is
  name: my-network             # Used as-is
  code: net-001                # Used as-is
  active: true                 # Used as-is
```

**Rule**: If the field name ends with `_id`, you can use human-readable names that will be automatically resolved to database IDs.

### Example Files
```bash
# Single VM
resources:
  my-server:
    type: client_vm
    fields:
      hostname: my-app-server
      vpc_id: rdb
      ssh_key_id: my-key

# Multiple resources
resources:
  network:
    type: client_net
    fields: 
      name: app-net
      vpc_id: rdb
  server:
    type: client_vm
    fields:
      hostname: app-server
      vpc_id: rdb
      net0: app-net  # References network above
```

## Common Workflows

### 1. Create and Start a VM
```bash
rdb vm create --interactive    # Create VM, note the ID
rdb vm start 12345            # Use ID from creation
rdb vm view 12345             # Check status
```

### 2. Database Management
```bash
rdb database create --name "myapp-db" --db_type mysql
rdb database list             # Find database ID
rdb database backup 67890     # Use ID from list
```

### 3. Infrastructure as Code
```bash
# Create infrastructure.yaml file
cat > infrastructure.yaml << EOF
---
# Test complex dependency chain: cloud_provider → cloud_region → dc
resources:
  dependency-test:
    type: client_vm
    fields:
      hostname: iac-test-01
      cloud_provider_id: radibase    # Level 1: Independent
      cloud_region_id: sof           # Level 2: Depends on cloud_provider_id  
      dc_id: SOF1                    # Level 3: Depends on cloud_region_id
      product_group_id: VPS-SOF1     # Level 1: Independent
      product_id: Z1-VM2-SOF1        # Level 2: Depends on product_group_id
      vpc_id: rdb                    # Level 1: Independent name)
      ssh_key_id: ssh-EP-test-01     # Independent
      vm_image_id: debian-10         # Direct ID - no resolution needed
EOF

# Validate and deploy
rdb iac validate infrastructure.yaml
rdb iac apply infrastructure.yaml
```

### 4. Automation Scripts
```bash
#!/bin/bash
export RDB_API_BEARER_TOKEN="your_token"

# Get VM ID and manage it
VM_ID=$(rdb vm list --hostname "web-01" --output json | jq -r '.data[0].id')
rdb vm start $VM_ID
echo "Started VM: $VM_ID"
```

## Troubleshooting

### Authentication Issues
```bash
# Check token
echo $RDB_API_BEARER_TOKEN

# Test with debug
rdb vm list --debug
```

### No Resources Showing
```bash
# Show all resources (bypass permissions)
rdb --all --help

# Disable permission filtering permanently
export RDB_MENU_FILTER_ENABLED=false
```

### Slow Performance
```bash
# Only working optimization currently:
rdb --all vm list  # Skip permission API call (~200ms faster)

# This shows all resources but doesn't improve performance:
export RDB_MENU_FILTER_ENABLED=false
```

## Key Principles

1. **Use IDs**: The ID in the first column of `list` commands is what you use for all operations
3. **JSON for automation**: Use `--output json` + `jq` for scripting
4. **Test first**: Use `rdb --help` to see what resources you have access to

## Quick Reference

```bash
# Essential commands
export RDB_API_BEARER_TOKEN="token"    # Authentication
rdb --help                             # Discovery
rdb <resource> list                    # List all
rdb <resource> view <id>               # View details
rdb <resource> create --interactive    # Create new
rdb <resource> <action> <id>           # Perform action

# Infrastructure as Code
rdb iac validate <file.yaml>          # Validate infrastructure
rdb iac apply <file.yaml>             # Deploy infrastructure

# Useful flags
--output json          # JSON output
--interactive         # Guided creation
--all                # Show all resources
--debug               # Debug output
--verbose             # Detailed help
```

## Resource Types

- **vm** - Virtual Machines
- **database** - Databases  
- **lb** - Load Balancers
- **net** - Networks
- **dns_record** - DNS Records
- **ssh_key** - SSH Keys
- **user** - Users
- **org** - Organizations

Run `rdb --help` to see all resources available to you.