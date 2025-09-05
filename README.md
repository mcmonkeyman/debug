# Debug - Speed Opening Alfred Plugin

A fast CLI tool and Alfred plugin for debugging multiple resource types (subscriptions, projects, users, etc.) with support for dev and qa environments.

## Features

- 🚀 **Fast opening**: Type `d subscription sub-123` to instantly open resources
- 🔄 **Multiple types**: Support for subscription, project, user, and custom open-types  
- 🌐 **Environment switching**: Support for dev and qa URLs with `--env` flag
- 🎯 **Alfred integration**: Seamless Alfred workflow with intelligent autocomplete
- ⚡ **Smart autocomplete**: Tab completion for open-types and item IDs in terminal and Alfred
- 📝 **Configurable**: YAML config for custom open-types, items, and URL templates

## Quick Start

### 1. Install CLI and Package Alfred Workflow

```bash
make install alfred-workflow package
```

This will:
- Build and install the CLI to `/usr/local/bin/open`
- Create an Alfred workflow package
- Display installation instructions

### 2. Install Alfred Workflow

Double-click the generated `build/Debug.alfredworkflow` file or drag it to Alfred Preferences > Workflows.

### 3. Configure Assets

Edit `~/.config/debug/config.yaml`:

```yaml
default_env: dev
open_types:
  subscription:
    name: "Subscription"
    description: "Open subscription pages by ID"
    urls:
      dev: "https://dev.example.com/subscriptions/{id}"
      qa: "https://qa.example.com/subscriptions/{id}"
    items:
      - id: "sub-123"
        name: "Main Subscription" 
        description: "Primary subscription dashboard"
      - id: "sub-456"
        name: "Analytics Sub"
        description: "Analytics subscription view"
  project:
    name: "Project"
    description: "Open project pages by ID"
    urls:
      dev: "https://dev.example.com/projects/{id}"
      qa: "https://qa.example.com/projects/{id}"
    items:
      - id: "proj-789"
        name: "Alpha Project"
        description: "Main development project"
```

## Usage

### Command Line

```bash
# Open subscription in default environment (dev)
debug subscription sub-123

# Open project in qa environment  
debug --env qa project proj-456

# Open user profile
debug user user-001

# List all configured open-types and items
debug list

# List items for specific open-type
debug list subscription

# Get help
debug --help
```

### Alfred

1. Press `⌘ + Space` to open Alfred
2. Type `d` followed by space to see all available items
3. Type `d subscription` to see subscription items
4. Type `d subscription sub-123` for direct opening
5. Items show descriptions and open-type context
6. Press Enter to open the selected resource

### Environment Control

Set your default debug environment:

```bash
# Use the --env flag for specific commands
debug --env qa subscription sub-123

# Set environment in config for session default
# Edit ~/.config/debug/config.yaml and change default_env
```

## Development

### Build

```bash
make build
```

### Test Installation

```bash
make install
debug --help
debug list
```

### Create Distribution Package

```bash
make package
```

This creates a complete distribution in `build/dist/` with:
- CLI binary
- Alfred workflow
- Installation instructions

## Architecture

Based on a stripped-down version of the `pa` CLI with:

- **Cobra CLI framework** for commands and flags
- **YAML configuration** for resources and URLs
- **Cross-platform URL opening** (macOS, Linux, Windows)
- **Alfred Script Filter** for real-time resource search
- **Go module structure** for maintainability

## Configuration Reference

```yaml
# Default environment when --env is not specified
default_env: dev

# Open-types define different resource categories
open_types:
  # Key used in CLI commands (e.g., "subscription")
  subscription:
    name: "Subscription"  # Human-readable name
    description: "Open subscription pages by ID"  # Helper text
    urls:
      dev: "https://dev.yoursite.com/subscriptions/{id}"
      qa: "https://qa.yoursite.com/subscriptions/{id}" 
      prod: "https://prod.yoursite.com/subscriptions/{id}"
    items:  # Available items for autocomplete
      - id: "sub-123"
        name: "Main Subscription"  # Optional display name
        description: "Primary subscription dashboard"  # Optional description
  
  # Add more open-types as needed
  project:
    name: "Project"
    description: "Open project pages by ID"
    urls:
      dev: "https://dev.yoursite.com/projects/{id}"
      qa: "https://qa.yoursite.com/projects/{id}"
    items:
      - id: "proj-456"
        name: "Alpha Project"
```

The final URL is constructed by replacing `{id}` in the URL template with the item ID.

## Makefile Targets

- `make build` - Build CLI binary
- `make install` - Install to `/usr/local/bin`
- `make alfred-workflow` - Create Alfred workflow package
- `make package` - Create complete distribution
- `make clean` - Clean build artifacts
- `make test` - Run tests
- `make help` - Show available targets