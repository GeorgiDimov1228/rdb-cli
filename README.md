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

## 🚀 Quick Start

### 1. Installation

**Download binary**:
```bash
curl -L https://github.com/your-org/rdb-cli/releases/latest/download/rdb-cli-linux -o rdb
chmod +x rdb && sudo mv rdb /usr/local/bin/
```

**Build from source**:
```bash
git clone https://github.com/your-org/rdb-cli.git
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
```

**Config locations** (in order of priority):
- `./config.yaml` (current directory)
- `~/.rdb-cli/config.yaml` (recommended)
- Environment variables
- Command-line flags

## 📖 Usage Examples

### Virtual Machines
```bash
rdb vm list
rdb vm create --hostname web-01 --ram 4096 --cpu 2 --active
rdb vm view vm-12345
rdb vm start vm-12345
rdb vm install vm-12345
```

### Databases
```bash
rdb database list  
rdb database create --name app-db --db_type mysql --active
rdb database backup db-67890
```

### Load Balancers & Networking
```bash
rdb lb create --name api-lb --lb_type haproxy
rdb net create --name private-net --cidr "10.0.0.0/24"
rdb dns_record create --name api.example.com --type A --value "192.168.1.100"
```

### Output Formats
```bash
rdb vm list                    # Table format
rdb vm list --output json      # JSON format
rdb vm list --output json | jq '.[] | select(.active == true)'
```

### Help & Documentation
```bash
rdb --help                     # General help
rdb vm --help                  # Resource help
rdb vm --help --verbose        # Show all fields without truncation
rdb vm --help --fields         # Show only field list
rdb test                       # List all commands
rdb --debug vm list            # Debug output
```

### Generate Documentation
```bash
rdb docs generate                         # Generate all documentation (markdown)
rdb docs generate --format html          # Generate HTML documentation
rdb docs generate --resource vm          # Generate docs for specific resource
rdb docs generate --output ./docs        # Specify output directory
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
```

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