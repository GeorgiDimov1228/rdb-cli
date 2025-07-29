# RDB CLI

> **Command-line interface for Radibase cloud infrastructure management**

Schema-driven CLI for managing VMs, databases, load balancers, and 400+ cloud resources. Zero hardcoded commands - everything generated from JSON definitions.

## ✨ Features

- **🚀 Zero Configuration**: Auto-detects SSH keys and environment
- **🔒 Secure Authentication**: Bearer token with multiple config options
- **📱 Cross-Platform**: Linux, macOS, Windows (WSL/Git Bash)
- **📊 Multiple Formats**: Table, JSON output, and comprehensive documentation generation
- **⚡ Fast & Lightweight**: Single 15MB binary, no dependencies
- **🔧 400+ Resources**: VMs, databases, networks, DNS, and more
- **🛡️ Permission-Based Filtering**: Shows only resources you have access to

## 🛡️ Permission-Based Resource Filtering

RDB CLI automatically filters available commands based on your user permissions via menu items. This ensures you only see resources you can actually manage, improving security and reducing command clutter.

### How It Works

The CLI fetches your accessible menu items from the API and only displays resources you have permissions for:

```bash
# Shows only resources you have access to (default behavior)
rdb --help

# Example: User with VM and database access sees:
Available Commands:
  vm           Manage Virtual Machines resources
  database     Manage Databases resources
  help         Help about any command
  version      Print the version number
```

### Show All Resources

Use `--all` to bypass filtering and see all available resources:

```bash
# Show all 400+ resources regardless of permissions
rdb --all --help

# Useful for admins or debugging
rdb --all vm --help
```

### Configuration Options

**Command-line flag:**
```bash
rdb --all --help                    # Show all resources
```

**Environment variable:**
```bash
export RDB_MENU_FILTER_ENABLED=false   # Disable filtering permanently
export RDB_MENU_FILTER_ENABLED=true    # Enable filtering permanently
rdb --help
```

**Config file**: Menu filtering is not configurable via config file. Use environment variable or `--all` flag instead.

### Error Handling

If the CLI cannot load your permissions (network issues, auth problems), it automatically falls back to showing all resources with a warning:

```bash
$ rdb --help
Warning: Unable to load user permissions, displaying all available resources. Use --all to suppress this warning.

Available Commands:
  anycast_domain    Manage Anycast Domains resources
  # ... all 400+ resources shown
```

Use `--all` to suppress this warning:
```bash
rdb --all --help    # No warning message
```

### Debug Mode

Enable debug mode to see detailed permission loading information:

```bash
rdb --debug --help
# Shows detailed [DEBUG] output for API calls and permission loading
```

## 🚀 Quick Start

### 1. Installation

**Download binary**:
```bash
curl -L https://git.radibase.com/devops/rdb-cli/-/releases -o rdb
chmod +x rdb && sudo mv rdb /usr/local/bin/
```

**Build from source**:
```bash
git clone https://git.radibase.com/devops/rdb-cli.git

# update sumodule 
git pull --recurse-submodules && git submodule update --remote

cd rdb-cli && make build
```

### 2. Authentication

```bash
export RDB_API_BEARER_TOKEN="your_token_here"
```

### 3. Basic Usage

```bash
# List resources
rdb vm list
rdb database list

# Create resources  
rdb vm create --hostname web-server --ram 4096 --cpu 2
rdb database create --name myapp-db --db_type mysql

# Manage lifecycle
rdb vm start vm-12345
rdb vm stop vm-12345
```

## ⚙️ Configuration

### Authentication (Required)
```bash
export RDB_API_BEARER_TOKEN="your_token_here"
```

### SSH Keys (Auto-detected)
Priority: `id_ed25519.pub` > `id_ecdsa.pub` > `id_rsa.pub` > `id_dsa.pub`

**Custom path**:
```bash
export RDB_SSH_PUBLIC_KEY_PATH="~/.ssh/custom_key.pub"
```

