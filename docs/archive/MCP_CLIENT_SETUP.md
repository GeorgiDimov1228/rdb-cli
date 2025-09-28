# MCP Client Configuration Guide

## How MCP Works with RDB CLI

The MCP (Model Context Protocol) server is **built into the RDB CLI binary**. It's not a separate service or daemon - it's a command that runs when AI assistants need it.

```
rdb (single binary)
  └── mcp serve (built-in command that starts MCP server)
```

## Setup for Different AI Clients

### Claude Desktop (macOS/Windows)

1. **Find your Claude Desktop config file:**
   - macOS: `~/Library/Application Support/Claude/claude_desktop_config.json`
   - Windows: `%APPDATA%\Claude\claude_desktop_config.json`

2. **Add RDB CLI as an MCP server:**
```json
{
  "mcpServers": {
    "rdb-cli": {
      "command": "/usr/local/bin/rdb",
      "args": ["mcp", "serve"],
      "env": {
        "RDB_API_BASE_URL": "https://your-domain.radibase.com",
        "RDB_API_BEARER_TOKEN": "your-token-here"
      }
    }
  }
}
```

3. **Restart Claude Desktop**

4. **Test in Claude:**
   - Type: "Search for VM resources using RDB"
   - Claude will use the MCP server to search

### Configuration Options

#### Option 1: Environment Variables (Recommended for Security)
```json
{
  "mcpServers": {
    "rdb-cli": {
      "command": "/usr/local/bin/rdb",
      "args": ["mcp", "serve"],
      "env": {
        "RDB_API_BASE_URL": "https://box.radibase.com",
        "RDB_API_BEARER_TOKEN": "your-token-here",
        "RDB_DEBUG": "false",
        "RDB_MENU_FILTER_ENABLED": "true"
      }
    }
  }
}
```

#### Option 2: Config File Path
```json
{
  "mcpServers": {
    "rdb-cli": {
      "command": "/usr/local/bin/rdb",
      "args": ["mcp", "serve", "--config", "/path/to/config.yaml"]
    }
  }
}
```

#### Option 3: Use Default Config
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
*This uses ~/.rdb-cli/config.yaml if it exists*

## What Happens When Claude Uses MCP

1. **Claude needs RDB data** → Decides to use MCP tools
2. **Starts process**: Runs `rdb mcp serve` as subprocess
3. **Communication**: Sends JSON-RPC messages via stdin/stdout
4. **RDB CLI**:
   - Receives commands
   - Makes API calls to Radibase
   - Returns results as JSON
5. **Process ends**: When task complete, process terminates

## Available MCP Tools

When configured, Claude gets access to 5 universal tools:

1. **search_resources** - Find resources by name/type
2. **resource_operation** - CRUD operations on any resource
3. **batch_operation** - Multiple operations at once
4. **get_resource_schema** - Get fields for a resource
5. **vm_operations** - Common VM shortcuts

## Prerequisites

### 1. RDB CLI Installed
```bash
# Download and install
curl -L https://your-download-url/rdb -o /usr/local/bin/rdb
chmod +x /usr/local/bin/rdb

# Verify
rdb version
```

### 2. RDB CLI Configured
```bash
# Set up credentials
export RDB_API_BEARER_TOKEN="your-token"
export RDB_API_BASE_URL="https://your.radibase.com"

# Or use config file
cat > ~/.rdb-cli/config.yaml << EOF
api:
  base_url: https://your.radibase.com
  bearer_token: your-token-here
EOF

# Test connection
rdb client_vm list
```

### 3. Test MCP Server Manually
```bash
# Should return server info
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' | rdb mcp serve | jq
```

## Security Considerations

### DO ✅
- Store tokens in environment variables
- Use read-only tokens if only querying
- Restrict file permissions on config files
- Use separate tokens for different environments

### DON'T ❌
- Commit tokens to version control
- Share config files with tokens
- Use admin tokens for MCP access
- Enable debug mode in production

## Troubleshooting

### MCP not working in Claude?

1. **Check binary path**:
```bash
which rdb  # Should show full path
```

2. **Test MCP server**:
```bash
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' | rdb mcp serve
```

3. **Check Claude config**:
```bash
# macOS
cat ~/Library/Application\ Support/Claude/claude_desktop_config.json

# Windows
type %APPDATA%\Claude\claude_desktop_config.json
```

4. **Enable debug logging**:
```json
{
  "mcpServers": {
    "rdb-cli": {
      "command": "/usr/local/bin/rdb",
      "args": ["mcp", "serve", "--debug"],
      "env": {
        "RDB_DEBUG": "true"
      }
    }
  }
}
```

### Common Issues

**"Command not found"**
- Use absolute path to rdb binary
- Example: `/usr/local/bin/rdb` not just `rdb`

**"Permission denied"**
```bash
chmod +x /usr/local/bin/rdb
```

**"Invalid token"**
- Check token in environment variables
- Verify token hasn't expired
- Test with: `rdb client_vm list`

**"No resources found"**
- Check if modules/submodules are present
- Run: `ls modules/rdb/*/forms/*.json | wc -l`
- Should show ~402 files

## Advanced Configuration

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

### With Custom Config
```json
{
  "mcpServers": {
    "rdb-custom": {
      "command": "/usr/local/bin/rdb",
      "args": ["mcp", "serve", "--config", "/etc/rdb/production.yaml"],
      "env": {
        "RDB_MENU_FILTER_ENABLED": "false"
      }
    }
  }
}
```

## How It's Different from API/SDK

| Aspect | Direct API | SDK | MCP Server |
|--------|-----------|-----|------------|
| **What it is** | REST endpoints | Language library | AI tool interface |
| **Used by** | Developers | Applications | AI assistants |
| **Protocol** | HTTP/REST | Language-specific | JSON-RPC over stdio |
| **Authentication** | Bearer token | Bearer token | Bearer token via config |
| **Integration** | Code required | Import library | Config file only |
| **Tools** | None | Methods/Functions | 5 universal tools |

## Summary

- MCP server is **built into** the RDB CLI binary
- Runs as **subprocess** when AI needs it
- Configure via **Claude Desktop config**
- Uses same **credentials** as regular CLI
- Provides **5 smart tools** instead of 2000+
- **No separate service** to install or maintain