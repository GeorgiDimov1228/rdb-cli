# MCP Server Testing Guide

## Quick Test

```bash
# Test initialization
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' | rdb mcp serve

# Test listing tools (should show 5 tools)
# IMPORTANT: Each JSON object must be on a single line!
printf '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}\n{"jsonrpc":"2.0","id":2,"method":"tools/list"}\n' | rdb mcp serve

# Test searching resources
printf '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}\n{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"search_resources","arguments":{"query":"vm"}}}\n' | rdb mcp serve
```

## Interactive Testing with jq

```bash
# Create test script
cat > test_mcp.sh << 'EOF'
#!/bin/bash
# Each JSON command on a single line
printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' \
  '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"search_resources","arguments":{"query":"database","module":"host"}}}' \
| rdb mcp serve 2>/dev/null | jq -c
EOF

chmod +x test_mcp.sh
./test_mcp.sh
```

## Test All Tools

### 1. Search Resources
```bash
# Single line format for each JSON command
printf '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}\n{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"search_resources","arguments":{"query":"vm","module":"host"}}}\n' | rdb mcp serve

```

### 2. Get Resource Schema
```bash
printf '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"get_resource_schema","arguments":{"resource":"client_vms","operation":"create"}}}
' | rdb mcp serve
```

### 3. Resource Operation (List)
```bash
printf '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"resource_operation","arguments":{"resource":"client_vms","operation":"list"}}}
' | rdb mcp serve
```

## Debug Mode

```bash
# Enable debug to see metadata loading
RDB_DEBUG=1 rdb mcp serve 2>debug.log

# In another terminal, send test commands
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' | nc localhost 8080

# Check debug output
tail -f debug.log
```

## Performance Test

```bash
# Time startup (should be ~100ms)
time echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' | rdb mcp serve >/dev/null 2>&1

# Memory usage (should be ~2MB initial)
/usr/bin/time -l rdb mcp serve < test_commands.txt
```