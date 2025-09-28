# IaC Testing Guide - Hands-On Commands

## Prerequisites

Before testing, ensure you have:
```bash
# 1. Build the latest version
make build

# 2. Set up your API token
export RDB_API_BEARER_TOKEN="your-token-here"

# 3. Set the API endpoint (if not default)
export RDB_API_BASE_URL="https://api.radibase.com/api"

# 4. Enable debug mode for detailed output
export RDB_DEBUG=1
```

## Test 1: Basic Validation

### Test YAML Syntax Validation

Create `test-syntax.yaml`:
```yaml
resources:
  test-vpc:
    type: vpc
    fields:
      name: test-vpc-syntax
      code: test-syntax
      active: true
```

**Run validation:**
```bash
# Should succeed
./rdb iac validate test-syntax.yaml

# Expected output:
# === Validating Infrastructure ===
# ✓ YAML syntax valid
# ✓ Found 1 resources
# ✓ test-vpc (type: vpc)
# ✓ All checks passed
```

### Test Invalid YAML

Create `test-invalid.yaml`:
```yaml
resources:
  broken-yaml
    type: vpc  # Missing colon
    fields:
      name: test
```

**Run validation:**
```bash
# Should fail with syntax error
./rdb iac validate test-invalid.yaml

# Expected output:
# failed to parse YAML: yaml: line 3: could not find expected ':'
```

## Test 2: Field Validation

### Test Missing Required Fields

Create `test-missing-fields.yaml`:
```yaml
resources:
  incomplete-vm:
    type: client_vm
    fields:
      # Missing required field: hostname
      cpu: 2
      memory: 4096
```

**Run validation:**
```bash
./rdb iac validate test-missing-fields.yaml

# Expected output:
# ❌ incomplete-vm: field 'hostname' is required
# validation failed
```

### Test Invalid Field Values

Create `test-invalid-fields.yaml`:
```yaml
resources:
  bad-vm:
    type: client_vm
    fields:
      hostname: "vm with spaces and special chars!@#"
      cpu: "not-a-number"
      memory: -1
```

**Run validation:**
```bash
./rdb iac validate test-invalid-fields.yaml

# Expected output:
# ❌ bad-vm.cpu: field 'cpu' must be a numeric value
# validation failed
```

## Test 3: Security Validation

### Test SQL Injection Prevention

Create `test-sql-injection.yaml`:
```yaml
resources:
  malicious-vm:
    type: client_vm
    fields:
      hostname: "'; DROP TABLE users; --"
      description: "test' OR '1'='1"
```

**Run validation:**
```bash
./rdb iac validate test-sql-injection.yaml

# Expected output:
# ❌ malicious-vm.hostname: field 'hostname' contains potentially dangerous content
# validation failed
```

### Test Command Injection Prevention

Create `test-command-injection.yaml`:
```yaml
resources:
  dangerous-vm:
    type: client_vm
    fields:
      hostname: "test$(whoami)"
      description: "test`rm -rf /`"
      config: "test && cat /etc/passwd"
```

**Run validation:**
```bash
./rdb iac validate test-command-injection.yaml

# Expected output:
# ❌ dangerous-vm.hostname: field 'hostname' contains potentially dangerous content
# validation failed
```

### Test Path Traversal Prevention

Create `test-path-traversal.yaml`:
```yaml
resources:
  traversal-test:
    type: client_vm
    fields:
      hostname: "test-vm"
      config_path: "../../../etc/passwd"
      backup_location: "..\\..\\windows\\system32"
```

**Run validation:**
```bash
./rdb iac validate test-path-traversal.yaml

# Expected output:
# ❌ traversal-test.config_path: field 'config_path' contains potentially dangerous content
# validation failed
```

## Test 4: Dependency Resolution

### Test Simple Dependencies

Create `test-dependencies.yaml`:
```yaml
resources:
  my-vpc:
    type: vpc
    fields:
      name: dependency-test-vpc
      code: dep-test

  my-subnet:
    type: subnet
    fields:
      vpc_id: my-vpc  # Depends on my-vpc
      name: dep-test-subnet
      cidr: 10.0.1.0/24

  my-vm:
    type: client_vm
    fields:
      subnet_id: my-subnet  # Depends on my-subnet
      hostname: dep-test-vm
```

**Run validation:**
```bash
./rdb iac validate test-dependencies.yaml

# Expected output:
# === Dependency Validation ===
# ✓ No circular dependencies
# ✓ Execution order: my-vpc → my-subnet → my-vm
```

### Test Circular Dependencies

