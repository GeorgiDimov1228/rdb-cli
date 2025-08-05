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

### 3. Automation Scripts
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
2. **Interactive for complex**: Use `--interactive` for resources with many fields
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