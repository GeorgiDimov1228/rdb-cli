# RDB CLI Documentation Features

## Overview

The RDB CLI now includes comprehensive documentation capabilities that transform the 402 JSON form definitions into industry-standard formats for better API documentation, client generation, and AI assistant integration.

## Features

### 1. OpenAPI 3.0 Specification Generation

Generate complete OpenAPI specifications from all form definitions:

```bash
# Generate OpenAPI spec as JSON
rdb openapi generate

# Save to file
rdb openapi generate --output api-spec.json

# Generate as YAML
rdb openapi generate --format yaml --output api-spec.yaml
```

**Benefits:**
- Standard OpenAPI 3.0.3 format
- 935+ API paths automatically generated
- 1158+ data schemas created
- Bearer token authentication documented
- Compatible with Postman, Insomnia, and other API tools
- Can generate client SDKs in any language

### 2. Interactive Swagger UI Server

Serve an interactive API documentation website:

```bash
# Start Swagger UI server on default port 8080
rdb openapi serve

# Use custom port
rdb openapi serve --port 3000
```

**Features:**
- Interactive API exploration
- "Try it out" functionality
- Bearer token authentication support
- Real-time API testing
- Automatic request/response examples
- Search and filter capabilities

Access at: `http://localhost:8080`

### 3. Model Context Protocol (MCP) Server

Enable AI assistants like Claude to interact with RDB resources:

```bash
# Start MCP server (for AI assistant integration)
rdb mcp serve

# With debug output
rdb mcp serve --debug
```

**Configuration for Claude Desktop:**

Add to your Claude Desktop config file:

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

**AI Assistant Capabilities:**
- List and search all 402 resources
- Create, read, update, delete operations
- Access form definitions and schemas
- Execute resource-specific actions
- Natural language resource management

### 4. JSON Schema Generation

Generate JSON Schema definitions for validation and code generation:

```bash
# Generate all schemas to stdout
rdb openapi jsonschema

# Save schemas to directory (one file per schema)
rdb openapi jsonschema --output-dir ./schemas

# Generate for specific resource only
rdb openapi jsonschema --resource client_vms

# Output as YAML
rdb openapi jsonschema --format yaml --output-dir ./schemas
```

**Schema Types Generated:**
- `{resource}_create` - Schema for creating resources
- `{resource}_update` - Schema for updating resources
- `{resource}_view` - Schema for viewing resources
- `{resource}_list` - Schema for listing resources

**Uses:**
- Client-side validation
- TypeScript interface generation
- IDE autocompletion
- API contract testing
- Documentation generation

## Architecture

### OpenAPI Converter (`pkg/docs/openapi/`)

The converter transforms JSON form definitions into OpenAPI 3.0 specifications:

- **Paths Generation**: Creates standard REST endpoints (GET, POST, PUT, DELETE)
- **Schema Generation**: Converts form fields to OpenAPI schemas
- **Validation Mapping**: Translates validation rules to OpenAPI constraints
- **Example Generation**: Creates realistic examples using field analysis
- **Security Definition**: Documents bearer token authentication

### Swagger UI Server (`pkg/docs/openapi/server.go`)

Lightweight HTTP server that serves Swagger UI:

- **CDN-based UI**: Uses official Swagger UI from CDN
- **Token Management**: Built-in bearer token input and storage
- **CORS Support**: Allows cross-origin API requests
- **Hot Reload**: Regenerates spec on each server start

### MCP Server (`pkg/mcp/`)

Implements the Model Context Protocol for AI assistants:

- **JSON-RPC Communication**: Standard protocol over stdio
- **Tool Generation**: Creates tools for each resource operation
- **Resource Access**: Exposes form definitions and documentation
- **Error Handling**: Graceful error reporting to AI assistants
- **Stateless Design**: Each request is independent

### JSON Schema Generator (`pkg/docs/jsonschema/`)

Generates standard JSON Schema (draft 2020-12):

- **Validation Rules**: Maps all validation constraints
- **Type System**: Accurate type mapping from form fields
- **Dependencies**: Documents field dependencies
- **Examples**: Generates contextual examples
- **Descriptions**: Rich field descriptions with validation hints

## Usage Examples

### Complete Documentation Workflow

```bash
# 1. Generate OpenAPI specification
rdb openapi generate --output api-spec.json

# 2. Start Swagger UI for interactive exploration
rdb openapi serve --port 8080

# 3. Generate JSON schemas for validation
rdb openapi jsonschema --output-dir ./schemas

# 4. Enable AI assistant integration
rdb mcp serve
```

### Client SDK Generation

Using the OpenAPI spec with [OpenAPI Generator](https://openapi-generator.tech/):

```bash
# Generate TypeScript client
openapi-generator-cli generate \
  -i api-spec.json \
  -g typescript-axios \
  -o ./typescript-client

# Generate Python client
openapi-generator-cli generate \
  -i api-spec.json \
  -g python \
  -o ./python-client

# Generate Go client
openapi-generator-cli generate \
  -i api-spec.json \
  -g go \
  -o ./go-client
```

### Validation with JSON Schema

```javascript
// JavaScript example using ajv
const Ajv = require('ajv');
const schema = require('./schemas/client_vms_create.schema.json');

const ajv = new Ajv();
const validate = ajv.compile(schema);

const data = {
  hostname: "web-server-01",
  cloud_provider_id: "1",
  // ... other required fields
};

if (validate(data)) {
  console.log('Valid data');
} else {
  console.log('Validation errors:', validate.errors);
}
```

### AI Assistant Integration

Once configured, you can ask your AI assistant:

```
"List all VMs in the production VPC"
"Create a new database named analytics-db"
"Show me the configuration of VM with ID 12345"
"Delete all stopped VMs older than 30 days"
```

## Performance Characteristics

- **OpenAPI Generation**: ~2 seconds for 402 resources
- **Schema Generation**: ~1.5 seconds for all schemas
- **Swagger UI Server**: <10ms response time
- **MCP Server**: <50ms per tool execution
- **Memory Usage**: ~30MB for full documentation suite

## Security Considerations

1. **Token Security**: Never commit bearer tokens to version control
2. **MCP Server**: Only expose to trusted AI assistants
3. **Swagger UI**: Don't expose on public networks without authentication
4. **Schema Validation**: Always validate on server-side as well

## Troubleshooting

### Swagger UI Not Loading

Check that port is not in use:
```bash
lsof -i :8080
```

### MCP Server Connection Issues

Enable debug mode:
```bash
RDB_DEBUG=1 rdb mcp serve
```

Check stderr output for connection details.

### Schema Generation Errors

Verify form definitions are loaded:
```bash
rdb client_vm --verbose
```

## Future Enhancements

- **GraphQL Schema Generation**: Generate GraphQL schemas from forms
- **AsyncAPI Support**: Document event-driven APIs
- **Postman Collection Export**: Direct Postman collection generation
- **API Change Detection**: Track API changes between versions
- **Documentation Website**: Static site generation with full search

## Summary

The RDB CLI documentation features provide a complete suite for API documentation, client generation, validation, and AI integration. With zero additional configuration, you get:

- 935+ documented API endpoints
- 1158+ data schemas
- 1600+ JSON schemas (4 per resource)
- Interactive API explorer
- AI assistant integration
- Client SDK generation in any language

All generated from the existing 402 JSON form definitions with no manual intervention required.