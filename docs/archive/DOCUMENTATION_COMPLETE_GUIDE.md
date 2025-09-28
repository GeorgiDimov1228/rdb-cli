# RDB CLI Documentation Features - Complete Guide

## Overview

RDB CLI provides **three powerful documentation systems**:

1. **Built-in Docs** - Generate docs for any resource
2. **OpenAPI/Swagger** - Interactive API documentation
3. **MCP Server** - AI assistant integration

## 1. Built-in Documentation Generator

### Generate docs for a specific resource
```bash
# Markdown format (default)
rdb docs generate --resource client_vm

# HTML format
rdb docs generate --resource client_vm --format html

# Save to file
rdb docs generate --resource client_vm > vm-docs.md
```

### Generate docs for all resources
```bash
# All resources in a module
rdb docs generate --module host

# Everything
rdb docs generate --all
```

### What you get:
- Field descriptions and types
- Required vs optional fields
- Validation rules
- Example values
- Available actions

## 2. OpenAPI/Swagger UI

### Start the Swagger UI server
```bash
# Start server (opens browser automatically)
rdb openapi serve

# Custom port
rdb openapi serve --port 9090

# No auto-open browser
rdb openapi serve --no-open
```

### Access points:
- http://localhost:8080 - Swagger UI
- http://localhost:8080/openapi.json - Raw OpenAPI spec

### Generate OpenAPI spec file
```bash
# Generate OpenAPI 3.0 specification
rdb openapi generate > api-spec.json

# Generate for specific module
rdb openapi generate --module host > host-api.json
```

### Use cases:
- Interactive API exploration
- Test API calls directly
- Generate client SDKs
- API documentation website

## 3. MCP Server for AI Assistants

### Configure Claude Desktop

**macOS:**
```bash
# Edit config
nano ~/Library/Application\ Support/Claude/claude_desktop_config.json
```

**Windows:**
```bash
# Edit config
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

### What you can ask Claude:
- "List all VMs in RDB"
- "Create a new database in RDB"
- "Search for network resources"
- "Show me the schema for client_vms"
- "Update VM with ID 12345 hostname to web-02"

## Quick Start Examples

### Example 1: Document your VMs
```bash
# Generate comprehensive VM documentation
rdb docs generate --resource client_vm --format html > vm-guide.html

# Open in browser
open vm-guide.html  # macOS
start vm-guide.html # Windows
```

### Example 2: Explore API interactively
```bash
# Start Swagger UI
rdb openapi serve

# Browser opens automatically
# Try out API calls with your credentials
```

### Example 3: Use with AI
```bash
# Test MCP server first
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' | rdb mcp serve | jq

# Configure Claude Desktop (see above)
# Ask Claude: "Use RDB to list my VMs"
```

## Complete Workflow Example

### Scenario: New team member onboarding

**1. Generate resource documentation:**
```bash
# Create docs directory
mkdir rdb-docs

# Generate docs for common resources
rdb docs generate --resource client_vm > rdb-docs/vms.md
rdb docs generate --resource database > rdb-docs/databases.md
rdb docs generate --resource vpc > rdb-docs/networks.md
```

**2. Start interactive API explorer:**
```bash
# Start Swagger UI for hands-on learning
rdb openapi serve --port 8080
```

**3. Setup AI assistant:**
```json
{
  "mcpServers": {
    "rdb-cli": {
      "command": "/usr/local/bin/rdb",
      "args": ["mcp", "serve"],
      "env": {
        "RDB_API_BASE_URL": "https://box.radibase.com",
        "RDB_API_BEARER_TOKEN": "training-token"
      }
    }
  }
}
```

**4. Provide learning resources:**
```bash
# Generate complete API specification
rdb openapi generate > rdb-api-spec.json

# Create SDK if needed
openapi-generator-cli generate \
  -i rdb-api-spec.json \
  -g python \
  -o rdb-python-sdk/
```

## Feature Comparison

| Feature | Use Case | Output | Best For |
|---------|----------|--------|----------|
| `rdb docs generate` | Static documentation | Markdown/HTML files | Reference guides, wikis |
| `rdb openapi serve` | Interactive exploration | Live Swagger UI | Testing, learning API |
| `rdb openapi generate` | API specification | OpenAPI JSON | SDK generation, documentation |
| `rdb mcp serve` | AI integration | JSON-RPC server | Claude Desktop, AI automation |

## Advanced Usage

### Custom documentation site
```bash
# Generate all docs
for resource in $(rdb --all --help | grep -E '^\s+\w+' | awk '{print $1}'); do
  rdb docs generate --resource $resource > docs/$resource.md
done

# Use with static site generator (e.g., MkDocs)
mkdocs build
```

### API client generation
```bash
# Generate OpenAPI spec
rdb openapi generate > openapi.json

# Generate clients
npx @openapitools/openapi-generator-cli generate \
  -i openapi.json \
  -g javascript \
  -o js-client/

npx @openapitools/openapi-generator-cli generate \
  -i openapi.json \
  -g python \
  -o python-client/
```

### Automated documentation updates
```bash
#!/bin/bash
# Update docs daily via cron

# Generate fresh docs
rdb openapi generate > /var/www/api/spec.json
rdb docs generate --all --format html > /var/www/docs/index.html

# Restart doc server if needed
systemctl reload nginx
```

## Security Best Practices

### For Documentation
- Don't include tokens in generated docs
- Review docs before sharing publicly
- Use read-only tokens for doc generation

### For Swagger UI
- Don't expose on public internet
- Use localhost binding only
- Clear browser cache after use

### For MCP/AI
- Use separate tokens for AI access
- Limit permissions to necessary operations
- Rotate tokens regularly
- Never share config files with tokens

## Troubleshooting

### Docs not generating?
```bash
# Check if resource exists
rdb --all --help | grep resource_name

# Verify form definitions loaded
ls modules/rdb/*/forms/*.json | wc -l  # Should be ~402
```

### Swagger UI not opening?
```bash
# Check if port is in use
lsof -i :8080  # macOS/Linux
netstat -ano | findstr :8080  # Windows

# Try different port
rdb openapi serve --port 9090
```

### MCP not working with Claude?
```bash
# Test MCP server standalone
./test_mcp.sh

# Check Claude config path
ls ~/Library/Application\ Support/Claude/  # macOS

# Verify binary path
which rdb  # Use this exact path in config
```

## Summary

The RDB CLI provides comprehensive documentation capabilities:
- **Generate** docs for any resource
- **Explore** APIs interactively with Swagger
- **Integrate** with AI assistants via MCP
- All features are **built into the single CLI binary**
- No additional services or installations required