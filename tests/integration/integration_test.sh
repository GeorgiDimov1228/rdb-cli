#!/bin/bash
# Main integration test runner for RDB CLI

# Don't exit on error immediately, let tests handle errors
# set -e

# Get the directory of this script
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Source helper functions
source "$SCRIPT_DIR/helpers.sh"

# Parse command line arguments
RUN_IAC=true
RUN_CLI=true
RUN_ERRORS=true
RUN_PERF=false
USE_MOCK_SERVER=false

while [[ $# -gt 0 ]]; do
    case $1 in
        --iac-only)
            RUN_CLI=false
            RUN_ERRORS=false
            shift
            ;;
        --cli-only)
            RUN_IAC=false
            RUN_ERRORS=false
            shift
            ;;
        --with-mock)
            USE_MOCK_SERVER=true
            shift
            ;;
        --with-perf)
            RUN_PERF=true
            shift
            ;;
        --debug)
            export RDB_DEBUG=1
            export TEST_DEBUG=1
            shift
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo "Options:"
            echo "  --iac-only      Run only IaC tests"
            echo "  --cli-only      Run only CLI tests"
            echo "  --with-mock     Use mock API server"
            echo "  --with-perf     Include performance tests"
            echo "  --debug         Enable debug output"
            echo "  --help          Show this help message"
            exit 0
            ;;
        *)
            echo "Unknown option: $1"
            exit 1
            ;;
    esac
done

# Main test execution
main() {
    echo "═══════════════════════════════════════════════════════════"
    echo "RDB CLI Integration Test Suite"
    echo "═══════════════════════════════════════════════════════════"
    echo

    # Setup test environment
    setup_test_env

    # Start mock server if requested
    if [ "$USE_MOCK_SERVER" = true ]; then
        start_mock_server
    fi

    # Run test suites
    if [ "$RUN_IAC" = true ]; then
        echo -e "\n${BLUE}━━━ Running IaC Tests ━━━${NC}"
        if [ -f "$SCRIPT_DIR/test_iac.sh" ]; then
            source "$SCRIPT_DIR/test_iac.sh"
            run_iac_tests
        else
            echo -e "${YELLOW}IaC test suite not found${NC}"
        fi
    fi

    if [ "$RUN_CLI" = true ]; then
        echo -e "\n${BLUE}━━━ Running CLI Tests ━━━${NC}"
        if [ -f "$SCRIPT_DIR/test_cli.sh" ]; then
            source "$SCRIPT_DIR/test_cli.sh"
            run_cli_tests
        else
            echo -e "${YELLOW}CLI test suite not found${NC}"
        fi
    fi

    if [ "$RUN_ERRORS" = true ]; then
        echo -e "\n${BLUE}━━━ Running Error Handling Tests ━━━${NC}"
        if [ -f "$SCRIPT_DIR/test_errors.sh" ]; then
            source "$SCRIPT_DIR/test_errors.sh"
            run_error_tests
        else
            echo -e "${YELLOW}Error test suite not found${NC}"
        fi
    fi

    if [ "$RUN_PERF" = true ]; then
        echo -e "\n${BLUE}━━━ Running Performance Tests ━━━${NC}"
        if [ -f "$SCRIPT_DIR/test_performance.sh" ]; then
            source "$SCRIPT_DIR/test_performance.sh"
            run_performance_tests
        else
            echo -e "${YELLOW}Performance test suite not found${NC}"
        fi
    fi

    # Stop mock server if running
    if [ "$USE_MOCK_SERVER" = true ]; then
        stop_mock_server
    fi

    # Cleanup and generate report
    cleanup_test_env
    generate_report
}

# Trap to ensure cleanup on exit
trap cleanup_test_env EXIT

# Run main function
main