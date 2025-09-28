# MCP Server Quick Test

## The Issue You Encountered

When testing the MCP server, you got JSON parsing errors because:
- The server reads JSON-RPC messages **line by line**
- Each JSON command must be on a **single line**
- Line breaks in the middle of JSON objects cause parsing errors

## Correct Testing Format

### ❌ Wrong (causes parsing error):
```bash
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"search_resources",
"arguments":{"query":"vm"}}}' | ./rdb mcp serve
```

### ✅ Correct (each command on one line):
```bash
printf '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}\n{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"search_resources","arguments":{"query":"vm"}}}\n' | ./rdb mcp serve
```

## Simple Test Commands

### 1. Test if server works
```bash
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' | ./rdb mcp serve | jq '.result.serverInfo'
```

### 2. See available tools
```bash
printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' \
| ./rdb mcp serve 2>/dev/null | jq -r '.result.tools[]?.name'
```

### 3. Search for VM resources
```bash
printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"search_resources","arguments":{"query":"vm"}}}' \
| ./rdb mcp serve 2>/dev/null | tail -1 | jq '.result.content[0].text' -r | jq '.[0:3]'
```

## Automated Test Script

Run this to test everything:
```bash
./test_mcp.sh
```

## Integration with Claude Desktop

Once tested, add to your Claude Desktop config:
```json
{
  "mcpServers": {
    "rdb-cli": {
      "command": "/path/to/rdb",
      "args": ["mcp", "serve"]
    }
  }
}
```

## What Fixed the Issue

The problem was the JSON files were in `forms/` subdirectory:
- Wrong: `modules/rdb/rdb-host-resources/*.json`
- Right: `modules/rdb/rdb-host-resources/forms/*.json`

Now the server:
- Loads metadata for all 402 resources
- Provides 5 universal tools instead of 2000+
- Uses lazy loading for performance