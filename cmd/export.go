package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/config"
	"rdb-cli/pkg/export"
	"rdb-cli/pkg/modules/rdb"
)

// exportCmd represents the export command
var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export RDB resources to external formats",
	Long: `Export RDB resources to various Infrastructure as Code formats.

This command exports your RDB infrastructure to formats compatible with
Terraform, Ansible, and other automation tools.

Examples:
  rdb export terraform --output-dir ./terraform
  rdb export ansible --output-dir ./ansible
  rdb export json --output rdb-export.json`,
}

// exportTerraformCmd represents the terraform export command
var exportTerraformCmd = &cobra.Command{
	Use:   "terraform",
	Short: "Export resources as Terraform configuration",
	Long: `Export RDB resources as Terraform configuration files.

This generates .tf files that can be used with Terraform to manage
your RDB infrastructure as code.

Examples:
  rdb export terraform --output-dir ./terraform
  rdb export terraform --output-dir ./terraform --group-by-type
  rdb export terraform --resource-types client_vms,client_lxcs --dry-run`,
	RunE: runExportTerraform,
}

// exportAnsibleCmd represents the ansible export command
var exportAnsibleCmd = &cobra.Command{
	Use:   "ansible",
	Short: "Export resources as Ansible inventory and playbooks",
	Long: `Export RDB resources as Ansible inventory and configuration playbooks.

This generates inventory files, group variables, and example playbooks
that can be used with Ansible to configure your infrastructure.

Examples:
  rdb export ansible --output-dir ./ansible
  rdb export ansible --output-dir ./ansible --resource-types client_vms
  rdb export ansible --dry-run`,
	RunE: runExportAnsible,
}

// exportJSONCmd represents the JSON export command
var exportJSONCmd = &cobra.Command{
	Use:   "json",
	Short: "Export resources as enhanced JSON",
	Long: `Export RDB resources as JSON with enhanced metadata for automation.

This generates JSON files with Ansible-friendly metadata including
connection information, groups, and labels.

Examples:
  rdb export json --output rdb-export.json
  rdb export json --resource-types client_vms --output vms.json
  rdb export json --dry-run`,
	RunE: runExportJSON,
}

// Command flags for export
var (
	exportOutputFile    string
	exportOutputDir     string
	exportResourceTypes []string
	exportGroupByType   bool
	exportDryRun        bool
	exportIncludeAll    bool
)

func init() {
	rootCmd.AddCommand(exportCmd)
	
	// Add subcommands
	exportCmd.AddCommand(exportTerraformCmd)
	exportCmd.AddCommand(exportAnsibleCmd)
	exportCmd.AddCommand(exportJSONCmd)
	
	// Common flags for all export commands
	exportCmd.PersistentFlags().StringVar(&exportOutputFile, "output", "", "Output file path")
	exportCmd.PersistentFlags().StringVar(&exportOutputDir, "output-dir", "", "Output directory path")
	exportCmd.PersistentFlags().StringSliceVar(&exportResourceTypes, "resource-types", []string{}, "Specific resource types to export (comma-separated)")
	exportCmd.PersistentFlags().BoolVar(&exportDryRun, "dry-run", false, "Show what would be exported without creating files")
	exportCmd.PersistentFlags().BoolVar(&exportIncludeAll, "include-all", false, "Include all resources regardless of permissions")
	
	// Terraform-specific flags
	exportTerraformCmd.Flags().BoolVar(&exportGroupByType, "group-by-type", false, "Group resources by type in separate files")
	
	// Ansible-specific flags  
	exportAnsibleCmd.Flags().BoolVar(&exportGroupByType, "group-by-type", true, "Generate separate playbooks by resource type")
}

func runExportTerraform(cmd *cobra.Command, args []string) error {
	cfg := config.LoadConfig()
	if err := cfg.ValidateConfig(); err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}
	
	// Create API client and module
	apiClient := api.NewClientWithConfig(cfg.API.BaseURL, cfg.API.BearerToken, cfg)
	module := rdb.NewModule(apiClient)
	
	// Load form definitions
	if err := module.LoadFormDefinitions(); err != nil {
		return fmt.Errorf("failed to load form definitions: %w", err)
	}
	
	// Create state manager
	stateManager := export.NewStateManager(apiClient, module)
	
	// Get current state
	resources, err := stateManager.GetCurrentState(exportResourceTypes)
	if err != nil {
		return fmt.Errorf("failed to get current state: %w", err)
	}
	
	if len(resources) == 0 {
		fmt.Println("No resources found to export")
		return nil
	}
	
	// Create Terraform exporter
	exporter := export.NewTerraformExporter(export.GetAllFormDefinitions(module))
	
	// Prepare export options
	options := export.ExportOptions{
		Format:      export.TerraformFormat,
		OutputDir:   exportOutputDir,
		OutputFile:  exportOutputFile,
		IncludeAll:  exportIncludeAll,
		DryRun:      exportDryRun,
		GroupByType: exportGroupByType,
	}
	
	// Set default output directory
	if options.OutputDir == "" {
		options.OutputDir = "terraform"
	}
	
	// Export resources
	result, err := exporter.Export(resources, options)
	if err != nil {
		return fmt.Errorf("export failed: %w", err)
	}
	
	// Display results
	printExportResults(result)
	
	return nil
}

