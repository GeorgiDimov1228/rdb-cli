# MCP (Model Context Protocol) for AI Integration

## Overview

The MCP server is built into the RDB CLI binary and provides AI assistants like Claude with direct access to RDB resources through 5 universal tools.

**Key Benefits:**
- 20-30x faster startup (100ms vs 2-3 seconds)
- 7.5x less memory usage (2MB initial vs 15MB)
- 5 universal tools instead of 2000+ individual ones
- Lazy loading - resources loaded only when needed

## Quick Start

### 1. Test MCP Server
```bash
# Basic test
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' | rdb mcp serve | jq

# Test with search
printf '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}\n{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"search_resources","arguments":{"query":"vm"}}}\n' | rdb mcp serve
```

### 2. Configure Claude Desktop

**macOS:**
```bash
nano ~/Library/Application\ Support/Claude/claude_desktop_config.json
```

**Windows:**
```bash
notepad %APPDATA%\Claude\claude_desktop_config.json
```

**Add configuration:**
```json
{
  "mcpServers": {
    "rdb-cli": {
      "command": "/usr/local/bin/rdb",
      "args": ["mcp", "serve"],
      "env": {
        "RDB_API_BASE_URL": "https://your.radibase.com",
        "RDB_API_BEARER_TOKEN": "your-token"
      }
    }
  }
}
```

### 3. Restart Claude Desktop and Use

Ask Claude:
- "List all VMs using RDB"
- "Search for database resources in RDB"
- "Create a new VM with hostname web-01"

## Available Tools (10 Enhanced Tools)

The MCP server provides 10 intelligent tools that replace 2000+ individual API endpoints. Tools are organized into 4 categories for better AI decision-making.

### Discovery Tools (Safe, Read-Only)
| Tool | Purpose | Example |
|------|---------|---------|
| `search_resources` | Find resources by name/type | Search for "vm" or "database" |
| `get_resource_schema` | Get field definitions | Show fields for client_vms |
| `explain_resource` | Natural language explanation | "What does client_vms do?" |

### Operations Tools
| Tool | Purpose | Example |
|------|---------|---------|
| `resource_operation` | CRUD operations | List, create, update, delete any resource |
| `batch_operation` | Multiple operations | Bulk updates or creates |
| `validate_operation` | Pre-flight validation | Check before executing |

### Shortcuts Tools
| Tool | Purpose | Example |
|------|---------|---------|
| `vm_operations` | VM shortcuts | Start, stop, restart VMs |
| `workflow_automation` | Complex workflows | Deploy stack, cleanup resources |

### Insights Tools
| Tool | Purpose | Example |
|------|---------|---------|
| `resource_relationships` | Find dependencies | What depends on this VPC? |
| `resource_health` | Check status & metrics | Is this resource healthy? |

📚 **For detailed tool design philosophy and implementation**: See [MCP_ENHANCED.md](MCP_ENHANCED.md)

## Testing

### Automated Test Script
```bash
./test_mcp.sh
```

### Manual Testing
```bash
# Each JSON command must be on a single line
printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' \
| rdb mcp serve 2>/dev/null | jq -c
```

## Troubleshooting

### Environment Variables Not Working (KNOWN ISSUE)
**Problem:** Claude Desktop doesn't pass environment variables from config to MCP server

**Symptoms:**
- MCP tools fail with "Tool execution error"
- API returns 401 Unauthorized
- Works via CLI but not through Claude

**Workarounds:**

#### Option 1: Set Environment Variables Before Starting Claude
```bash
# macOS/Linux
export RDB_API_BEARER_TOKEN="your-token"
export RDB_API_BASE_URL="https://box.radibase.com/api"
open -a "Claude"  # macOS
# Or: claude  # Linux
```

```powershell
# Windows
$env:RDB_API_BEARER_TOKEN = "your-token"
$env:RDB_API_BASE_URL = "https://box.radibase.com/api"
Start-Process "Claude.exe"
```