Create `test-circular.yaml`:
```yaml
resources:
  resource-a:
    type: vpc
    fields:
      name: vpc-a
      peer_id: resource-b  # A depends on B

  resource-b:
    type: vpc
    fields:
      name: vpc-b
      peer_id: resource-a  # B depends on A - CIRCULAR!
```

**Run validation:**
```bash
./rdb iac validate test-circular.yaml

# Expected output:
# ❌ circular dependency detected: resource-a → resource-b → resource-a
# validation failed
```

### Test Complex Dependencies

Create `test-complex-deps.yaml`:
```yaml
resources:
  vpc1:
    type: vpc
    fields:
      name: vpc1

  vpc2:
    type: vpc
    fields:
      name: vpc2

  subnet1:
    type: subnet
    fields:
      vpc_id: vpc1
      name: subnet1

  subnet2:
    type: subnet
    fields:
      vpc_id: vpc2
      name: subnet2

  vm1:
    type: client_vm
    fields:
      subnet_id: subnet1
      hostname: vm1

  vm2:
    type: client_vm
    fields:
      subnet_id: subnet2
      hostname: vm2
      peer_vm: vm1  # Cross-reference
```

**Run validation:**
```bash
./rdb iac validate test-complex-deps.yaml

# Expected output:
# ✓ Execution order: vpc1 → vpc2 → subnet1 → subnet2 → vm1 → vm2
```

## Test 5: Dry Run Mode

### Test Execution Plan

Create `test-dryrun.yaml`:
```yaml
resources:
  test-vpc:
    type: vpc
    fields:
      name: dryrun-test-vpc
      code: dryrun-vpc

  test-subnet:
    type: subnet
    fields:
      vpc_id: test-vpc
      name: dryrun-subnet
      cidr: 10.0.1.0/24
```

**Run dry run:**
```bash
./rdb iac apply --dry-run test-dryrun.yaml

# Expected output:
# === Execution Plan ===
# Resources to create (2):
# 1. test-vpc (type: vpc)
# 2. test-subnet (type: subnet)
#
# === Dry Run Complete ===
# No resources were created (dry run mode)
```

## Test 6: State Management

### Test State Creation

Create `test-state.yaml`:
```yaml
resources:
  state-test-vpc:
    type: vpc
    fields:
      name: state-test-vpc
      code: state-test
```

**Run with custom state:**
```bash
# Apply with custom state name
./rdb iac apply --state test-state --dry-run test-state.yaml

# Check state file location
ls -la ~/.rdb-cli/state/test-state.state

# If actually applied (without dry-run), state would contain:
# {
#   "version": "1.0",
#   "resources": {
#     "state-test-vpc": {
#       "type": "vpc",
#       "id": "12345",
#       "status": "created"
#     }
#   }
# }
```

### Test State Locking

```bash
# Terminal 1: Start a long-running apply
./rdb iac apply --state lock-test large-infrastructure.yaml

# Terminal 2: Try to apply with same state (should fail)
./rdb iac apply --state lock-test another-file.yaml

# Expected output in Terminal 2:
# failed to lock state: state is locked by another process

# Check lock file
ls -la ~/.rdb-cli/state/lock-test.state.lock
```

### Test State Backup

```bash
# Apply infrastructure
./rdb iac apply --state backup-test test-state.yaml

# Apply again (will create backup)
./rdb iac apply --state backup-test test-state.yaml

# Check for backup files
ls -la ~/.rdb-cli/state/backup-test.state.backup.*

# Expected files:
# backup-test.state.backup.20240101-120000
# backup-test.state.backup.20240101-130000
```

## Test 7: Rollback Mechanism

### Test Rollback on Failure

Create `test-rollback.yaml`:
```yaml
resources:
  rollback-vpc:
    type: vpc
    fields:
      name: rollback-test-vpc

  rollback-vm-success:
    type: client_vm
    fields:
      vpc_id: rollback-vpc
      hostname: success-vm

  rollback-vm-fail:
    type: client_vm
    fields:
      invalid_field: "This will cause failure"
      hostname: fail-vm
```

**Run apply (will fail and rollback):**
```bash
./rdb iac apply test-rollback.yaml

# Expected output:
# Creating rollback-vpc...
# ✓ Created with ID: 123
# Creating rollback-vm-success...
# ✓ Created with ID: 456
# Creating rollback-vm-fail...
# ❌ Failed: field 'invalid_field' not found
#
# === Initiating Rollback ===
# Rolling back 2 resources...
# Rolling back: rollback-vm-success (ID: 456)
# ✓ Successfully rolled back
# Rolling back: rollback-vpc (ID: 123)
# ✓ Successfully rolled back
```

