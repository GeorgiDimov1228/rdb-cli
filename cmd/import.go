package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/config"
	"rdb-cli/pkg/export"
	"rdb-cli/pkg/modules/rdb"
)

// importCmd represents the import command
var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Import external infrastructure state into RDB",
	Long: `Import infrastructure state from external tools into RDB format.

This command allows you to import state from Terraform, Ansible, or other
infrastructure tools to understand and manage external resources within RDB.

Examples:
  rdb import terraform --state terraform.tfstate
  rdb import ansible --inventory inventory.yml
  rdb import json --file external-state.json`,
}

// importTerraformCmd represents the terraform import command
var importTerraformCmd = &cobra.Command{
	Use:   "terraform",
	Short: "Import Terraform state into RDB format",
	Long: `Import Terraform state file into RDB-compatible format.

This analyzes a Terraform state file and converts it to RDB resource format,
allowing you to understand what resources are managed by Terraform and
potentially migrate them to RDB management.

Examples:
  rdb import terraform --state terraform.tfstate
  rdb import terraform --state terraform.tfstate --output imported-resources.json
  rdb import terraform --state terraform.tfstate --dry-run`,
	RunE: runImportTerraform,
}

// importAnsibleCmd represents the ansible import command
var importAnsibleCmd = &cobra.Command{
	Use:   "ansible",
	Short: "Import Ansible inventory into RDB format",
	Long: `Import Ansible inventory and configuration into RDB-compatible format.

This analyzes Ansible inventory files and converts them to RDB resource format,
helping you understand what infrastructure is managed by Ansible.

Examples:
  rdb import ansible --inventory inventory.yml
  rdb import ansible --inventory inventory.ini --output imported-hosts.json
  rdb import ansible --inventory inventory.py --dry-run`,
	RunE: runImportAnsible,
}

// importJSONCmd represents the JSON import command
var importJSONCmd = &cobra.Command{
	Use:   "json",
	Short: "Import JSON state into RDB format",
	Long: `Import JSON state file into RDB format.

This imports a JSON file containing infrastructure state (potentially exported
from another RDB instance or converted from other tools) into the current
RDB environment.

Examples:
  rdb import json --file state-export.json
  rdb import json --file resources.json --resource-types client_vms
  rdb import json --file backup.json --dry-run`,
	RunE: runImportJSON,
}

// Command flags for import
var (
	importStateFile     string
	importInventoryFile string
	importJSONFile      string
	importOutputFile    string
	importResourceTypes []string
	importDryRun        bool
	importForceUpdate   bool
)

func init() {
	rootCmd.AddCommand(importCmd)
	
	// Add subcommands
	importCmd.AddCommand(importTerraformCmd)
	importCmd.AddCommand(importAnsibleCmd)
	importCmd.AddCommand(importJSONCmd)
	
	// Terraform import flags
	importTerraformCmd.Flags().StringVar(&importStateFile, "state", "", "Terraform state file to import (required)")
	importTerraformCmd.Flags().StringVar(&importOutputFile, "output", "", "Output file for imported resources")
	importTerraformCmd.Flags().StringSliceVar(&importResourceTypes, "resource-types", []string{}, "Specific resource types to import")
	importTerraformCmd.Flags().BoolVar(&importDryRun, "dry-run", false, "Show what would be imported without making changes")
	importTerraformCmd.MarkFlagRequired("state")
	
	// Ansible import flags
	importAnsibleCmd.Flags().StringVar(&importInventoryFile, "inventory", "", "Ansible inventory file to import (required)")
	importAnsibleCmd.Flags().StringVar(&importOutputFile, "output", "", "Output file for imported resources")
	importAnsibleCmd.Flags().StringSliceVar(&importResourceTypes, "resource-types", []string{}, "Specific resource types to import")
	importAnsibleCmd.Flags().BoolVar(&importDryRun, "dry-run", false, "Show what would be imported without making changes")
	importAnsibleCmd.MarkFlagRequired("inventory")
	
	// JSON import flags
	importJSONCmd.Flags().StringVar(&importJSONFile, "file", "", "JSON file to import (required)")
	importJSONCmd.Flags().StringVar(&importOutputFile, "output", "", "Output file for imported resources")
	importJSONCmd.Flags().StringSliceVar(&importResourceTypes, "resource-types", []string{}, "Specific resource types to import")
	importJSONCmd.Flags().BoolVar(&importDryRun, "dry-run", false, "Show what would be imported without making changes")
	importJSONCmd.Flags().BoolVar(&importForceUpdate, "force", false, "Force update existing resources")
	importJSONCmd.MarkFlagRequired("file")
}

func runImportTerraform(cmd *cobra.Command, args []string) error {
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
	
	// Prepare import options
	options := export.ExportOptions{
		Format:      export.TerraformFormat,
		OutputFile:  importOutputFile,
		DryRun:      importDryRun,
	}
	
	// Import Terraform state
	fmt.Printf("Importing Terraform state from: %s\n", importStateFile)
	
	resources, err := stateManager.ImportState(importStateFile, options)
	if err != nil {
		return fmt.Errorf("failed to import Terraform state: %w", err)
	}
	
	// Display import results
	printImportResults("Terraform", len(resources), importDryRun)
	
	// Show resource summary
	if len(resources) > 0 {
		printResourceSummary(resources)
	}
	
	// Export results if output file specified
	if importOutputFile != "" && !importDryRun {
		exportOptions := export.ExportOptions{
			Format:     export.JSONFormat,
			OutputFile: importOutputFile,
			DryRun:     false,
		}
		
		if err := stateManager.ExportState(resources, exportOptions); err != nil {
			return fmt.Errorf("failed to save imported resources: %w", err)
		}
		
		fmt.Printf("Imported resources saved to: %s\n", importOutputFile)
	}
	
	return nil
}

