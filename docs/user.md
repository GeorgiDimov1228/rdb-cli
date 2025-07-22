# RDB CLI User Guide

RDB CLI is a **schema-driven CLI** managing Radibase cloud infrastructure with **402 dynamically generated commands** from 3 modules: common (68), host (299), and sell (35) resources.

## Setup

```bash
# 1. Download binary (choose your method)
# Option A: Direct download
curl -L https://releases.example.com/rdb-cli/latest/rdb-linux -o rdb && chmod +x rdb

# Option B: GitHub releases  
gh release download --repo your-org/rdb-cli --pattern "rdb-*" && chmod +x rdb-*

# 2. Set auth token (REQUIRED)
export RDB_API_BEARER_TOKEN="your_token_here"

# 3. Verify
./rdb --help && ./rdb client_vm list --limit 1
```

**Optional**: `RDB_DEBUG=1`, `RDB_OUTPUT_FORMAT=json`, custom SSH key path

**Note**: The CLI dynamically loads resource definitions at runtime - no additional setup needed!

## Basic Usage

### Discovery
```bash
./rdb --help                    # Available resources
./rdb vm --help                 # VM operations  
./rdb vm --verbose              # All actions & fields
./rdb vm --fields               # Field details only
./rdb vm --examples             # Usage examples
```

### Resource Management
```bash
# List (ID is always first column)
./rdb client_vm list
./rdb client_vm list --hostname "web-01"

# Operations (use ID from first column)
./rdb client_vm view 34643
./rdb client_vm update 34643 --hostname "new-name"
./rdb client_vm delete_vm 34643
./rdb client_vm resize_vm 34643 --product_id 5
```

### Creation
```bash
# Interactive (recommended)
./rdb client_vm create --interactive

# Direct
./rdb client_vm create --hostname "server" --ram 4096 [other required fields]
```

## Advanced Usage

### Scripting
```bash
# JSON output for automation
./rdb client_vm list --output json

# Store ID for reuse
VM_ID=$(./rdb client_vm list --hostname "web-01" --output json | jq -r '.data[].id')
./rdb client_vm start_vm $VM_ID
```

### Help Levels
- `--help`: Basic command info
- `--verbose`: Complete capabilities 
- `--fields`: Data model only
- `--examples`: Copy-paste patterns
- `--interactive`: Guided creation

### Output Formats
- `--output table` (default): Human readable
- `--output json`: Machine readable
- `--debug`: Show HTTP requests

## Key Workflows

1. **Create**: `./rdb client_vm create --interactive`
2. **Manage**: `./rdb client_vm list` → note ID from first column → `./rdb client_vm view/update/delete ID`
3. **Explore**: `./rdb resource --verbose` to see all capabilities
4. **Automate**: Use `--output json` + jq for scripting

## Troubleshooting

```bash
# Commands missing
git submodule update --init --recursive && make build

# Auth errors  
echo $RDB_API_BEARER_TOKEN  # Should show token
./rdb client_vm list --debug  # See HTTP errors

# Debug
export RDB_DEBUG=1  # Persistent debug mode
./rdb vm --verbose  # See all available fields/actions
```

## Resource Types

Explore: `user`, `role`, `database`, `network`, `load_balancer`, `vm`, `vpc`, etc.
Each follows the same pattern: `list` → `view/update/delete ID` → `actions ID`

**Core Principle**: The ID in the first column of any `list` command is what you use for all other operations.