### Output Format
```bash
export RDB_OUTPUT_FORMAT="json"  # or "table"
rdb vm list --output json        # per-command
```

### Config File (Optional)

**Quick Setup**:
```bash
# Copy example config and customize
cp configs/config.example.yaml ~/.rdb-cli/config.yaml
# Edit with your settings
```

**Example configuration** (`configs/config.example.yaml`):
```yaml
api:
  base_url: "https://box.radibase.com/api"
  bearer_token: "your-bearer-token-here"  # Use RDB_API_BEARER_TOKEN env var instead
  
output:
  format: "table"  # or "json"

ssh:
  public_key_path: ""   # Auto-detected if empty
  private_key_path: ""  # Auto-detected if empty
  
debug:
  enabled: false

# menu_filter is controlled via environment variable RDB_MENU_FILTER_ENABLED=true/false
# Default: true (filtering enabled for security)
```

**Config locations** (in order of priority):
- `./config.yaml` (current directory)
- `~/.rdb-cli/config.yaml` (recommended)
- Environment variables
- Command-line flags

**Menu filtering priority** (highest to lowest):
1. `--all` flag (always shows all resources)
2. `RDB_MENU_FILTER_ENABLED` environment variable (`true`/`false`)
3. Default: `true` (filtering enabled for security)

## 📖 Usage Examples

### Discovery
```bash
rdb --help                     # Available resources (filtered by permissions)
rdb --all --help               # All 400+ resources (bypass permissions)
rdb client_vm --help           # VM operations  
rdb client_vm --help --verbose # All actions & fields
rdb client_vm --help --fields  # Field details only
rdb docs generate --resource vm # Comprehensive documentation
```

### Resource Management
```bash
# List (ID is always first column)
rdb client_vm list
rdb client_vm list --hostname "web-01"

# Operations (use ID from first column)
rdb client_vm view 34643
rdb client_vm update 34643 --hostname "new-name"
rdb client_vm delete_vm 34643
rdb client_vm resize_vm 34643 --product_id 5
```

### Creation
```bash
# Interactive (recommended)
rdb client_vm create --interactive

# Direct
rdb client_vm create --hostname "server" --ram 4096 [other required fields]
```

### Databases & Networking
```bash
rdb database list  
rdb database create --name app-db --db_type mysql --active
rdb database backup db-67890

rdb lb create --name api-lb --lb_type haproxy
rdb net create --name private-net --cidr "10.0.0.0/24"
rdb dns_record create --name api.example.com --type A --value "192.168.1.100"
```

### Scripting & Automation
```bash
# JSON output for automation
rdb client_vm list --output json

# Store ID for reuse
VM_ID=$(rdb client_vm list --hostname "web-01" --output json | jq -r '.data[].id')
rdb client_vm start_vm $VM_ID

# Debug output
rdb --debug client_vm list
```

### Generate Documentation
```bash
rdb docs generate                         # Generate all documentation (markdown)
rdb docs generate --format html          # Generate HTML documentation
rdb docs generate --resource vm          # Generate docs for specific resource
rdb docs generate --output ./docs        # Specify output directory
```

### Shell Completion

⏺ The `./rdb completion zsh` command generates a zsh shell autocompletion script for the RDB CLI.

**What it does:**
- Generates shell completion code that enables tab-completion for RDB commands, subcommands, and flags in zsh
- Allows you to press `Tab` to autocomplete command names, options, and arguments
- Provides command descriptions during completion (unless `--no-descriptions` is used)

**Usage examples:**
```bash
./rdb completion zsh                                      # outputs the completion script to stdout
source <(./rdb completion zsh)                           # loads completions for current session

# Save for permanent use (choose first writable directory from FPATH):
./rdb completion zsh > $(echo $FPATH | tr ':' '\n' | head -1)/_rdb
```