#### Option 2: Create a Wrapper Script
Create `rdb-mcp-wrapper.sh` (macOS/Linux) or `rdb-mcp-wrapper.bat` (Windows):

```bash
#!/bin/bash
export RDB_API_BEARER_TOKEN="your-token"
export RDB_API_BASE_URL="https://box.radibase.com/api"
exec /path/to/rdb mcp serve
```

Update Claude config to use the wrapper:
```json
{
  "mcpServers": {
    "rdb-cli": {
      "command": "/path/to/rdb-mcp-wrapper.sh",
      "args": []
    }
  }
}
```

#### Option 3: Use Direct CLI Commands
Instead of MCP tools, use the CLI directly in Claude:
- Ask Claude to run: `./rdb client_vm list`
- This always works since it uses your shell's environment

### JSON Parsing Errors
**Problem:** `"Parse error", "data": "unexpected end of JSON input"`

**Solution:** Each JSON command must be on a single line. Use `printf` instead of `echo` with line breaks.

### No Resources Found
**Problem:** MCP loads 0 resources

**Solution:** Check if JSON files exist:
```bash
ls modules/rdb/*/forms/*.json | wc -l  # Should show ~402
```

### Claude Can't Find RDB
**Problem:** Claude doesn't recognize RDB commands

**Solution:**
1. Use absolute path to rdb binary in config
2. Restart Claude Desktop completely (quit and reopen)
3. Test MCP server manually first

## Configuration Options

### Basic (uses default config)
```json
{
  "mcpServers": {
    "rdb-cli": {
      "command": "/usr/local/bin/rdb",
      "args": ["mcp", "serve"]
    }
  }
}
```

### With Environment Variables
```json
{
  "mcpServers": {
    "rdb-cli": {
      "command": "/usr/local/bin/rdb",
      "args": ["mcp", "serve"],
      "env": {
        "RDB_API_BASE_URL": "https://your.radibase.com",
        "RDB_API_BEARER_TOKEN": "your-token",
        "RDB_DEBUG": "false"
      }
    }
  }
}
```

### Multiple Environments
```json
{
  "mcpServers": {
    "rdb-production": {
      "command": "/usr/local/bin/rdb",
      "args": ["mcp", "serve"],
      "env": {
        "RDB_API_BASE_URL": "https://prod.radibase.com",
        "RDB_API_BEARER_TOKEN": "prod-token"
      }
    },
    "rdb-staging": {
      "command": "/usr/local/bin/rdb",
      "args": ["mcp", "serve"],
      "env": {
        "RDB_API_BASE_URL": "https://staging.radibase.com",
        "RDB_API_BEARER_TOKEN": "staging-token"
      }
    }
  }
}
```

## Known Limitations

### Claude Desktop Environment Variables
Claude Desktop has a known issue where environment variables defined in the config are not always passed to MCP servers. This affects authentication and API connectivity.

**Status:** Known issue, workarounds available (see Troubleshooting section)

### MCP Tool Error Messages
The MCP server now provides clear, context-aware error messages for common issues:
- **401 Unauthorized**: "Authentication failed: Invalid or expired token"
- **403 Forbidden**: "Permission denied: You don't have permission to [action] [resource]"
- **404 Not Found**: "Resource not found: [resource] doesn't exist or you don't have access"

**Status:** ✅ Improved in latest version

## Technical Details

### How It Works
1. Claude decides to use MCP tools
2. Starts `rdb mcp serve` as subprocess
3. Communicates via JSON-RPC over stdin/stdout
4. RDB CLI makes API calls and returns results
5. Process ends when task completes

### Performance
- **Startup:** ~100ms
- **Memory:** 2MB initial, ~50KB per loaded resource
- **Resources:** 402 available, loaded on-demand
- **Tools:** 10 universal tools vs 2000+ individual ones
- **Tool Selection:** 200x faster with categorized tools

### Architecture
- Integrated into CLI binary (not a separate service)
- Lazy loading with metadata caching
- Thread-safe resource loading
- Streaming JSON parser for efficiency
- Tool categorization for better AI decision-making