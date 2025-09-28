#!/bin/bash

# IaC Integration Test Script
# Tests the complete IaC workflow: plan, apply, destroy

set -e  # Exit on error

echo "========================================="
echo "IaC Integration Test Suite"
echo "========================================="

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Test counter
TESTS_PASSED=0
TESTS_FAILED=0

# Function to run a test
run_test() {
    local test_name="$1"
    local command="$2"
    local expected_result="$3"

    echo -n "Testing: $test_name ... "

    if eval "$command"; then
        if [ "$expected_result" == "success" ]; then
            echo -e "${GREEN}✓ PASSED${NC}"
            ((TESTS_PASSED++))
        else
            echo -e "${RED}✗ FAILED (expected failure)${NC}"
            ((TESTS_FAILED++))
        fi
    else
        if [ "$expected_result" == "failure" ]; then
            echo -e "${GREEN}✓ PASSED (expected failure)${NC}"
            ((TESTS_PASSED++))
        else
            echo -e "${RED}✗ FAILED${NC}"
            ((TESTS_FAILED++))
        fi
    fi
}

# Clean up function
cleanup() {
    echo "Cleaning up test resources..."
    rm -f test-*.yaml
    rm -f test-*.tfstate*
    ./rdb client_vm list --hostname=test-iac- --output json 2>/dev/null | \
        jq -r '.data[]?.id' 2>/dev/null | \
        while read id; do
            [ ! -z "$id" ] && echo "delete" | ./rdb client_vm delete_vm "$id" 2>/dev/null || true
        done
}

# Ensure cleanup on exit
trap cleanup EXIT

echo ""
echo "1. Testing YAML Validation"
echo "----------------------------------------"

# Create invalid YAML
cat > test-invalid.yaml << 'EOF'
resources:
  test-vm:
    type: client_vm
    fields:
      invalid_field: "should fail validation"
EOF

run_test "Invalid field detection" \
    "./rdb iac plan test-invalid.yaml 2>&1 | grep -q 'not found in resource definition'" \
    "success"

# Create valid YAML
cat > test-valid.yaml << 'EOF'
resources:
  test-vm:
    type: client_vm
    fields:
      hostname: "test-iac-vm"
      cloud_provider_id: radibase
      cloud_region_id: sof
      dc_id: SOF1
      product_group_id: VPS-SOF1
      product_id: Z1-VM1-SOF1
      vpc_id: rdb
      net0_id: thouse2
      vm_image_id: ubuntu-22.04
      ssh_key_id: georgi-runner
EOF

run_test "Valid YAML parsing" \
    "./rdb iac plan test-valid.yaml 2>&1 | grep -q 'Resources to create'" \
    "success"

echo ""
echo "2. Testing Dependency Resolution"
echo "----------------------------------------"

# Create YAML with dependencies
cat > test-deps.yaml << 'EOF'
resources:
  my-ssh-key:
    type: ssh_key
    fields:
      name: "test-iac-key"
      pub_key: "ssh-rsa AAAAB3NzaC1yc test@iac"

  my-vm:
    type: client_vm
    fields:
      hostname: "test-iac-deps"
      cloud_provider_id: radibase
      cloud_region_id: sof
      dc_id: SOF1
      product_group_id: VPS-SOF1
      product_id: Z1-VM1-SOF1
      vpc_id: rdb
      net0_id: thouse2
      vm_image_id: ubuntu-22.04
      ssh_key_id: my-ssh-key
EOF

run_test "Dependency ordering" \
    "./rdb iac plan test-deps.yaml 2>&1 | grep -q 'my-ssh-key.*my-vm'" \
    "success"

echo ""
echo "3. Testing State Management"
echo "----------------------------------------"

run_test "State file creation" \
    "echo 'y' | ./rdb iac apply test-valid.yaml --state test-state 2>&1 | grep -q 'Successfully created' && [ -f test-state.tfstate ]" \
    "success"

run_test "State file prevents duplicates" \
    "echo 'y' | ./rdb iac apply test-valid.yaml --state test-state 2>&1 | grep -q 'already exists in state'" \
    "success"

run_test "Destroy with state" \
    "echo 'yes' | ./rdb iac destroy test-valid.yaml --state test-state 2>&1 | grep -q 'Successfully destroyed'" \
    "success"