func runExportAnsible(cmd *cobra.Command, args []string) error {
	cfg := config.LoadConfig()
	if err := cfg.ValidateConfig(); err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}
	
	// Create API client and module
	apiClient := api.NewClientWithConfig(cfg.API.BaseURL, cfg.API.BearerToken, cfg)
	module := rdb.NewModule(apiClient)
	
	// Load form definitions
	if err := module.LoadFormDefinitions(); err != nil {
		return fmt.Errorf("failed to load form definitions: %w", err)
	}
	
	// Create state manager
	stateManager := export.NewStateManager(apiClient, module)
	
	// Get current state
	resources, err := stateManager.GetCurrentState(exportResourceTypes)
	if err != nil {
		return fmt.Errorf("failed to get current state: %w", err)
	}
	
	if len(resources) == 0 {
		fmt.Println("No resources found to export")
		return nil
	}
	
	// Create Ansible exporter
	exporter := export.NewAnsibleExporter(export.GetAllFormDefinitions(module))
	
	// Prepare export options
	options := export.ExportOptions{
		Format:      export.AnsibleFormat,
		OutputDir:   exportOutputDir,
		OutputFile:  exportOutputFile,
		IncludeAll:  exportIncludeAll,
		DryRun:      exportDryRun,
		GroupByType: exportGroupByType,
	}
	
	// Set default output directory
	if options.OutputDir == "" {
		options.OutputDir = "ansible"
	}
	
	// Export resources
	result, err := exporter.Export(resources, options)
	if err != nil {
		return fmt.Errorf("export failed: %w", err)
	}
	
	// Display results
	printExportResults(result)
	
	return nil
}

func runExportJSON(cmd *cobra.Command, args []string) error {
	cfg := config.LoadConfig()
	if err := cfg.ValidateConfig(); err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}
	
	// Create API client and module
	apiClient := api.NewClientWithConfig(cfg.API.BaseURL, cfg.API.BearerToken, cfg)
	module := rdb.NewModule(apiClient)
	
	// Load form definitions
	if err := module.LoadFormDefinitions(); err != nil {
		return fmt.Errorf("failed to load form definitions: %w", err)
	}
	
	// Create state manager
	stateManager := export.NewStateManager(apiClient, module)
	
	// Get current state
	resources, err := stateManager.GetCurrentState(exportResourceTypes)
	if err != nil {
		return fmt.Errorf("failed to get current state: %w", err)
	}
	
	if len(resources) == 0 {
		fmt.Println("No resources found to export")
		return nil
	}
	
	// Prepare export options
	options := export.ExportOptions{
		Format:     export.JSONFormat,
		OutputDir:  exportOutputDir,
		OutputFile: exportOutputFile,
		IncludeAll: exportIncludeAll,
		DryRun:     exportDryRun,
	}
	
	// Set default output file
	if options.OutputFile == "" && options.OutputDir == "" {
		options.OutputFile = "rdb-export.json"
	}
	
	// Export using state manager
	err = stateManager.ExportState(resources, options)
	if err != nil {
		return fmt.Errorf("export failed: %w", err)
	}
	
	// Create a simple result for display
	result := &export.ExportResult{
		Format:    export.JSONFormat,
		Resources: resources,
		Summary: export.ExportSummary{
			TotalResources:  len(resources),
			FilesGenerated:  1,
			ResourcesByType: make(map[string]int),
		},
	}
	
	// Count resources by type
	for _, resource := range resources {
		result.Summary.ResourcesByType[resource.Type]++
	}
	
	if !exportDryRun {
		if options.OutputFile != "" {
			result.Files = []string{options.OutputFile}
		} else {
			result.Files = []string{"JSON output written to stdout"}
		}
	}
	
	// Display results
	printExportResults(result)
	
	return nil
}

// printExportResults displays the results of an export operation
func printExportResults(result *export.ExportResult) {
	fmt.Printf("Export completed successfully:\n")
	fmt.Printf("  Format: %s\n", result.Format)
	fmt.Printf("  Resources: %d\n", result.Summary.TotalResources)
	
	if len(result.Summary.ResourcesByType) > 0 {
		fmt.Printf("  Resources by type:\n")
		for resourceType, count := range result.Summary.ResourcesByType {
			fmt.Printf("    %s: %d\n", resourceType, count)
		}
	}
	
	fmt.Printf("  Files generated: %d\n", result.Summary.FilesGenerated)
	
	if result.Summary.Duration != "" {
		fmt.Printf("  Duration: %s\n", result.Summary.Duration)
	}
	
	if len(result.Files) > 0 {
		fmt.Printf("  Files created:\n")
		for _, file := range result.Files {
			fmt.Printf("    - %s\n", file)
		}
	}
	
	if len(result.Errors) > 0 {
		fmt.Printf("  Errors:\n")
		for _, errMsg := range result.Errors {
			fmt.Printf("    - %s\n", errMsg)
		}
	}
	
	// Provide next steps based on format
	fmt.Printf("\nNext steps:\n")
	switch result.Format {
	case export.TerraformFormat:
		fmt.Printf("  1. Review the generated .tf files\n")
		fmt.Printf("  2. Initialize Terraform: terraform init\n")
		fmt.Printf("  3. Plan changes: terraform plan\n")
		fmt.Printf("  4. Apply changes: terraform apply\n")
	case export.AnsibleFormat:
		fmt.Printf("  1. Review the generated inventory and playbooks\n")
		fmt.Printf("  2. Test inventory: ansible-inventory -i ansible/inventory.yml --list\n")
		fmt.Printf("  3. Run playbook: ansible-playbook -i ansible/inventory.yml ansible/site.yml\n")
		fmt.Printf("  4. Or use dynamic inventory: ansible-playbook -i ansible/rdb_inventory.py ansible/site.yml\n")
	case export.JSONFormat:
		fmt.Printf("  1. Review the exported JSON data\n")
		fmt.Printf("  2. Use with automation tools or import into other systems\n")
		fmt.Printf("  3. Consider using 'rdb export terraform' or 'rdb export ansible' for IaC\n")
	}
}