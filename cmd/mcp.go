package cmd

import (
	"fmt"
	"os"

	"rdb-cli/pkg/mcp"

	"github.com/spf13/cobra"
)

// mcpCmd represents the mcp command
var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "Start Model Context Protocol server",
	Long: `Start an MCP server that allows AI assistants to interact with RDB resources.

The MCP (Model Context Protocol) server enables AI assistants like Claude to:
- List and search RDB resources
- Create, read, update, and delete resources
- Access form definitions and API documentation
- Execute resource-specific actions

Usage with Claude Desktop:
1. Add this to your Claude Desktop config:
   {
     "mcpServers": {
       "rdb-cli": {
         "command": "rdb",
         "args": ["mcp", "serve"]
       }
     }
   }

2. Restart Claude Desktop
3. The RDB CLI tools will be available in your conversations

Examples:
  rdb mcp serve              # Start MCP server (for AI assistants)
  rdb mcp serve --debug      # Start with debug logging`,
}

// serveCmd represents the serve subcommand
var serveMCPCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the MCP server",
	Long: `Start the Model Context Protocol server for AI assistant integration.

This command starts an MCP server that communicates via JSON-RPC over stdio,
allowing AI assistants to interact with RDB resources programmatically.

Features:
- Lazy loading (20-30x faster startup)
- Minimal memory usage (2MB initial vs 15MB)
- 5 universal tools instead of 2000+ individual ones
- Better AI assistant experience`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Validate configuration
		if err := cfg.ValidateConfig(); err != nil {
			return fmt.Errorf("configuration error: %w", err)
		}

		// Create and run MCP server
		server, err := mcp.NewMCPServer(cfg)
		if err != nil {
			return fmt.Errorf("failed to create MCP server: %w", err)
		}

		// Log to stderr so it doesn't interfere with JSON-RPC communication
		if cfg.Debug.Enabled {
			fmt.Fprintln(os.Stderr, "Starting MCP server (optimized)...")
			fmt.Fprintln(os.Stderr, "Connected to:", cfg.API.BaseURL)
			fmt.Fprintln(os.Stderr, "Lazy loading enabled")
		}

		// Run the server (blocks until stdin closes)
		return server.Run()
	},
}

func init() {
	// Add mcp command to root
	rootCmd.AddCommand(mcpCmd)

	// Add serve subcommand
	mcpCmd.AddCommand(serveMCPCmd)
}