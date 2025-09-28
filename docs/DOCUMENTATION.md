# Documentation Features

RDB CLI includes three powerful documentation systems, all built into the single binary.

## 1. Documentation Generator

Generate comprehensive documentation for any resource.

### Commands
```bash
# Single resource
rdb docs generate --resource client_vm

# By module
rdb docs generate --module host

# All resources
rdb docs generate --all

# HTML format
rdb docs generate --resource client_vm --format html > vm-docs.html
```

### Features
- Field descriptions with types
- Required vs optional indicators
- Validation rules
- Smart example values
- Available actions

## 2. OpenAPI/Swagger UI

Interactive API documentation with live testing capabilities.

### Commands
```bash
# Start Swagger UI (opens browser)
rdb openapi serve

# Custom port
rdb openapi serve --port 9090

# Generate OpenAPI spec
rdb openapi generate > api-spec.json
```

### Access Points
- http://localhost:8080 - Swagger UI interface
- http://localhost:8080/openapi.json - Raw OpenAPI specification

### Use Cases
- Interactive API exploration
- Test API calls with real data
- Generate client SDKs
- API documentation websites

### SDK Generation
```bash
# Generate OpenAPI spec
rdb openapi generate > openapi.json

# Generate Python SDK
npx @openapitools/openapi-generator-cli generate \
  -i openapi.json \
  -g python \
  -o python-sdk/

# Generate JavaScript SDK
npx @openapitools/openapi-generator-cli generate \
  -i openapi.json \
  -g javascript \
  -o js-sdk/
```


### SDK Generation Workflow

#### 1. OpenAPI Specification Generation

```bash
  rdb openapi generate > openapi.json
```
    - Exports the complete OpenAPI 3.0 specification for all 400+ RDB resources
    - Creates a machine-readable API contract file


#### 2. Python SDK Generation

```python
    - Uses OpenAPI Generator to create a fully-functional Python client library
    - Developers can then: pip install ./python-sdk and use it like:

  from rdb_sdk import ApiClient, VmsApi
  api = VmsApi(ApiClient(bearer_token="..."))
  vms = api.list_vms()
  api.create_vm(hostname="web-01", ...)
```

#### 3. JavaScript SDK Generation

    - Creates a JavaScript/TypeScript client library
    - Can be published to npm and used in web apps:
```javascript
  import { VmsApi } from 'rdb-sdk';

  const api = new VmsApi({ token: '...' });
  const vms = await api.listVms();
```
  Benefits

  - Zero manual SDK maintenance - SDKs auto-update when your API changes
  - Type safety - Generated code includes proper types/models
  - Multiple languages - Support Python, JS, Go, Java, C#, Ruby, etc.
  - Consistent API clients - All SDKs follow the same patterns
  - Documentation included - Generated SDKs include inline docs from your OpenAPI spec

  This enables external developers to integrate with your RDB API without writing HTTP code manually.


## 3. MCP for AI Assistants

See [MCP.md](MCP.md) for complete AI integration guide.

### Quick Setup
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

## Feature Comparison

| Feature | Purpose | Output | Best For |
|---------|---------|---------|----------|
| `rdb docs generate` | Static documentation | Markdown/HTML files | Reference guides, wikis |
| `rdb openapi serve` | Interactive API explorer | Live Swagger UI | Testing, learning |
| `rdb openapi generate` | API specification | OpenAPI 3.0 JSON | SDK generation |
| `rdb mcp serve` | AI assistant integration | JSON-RPC server | Ai Agents |

## Examples

### Create Complete Documentation Site
```bash
#!/bin/bash
# Generate documentation for all resources

mkdir -p docs/resources

# Generate individual resource docs
for resource in $(rdb --all --help | grep -E '^\s+\w+' | awk '{print $1}'); do
  echo "Generating docs for $resource..."
  rdb docs generate --resource $resource --format html > docs/resources/$resource.html
done

# Generate API spec
rdb openapi generate > docs/api-spec.json

# Start documentation server
cd docs && python -m http.server 8000
```

### Quick API Testing
```bash
# Start Swagger UI
rdb openapi serve

# Browser opens automatically
# 1. Enter your bearer token in Authorize button
# 2. Try any endpoint with "Try it out"
# 3. See real responses from your API
```

### AI Assistant Workflow
```bash
# 1. Test MCP server
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' | rdb mcp serve | jq

# 2. Configure Claude (see MCP.md)

# 3. Ask Claude:
# "List all VMs using RDB"
# "Create a database named test-db"
```

## Performance

| Feature | Metric | Value |
|---------|--------|-------|
| **Docs Generate** | Time per resource | <100ms |
| **OpenAPI Generate** | Total paths | 935 |
| | Total schemas | 1158 |
| | Generation time | <1 second |
| **Swagger UI** | Startup time | <500ms |
| | Default port | 8080 |
| **MCP Server** | Startup time | 100ms |
| | Memory usage | 2MB initial |

## Security Notes

- Never commit generated docs with sensitive data
- Use read-only tokens for documentation generation
- Don't expose Swagger UI on public networks
- Clear browser cache after using Swagger UI with tokens
- Use separate tokens for AI assistant access