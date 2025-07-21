package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/docs"
	"rdb-cli/pkg/modules/rdb"
)

// docsCmd represents the docs command
var docsCmd = &cobra.Command{
	Use:   "docs",
	Short: "Generate and export documentation",
	Long: `Generate comprehensive documentation for all RDB CLI resources.

This command creates markdown documentation files that include:
- Complete field information with types and validation
- Command usage examples
- Interactive mode instructions
- Action descriptions

Examples:
  rdb docs generate                    # Generate all documentation
  rdb docs generate --resource vm      # Generate docs for specific resource
  rdb docs generate --output ./output # Specify output directory
  rdb docs export --format html       # Export as HTML (future feature)`,
}

// generateCmd represents the generate command
var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate markdown documentation",
	Long: `Generate comprehensive markdown documentation for RDB CLI resources.

This will create individual markdown files for each resource, plus an index file
with links to all resources and usage examples.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get flags
		outputDir, _ := cmd.Flags().GetString("output")
		resource, _ := cmd.Flags().GetString("resource")
		includeExamples, _ := cmd.Flags().GetBool("examples")
		includeActions, _ := cmd.Flags().GetBool("actions")
		
		// Validate configuration
		if err := cfg.ValidateConfig(); err != nil {
			return fmt.Errorf("configuration error: %w", err)
		}
		
		// Create API client and RDB module
		apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
		rdbModule := rdb.NewModule(apiClient)
		
		// Create documentation generator
		docGen := docs.NewGenerator(rdbModule)
		
		// Generate documentation
		opts := docs.GenerateOptions{
			OutputDir:       outputDir,
			Format:         "markdown",
			Resource:       resource,
			IncludeExamples: includeExamples,
			IncludeActions:  includeActions,
		}
		
		return docGen.GenerateAll(opts)
	},
}

// exportCmd represents the export command
var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export documentation in different formats",
	Long: `Export documentation in various formats like HTML, PDF, etc.

This is a future enhancement that will allow converting the markdown
documentation to other formats for web publishing or distribution.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		format, _ := cmd.Flags().GetString("format")
		
		switch format {
		case "html":
			return fmt.Errorf("HTML export not yet implemented - coming soon!")
		case "pdf":
			return fmt.Errorf("PDF export not yet implemented - coming soon!")
		default:
			return fmt.Errorf("unsupported format: %s. Available formats: html, pdf", format)
		}
	},
}

func init() {
	// Add docs command to root
	rootCmd.AddCommand(docsCmd)
	
	// Add subcommands
	docsCmd.AddCommand(generateCmd)
	docsCmd.AddCommand(exportCmd)
	
	// Generate command flags
	generateCmd.Flags().StringP("output", "o", "./docs", "Output directory for documentation")
	generateCmd.Flags().StringP("resource", "r", "", "Generate docs for specific resource only")
	generateCmd.Flags().Bool("examples", true, "Include usage examples")
	generateCmd.Flags().Bool("actions", true, "Include action commands")
	
	// Export command flags
	exportCmd.Flags().StringP("format", "f", "html", "Export format (html, pdf)")
	exportCmd.Flags().StringP("input", "i", "./docs", "Input directory containing markdown files")
	exportCmd.Flags().StringP("output", "o", "./docs-export", "Output directory for exported files")
}