# RDB CLI Permission Requirements

## Overview

The RDB CLI respects the Radibase API's permission system. Different operations require different permission levels. This document outlines the permission requirements for various operations.

## Permission Levels

### Read Permissions (Most Common)
- **Required for**: `list`, `view` operations
- **Scope**: Can view resources you own or have been granted access to
- **Availability**: Most users have read access to their resources

### Write Permissions (Restricted)
- **Required for**: `create`, `update`, `delete` operations
- **Scope**: Can modify resources you own or manage
- **Availability**: Varies by role and organization settings

### Execute Permissions (Action-Specific)
- **Required for**: Custom actions (e.g., `start_vm`, `stop_vm`, `restart`)
- **Scope**: Can perform state-changing operations
- **Availability**: Usually tied to resource ownership

## Common Permission Patterns

| Resource | List | View | Create | Update | Delete | Actions |
|----------|------|------|--------|--------|--------|---------|
| **client_vms** | ✅ READ | ✅ READ | ⚠️ WRITE | ⚠️ WRITE | ⚠️ WRITE | ⚠️ EXECUTE |
| **client_api_tokens** | ✅ READ | ✅ READ | ⚠️ WRITE | ⚠️ WRITE | ⚠️ WRITE | ✅ EXECUTE (generate) |
| **databases** | ✅ READ | ✅ READ | ⚠️ WRITE | ⚠️ WRITE | ⚠️ WRITE | ⚠️ EXECUTE |
| **users** | ❌ ADMIN | ❌ ADMIN | ❌ ADMIN | ⚠️ SELF/ADMIN | ❌ ADMIN | - |
| **organizations** | ✅ READ | ✅ READ | ❌ ADMIN | ⚠️ ADMIN | ❌ ADMIN | - |

### Legend:
- ✅ **Generally Available** - Most users have this permission
- ⚠️ **Restricted** - Requires elevated privileges or ownership
- ❌ **Admin Only** - Requires administrator role

## Error Codes and Meanings

| HTTP Code | Meaning | Common Cause |
|-----------|---------|--------------|
| **200** | Success | Operation completed |
| **400** | Bad Request | Missing or invalid parameters |
| **401** | Unauthorized | Invalid or expired token |
| **403** | Forbidden | No permission for this operation |
| **404** | Not Found | Resource doesn't exist or no access |
| **422** | Validation Error | Data doesn't meet requirements |

## Checking Your Permissions

### Method 1: Using the Permission Test Script
```bash
./debug_permissions.sh
```

### Method 2: Manual Testing
```bash
# Test if you can list resources
rdb client_vm list

# Test if you can create (will fail at validation if no permission)
rdb client_vm create --hostname test

# Test if you can update
rdb client_vm update <id> --hostname new-name

# Test if you can delete
rdb client_vm delete <id>
```

### Method 3: Check via API
```bash
# Get your user info and roles
rdb user view <your-user-id>
```

## Common Permission Issues

### Issue: "Tool execution error" in Claude/MCP
**Cause**: Often a 403 Forbidden error that's not properly reported
**Solution**: Check permissions using the debug script

### Issue: Can list but can't create
**Cause**: Read permission without write permission
**Solution**: Request elevated access from your administrator

### Issue: Can't see certain resources
**Cause**: Permission filtering is hiding resources you don't have access to
**Solution**: Use `--all` flag to see if resources exist (may still not be accessible)

## Permission Requirements by Module

### Common Module (Users, Organizations)
- **High Restriction**: Most operations require admin privileges
- **Self-Service**: Users can usually update their own profile
- **Read Access**: Organization members can view org details

### Host Module (VMs, Databases, Networks)
- **Owner-Based**: Can manage resources you created
- **Organization-Shared**: May access resources shared within your org
- **Write Restricted**: Creating new resources may require quota/permission

### Sell Module (Billing, Products)
- **Read Common**: Can view products and pricing
- **Write Restricted**: Only billing admins can modify
- **Order Creation**: Usually available to all users

## Best Practices

1. **Test Permissions Early**: Before automating, verify you have necessary permissions
2. **Handle 403 Gracefully**: Expect and handle permission denied errors
3. **Use Read Operations**: When possible, prefer read-only operations
4. **Request Minimal Permissions**: Only request what you need
5. **Cache Permission State**: Avoid repeated permission checks

## Troubleshooting Permissions

### Step 1: Verify Authentication
```bash
# Check if your token is valid
rdb client_vm list
# If this fails with 401, your token is invalid
```

### Step 2: Check Specific Permissions
```bash
# Try each operation type
rdb <resource> list        # Test READ
rdb <resource> create      # Test WRITE (will show form if permitted)
rdb <resource> view <id>   # Test READ on specific item
```

### Step 3: Review Error Messages
- **401**: Token problem - check RDB_API_BEARER_TOKEN
- **403**: Permission denied - you don't have access
- **404**: Either doesn't exist or you can't see it

### Step 4: Contact Administrator
If you need additional permissions, contact your Radibase administrator with:
- The specific resource type
- The operation you need to perform
- Your use case/justification

## MCP-Specific Permission Handling

When using the MCP server with AI assistants:

1. **Read Operations Usually Work**: AI can list and view resources
2. **Write Operations May Fail**: Creating/updating/deleting requires permissions
3. **Error Messages Are Generic**: "Tool execution error" often means 403
4. **Fallback to CLI**: Direct CLI usage provides clearer error messages

## Security Notes

- **Never share your bearer token**
- **Tokens should be stored in environment variables**
- **Use read-only tokens for automation when possible**
- **Audit logs track all operations**
- **Permission changes may take time to propagate**