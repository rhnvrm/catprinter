# catprinter justfile

# Default recipe
default:
    @just --list

# Build the catprinter binary
build:
    go build -o catprinter ./cmd/catprinter

# Run go mod tidy
tidy:
    go mod tidy

# Run tests
test:
    go test ./...

# Build and run with arguments
run *args:
    go run ./cmd/catprinter {{args}}

# Scan for printers
scan duration="10s":
    go run ./cmd/catprinter scan --duration {{duration}} --printers

# Print text to printer
print addr text size="60":
    go run ./cmd/catprinter print --addr {{addr}} --text "{{text}}" --size {{size}}

# Print test pattern
test-print addr:
    go run ./cmd/catprinter print --addr {{addr}}

# Clean build artifacts
clean:
    rm -f catprinter *.bin
