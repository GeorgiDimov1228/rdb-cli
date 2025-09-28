# RDB CLI Customer Guide

## Installation

```bash
# Download latest release
curl -L https://github.com/radibase/rdb-cli/releases/latest/download/rdb-linux-amd64 -o rdb
chmod +x rdb
sudo mv rdb /usr/local/bin/

# Configure
export RDB_API_BEARER_TOKEN="your-token-here"
export RDB_API_BASE_URL="https://api.radibase.com"
```

## 1. API Documentation (OpenAPI/Swagger)

### Generate OpenAPI Spec
```bash
# JSON format
rdb openapi generate --output api.json

# YAML format
rdb openapi generate --format yaml --output api.yaml
```

### Interactive Swagger UI
```bash
# Start Swagger UI on http://localhost:8080
rdb openapi serve

# Custom port
rdb openapi serve --port 3000
```

### Generate JSON Schemas
```bash
# All schemas to directory
rdb openapi jsonschema --output-dir ./schemas

# Specific resource
rdb openapi jsonschema --resource client_vms
```

## 2. Generate Documentation

### HTML Documentation
```bash
# Single resource
rdb docs generate --resource client_vm --format html > vm-docs.html

# All resources
rdb docs generate --all --format html --output docs.html
```

### Markdown Documentation
```bash
# Resource documentation
rdb docs generate --resource database --format markdown

# List all available resources
rdb docs list-resources
```

## 3. AI Assistant Integration (MCP)

### Setup for Claude Desktop

Add to Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "rdb-cli": {
      "command": "rdb",
      "args": ["mcp", "serve"],
      "env": {
        "RDB_API_BEARER_TOKEN": "your-token-here",
        "RDB_API_BASE_URL": "https://api.radibase.com"
      }
    }
  }
}
```

Restart Claude Desktop. Now you can:
- "List all VMs in production"
- "Create a new database called analytics"
- "Show resources available in host module"
- "Delete VM with ID 12345"

### Manual MCP Testing
```bash
# Test MCP server
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' | rdb mcp serve

# List available tools (returns 5 smart tools)
echo '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' | rdb mcp serve
```

## 4. Client SDK Generation

Use generated OpenAPI spec with any SDK generator:

```bash
# Generate TypeScript client
npx @openapitools/openapi-generator-cli generate \
  -i api.json \
  -g typescript-axios \
  -o ./typescript-sdk

# Generate Python client
pip install openapi-generator-cli
openapi-generator-cli generate \
  -i api.json \
  -g python \
  -o ./python-sdk

# Generate Go client
openapi-generator-cli generate \
  -i api.json \
  -g go \
  -o ./go-sdk
```

## 5. Quick Examples

### Resource Discovery
```bash
# List all resources you have access to
rdb --help

# Search for VM-related resources
rdb --help | grep vm

# Get detailed help for a resource
rdb client_vm --help --verbose
```

### Common Operations
```bash
# List VMs
rdb client_vm list

# Create VM interactively
rdb client_vm create --interactive

# View VM details
rdb client_vm view 12345

# Delete VM
rdb client_vm delete 12345
```

### Export Data
```bash
# JSON output for automation
rdb client_vm list --output json | jq '.data[] | .hostname'

# Save to file
rdb database list --output json > databases.json
```

## 6. Infrastructure as Code

```yaml
# infrastructure.yaml
resources:
  prod-vpc:
    type: vpc
    fields:
      name: production

  web-server:
    type: client_vm
    fields:
      hostname: web-01
      vpc_id: prod-vpc  # Reference other resource
```

```bash
# Validate
rdb iac validate infrastructure.yaml

# Deploy
rdb iac apply infrastructure.yaml

# Destroy
rdb iac destroy infrastructure.yaml
```

## Features Summary

| Feature | Command | Output |
|---------|---------|--------|
| **OpenAPI Spec** | `rdb openapi generate` | 935 paths, 1158 schemas |
| **Swagger UI** | `rdb openapi serve` | Interactive API explorer |
| **JSON Schemas** | `rdb openapi jsonschema` | Validation schemas |
| **HTML Docs** | `rdb docs generate --format html` | Web documentation |
| **AI Assistant** | `rdb mcp serve` | 5 smart tools for AI |
| **Resource List** | `rdb --help` | 402 resources |

## Troubleshooting

```bash
# Debug mode
RDB_DEBUG=1 rdb client_vm list

# Check version
rdb version

# Validate config
rdb client_vm list --debug

# Test API connection
curl -H "Authorization: Bearer $RDB_API_BEARER_TOKEN" $RDB_API_BASE_URL/common/users
```

## Support

- Documentation: `rdb docs generate --all`
- API Explorer: `rdb openapi serve`
- Resource Help: `rdb [resource] --help --verbose`
- GitHub Issues: https://github.com/radibase/rdb-cli/issues