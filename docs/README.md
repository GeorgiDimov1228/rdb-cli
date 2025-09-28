# Documentation Structure

This directory contains the consolidated documentation for RDB CLI.

## Main Documentation

| File | Purpose | Audience |
|------|---------|----------|
| **[QUICK_REFERENCE.md](QUICK_REFERENCE.md)** | Command cheat sheet and quick lookup | All users |
| **[IAC.md](IAC.md)** | Infrastructure as Code guide | DevOps/SRE |
| **[DOCUMENTATION.md](DOCUMENTATION.md)** | Doc generation, OpenAPI/Swagger features | Developers |
| **[MCP.md](MCP.md)** | AI assistant integration (Claude Desktop) | AI users |
| **[ARCHITECTURE.md](ARCHITECTURE.md)** | Technical implementation details | Contributors |

## Documentation Consolidation

The documentation has been streamlined from 15+ files to 5 focused guides:

### Before
- 4 separate MCP files with overlapping content
- 3 IAC guides repeating information
- Multiple documentation feature files
- Redundant testing guides

### After
- **MCP.md** - All AI/MCP content in one place
- **IAC.md** - Complete IaC guide
- **DOCUMENTATION.md** - All doc generation features
- **QUICK_REFERENCE.md** - Single command reference
- **ARCHITECTURE.md** - Technical details (unchanged)

## Quick Links by Task

### "I want to..."

**Use the CLI:**
- Basic commands → [QUICK_REFERENCE.md](QUICK_REFERENCE.md)
- Manage infrastructure → [IAC.md](IAC.md)

**Generate documentation:**
- Create API docs → [DOCUMENTATION.md](DOCUMENTATION.md)
- Use Swagger UI → [DOCUMENTATION.md](DOCUMENTATION.md#2-openapiswagger-ui)

**Integrate with AI:**
- Setup Claude Desktop → [MCP.md](MCP.md#quick-start)
- Test MCP server → [MCP.md](MCP.md#testing)

**Understand the code:**
- Architecture overview → [ARCHITECTURE.md](ARCHITECTURE.md)
- Contributing → See main [README.md](../README.md#-contributing)

## Archived Documentation

Previous documentation versions with redundant content have been moved to `docs/archive/` for reference.