### Test No-Rollback Mode

```bash
# Apply without rollback (dangerous - for testing only)
./rdb iac apply --no-rollback test-rollback.yaml

# Expected output:
# ⚠️ WARNING: Rollback is disabled. Failures may leave partial resources.
# ...
# ❌ Failed: field 'invalid_field' not found
# (No rollback performed - resources left in partial state)

# Manual cleanup required:
./rdb vpc list
./rdb vpc delete 123
```

## Test 8: Name Resolution

### Test Automatic Name Resolution

Create `test-name-resolution.yaml`:
```yaml
resources:
  resolution-vm:
    type: client_vm
    fields:
      hostname: name-res-test

      # These should resolve to IDs automatically
      cloud_provider: radibase     # Should resolve to provider ID
      cloud_region: amsterdam       # Should resolve to region ID

      # Reference another resource by name
      vpc_id: resolution-vpc

  resolution-vpc:
    type: vpc
    fields:
      name: resolution-test-vpc
```

**Test validation:**
```bash
./rdb iac validate test-name-resolution.yaml

# Expected output:
# ✓ resolution-vm (type: client_vm) - valid
# ✓ resolution-vpc (type: vpc) - valid
# ✓ Execution order: resolution-vpc → resolution-vm
```

## Test 9: Real Infrastructure

### Test Small Infrastructure

Create `test-real-small.yaml`:
```yaml
resources:
  test-vpc:
    type: vpc
    fields:
      name: iac-test-vpc
      code: iac-test
      active: true
```

**Apply with confirmation:**
```bash
# First validate
./rdb iac validate test-real-small.yaml

# Dry run to check
./rdb iac apply --dry-run test-real-small.yaml

# Apply for real (will ask for confirmation)
./rdb iac apply test-real-small.yaml

# Type 'y' when prompted:
# Continue with resource creation? [y/N]: y

# Check created resource
./rdb vpc list --name iac-test-vpc

# Clean up
./rdb vpc delete <id-from-list>
```

### Test Medium Infrastructure

Create `test-real-medium.yaml`:
```yaml
resources:
  test-vpc:
    type: vpc
    fields:
      name: iac-medium-test
      code: medium-test

  test-subnet-1:
    type: subnet
    fields:
      vpc_id: test-vpc
      name: subnet-1
      cidr: 10.0.1.0/24

  test-subnet-2:
    type: subnet
    fields:
      vpc_id: test-vpc
      name: subnet-2
      cidr: 10.0.2.0/24

  test-vm-1:
    type: client_vm
    fields:
      subnet_id: test-subnet-1
      hostname: test-vm-1
      cpu: 2
      memory: 4096

  test-vm-2:
    type: client_vm
    fields:
      subnet_id: test-subnet-2
      hostname: test-vm-2
      cpu: 2
      memory: 4096
```

**Test with timing:**
```bash
# Time the execution
time ./rdb iac apply --dry-run test-real-medium.yaml

# Check execution order
./rdb iac validate test-real-medium.yaml | grep "Execution order"

# Expected: test-vpc → test-subnet-1 → test-subnet-2 → test-vm-1 → test-vm-2
```

## Test 10: Error Scenarios

### Test Network Failure

```bash
# Temporarily break network
export RDB_API_BASE_URL="https://invalid-url-that-does-not-exist.com"

./rdb iac apply test-small.yaml

# Expected output:
# failed to parse YAML: API unreachable

# Restore
unset RDB_API_BASE_URL
```

### Test Invalid Token

```bash
# Use invalid token
export RDB_API_BEARER_TOKEN="invalid-token"

./rdb iac apply test-small.yaml

# Expected output:
# API create failed: 401 Unauthorized

# Restore
export RDB_API_BEARER_TOKEN="your-real-token"
```

### Test File Not Found

```bash
./rdb iac validate non-existent-file.yaml

# Expected output:
# failed to parse YAML: file does not exist: non-existent-file.yaml
```

### Test Empty YAML

Create `test-empty.yaml`:
```yaml
# Empty file or just comments
```

```bash
./rdb iac validate test-empty.yaml

# Expected output:
# ✓ Found 0 resources
# No resources to create.
```

## Test 11: Performance Testing

### Test Large Infrastructure

