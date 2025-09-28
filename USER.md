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
rdb --help                      # Show your available resources
rdb client_vm --help            # Show client VM operations
rdb client_vm --help --verbose  # Show all fields and actions
rdb client_database --help      # Show client database operations
rdb client_net --help           # Show client network operations
```

### Client VM Management (Non-Admin)
```bash
# List your VMs (ID is always first column)
rdb client_vm list
rdb client_vm list --hostname "web"  # Filter by hostname

# View VM details
rdb client_vm view 12345          # Use ID from list command

# Create VM
rdb client_vm create --interactive     # Guided creation (recommended)
rdb client_vm create --hostname "web-01" --cloud_provider_id radibase \
  --cloud_region_id sof --dc_id SOF1 --product_id Z1-VM1-SOF1 \
  --vpc_id rdb --net0_id thouse2 --vm_image_id ubuntu-22.04 \
  --ssh_key_id my-key

# VM Lifecycle Actions
rdb client_vm start_vm 12345      # Start VM
rdb client_vm stop_vm 12345       # Stop VM
rdb client_vm restart_vm 12345    # Restart VM
rdb client_vm delete_vm 12345     # Delete VM (initiates deletion)

# Note: For non-admin users, VM deletion uses delete_vm action
# which queues the VM for deletion (takes 30-60 seconds)
```

### Client Database Management
```bash
# List your databases
rdb client_database list

# Create database
rdb client_database create --interactive
rdb client_database create --name "myapp-db" --db_type mysql

# Database actions
rdb client_database backup 67890
rdb client_database restore 67890
```

### Client Network Management
```bash
# List your networks
rdb client_net list

# Create network
rdb client_net create --name "app-network" --vpc_id rdb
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
# Plan - Preview what will be created/changed
rdb iac plan infrastructure.yaml

# Apply - Deploy infrastructure
rdb iac apply infrastructure.yaml
rdb iac apply --dry-run infrastructure.yaml  # Preview only

# Import - Adopt existing resources
rdb iac import my-vm client_vm 12345
rdb iac import my-vm client_vm 12345 --generate-config > vm.yaml

# Destroy - Remove infrastructure
rdb iac destroy infrastructure.yaml

# Validate - Check syntax and dependencies
rdb iac validate infrastructure.yaml
```

### Key IaC Features
- **Full Lifecycle**: Plan → Apply → Import → Destroy
- **Human-friendly names**: Use `vpc_id: rdb` instead of `vpc_id: 2`
- **Automatic ID resolution**: Names resolved to IDs via API
- **State Management**: Tracks created resources with rollback
- **Import Existing**: Bring manual resources under IaC control
- **Generate Config**: Create YAML from existing resources
- **Dependency Ordering**: Automatic resource creation order
- **Safe by Default**: Dry-run, validation, state locking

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

### 1. Create and Start a Client VM
```bash
# Interactive creation (easiest)
rdb client_vm create --interactive    # Follow prompts, note the ID
rdb client_vm start_vm 12345         # Use ID from creation
rdb client_vm view 12345             # Check status

# Direct creation with all parameters
rdb client_vm create \
  --hostname "web-server-01" \
  --cloud_provider_id radibase \
  --cloud_region_id sof \
  --dc_id SOF1 \
  --product_group_id VPS-SOF1 \
  --product_id Z1-VM2-SOF1 \
  --vpc_id rdb \
  --net0_id thouse2 \
  --vm_image_id ubuntu-22.04 \
  --ssh_key_id georgi-runner
```

### 2. Client Database Management
```bash
rdb client_database create --name "myapp-db" --db_type mysql
rdb client_database list             # Find database ID
rdb client_database backup 67890     # Use ID from list
```

### 3. VM Lifecycle Management
```bash
# Start/Stop/Restart
rdb client_vm stop_vm 12345
rdb client_vm start_vm 12345
rdb client_vm restart_vm 12345

