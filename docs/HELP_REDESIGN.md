# RDB CLI Help Redesign Plan

## Inspiration: CF CLI Help Structure

The CF CLI has an excellent help structure that we want to emulate for the RDB CLI.

### CF CLI Example:
```bash
cf --help
cf version 8.7.8+515cf4e.2024-02-08, Cloud Foundry command line tool
Usage: cf [global options] command [arguments...] [command options]

Before getting started:
  config    login,l      target,t
  help,h    logout,lo    

Application lifecycle:
  apps,a        run-task,rt    events
  push,p        logs           set-env,se
  start,st      ssh            create-app-manifest
  stop,sp       app            delete,d
  restart,rs    env,e          apply-manifest
  restage,rg    scale          revisions

Services integration:
  marketplace,m        create-user-provided-service,cups
  services,s           update-user-provided-service,uups
  create-service,cs    create-service-key,csk
  update-service       delete-service-key,dsk
  delete-service,ds    service-keys,sk
  service              service-key
  bind-service,bs      bind-route-service,brs
  unbind-service,us    unbind-route-service,urs

Route and domain management:
  routes,r        delete-route    create-private-domain,create-domain
  domains         map-route       
  create-route    unmap-route     

Space management:
  spaces            create-space,csp    set-space-role
  space-users       delete-space        unset-space-role
  apply-manifest                        

Org management:
  orgs,o       set-org-role
  org-users    unset-org-role

CLI plugin management:
  plugins           add-plugin-repo      repo-plugins
  install-plugin    list-plugin-repos    

Commands offered by installed plugins:

Global options:
  --help, -h                         Show help
  -v                                 Print API request diagnostics to stdout

TIP: Use 'cf help -a' to see all commands.
```

### CF CLI Individual Command Help:
```bash
cf domains --help 
NAME:
   domains - List domains in the target org

USAGE:
   cf domains

EXAMPLES:
   cf domains
   cf domains --labels 'environment in (production,staging),tier in (backend)'
   cf domains --labels 'env=dev,!chargeback-code,tier in (backend,worker)'

OPTIONS:
   --labels      Selector to filter domains by labels

SEE ALSO:
   create-private-domain, create-route, create-shared-domain, routes, set-label
```

## Proposed RDB CLI Redesign

### Main Help (`rdb --help`)
```bash
rdb version 1.0.1, Radibase CLI tool
Usage: rdb [global options] command [arguments...] [command options]

Infrastructure Management:
  client_vm         Virtual Machines (client)
  vm                Virtual Machines (admin)
  net               Networks
  vpc               VPCs
  cloud_provider    Cloud Providers
  cloud_region      Cloud Regions
  dc                Data Centers
  
Resource Management:
  product           Products
  product_group     Product Groups
  ssh_key           SSH Keys
  vm_image          VM Images
  disk_type         Disk Types
  
User Management:
  user              Users
  role              Roles
  permission        Permissions
  
Utilities:
  version           Show version information
  docs              Generate documentation
  test              List all available commands

Global options:
  --help, -h        Show help
  --debug           Enable debug output
  --output string   Output format (table, json)
  --verbose         Enable verbose output

TIP: Use 'rdb docs generate --resource <resource>' to see comprehensive documentation.
```

### Individual Resource Help (`rdb client_vm --help`)
```bash
NAME:
   client_vm - Manage Virtual Machines (client access)

USAGE:
   rdb client_vm <command> [arguments...] [options]

COMMANDS:
   list              List all Virtual Machines
   view <id>         View Virtual Machine details
   create            Create new Virtual Machine
   update <id>       Update Virtual Machine
   delete <id>       Delete Virtual Machine
   
   Actions:
   delete_vm <id>    Delete VM (asynchronous)
   start_vm <id>     Start VM
   stop_vm <id>      Stop VM
   shutdown_vm <id>  Shutdown VM
   reboot_vm <id>    Reboot VM
   reset_vm <id>     Reset VM
   resize_vm <id>    Resize VM
   reinstall_vm <id> Reinstall VM
   activate_firewall <id>    Activate Firewall
   deactivate_firewall <id>  Deactivate Firewall

EXAMPLES:
   rdb client_vm list
   rdb client_vm list --hostname demo-server
   rdb client_vm create --interactive
   rdb client_vm create --hostname demo --dc_id 1 --product_id 302
   rdb client_vm delete_vm 12345
   rdb client_vm start_vm 12345

OPTIONS:
   --interactive     Use interactive prompts
   --output string   Output format (table, json)

SEE ALSO:
   vm, docs generate --resource client_vm
```

## Implementation Plan

### 1. Main Help Redesign
- **File**: `cmd/root.go`
- **Changes**: 
  - Add version info at top
  - Group commands by category (Infrastructure, Resource, User, Utilities)
  - Add command aliases if needed
  - Improve global options section
  - Add helpful TIP at bottom

### 2. Individual Command Help Redesign
- **File**: `pkg/generator/commands.go`
- **Changes**:
  - Use CF CLI format: NAME, USAGE, COMMANDS, EXAMPLES, OPTIONS, SEE ALSO
  - Show all available commands and actions
  - Add real working examples
  - Add cross-references to related commands

### 3. Key Improvements
- **Professional appearance**: Match industry standards
- **Better categorization**: Logical grouping of commands
- **Comprehensive examples**: Real-world usage patterns
- **Cross-references**: Help users discover related commands
- **Consistent formatting**: Standardized help structure

### 4. Benefits
- **Better user experience**: Easier to find and use commands
- **Reduced learning curve**: Familiar patterns from other CLIs
- **Professional appearance**: Matches enterprise CLI tools
- **Self-documenting**: Clear command organization and examples

## Current vs Proposed

### Current Issues:
- No command categorization
- Minimal examples
- Inconsistent help formatting
- No cross-references between commands

### Proposed Solutions:
- Clear command grouping by purpose
- Comprehensive examples for each command
- Standardized help format across all commands
- Cross-references to related commands and documentation

## Implementation Notes

- This redesign can be implemented incrementally
- Start with main help structure
- Then update individual command help templates
- Consider adding command aliases for frequently used commands
- Ensure all generated documentation stays consistent