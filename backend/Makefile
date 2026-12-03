
.PHONY: run build tidy clean

# Run development server
run:
	go run ./cmd/api

# Build binary
build:
	go build -o bin/api ./cmd/api

# Download and tidy dependencies
tidy:
	go mod tidy

# Remove build artifacts
clean:
	rm -rf bin

# Test
test:
	go test -v ./...

# Formatting
fmt :
	go fmt ./...
