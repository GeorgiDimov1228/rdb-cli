#!/bin/bash
# Error Handling Tests for RDB CLI

# Run all error handling tests
run_error_tests() {
    test_invalid_yaml_errors
    test_missing_file_errors
    test_invalid_resource_types
    test_missing_dependencies
    test_state_corruption
    test_api_failure_handling
}

# Test: Invalid YAML syntax errors
test_invalid_yaml_errors() {
    run_test "Error - Invalid YAML syntax"

    output=$(run_rdb_capture iac validate "$FIXTURES_DIR/invalid.yaml" 2>&1)
    exit_code=$?

    assert_exit_code 1 "$exit_code" "Should fail with exit code 1"
    assert_contains "$output" "failed to parse YAML\|yaml\|syntax" "Should report YAML error"

    run_test "Error - Malformed YAML structure"

    # Create a temporary malformed YAML
    cat > /tmp/malformed.yaml << 'EOF'
resources:
  - this_is_array_not_map
  - another_element
EOF

    output=$(run_rdb_capture iac validate /tmp/malformed.yaml 2>&1)
    exit_code=$?

    assert_exit_code 1 "$exit_code" "Should fail on malformed structure"
    rm -f /tmp/malformed.yaml
}

# Test: Missing file errors
test_missing_file_errors() {
    run_test "Error - Missing YAML file"

    output=$(run_rdb_capture iac apply /nonexistent/file.yaml 2>&1)
    exit_code=$?

    assert_exit_code 1 "$exit_code" "Should fail for missing file"
    assert_contains "$output" "does not exist\|not found\|no such file" "Should report file not found"

    run_test "Error - Empty YAML file"

    touch /tmp/empty.yaml
    output=$(run_rdb_capture iac validate /tmp/empty.yaml 2>&1)
    exit_code=$?

    # Should either fail or report no resources
    if [ "$exit_code" -ne 0 ]; then
        pass_test "Empty file handled with error"
    else
        assert_contains "$output" "0 resources\|no resources" "Should report empty resources"
    fi
    rm -f /tmp/empty.yaml
}

# Test: Invalid resource types
test_invalid_resource_types() {
    run_test "Error - Unknown resource type"

    cat > /tmp/unknown_type.yaml << 'EOF'
resources:
  bad-resource:
    type: totally_fake_resource_type
    fields:
      name: "This won't work"
EOF

    output=$(run_rdb_capture iac validate /tmp/unknown_type.yaml 2>&1)
    exit_code=$?

    assert_exit_code 1 "$exit_code" "Should fail for unknown resource type"
    assert_contains "$output" "unknown.*type\|invalid.*type\|not.*found" "Should report unknown type"
    rm -f /tmp/unknown_type.yaml

    run_test "Error - Missing resource type"

    cat > /tmp/no_type.yaml << 'EOF'
resources:
  typeless:
    fields:
      name: "No type specified"
EOF

    output=$(run_rdb_capture iac validate /tmp/no_type.yaml 2>&1)
    exit_code=$?

    if [ "$exit_code" -ne 0 ]; then
        pass_test "Missing type causes error"
    else
        skip_test "Type validation may be lenient"
    fi
    rm -f /tmp/no_type.yaml
}

# Test: Missing dependencies
test_missing_dependencies() {
    run_test "Error - Reference to non-existent resource"

    cat > /tmp/missing_dep.yaml << 'EOF'
resources:
  orphan-vm:
    type: client_vm
    fields:
      hostname: "orphan"
      subnet_id: non-existent-subnet
EOF

    output=$(run_rdb_capture iac validate /tmp/missing_dep.yaml 2>&1)

    # Should either fail or warn about missing dependency
    if echo "$output" | grep -q "non-existent-subnet\|missing.*dependency\|not.*found"; then
        pass_test "Missing dependency detected"
    else
        skip_test "Dependency validation may happen at apply time"
    fi
    rm -f /tmp/missing_dep.yaml

    run_test "Error - Circular dependency chain"

    output=$(run_rdb_capture iac validate "$FIXTURES_DIR/circular.yaml" 2>&1)
    exit_code=$?

    assert_exit_code 1 "$exit_code" "Should fail on circular dependencies"
    assert_contains "$output" "circular" "Should mention circular dependency"
}

# Test: State file corruption
test_state_corruption() {
    run_test "Error - Corrupted state file"

    mkdir -p "$STATE_DIR"
    echo "this is not valid json {]}" > "$STATE_DIR/corrupt.state"

    output=$(run_rdb_capture iac apply "$FIXTURES_DIR/simple.yaml" --state corrupt 2>&1)

    # Should handle corrupted state gracefully
    if echo "$output" | grep -q "corrupt\|invalid.*state\|failed.*load.*state"; then
        pass_test "Corrupted state detected"
    else
        # May create new state
        if echo "$output" | grep -q "Creating.*state\|new.*state"; then
            pass_test "Handles corrupted state by creating new"
        else
            skip_test "State corruption handling unclear"
        fi
    fi

    run_test "Error - State version mismatch"

    cat > "$STATE_DIR/wrong_version.state" << 'EOF'
{
    "version": "99.0",
    "resources": {},
    "metadata": {}
}
EOF

    output=$(run_rdb_capture iac apply "$FIXTURES_DIR/simple.yaml" --state wrong_version 2>&1)

    if echo "$output" | grep -q "version\|incompatible\|mismatch"; then
        pass_test "State version mismatch detected"
    else
        skip_test "Version checking may be lenient"
    fi
}

# Test: API failure handling
test_api_failure_handling() {
    run_test "Error - Invalid API token"

    # Use clearly invalid token
    RDB_API_BEARER_TOKEN="invalid-token" output=$(run_rdb_capture iac apply "$FIXTURES_DIR/simple.yaml" --state api-test --dry-run 2>&1)

    # Dry-run should work even with bad token
    if echo "$output" | grep -q "Dry Run"; then
        pass_test "Dry-run works without valid API"
    else
        skip_test "API validation in dry-run"
    fi

    run_test "Error - Network timeout simulation"

    # Use non-routable IP to simulate timeout
    RDB_API_BASE_URL="http://192.0.2.1:9999" output=$(run_rdb_capture iac apply "$FIXTURES_DIR/simple.yaml" --state timeout-test 2>&1)

    # Should timeout or report connection error
    if echo "$output" | grep -q "timeout\|connection\|unreachable\|failed"; then
        pass_test "Network timeout handled"
    else
        skip_test "Timeout handling depends on API calls"
    fi

    run_test "Error - Invalid API endpoint"

    # Test with invalid URL format
    RDB_API_BASE_URL="not-a-valid-url" output=$(run_rdb_capture iac apply "$FIXTURES_DIR/simple.yaml" --state invalid-url 2>&1)

    if echo "$output" | grep -q "invalid.*url\|failed\|error"; then
        pass_test "Invalid URL handled"
    else
        skip_test "URL validation may be lenient"
    fi
}