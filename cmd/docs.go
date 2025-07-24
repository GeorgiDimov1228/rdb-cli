package cmd

import (
	"fmt"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/docs"
	"rdb-cli/pkg/modules/rdb"

	"github.com/spf13/cobra"
)

// docsCmd represents the docs command
var docsCmd = &cobra.Command{
	Use:   "docs",
	Short: "Generate comprehensive documentation",
	Long: `Generate comprehensive documentation for all RDB CLI resources.

This command creates documentation files in markdown or HTML format that include:
- Complete field information with realistic examples
- Human-readable validation descriptions
- Command usage examples and patterns
- Interactive mode instructions
- Action descriptions with confirmation requirements

Examples:
  rdb docs generate                         # Generate all documentation (markdown)
  rdb docs generate --format html          # Generate all documentation (HTML)
  rdb docs generate --resource vm          # Generate docs for specific resource
  rdb docs generate --output ./docs        # Specify output directory`,
}

// generateCmd represents the generate command
var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate documentation in markdown or HTML format",
	Long: `Generate comprehensive documentation for RDB CLI resources in markdown or HTML format.

This will create individual documentation files for each resource, plus an index file
with links to all resources and usage examples. HTML format includes modern responsive
design suitable for web publishing.`,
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

		// Get format flag
		format, _ := cmd.Flags().GetString("format")
		
		// Create documentation generator
		docGen := docs.NewTemplatedGenerator(rdbModule)
		opts := docs.GenerateOptions{
			OutputDir:       outputDir,
			Format:          format,
			Resource:        resource,
			IncludeExamples: includeExamples,
			IncludeActions:  includeActions,
		}
		
		return docGen.GenerateAll(opts)
	},
}


func init() {
	// Add docs command to root
	rootCmd.AddCommand(docsCmd)

	// Add subcommands
	docsCmd.AddCommand(generateCmd)

	// Generate command flags
	generateCmd.Flags().StringP("output", "o", "./docs", "Output directory for documentation")
	generateCmd.Flags().StringP("resource", "r", "", "Generate docs for specific resource only")
	generateCmd.Flags().StringP("format", "f", "markdown", "Output format (markdown, html)")
	generateCmd.Flags().Bool("examples", true, "Include usage examples")
	generateCmd.Flags().Bool("actions", true, "Include action commands")
}
