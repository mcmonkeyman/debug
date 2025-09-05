# Open CLI Makefile

VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BINARY_NAME := debug
BUILD_DIR := build
ALFRED_WORKFLOW_NAME := Debug.alfredworkflow
INSTALL_PATH := /usr/local/bin

.PHONY: all build clean install alfred-binaries alfred-workflow package help test

all: build

# Build the CLI binary
build:
	@echo "Building $(BINARY_NAME) version $(VERSION)..."
	@mkdir -p $(BUILD_DIR)
	@go build -ldflags "-X github.com/debug/cmd.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME) .
	@echo "Built $(BUILD_DIR)/$(BINARY_NAME)"

# Install CLI to local machine
install: build
	@echo "Installing $(BINARY_NAME) to $(INSTALL_PATH)..."
	@echo "This will require administrator privileges..."
	sudo cp $(BUILD_DIR)/$(BINARY_NAME) $(INSTALL_PATH)/$(BINARY_NAME)
	sudo chmod +x $(INSTALL_PATH)/$(BINARY_NAME)
	@echo "✅ Installed $(BINARY_NAME) to $(INSTALL_PATH)"
	@echo ""
	@echo "Creating default configuration..."
	@$(INSTALL_PATH)/$(BINARY_NAME) list > /dev/null 2>&1 || true
	@echo "✅ Default configuration created at ~/.config/debug/config.yaml"
	@echo ""
	@echo "Test the installation:"
	@echo "  $(INSTALL_PATH)/$(BINARY_NAME) --help"
	@echo "  $(INSTALL_PATH)/$(BINARY_NAME) list"

# Build Alfred workflow Go binaries
alfred-binaries:
	@echo "Building Alfred workflow Go binaries..."
	@mkdir -p $(BUILD_DIR)/alfred
	@cd alfred-workflow && go build -o ../$(BUILD_DIR)/alfred/search search.go
	@cd alfred-workflow && go build -o ../$(BUILD_DIR)/alfred/action action.go
	@echo "✅ Built Alfred workflow binaries in $(BUILD_DIR)/alfred/"

# Create Alfred workflow package
alfred-workflow: build alfred-binaries
	@echo "Creating Alfred workflow package..."
	@mkdir -p $(BUILD_DIR)/workflow-temp
	@cp -r alfred-workflow/* $(BUILD_DIR)/workflow-temp/
	@cp $(BUILD_DIR)/alfred/search $(BUILD_DIR)/workflow-temp/
	@cp $(BUILD_DIR)/alfred/action $(BUILD_DIR)/workflow-temp/
	@cd $(BUILD_DIR)/workflow-temp && zip -r ../$(ALFRED_WORKFLOW_NAME) .
	@rm -rf $(BUILD_DIR)/workflow-temp
	@echo "✅ Created $(BUILD_DIR)/$(ALFRED_WORKFLOW_NAME)"
	@echo ""
	@echo "Installing/updating Alfred workflow..."
	@/usr/bin/open $(BUILD_DIR)/$(ALFRED_WORKFLOW_NAME)
	@echo "✅ Alfred workflow opened for installation/update"

# Package everything for distribution
package: build alfred-workflow
	@echo "Packaging complete build..."
	@mkdir -p $(BUILD_DIR)/dist
	@cp $(BUILD_DIR)/$(BINARY_NAME) $(BUILD_DIR)/dist/
	@cp $(BUILD_DIR)/$(ALFRED_WORKFLOW_NAME) $(BUILD_DIR)/dist/
	@cp README.md $(BUILD_DIR)/dist/ 2>/dev/null || echo "# Open CLI\n\nSee installation instructions below." > $(BUILD_DIR)/dist/README.md
	@echo "✅ Distribution package ready in $(BUILD_DIR)/dist/"
	@echo ""
	@echo "📦 Installation Instructions:"
	@echo ""
	@echo "1. Install the CLI:"
	@echo "   sudo cp $(BUILD_DIR)/dist/$(BINARY_NAME) $(INSTALL_PATH)/"
	@echo "   sudo chmod +x $(INSTALL_PATH)/$(BINARY_NAME)"
	@echo ""
	@echo "2. Install Alfred Workflow:"
	@echo "   ❯ open $(BUILD_DIR)/dist/$(ALFRED_WORKFLOW_NAME)"
	@echo "   - Or drag it to Alfred Preferences > Workflows"
	@echo ""
	@echo "3. Configure your assets:"
	@echo "   - Edit ~/.config/debug/config.yaml"
	@echo "   - Add your open-types and configure URLs for dev/qa"
	@echo ""
	@echo "4. Usage:"
	@echo "   - In Alfred: type 'd' then open-type and item-id"
	@echo "   - In Terminal: $(BINARY_NAME) subscription sub-123"
	@echo "   - List open-types: $(BINARY_NAME) list"
	@echo "   - List items: $(BINARY_NAME) list subscription"
	@echo ""
	@echo "Opening Alfred workflow for installation..."
	@/usr/bin/open $(BUILD_DIR)/dist/$(ALFRED_WORKFLOW_NAME)

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@echo "✅ Cleaned"

# Show help
help:
	@echo "Available targets:"
	@echo "  build           - Build the CLI binary"
	@echo "  install         - Install CLI to $(INSTALL_PATH)"
	@echo "  alfred-workflow - Create Alfred workflow package"
	@echo "  package         - Create complete distribution package"
	@echo "  test            - Run tests"
	@echo "  clean           - Clean build artifacts"
	@echo "  help            - Show this help"