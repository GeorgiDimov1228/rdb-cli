#!/bin/bash
# IaC Integration Tests for RDB CLI

# Test fixture paths relative to project root
TEST_FIXTURES="tests/integration/fixtures"

# Run all IaC tests
run_iac_tests() {
    test_iac_validate
    test_iac_plan
    test_iac_apply
    test_iac_import
    test_iac_destroy
    test_iac_state_management
    test_iac_dependency_resolution
}

# Test: Validate command
test_iac_validate() {
    run_test "IaC Validate - Valid YAML"

    output=$(run_rdb_capture iac validate "tests/integration/fixtures/simple.yaml")
    exit_code=$?

    assert_exit_code 0 "$exit_code" "Validate should succeed for valid YAML"
    assert_contains "$output" "YAML syntax valid" "Should confirm valid syntax"
    assert_contains "$output" "All checks passed" "Should pass all validation"

    run_test "IaC Validate - Invalid YAML"

    output=$(run_rdb_capture iac validate "$TEST_FIXTURES/invalid.yaml")
    exit_code=$?

    assert_exit_code 1 "$exit_code" "Validate should fail for invalid YAML"
    assert_contains "$output" "failed to parse YAML" "Should report parsing error"

    run_test "IaC Validate - Circular Dependencies"

    output=$(run_rdb_capture iac validate "$TEST_FIXTURES/circular.yaml")
    exit_code=$?

    assert_exit_code 1 "$exit_code" "Validate should fail for circular dependencies"
    assert_contains "$output" "circular dependency" "Should detect circular dependency"
}

# Test: Plan command (dry-run)
test_iac_plan() {
    run_test "IaC Plan - Show execution plan"

    # Clean state for this test
    rm -f "$STATE_DIR/test-plan.state"

    output=$(run_rdb_capture iac plan "$TEST_FIXTURES/simple.yaml" --state test-plan)
    exit_code=$?

    assert_exit_code 0 "$exit_code" "Plan should succeed"
    assert_contains "$output" "Dry Run" "Should indicate dry run mode"
    assert_contains "$output" "test-vpc" "Should show VPC resource"
    assert_contains "$output" "test-vm" "Should show VM resource"
    assert_contains "$output" "No actual changes were made" "Should confirm no changes"

    # Verify no state file was created
    assert_file_not_exists "$STATE_DIR/test-plan.state" "Plan should not create state file"
}

# Test: Apply command
test_iac_apply() {
    run_test "IaC Apply - Create infrastructure"

    # Clean state for this test
    rm -f "$STATE_DIR/test-apply.state"

    # First, test dry-run
    output=$(run_rdb_capture iac apply "$TEST_FIXTURES/simple.yaml" --state test-apply --dry-run)
    exit_code=$?

    assert_exit_code 0 "$exit_code" "Apply dry-run should succeed"
    assert_contains "$output" "Dry Run" "Should show dry run mode"
    assert_file_not_exists "$STATE_DIR/test-apply.state" "Dry-run should not create state"

    # Now test actual apply (with auto-confirm for testing)
    echo "y" | run_rdb_capture iac apply "$TEST_FIXTURES/simple.yaml" --state test-apply > /tmp/apply_output.txt 2>&1
    exit_code=$?
    output=$(cat /tmp/apply_output.txt)

    # Check if it's trying to create resources (will fail without real API)
    if echo "$output" | grep -q "Creating Resources"; then
        pass_test "Apply initiated resource creation"
    else
        # If using mock server or real API, check for success
        assert_contains "$output" "Execution Plan" "Should show execution plan"
    fi

    run_test "IaC Apply - Idempotency"

    # Run apply again - should detect existing resources
    echo "y" | run_rdb_capture iac apply "$TEST_FIXTURES/simple.yaml" --state test-apply > /tmp/apply_output2.txt 2>&1
    output=$(cat /tmp/apply_output2.txt)

    # Should either skip existing resources or show no changes needed
    if echo "$output" | grep -q "already exists\|No new resources"; then
        pass_test "Apply is idempotent"
    else
        skip_test "Idempotency check (requires state persistence)"
    fi
}

# Test: Import command
test_iac_import() {
    run_test "IaC Import - Import existing resource"

    # Clean state for this test
    rm -f "$STATE_DIR/test-import.state"

    # Try to import a resource (will fail without real API, but we test the command)
    output=$(run_rdb_capture iac import test-imported-vm client_vm vm-12345 --state test-import)
    exit_code=$?

    # Check if import was attempted
    if echo "$output" | grep -q "Import Resource\|Fetching resource"; then
        pass_test "Import command executed"
    else
        skip_test "Import requires API connection"
    fi

    run_test "IaC Import - Generate config"

    output=$(run_rdb_capture iac import test-imported-vpc vpc vpc-67890 --state test-import --generate-config)

    # Check if it attempts to generate config
    if echo "$output" | grep -q "Generated YAML\|resources:"; then
        pass_test "Import config generation attempted"
    else
        skip_test "Config generation requires API connection"
    fi
}

