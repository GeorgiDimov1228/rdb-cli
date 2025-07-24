# RDB CLI User Guide

RDB CLI is a **schema-driven CLI** managing Radibase cloud infrastructure with **402 dynamically generated commands** from 3 modules: common (68), host (299), and sell (35) resources.

## Setup

```bash
# 1. Get binary

curl -L https://releases.example.com/rdb-cli/latest/rdb-linux -o rdb && chmod +x rdb

gh release download --repo your-org/rdb-cli --pattern "rdb-*" && chmod +x rdb-*

make build 
# 2. Set auth token (REQUIRED)
export RDB_API_BEARER_TOKEN="your_token_here"

# 3. Verify
./rdb --help && ./rdb client_vm list --limit 1
```

## Configuration

### Quick Setup (Optional)
```bash
# Copy example config and customize
cp configs/config.example.yaml ~/.rdb-cli/config.yaml
# Edit with your settings
```

### Environment Variables
```bash
# Required
export RDB_API_BEARER_TOKEN="your_token_here"

# Optional
export RDB_API_BASE_URL="https://box.radibase.com/api"
export RDB_OUTPUT_FORMAT="json"                    # or "table" (default)
export RDB_SSH_PUBLIC_KEY_PATH="~/.ssh/custom.pub"
export RDB_DEBUG=1                                 # Enable debug output
```

### Config File Locations (in priority order)
- `./config.yaml` (current directory)
- `~/.rdb-cli/config.yaml` (recommended for personal setup)
- Environment variables override config file settings

### Example Configuration
See `configs/config.example.yaml` for a complete example with:
- API endpoint and authentication
- SSH key path configuration
- Output format preferences  
- Debug settings

**Note**: The CLI dynamically loads resource definitions at runtime - no additional setup needed!

## Basic Usage

### Discovery
```bash
./rdb --help                    # Available resources
./rdb vm --help                 # VM operations  
./rdb vm --help --verbose       # All actions & fields
./rdb vm --help --fields        # Field details only
./rdb docs generate --resource vm  # Comprehensive documentation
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
- `--help --verbose`: Complete capabilities 
- `--help --fields`: Data model only
- `rdb docs generate`: Comprehensive documentation with smart examples
- `--interactive`: Guided creation

### Output Formats
- `--output table` (default): Human readable
- `--output json`: Machine readable
- `--debug`: Show HTTP requests

### Documentation Generation
```bash
# Generate all resource documentation (markdown)
./rdb docs generate

# Generate HTML documentation
./rdb docs generate --format html

# Generate docs for specific resource
./rdb docs generate --resource vm

# Custom output directory
./rdb docs generate --output ./docs
```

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


## Interactive Mode for Creation

Interactive mode provides guided prompts for resource creation with flexible selection methods:
  - Select by option number (1-n)
  - Enter option code directly
  - Use partial name matching

The interactive mode supports **smart partial matching** for all options. Simply type part of the option name instead of selecting numbers.

### Quick Reference

| Category | Examples | Partial Matches |
|----------|----------|-----------------|
| **VPC** | RDB Netherlands, RDB Bulgaria | `netherlands`, `rdb`, `bulgaria`, `bulg` |
| **Network Interface** | Telehouse 1, Amsterdam 1, rdb-anycast-1 | `telehouse`, `amsterdam`, `anycast`, `test-ep` |
| **Cloud Provider** | Radibase | `radibase`, `radi`, `base` |
| **Regions** | Sofia, Amsterdam, Falkenstein | `sofia`, `amsterdam`, `falken` |
| **Products** | Z1-1CPU-1RAM-25SSD-SOF1 | `z1`, `1cpu`, `1ram`, `sof1` |
| **VM Images** | Ubuntu 22.04, Debian 11 | `ubuntu`, `debian`, `22`, `24.04` |
| **SSH Keys** | Dimitar Vanev - DevOps, Dan | `devops`, `dan`, `georgi` |
| **Data Centers** | SOF1, AMS1, FSN1 | `sof1`, `ams1`, `fsn1` |

### Usage Examples

```bash
# Instead of selecting option numbers, type partial matches:
VPC: netherlands          # Matches "RDB Netherlands"
Image: ubuntu 24         # Matches "Ubuntu 24.04"
SSH Key: devops          # Matches "Dimitar Vanev - DevOps"
Region: amsterdam        # Matches first Amsterdam option
Product: z1 1cpu         # Matches "Z1-1CPU-1RAM-25SSD-*"
```

**Notes:**
- Matching is **case-insensitive** (`ubuntu` = `UBUNTU` = `Ubuntu`)
- Use **space-separated keywords** for better matching (`ubuntu 24`, `z1 1cpu`)
- First match wins when multiple options contain your keywords