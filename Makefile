# The name of the binary
BINARY_NAME=agent-discovery

# The output folder
BIN_DIR=./bin

# Default target: build all platforms
all: clean windows linux darwin
	@echo "✅ Build complete! Check the $(BIN_DIR) folder."

# Build for Windows (amd64)
windows:
	@echo "Building for Windows..."
	@mkdir -p $(BIN_DIR)
	@CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o $(BIN_DIR)/$(BINARY_NAME).exe main.go

# Build for Linux (amd64)
linux:
	@echo "Building for Linux..."
	@mkdir -p $(BIN_DIR)
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o $(BIN_DIR)/$(BINARY_NAME)-linux main.go

# Build for macOS (using your local architecture)
darwin:
	@echo "Building for macOS..."
	@mkdir -p $(BIN_DIR)
	@CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 @go build -o $(BIN_DIR)/$(BINARY_NAME)-darwin main.go

# Clean up artifacts
clean:
	@echo "Cleaning up..."
	@rm -rf $(BIN_DIR)

# Run the local version (macOS)
run: darwin
	@./$(BIN_DIR)/$(BINARY_NAME)-darwin