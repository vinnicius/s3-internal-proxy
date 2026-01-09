.PHONY: build run test clean fmt lint

# Build the application
build:
	go build -o s3-internal-proxy .

# Run the application
run: build
	./s3-internal-proxy --listen=:8080 --config=objstore-config.yaml

# Download dependencies
deps:
	go mod download
	go mod tidy

# Run tests
test:
	go test -v ./...

# Format code
fmt:
	gofmt -s -w .

# Run linter
lint:
	golangci-lint run ./...

# Build Docker image
docker-build:
	docker build -t s3-internal-proxy:latest .

# Clean build artifacts
clean:
	rm -f s3-internal-proxy
	go clean

# Development setup
dev: deps fmt
	@echo "Development setup complete. Run 'make run' to start the server."

# Help
help:
	@echo "Available targets:"
	@echo "  build         - Build the binary"
	@echo "  run           - Build and run the application"
	@echo "  test          - Run tests"
	@echo "  fmt           - Format code"
	@echo "  lint          - Run linter"
	@echo "  docker-build  - Build Docker image"
	@echo "  deps          - Download and tidy dependencies"
	@echo "  clean         - Clean build artifacts"
	@echo "  dev           - Setup development environment"
	@echo "  help          - Show this help message"
