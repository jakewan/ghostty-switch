# Build the binary
build:
    @mkdir -p bin
    go build -o bin/ghostty-switch ./cmd/ghostty-switch

# Install to ~/.local/bin
install: build
    @mkdir -p ~/.local/bin
    @cp bin/ghostty-switch ~/.local/bin/
    @echo "Installed to ~/.local/bin/ghostty-switch"
    @echo "(ensure ~/.local/bin is in your PATH)"

# Run all tests
test:
    go test -v ./...

# Run tests with coverage
test-coverage:
    go test -coverprofile=coverage.out ./...
    go tool cover -html=coverage.out

# Lint with golangci-lint
lint:
    golangci-lint run ./...

# Format code
fmt:
    gofmt -w .

# Clean build artifacts
clean:
    rm -rf bin/
    rm -f coverage.out

# Update dependencies to latest versions
update-deps:
    go get -u ./...
    go mod tidy

# Verify dependencies
verify:
    go mod verify