# Delete VM (for non-admin users)
rdb client_vm delete_vm 12345   # Initiates deletion
# Note: Deletion takes 30-60 seconds to complete
```

### 4. Infrastructure as Code for Client VMs
```bash
# Create infrastructure.yaml for client VMs
cat > infrastructure.yaml << EOF
---
resources:
  # Web server VM
  web-server:
    type: client_vm
    fields:
      hostname: web-server-01
      cloud_provider_id: radibase    # Resolves to ID 121
      cloud_region_id: sof           # Resolves to ID 89
      dc_id: SOF1                    # Resolves to ID 44
      product_group_id: VPS-SOF1     # Resolves to ID 56
      product_id: Z1-VM2-SOF1        # 2 CPU, 2GB RAM
      vpc_id: rdb                    # Resolves to VPC ID
      net0_id: thouse2               # Network interface
      vm_image_id: ubuntu-22.04      # OS image
      ssh_key_id: georgi-runner      # Your SSH key

  # Database server VM
  db-server:
    type: client_vm
    fields:
      hostname: db-server-01
      cloud_provider_id: radibase
      cloud_region_id: sof
      dc_id: SOF1
      product_group_id: VPS-SOF1
      product_id: Z1-VM4-SOF1        # 4 CPU, 4GB RAM
      vpc_id: rdb
      net0_id: thouse2
      vm_image_id: ubuntu-22.04
      ssh_key_id: georgi-runner
EOF

# Deploy infrastructure with state tracking
rdb iac plan infrastructure.yaml --state infra
rdb iac apply infrastructure.yaml --state infra

# Later, destroy all resources
rdb iac destroy infrastructure.yaml --state infra
```

### 5. Automation Scripts for Client VMs
```bash
#!/bin/bash
export RDB_API_BEARER_TOKEN="your_token"

# Get client VM ID and manage it
VM_ID=$(rdb client_vm list --hostname "web-01" --output json | jq -r '.data[0].id')
rdb client_vm start_vm $VM_ID
echo "Started VM: $VM_ID"

# Batch operations on multiple VMs
for hostname in web-01 web-02 web-03; do
  VM_ID=$(rdb client_vm list --hostname "$hostname" --output json | jq -r '.data[0].id')
  if [ ! -z "$VM_ID" ]; then
    rdb client_vm restart_vm $VM_ID
    echo "Restarted VM: $hostname (ID: $VM_ID)"
  fi
done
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

## Quick Reference for Client VMs

```bash
# Essential client VM commands
export RDB_API_BEARER_TOKEN="token"        # Authentication
rdb client_vm --help                       # Show VM operations
rdb client_vm list                         # List your VMs
rdb client_vm view <id>                    # View VM details
rdb client_vm create --interactive         # Create new VM
rdb client_vm start_vm <id>                # Start VM
rdb client_vm stop_vm <id>                 # Stop VM
rdb client_vm restart_vm <id>              # Restart VM
rdb client_vm delete_vm <id>               # Delete VM

# Infrastructure as Code
rdb iac plan <file.yaml>              # Preview changes
rdb iac apply <file.yaml>             # Deploy infrastructure
rdb iac import <name> <type> <id>     # Import existing
rdb iac destroy <file.yaml>           # Remove infrastructure
rdb iac validate <file.yaml>          # Check syntax

# Useful flags
--output json          # JSON output
--interactive         # Guided creation
--all                # Show all resources
--debug               # Debug output
--verbose             # Detailed help
```

## Resource Types for Non-Admin Users

### Client Resources (Non-Admin)
- **client_vm** - Your Virtual Machines
- **client_database** - Your Databases
- **client_lb** - Your Load Balancers
- **client_net** - Your Networks
- **client_dns_record** - Your DNS Records
- **client_ssh_key** - Your SSH Keys
- **client_backup** - Your Backups
- **client_snapshot** - Your VM Snapshots

### Important Notes for Client VMs
1. **VM Actions**: Use `start_vm`, `stop_vm`, `restart_vm`, `delete_vm` (not just `start`, `stop`, etc.)
2. **VM Deletion**: The `delete_vm` action queues deletion (takes 30-60 seconds)
3. **Required Fields**: When creating VMs, all `_id` fields are required:
   - `cloud_provider_id`, `cloud_region_id`, `dc_id`
   - `product_group_id`, `product_id`
   - `vpc_id`, `net0_id`
   - `vm_image_id`, `ssh_key_id`

### Available VM Products (Examples)
```bash
# Sofia datacenter products
Z1-VM1-SOF1  # 1 CPU, 1GB RAM
Z1-VM2-SOF1  # 2 CPU, 2GB RAM
Z1-VM4-SOF1  # 4 CPU, 4GB RAM
Z1-VM8-SOF1  # 8 CPU, 8GB RAM

# Use these in product_id field when creating VMs
```

Run `rdb --help` to see all resources available to you based on your permissions.