#!/bin/bash

# Integration Tests Runner
# This script sets up the test environment and runs integration tests

set -e

echo "Starting rootly Integration Tests"
echo "======================================"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if Docker and Docker Compose are available
check_dependencies() {
    print_status "Checking dependencies..."

    if ! command -v docker &> /dev/null; then
        print_error "Docker is not installed or not in PATH"
        exit 1
    fi

    if ! command -v docker-compose &> /dev/null; then
        print_error "Docker Compose is not installed or not in PATH"
        exit 1
    fi

    print_success "Dependencies check passed"
}

# Start test services
start_services() {
    print_status "Starting test services (InfluxDB, MinIO)..."

    cd tests/integration

    # Start services in background
    docker-compose -f docker-compose.test.yml up -d influxdb-test minio-test

    # Wait for services to be healthy
    print_status "Waiting for services to be healthy..."
    docker-compose -f docker-compose.test.yml up -d app-test

    # Give some time for the app to start
    sleep 10

    cd ../..
    print_success "Test services started"
}

# Run integration tests
run_tests() {
    print_status "Running integration tests..."

    # Set environment variables for integration tests
    export RUN_INTEGRATION_TESTS=true
    export INFLUXDB_URL=http://localhost:8087
    export INFLUXDB_TOKEN=test_super_secret_token
    export DOCKER_INFLUXDB_INIT_ORG=test_rootly
    export DOCKER_INFLUXDB_INIT_BUCKET=test_agricultural_data
    export MINIO_ENDPOINT=localhost:9001
    export MINIO_ROOT_USER=test_minio_admin
    export MINIO_ROOT_PASSWORD=test_minio_password
    export MINIO_BUCKET=test-raw-data
    export MINIO_USE_SSL=false

    # Change to project root directory (the directory containing go.mod)
    cd ..
    if [ ! -f "go.mod" ] && [ -d "rootly-data-management-backend" ]; then
        cd rootly-data-management-backend
    fi

    # Run the tests from host (from the directory containing go.mod)
    if go test ./tests/integration/... -v -timeout 5m; then
        print_success "Integration tests passed!"
        TEST_RESULT=0
    else
        print_error "Integration tests failed!"
        TEST_RESULT=1
    fi
}

# Clean up test environment
cleanup() {
    print_status "Cleaning up test environment..."

    # Try to stop containers from the correct directory
    if [ -f "tests/integration/docker-compose.test.yml" ]; then
        cd tests/integration
        docker-compose -f docker-compose.test.yml down -v --remove-orphans
        cd ../..
    else
        # Fallback: try to stop from current directory
        docker-compose -f docker-compose.test.yml down -v --remove-orphans 2>/dev/null || \
        docker-compose down -v --remove-orphans 2>/dev/null || \
        print_warning "Could not stop containers automatically"
    fi

    print_success "Cleanup completed"
}

# Main execution
main() {
    check_dependencies

    # Set up trap to ensure cleanup on exit
    trap cleanup EXIT

    start_services
    run_tests

    # Exit with test result
    exit $TEST_RESULT
}

# Run main function
main "$@"