echo ""
echo "4. Testing Rollback Mechanism"
echo "----------------------------------------"

# Create YAML that will fail
cat > test-rollback.yaml << 'EOF'
resources:
  vm-success:
    type: client_vm
    fields:
      hostname: "test-iac-rollback-1"
      cloud_provider_id: radibase
      cloud_region_id: sof
      dc_id: SOF1
      product_group_id: VPS-SOF1
      product_id: Z1-VM1-SOF1
      vpc_id: rdb
      net0_id: thouse2
      vm_image_id: ubuntu-22.04
      ssh_key_id: georgi-runner

  vm-fail:
    type: client_vm
    fields:
      hostname: "test-iac-rollback-2"
      cloud_provider_id: radibase
      cloud_region_id: sof
      dc_id: SOF1
      product_group_id: VPS-SOF1
      product_id: 999999  # Invalid product ID
      vpc_id: rdb
      net0_id: thouse2
      vm_image_id: ubuntu-22.04
      ssh_key_id: georgi-runner
EOF

run_test "Rollback triggers on failure" \
    "echo 'y' | ./rdb iac apply test-rollback.yaml --state test-rollback 2>&1 | grep -q 'Initiating Rollback'" \
    "success"

echo ""
echo "5. Testing Import Functionality"
echo "----------------------------------------"

# First create a VM manually
VM_ID=$(echo '{"hostname":"test-iac-import","cloud_provider_id":"radibase","cloud_region_id":"sof","dc_id":"SOF1","product_group_id":"VPS-SOF1","product_id":"Z1-VM1-SOF1","vpc_id":"rdb","net0_id":"thouse2","vm_image_id":"ubuntu-22.04","ssh_key_id":"georgi-runner"}' | \
    ./rdb client_vm create --input json 2>/dev/null | \
    jq -r '.data.id' 2>/dev/null || echo "")

if [ ! -z "$VM_ID" ]; then
    run_test "Import existing resource" \
        "./rdb iac import imported-vm client_vm $VM_ID --state test-import 2>&1 | grep -q 'successfully imported'" \
        "success"

    run_test "Import with config generation" \
        "./rdb iac import imported-vm client_vm $VM_ID --generate-config 2>&1 | grep -q 'resources:'" \
        "success"

    # Clean up imported VM
    echo "delete" | ./rdb client_vm delete_vm "$VM_ID" 2>/dev/null || true
else
    echo -e "${RED}✗ SKIPPED (couldn't create test VM)${NC}"
fi

echo ""
echo "6. Testing Multi-Resource Operations"
echo "----------------------------------------"

cat > test-multi.yaml << 'EOF'
resources:
  vm-1:
    type: client_vm
    fields:
      hostname: "test-iac-multi-1"
      cloud_provider_id: radibase
      cloud_region_id: sof
      dc_id: SOF1
      product_group_id: VPS-SOF1
      product_id: Z1-VM1-SOF1
      vpc_id: rdb
      net0_id: thouse2
      vm_image_id: ubuntu-22.04
      ssh_key_id: georgi-runner

  vm-2:
    type: client_vm
    fields:
      hostname: "test-iac-multi-2"
      cloud_provider_id: radibase
      cloud_region_id: sof
      dc_id: SOF1
      product_group_id: VPS-SOF1
      product_id: Z1-VM2-SOF1
      vpc_id: rdb
      net0_id: thouse2
      vm_image_id: ubuntu-22.04
      ssh_key_id: georgi-runner
EOF

run_test "Multiple resource creation" \
    "echo 'y' | ./rdb iac apply test-multi.yaml --state test-multi 2>&1 | grep -q 'Successfully created 2 resources'" \
    "success"

run_test "Multiple resource destruction" \
    "echo 'yes' | ./rdb iac destroy test-multi.yaml --state test-multi 2>&1 | grep -q 'Successfully destroyed 2 resources'" \
    "success"

echo ""
echo "========================================="
echo "Test Results:"
echo "----------------------------------------"
echo -e "Passed: ${GREEN}$TESTS_PASSED${NC}"
echo -e "Failed: ${RED}$TESTS_FAILED${NC}"
echo "========================================="

if [ $TESTS_FAILED -eq 0 ]; then
    echo -e "${GREEN}All tests passed!${NC}"
    exit 0
else
    echo -e "${RED}Some tests failed!${NC}"
    exit 1
fi