Create `test-performance.yaml`:
```yaml
resources:
  perf-vpc:
    type: vpc
    fields:
      name: performance-test-vpc

  # Generate 50 subnets
  perf-subnet-1:
    type: subnet
    fields:
      vpc_id: perf-vpc
      name: subnet-1
      cidr: 10.0.1.0/24

  perf-subnet-2:
    type: subnet
    fields:
      vpc_id: perf-vpc
      name: subnet-2
      cidr: 10.0.2.0/24

  # ... repeat for 50 subnets ...

  # Generate 100 VMs
  perf-vm-1:
    type: client_vm
    fields:
      subnet_id: perf-subnet-1
      hostname: vm-1

  perf-vm-2:
    type: client_vm
    fields:
      subnet_id: perf-subnet-1
      hostname: vm-2

  # ... repeat for 100 VMs ...
```

**Test validation performance:**
```bash
# Time validation of large file
time ./rdb iac validate test-performance.yaml

# Expected: Should complete in < 5 seconds for 150 resources
```

## Test 12: Integration Testing

### Test with Existing Infrastructure

```bash
# 1. Create a VPC manually
./rdb vpc create --name manual-vpc --code manual

# 2. Get the VPC ID
VPC_ID=$(./rdb vpc list --name manual-vpc --output json | jq -r '.data[0].id')

# 3. Create YAML that references it
cat > test-integration.yaml << EOF
resources:
  integration-subnet:
    type: subnet
    fields:
      vpc_id: $VPC_ID  # Use actual ID
      name: integration-subnet
      cidr: 10.0.1.0/24
EOF

# 4. Apply
./rdb iac apply test-integration.yaml

# 5. Verify
./rdb subnet list --vpc_id $VPC_ID
```

## Test Cleanup Script

Create `cleanup-tests.sh`:
```bash
#!/bin/bash

echo "Cleaning up test resources..."

# Remove state files
rm -f ~/.rdb-cli/state/test-*.state*
rm -f ~/.rdb-cli/state/*.lock

# List and remove test VPCs
./rdb vpc list --output json | \
  jq -r '.data[] | select(.name | startswith("test-") or startswith("iac-test")) | .id' | \
  xargs -I {} ./rdb vpc delete {}

# List and remove test VMs
./rdb client_vm list --output json | \
  jq -r '.data[] | select(.hostname | startswith("test-")) | .id' | \
  xargs -I {} ./rdb client_vm delete {}

echo "Cleanup complete"
```

## Debugging Commands

### Enable Maximum Debug Output

```bash
# Set all debug options
export RDB_DEBUG=1
export RDB_DEBUG_API=1
export RDB_DEBUG_VALIDATION=1

# Run with debug
./rdb iac validate test.yaml 2>&1 | tee debug.log

# Analyze debug output
grep "ERROR\|WARN\|Failed" debug.log
```

### Check Resource Creation

```bash
# Monitor resource creation in real-time
watch -n 1 './rdb vpc list --output json | jq ".data | length"'

# In another terminal, apply infrastructure
./rdb iac apply infrastructure.yaml
```

## Expected Test Results Summary

| Test | Expected Result |
|------|----------------|
| Valid YAML | ✅ Validation passes |
| Invalid syntax | ❌ Syntax error |
| Missing fields | ❌ Validation error |
| SQL injection | ❌ Security block |
| Command injection | ❌ Security block |
| Path traversal | ❌ Security block |
| Simple dependencies | ✅ Correct order |
| Circular dependencies | ❌ Detected and blocked |
| Dry run | ✅ No resources created |
| State management | ✅ State file created |
| State locking | ✅ Concurrent access blocked |
| Rollback on failure | ✅ Resources cleaned up |
| No-rollback mode | ⚠️ Resources left (as expected) |
| Name resolution | ✅ Names resolved to IDs |

## Continuous Testing

### Automated Test Script

Create `run-all-tests.sh`:
```bash
#!/bin/bash

set -e

echo "Running IaC Test Suite..."

# Test 1: Validation
echo "Test 1: Basic validation..."
./rdb iac validate test-syntax.yaml

# Test 2: Security
echo "Test 2: Security validation..."
./rdb iac validate test-sql-injection.yaml && echo "FAIL: Should block SQL injection" || echo "PASS: Blocked SQL injection"

# Test 3: Dependencies
echo "Test 3: Dependency resolution..."
./rdb iac validate test-dependencies.yaml

# Test 4: Dry run
echo "Test 4: Dry run mode..."
./rdb iac apply --dry-run test-dryrun.yaml

# Test 5: State
echo "Test 5: State management..."
./rdb iac apply --state test-automated --dry-run test-state.yaml

echo "All tests completed!"
```

Run all tests:
```bash
chmod +x run-all-tests.sh
./run-all-tests.sh
```