func runImportAnsible(cmd *cobra.Command, args []string) error {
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
	
	// Prepare import options
	options := export.ExportOptions{
		Format:      export.AnsibleFormat,
		OutputFile:  importOutputFile,
		DryRun:      importDryRun,
	}
	
	// Import Ansible inventory
	fmt.Printf("Importing Ansible inventory from: %s\n", importInventoryFile)
	
	resources, err := stateManager.ImportState(importInventoryFile, options)
	if err != nil {
		return fmt.Errorf("failed to import Ansible inventory: %w", err)
	}
	
	// Display import results
	printImportResults("Ansible", len(resources), importDryRun)
	
	// Show resource summary
	if len(resources) > 0 {
		printResourceSummary(resources)
	}
	
	// Export results if output file specified
	if importOutputFile != "" && !importDryRun {
		exportOptions := export.ExportOptions{
			Format:     export.JSONFormat,
			OutputFile: importOutputFile,
			DryRun:     false,
		}
		
		if err := stateManager.ExportState(resources, exportOptions); err != nil {
			return fmt.Errorf("failed to save imported resources: %w", err)
		}
		
		fmt.Printf("Imported resources saved to: %s\n", importOutputFile)
	}
	
	return nil
}

func runImportJSON(cmd *cobra.Command, args []string) error {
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
	
	// Prepare import options
	options := export.ExportOptions{
		Format:     export.JSONFormat,
		OutputFile: importOutputFile,
		DryRun:     importDryRun,
	}
	
	// Import JSON state
	fmt.Printf("Importing JSON state from: %s\n", importJSONFile)
	
	resources, err := stateManager.ImportState(importJSONFile, options)
	if err != nil {
		return fmt.Errorf("failed to import JSON state: %w", err)
	}
	
	// Filter by resource types if specified
	if len(importResourceTypes) > 0 {
		resources = filterResourcesByType(resources, importResourceTypes)
	}
	
	// Display import results
	printImportResults("JSON", len(resources), importDryRun)
	
	// Show resource summary
	if len(resources) > 0 {
		printResourceSummary(resources)
	}
	
	// If not dry-run, potentially create/update resources in RDB
	if !importDryRun && importForceUpdate {
		fmt.Printf("\nNote: --force flag specified, but actual resource creation/update in RDB is not yet implemented.\n")
		fmt.Printf("This would require mapping imported resources to RDB API operations.\n")
	}
	
	// Export results if output file specified
	if importOutputFile != "" && !importDryRun {
		exportOptions := export.ExportOptions{
			Format:     export.JSONFormat,
			OutputFile: importOutputFile,
			DryRun:     false,
		}
		
		if err := stateManager.ExportState(resources, exportOptions); err != nil {
			return fmt.Errorf("failed to save imported resources: %w", err)
		}
		
		fmt.Printf("Imported resources saved to: %s\n", importOutputFile)
	}
	
	return nil
}

// printImportResults displays the results of an import operation
func printImportResults(sourceType string, resourceCount int, dryRun bool) {
	action := "imported"
	if dryRun {
		action = "would be imported"
	}
	
	fmt.Printf("\nImport completed:\n")
	fmt.Printf("  Source: %s\n", sourceType)
	fmt.Printf("  Resources %s: %d\n", action, resourceCount)
	
	if dryRun {
		fmt.Printf("  (Dry run mode - no changes made)\n")
	}
}

// printResourceSummary displays a summary of resource types found
func printResourceSummary(resources []export.ResourceExport) {
	// Count resources by type
	resourceCounts := make(map[string]int)
	manageableCount := 0
	
	for _, resource := range resources {
		resourceCounts[resource.Type]++
		
		// Count manageable resources (with connection info)
		if resource.Metadata.IPAddress != "" || resource.Metadata.Hostname != "" {
			manageableCount++
		}
	}
	
	fmt.Printf("\nResource summary:\n")
	for resourceType, count := range resourceCounts {
		fmt.Printf("  %s: %d\n", resourceType, count)
	}
	
	if manageableCount > 0 {
		fmt.Printf("  Manageable resources (with connection info): %d\n", manageableCount)
	}
	
	fmt.Printf("\nNext steps:\n")
	fmt.Printf("  1. Review the imported resources\n")
	fmt.Printf("  2. Use 'rdb state compare' to compare with current RDB state\n")
	fmt.Printf("  3. Use 'rdb export' to generate Infrastructure as Code configurations\n")
	fmt.Printf("  4. Consider using the imported data for migration planning\n")
}

// filterResourcesByType filters resources by specified types
func filterResourcesByType(resources []export.ResourceExport, resourceTypes []string) []export.ResourceExport {
	if len(resourceTypes) == 0 {
		return resources
	}
	
	var filtered []export.ResourceExport
	typeMap := make(map[string]bool)
	
	// Create lookup map
	for _, resourceType := range resourceTypes {
		typeMap[resourceType] = true
	}
	
	// Filter resources
	for _, resource := range resources {
		if typeMap[resource.Type] {
			filtered = append(filtered, resource)
		}
	}
	
	return filtered
}