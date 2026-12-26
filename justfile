# Must stay first: a recipe above this one becomes the default.

# Show this list
default:
    @just --list

# Build the binary
build:
    @mkdir -p bin
    go build -o bin/ghostty-switch ./cmd/ghostty-switch

# Renaming into place works even while an older copy is running. Each install has
# its own temporary file, so overlapping installs cannot publish a partial copy.

# Install to ~/.local/bin
install: build
    @mkdir -p ~/.local/bin
    @tmp=~/.local/bin/ghostty-switch.tmp.$$; trap 'rm -f "$tmp"' EXIT; cp bin/ghostty-switch "$tmp" && mv "$tmp" ~/.local/bin/ghostty-switch
    @echo "Installed to ~/.local/bin/ghostty-switch"
    @echo "(ensure ~/.local/bin is in your PATH)"

# Run all tests
test:
    go test -v ./...

# Run all tests under the race detector
test-race:
    go test -race ./...

# Run tests with coverage
test-coverage:
    go test -coverprofile=coverage.out ./...
    go tool cover -html=coverage.out

# Lint with golangci-lint
lint:
    golangci-lint run ./...

# Format code with the formatters .golangci.yml enables
fmt:
    golangci-lint fmt ./...

# Tidy module dependencies
tidy:
    go mod tidy

# Fail if go.mod or go.sum is not tidy
tidy-check:
    go mod tidy -diff

# Clean build artifacts
clean:
    rm -rf bin/
    rm -f coverage.out

# Update dependencies, and the tools go.mod pins, to latest versions
update-deps:
    go get -u ./... tool
    go mod tidy

# Verify dependencies
verify:
    go mod verify

# Scan dependencies and the standard library for known vulnerabilities
vuln:
    go tool govulncheck ./...

# --bump because every version in mise.toml is exact: without it, mise compares
# each pin with itself and always reports it as current.

# Report tools with newer versions available
toolchain-outdated:
    mise outdated --bump --local

# Install the git hooks
hooks:
    lefthook install
