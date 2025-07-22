# Manual Testing Guide for RDB CLI

## 🎯 **Quick Tests to Verify Everything Works**

### **1. Basic Functionality Tests**

```bash
# Build the project
go build -o rdb

# Test basic command loading
./rdb test

# Test help system
./rdb --help
./rdb vm --help
./rdb cloud-provider --help
```

### **2. Core Module Function Tests**

```bash
# Test GetFormDefinition (now with error handling)
./rdb vm list --limit 1  # Should work
./rdb nonexistent list   # Should give proper error

# Test GetAPIEndpoint (now with fallback)
./rdb vm list --limit 1
./rdb ssh-key list --limit 1

# Test ValidateResourceExists (now with better errors)
./rdb invalidresource list  # Should show available resources
```

### **3. CRUD Operations Tests**

```bash
# List resources (READ)
./rdb vm list --limit 5
./rdb cloud-provider list
./rdb ssh-key list

# View specific resource (READ)
./rdb vm view 1492  # Use ID from list command
./rdb cloud-provider view 1

# Create resource (CREATE) - TEST CAREFULLY!
./rdb ssh-key create --name "test-key" --key "ssh-rsa AAAAB3..."

# Update resource (UPDATE) - TEST CAREFULLY!
./rdb ssh-key update 123 --name "updated-name"

# Delete resource (DELETE) - BE VERY CAREFUL!
./rdb ssh-key delete 123 --force
```

### **4. Error Handling Tests**

```bash
# Test missing required fields
./rdb vm create  # Should show validation errors

./rdb vm create --debug --dc_id 1 --hostname "test-real-product" --net0_id 1038 --product_id 302 --ssh_key_id 3136 --vm_image_id 1 

# Test invalid resource names
./rdb invalidresource list

# Test malformed commands
./rdb vm create --invalid-field value

# Test API errors
./rdb vm view 999999  # Non-existent ID
```

### **5. Output Format Tests**

```bash
# Test different output formats
./rdb vm list --output table
./rdb vm list --output json
./rdb vm view 1492 --output json
```

### **6. Edge Case Tests**

```bash
# Test with no internet connection
# Test with invalid API token
# Test with empty forms directory
# Test with corrupted JSON forms
```

## 🚦 **Expected Results**

- ✅ **All commands should work without panics**
- ✅ **Error messages should be clear and helpful**
- ✅ **API calls should succeed with valid data**
- ✅ **Invalid inputs should give proper validation errors**
- ✅ **Resource names should be converted properly (host_vms → vm)**

## 🔧 **Safe Testing Tips**

1. **Start with READ operations** (list, view) - these are safe
2. **Use `--help` extensively** to understand command structure
3. **Test CREATE/UPDATE/DELETE on test resources only**
4. **Always backup important data before testing**
5. **Use `--output json` to see full API responses**