**Available shells:**
- `rdb completion bash` - Bash completion
- `rdb completion zsh` - Zsh completion  
- `rdb completion fish` - Fish completion
- `rdb completion powershell` - PowerShell completion

### Interactive Mode for Creation

Interactive mode provides guided prompts with smart partial matching:
- Select by option number (1-n), option code, or partial name
- Case-insensitive matching (`ubuntu` = `UBUNTU`)
- Space-separated keywords for better matching (`ubuntu 24`, `z1 1cpu`)

**Examples:**
```bash
# Instead of selecting option numbers, type partial matches:
VPC: netherlands          # Matches "RDB Netherlands"
Image: ubuntu 24         # Matches "Ubuntu 24.04"
SSH Key: devops          # Matches "Dimitar Vanev - DevOps"
Region: amsterdam        # Matches first Amsterdam option
Product: z1 1cpu         # Matches "Z1-1CPU-1RAM-25SSD-*"
```

## 🔧 For Developers

### Development Setup
```bash
git clone https://github.com/your-org/rdb-cli.git
cd rdb-cli
git submodule update --init --recursive  # Essential for command generation
make dev
```

### Build Commands
```bash
make build                  # Build with version injection
make build-all             # Multi-platform builds
make test                  # Run tests
make test-coverage         # Coverage summary  
make test-coverage-html    # HTML coverage report
make clean                 # Clean artifacts
```

### Version Management
```bash
echo "1.0.2" > VERSION      # Update version
make build                  # Auto-injects from VERSION file
./rdb version               # Check version
```

### Environment Variables
```bash
# Required
export RDB_API_BEARER_TOKEN="your_token_here"

# Optional
export RDB_API_BASE_URL="https://custom.radibase.com"
export RDB_OUTPUT_FORMAT="json"
export RDB_SSH_PUBLIC_KEY_PATH="~/.ssh/custom_key.pub"
export RDB_DEBUG=1
export RDB_MENU_FILTER_ENABLED=false  # Disable permission-based filtering
export RDB_MENU_FILTER_ENABLED=true   # Enable permission-based filtering
```

### Troubleshooting
```bash
# Commands missing
git submodule update --init --recursive && make build

# Auth errors  
echo $RDB_API_BEARER_TOKEN  # Should show token
rdb client_vm list --debug  # See HTTP errors

# Resources not showing (permission filtering)
rdb --all --help            # Show all resources, bypass permissions
rdb --debug --help          # See permission loading details
export RDB_MENU_FILTER_ENABLED=false  # Disable filtering permanently

# Debug
export RDB_DEBUG=1  # Persistent debug mode
rdb client_vm --verbose  # See all available fields/actions
```

### Key Workflows
1. **Create**: `rdb client_vm create --interactive`
2. **Manage**: `rdb client_vm list` → note ID from first column → `rdb client_vm view/update/delete ID`
3. **Explore**: `rdb resource --verbose` to see all capabilities
4. **Automate**: Use `--output json` + jq for scripting

**Core Principle**: The ID in the first column of any `list` command is what you use for all other operations.

### Project Architecture

**Schema-Driven**: Commands generated from 402 JSON forms across 3 modules
- `rdb-common-resources` (68): Users, roles, permissions
- `rdb-host-resources` (299): VMs, databases, networks  
- `rdb-sell-resources` (35): Billing, products

**Zero Maintenance**: New resources automatically generate new commands

For technical details, see [ARCHITECTURE.md](ARCHITECTURE.md).

## 🤝 Contributing

1. Fork repository
2. Create feature branch (`git checkout -b feature/name`)
3. Commit changes (`git commit -m 'Add feature'`)
4. Push branch (`git push origin feature/name`)
5. Open Pull Request

## 📞 Support

- **Issues**: [GitHub Issues](https://github.com/your-org/rdb-cli/issues)
- **API Docs**: [box.radibase.com/docs](https://box.radibase.com/docs)

## 📄 License

MIT License - see [LICENSE](LICENSE) file for details.