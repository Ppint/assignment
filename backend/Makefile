
.PHONY: run build tidy clean swagger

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

# Generate Swagger documentation
swagger:
	swag init --parseInternal -g main.go -d ./cmd/api,./internal/handler,./internal/model,./internal/router -o docs

# Formatting
fmt :
	go fmt ./...
