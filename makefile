.PHONY: test test-verbose test-cover test-clean

# Run all tests quickly
test:
	go test ./...

# Run all tests with detailed verbose output
test-verbose:
	go test -v ./...

# Run tests and generate a code coverage report
test-cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

# Force run tests by clearing the cache
test-clean:
	go clean -testcache
	go test ./...