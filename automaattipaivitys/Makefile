# Build variables
BINARY_NAME=automaattipaivitys
VERSION?=1.0.0
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS=-ldflags "-X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME}"

# Default target
.PHONY: all
all: build

# Build the application
.PHONY: build
build:
	go build ${LDFLAGS} -o ${BINARY_NAME} main.go

# Build for Windows
.PHONY: build-windows
build-windows:
	GOOS=windows GOARCH=amd64 go build ${LDFLAGS} -o ${BINARY_NAME}.exe main.go

# Build for Linux
.PHONY: build-linux
build-linux:
	GOOS=linux GOARCH=amd64 go build ${LDFLAGS} -o ${BINARY_NAME}-linux main.go

# Build for macOS
.PHONY: build-macos
build-macos:
	GOOS=darwin GOARCH=amd64 go build ${LDFLAGS} -o ${BINARY_NAME}-macos main.go

# Build for all platforms
.PHONY: build-all
build-all: build-windows build-linux build-macos

# Run the application
.PHONY: run
run:
	go run main.go

# Run with verbose logging
.PHONY: run-verbose
run-verbose:
	go run main.go -verbose

# Run in dry-run mode
.PHONY: run-dry
run-dry:
	go run main.go -dry-run -verbose

# Test the application
.PHONY: test
test:
	go test -v ./...

# Get dependencies
.PHONY: deps
deps:
	go mod download
	go mod tidy

# Clean build artifacts
.PHONY: clean
clean:
	rm -f ${BINARY_NAME}
	rm -f ${BINARY_NAME}.exe
	rm -f ${BINARY_NAME}-linux
	rm -f ${BINARY_NAME}-macos

# Format code
.PHONY: fmt
fmt:
	go fmt ./...

# Lint code
.PHONY: lint
lint:
	golangci-lint run

# Create release package
.PHONY: package
package: build-all
	mkdir -p dist
	cp ${BINARY_NAME}.exe dist/
	cp ${BINARY_NAME}-linux dist/
	cp ${BINARY_NAME}-macos dist/
	cp config.json.example dist/
	cp README.md dist/
	tar -czf dist/${BINARY_NAME}-${VERSION}.tar.gz -C dist .

# Show help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  build         - Build for current platform"
	@echo "  build-windows - Build for Windows"
	@echo "  build-linux   - Build for Linux"
	@echo "  build-macos   - Build for macOS"
	@echo "  build-all     - Build for all platforms"
	@echo "  run           - Run the application"
	@echo "  run-verbose   - Run with verbose logging"
	@echo "  run-dry       - Run in dry-run mode"
	@echo "  test          - Run tests"
	@echo "  deps          - Download dependencies"
	@echo "  clean         - Clean build artifacts"
	@echo "  fmt           - Format code"
	@echo "  lint          - Lint code"
	@echo "  package       - Create release package"
	@echo "  help          - Show this help"