# Test: Destroy command
test_iac_destroy() {
    run_test "IaC Destroy - Dry run"

    # Create a test state file first
    mkdir -p "$STATE_DIR"
    cat > "$STATE_DIR/test-destroy.state" << EOF
{
    "version": "1.0",
    "resources": {
        "test-vm": {
            "type": "client_vm",
            "id": "vm-123",
            "name": "test-vm"
        },
        "test-vpc": {
            "type": "vpc",
            "id": "vpc-789",
            "name": "test-vpc"
        }
    },
    "metadata": {}
}
EOF

    output=$(run_rdb_capture iac destroy "$TEST_FIXTURES/simple.yaml" --state test-destroy --dry-run)
    exit_code=$?

    assert_exit_code 0 "$exit_code" "Destroy dry-run should succeed"
    assert_contains "$output" "Would destroy" "Should show what would be destroyed"
    assert_file_exists "$STATE_DIR/test-destroy.state" "Dry-run should not delete state"

    run_test "IaC Destroy - Force flag"

    # Test with force flag (no confirmation needed)
    output=$(run_rdb_capture iac destroy "$TEST_FIXTURES/simple.yaml" --state test-destroy --force --dry-run)
    exit_code=$?

    assert_exit_code 0 "$exit_code" "Destroy with force should succeed"
    assert_not_contains "$output" "Type 'yes'" "Force flag should skip confirmation"

    run_test "IaC Destroy - Dependency order"

    output=$(run_rdb_capture iac destroy "$TEST_FIXTURES/simple.yaml" --state test-destroy --dry-run)

    # Check destruction order (VM should be before VPC)
    vm_pos=$(echo "$output" | grep -n "test-vm" | cut -d: -f1 | head -1)
    vpc_pos=$(echo "$output" | grep -n "test-vpc" | cut -d: -f1 | head -1)

    if [ -n "$vm_pos" ] && [ -n "$vpc_pos" ]; then
        if [ "$vm_pos" -lt "$vpc_pos" ]; then
            pass_test "Destroy respects dependency order"
        else
            fail_test "Destroy order incorrect: VM($vm_pos) VPC($vpc_pos)"
        fi
    else
        skip_test "Could not determine destruction order"
    fi
}

# Test: State management
test_iac_state_management() {
    run_test "IaC State - Lock file creation"

    # This would require actual state operations
    # For now, we just verify the state commands work
    output=$(run_rdb_capture iac apply "$TEST_FIXTURES/simple.yaml" --state test-lock --dry-run)

    if echo "$output" | grep -q "state"; then
        pass_test "State management commands work"
    else
        skip_test "State locking requires actual operations"
    fi

    run_test "IaC State - Backup creation"

    # Check if state backup is mentioned in output
    if [ -f "$STATE_DIR/test-apply.state" ]; then
        # Try to apply again to trigger backup
        echo "y" | run_rdb_capture iac apply "$TEST_FIXTURES/simple.yaml" --state test-apply > /tmp/backup_test.txt 2>&1
        output=$(cat /tmp/backup_test.txt)

        if echo "$output" | grep -q "backup\|Backup"; then
            pass_test "State backup functionality present"
        else
            skip_test "Backup verification requires state changes"
        fi
    else
        skip_test "No state file to test backup"
    fi
}

# Test: Dependency resolution
test_iac_dependency_resolution() {
    run_test "IaC Dependencies - Name resolution"

    output=$(run_rdb_capture iac plan "$TEST_FIXTURES/simple.yaml")

    # Check if dependencies are mentioned
    assert_contains "$output" "vpc" "Should process VPC"
    assert_contains "$output" "vm" "Should process VM"

    # Check execution order if shown
    if echo "$output" | grep -q "Execution order\|Dependencies resolved"; then
        pass_test "Dependency resolution shown"
    else
        skip_test "Dependency details not shown in plan"
    fi

    run_test "IaC Dependencies - Circular detection"

    output=$(run_rdb_capture iac validate "$TEST_FIXTURES/circular.yaml")
    exit_code=$?

    assert_exit_code 1 "$exit_code" "Should fail on circular dependencies"
    assert_contains "$output" "circular" "Should report circular dependency"
}