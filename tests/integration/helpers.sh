#!/bin/bash
# Helper functions for integration tests

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Test counters
TESTS_RUN=0
TESTS_PASSED=0
TESTS_FAILED=0

# Paths
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
RDB_BIN="$PROJECT_ROOT/rdb"
FIXTURES_DIR="$SCRIPT_DIR/fixtures"
REPORTS_DIR="$SCRIPT_DIR/reports"
STATE_DIR="$SCRIPT_DIR/test-state"

# Test configuration
# The CLI will use config.yaml automatically, so we don't need to set environment variables
# unless explicitly overridden for testing (e.g., when using mock server)
if [ -n "$TEST_API_URL" ] || [ -n "$TEST_API_TOKEN" ]; then
    # Only export if explicitly set for testing (e.g., mock server)
    export RDB_API_BASE_URL="${TEST_API_URL}"
    export RDB_API_BEARER_TOKEN="${TEST_API_TOKEN}"
fi

# Always disable menu filter for testing to see all resources
export RDB_MENU_FILTER_ENABLED=false
export RDB_DEBUG="${TEST_DEBUG:-0}"

# Setup function
setup_test_env() {
    echo -e "${BLUE}Setting up test environment...${NC}"

    # Clean up any previous test state
    rm -rf "$STATE_DIR"
    mkdir -p "$STATE_DIR"
    mkdir -p "$REPORTS_DIR"

    # Build the CLI if not exists
    if [ ! -f "$RDB_BIN" ]; then
        echo "Building RDB CLI..."
        cd "$PROJECT_ROOT" && make build
    fi

    # Verify binary exists
    if [ ! -f "$RDB_BIN" ]; then
        echo -e "${RED}Error: RDB binary not found at $RDB_BIN${NC}"
        exit 1
    fi

    echo -e "${GREEN}Test environment ready${NC}"
}

# Cleanup function
cleanup_test_env() {
    echo -e "${BLUE}Cleaning up test environment...${NC}"
    rm -rf "$STATE_DIR"
}

# Test assertion functions
assert_equals() {
    local expected="$1"
    local actual="$2"
    local message="${3:-Assertion failed}"

    if [ "$expected" = "$actual" ]; then
        pass_test "$message"
    else
        fail_test "$message: expected '$expected', got '$actual'"
    fi
}

assert_contains() {
    local haystack="$1"
    local needle="$2"
    local message="${3:-Assertion failed}"

    if echo "$haystack" | grep -q "$needle"; then
        pass_test "$message"
    else
        fail_test "$message: '$needle' not found in output"
    fi
}

assert_not_contains() {
    local haystack="$1"
    local needle="$2"
    local message="${3:-Assertion failed}"

    if echo "$haystack" | grep -q "$needle"; then
        fail_test "$message: '$needle' found in output (should not be present)"
    else
        pass_test "$message"
    fi
}

assert_exit_code() {
    local expected="$1"
    local actual="$2"
    local message="${3:-Exit code assertion failed}"

    if [ "$expected" = "$actual" ]; then
        pass_test "$message"
    else
        fail_test "$message: expected exit code $expected, got $actual"
    fi
}

assert_file_exists() {
    local file="$1"
    local message="${2:-File should exist}"

    if [ -f "$file" ]; then
        pass_test "$message: $file"
    else
        fail_test "$message: $file not found"
    fi
}

assert_file_not_exists() {
    local file="$1"
    local message="${2:-File should not exist}"

    if [ ! -f "$file" ]; then
        pass_test "$message: $file"
    else
        fail_test "$message: $file exists (should not)"
    fi
}

# Test execution helpers
run_test() {
    local test_name="$1"
    echo -e "\n${BLUE}Running: $test_name${NC}"
    TESTS_RUN=$((TESTS_RUN + 1))
}

pass_test() {
    local message="$1"
    echo -e "  ${GREEN}✓${NC} $message"
    TESTS_PASSED=$((TESTS_PASSED + 1))
}

fail_test() {
    local message="$1"
    echo -e "  ${RED}✗${NC} $message"
    TESTS_FAILED=$((TESTS_FAILED + 1))
}

skip_test() {
    local message="$1"
    echo -e "  ${YELLOW}⊘${NC} SKIPPED: $message"
}

# Run RDB command with test configuration
# Always run from project root to ensure config.yaml is found
run_rdb() {
    (cd "$PROJECT_ROOT" && "$RDB_BIN" "$@")
}

# Run RDB command and capture output
# Always run from project root to ensure config.yaml is found
run_rdb_capture() {
    (cd "$PROJECT_ROOT" && "$RDB_BIN" "$@" 2>&1)
}

# Report generation
generate_report() {
    local report_file="$REPORTS_DIR/test-report-$(date +%Y%m%d-%H%M%S).txt"

    cat > "$report_file" << EOF
Integration Test Report
=======================
Date: $(date)
Total Tests: $TESTS_RUN
Passed: $TESTS_PASSED
Failed: $TESTS_FAILED
Success Rate: $(awk "BEGIN {printf \"%.1f\", $TESTS_PASSED/$TESTS_RUN*100}")%

Test Details:
EOF

    echo -e "\n${BLUE}═══════════════════════════════════════${NC}"
    echo -e "${BLUE}Test Summary:${NC}"
    echo -e "  Total Tests: $TESTS_RUN"
    echo -e "  ${GREEN}Passed: $TESTS_PASSED${NC}"
    echo -e "  ${RED}Failed: $TESTS_FAILED${NC}"

    if [ $TESTS_FAILED -eq 0 ]; then
        echo -e "\n${GREEN}All tests passed! ✓${NC}"
        return 0
    else
        echo -e "\n${RED}Some tests failed ✗${NC}"
        return 1
    fi
}

# Mock server helpers
start_mock_server() {
    local port="${1:-8080}"
    echo "Starting mock API server on port $port..."

    # Check if mock server exists
    if [ -f "$SCRIPT_DIR/mock_server" ]; then
        "$SCRIPT_DIR/mock_server" -port "$port" &
        MOCK_SERVER_PID=$!
        sleep 2  # Give server time to start
        echo "Mock server started with PID $MOCK_SERVER_PID"
    else
        echo -e "${YELLOW}Warning: Mock server not found, using real API${NC}"
    fi
}

stop_mock_server() {
    if [ -n "$MOCK_SERVER_PID" ]; then
        echo "Stopping mock server (PID: $MOCK_SERVER_PID)..."
        kill "$MOCK_SERVER_PID" 2>/dev/null
        wait "$MOCK_SERVER_PID" 2>/dev/null
    fi
}

# Wait for condition with timeout
wait_for() {
    local condition="$1"
    local timeout="${2:-10}"
    local message="${3:-Waiting for condition}"

    local elapsed=0
    while [ $elapsed -lt $timeout ]; do
        if eval "$condition"; then
            return 0
        fi
        sleep 1
        elapsed=$((elapsed + 1))
    done

    echo -e "${RED}Timeout waiting for: $message${NC}"
    return 1
}