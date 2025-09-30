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

## Refactoring Documentation 🆕

| File | Purpose | Audience |
|------|---------|----------|
| **[REFACTORING_SUMMARY.md](REFACTORING_SUMMARY.md)** | Overview of all refactoring work | Developers/Contributors |
| **[MCP_REFACTORING.md](archive/MCP_REFACTORING.md)** | Detailed MCP package refactoring (archived) | Developers/Architects |

## Documentation Consolidation

The documentation has been streamlined from 15+ files to 5 focused guides:

### Before
- 4 separate MCP files with overlapping content (MCP.md, MCP_ENHANCED.md, MCP_REFACTORING.md + archived)
- 3 IAC guides repeating information
- Multiple documentation feature files
- Redundant testing guides

### After
- **MCP.md** - All AI/MCP content consolidated (overview, tools, architecture, testing, troubleshooting)
- **IAC.md** - Complete IaC guide
- **DOCUMENTATION.md** - All doc generation features
- **QUICK_REFERENCE.md** - Single command reference
- **ARCHITECTURE.md** - Technical details (unchanged)
- **archive/** - Previous versions for reference (MCP_ENHANCED.md, MCP_REFACTORING.md)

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
- MCP architecture & design → [MCP.md - Technical Architecture](MCP.md#technical-architecture)
- Refactoring history → [REFACTORING_SUMMARY.md](REFACTORING_SUMMARY.md)
- MCP refactoring deep-dive → [MCP_REFACTORING.md](archive/MCP_REFACTORING.md) (archived)
- Contributing → See main [README.md](../README.md#-contributing)

## Archived Documentation

Previous documentation versions with redundant content have been moved to `docs/archive/` for reference.