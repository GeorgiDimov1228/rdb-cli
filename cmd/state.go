package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/config"
	"rdb-cli/pkg/export"
	"rdb-cli/pkg/modules/rdb"
)

// stateCmd represents the state command
var stateCmd = &cobra.Command{
	Use:   "state",
	Short: "Manage infrastructure state",
	Long: `State management commands for RDB infrastructure.

This command provides operations to export, import, compare, and validate
infrastructure state for integration with tools like Terraform and Ansible.

Examples:
  rdb state export --format json --output rdb-state.json
  rdb state export --format terraform --output-dir ./terraform
  rdb state compare --external terraform.tfstate
  rdb state validate --format terraform`,
}

// stateExportCmd represents the state export command
var stateExportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export current RDB state",
	Long: `Export current RDB infrastructure state to various formats.

Supported formats:
  - json: Raw JSON export of all resources
  - yaml: YAML format export
  - terraform: Generate Terraform configuration files
  - ansible: Generate Ansible inventory and playbooks

Examples:
  rdb state export --format json --output rdb-state.json
  rdb state export --format terraform --output-dir ./terraform --group-by-type
  rdb state export --format ansible --output-dir ./ansible`,
	RunE: runStateExport,
}

// stateCompareCmd represents the state compare command
var stateCompareCmd = &cobra.Command{
	Use:   "compare",
	Short: "Compare RDB state with external state",
	Long: `Compare current RDB state with external tool state files.

This helps identify differences between your RDB infrastructure and
what's defined in Terraform state files or other infrastructure definitions.

Examples:
  rdb state compare --external terraform.tfstate
  rdb state compare --external ansible-inventory.json --format ansible`,
	RunE: runStateCompare,
}

// stateValidateCmd represents the state validate command
var stateValidateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate state for external tool compatibility",
	Long: `Validate that RDB state can be properly exported for external tools.

This checks that resources have required fields for successful export
to formats like Terraform or Ansible.

Examples:
  rdb state validate --format terraform
  rdb state validate --format ansible`,
	RunE: runStateValidate,
}

// stateListCmd represents the state list command  
var stateListCmd = &cobra.Command{
	Use:   "list",
	Short: "List current RDB state",
	Long: `List current RDB infrastructure resources with metadata.

This provides a comprehensive view of your infrastructure including
connection details and grouping information useful for automation.

Examples:
  rdb state list --output json
  rdb state list --resource-types client_vms,client_lxcs`,
	RunE: runStateList,
}

// Command flags
var (
	stateFormat      string
	stateOutputFile  string
	stateOutputDir   string
	stateExternalFile string
	stateResourceTypes []string
	stateGroupByType bool
	stateDryRun      bool
	stateIncludeAll  bool
)

func init() {
	rootCmd.AddCommand(stateCmd)
	
	// Add subcommands
	stateCmd.AddCommand(stateExportCmd)
	stateCmd.AddCommand(stateCompareCmd)
	stateCmd.AddCommand(stateValidateCmd)
	stateCmd.AddCommand(stateListCmd)
	
	// Export command flags
	stateExportCmd.Flags().StringVar(&stateFormat, "format", "json", "Export format (json, yaml, terraform, ansible)")
	stateExportCmd.Flags().StringVar(&stateOutputFile, "output", "", "Output file path")
	stateExportCmd.Flags().StringVar(&stateOutputDir, "output-dir", "", "Output directory path")
	stateExportCmd.Flags().StringSliceVar(&stateResourceTypes, "resource-types", []string{}, "Specific resource types to export (comma-separated)")
	stateExportCmd.Flags().BoolVar(&stateGroupByType, "group-by-type", false, "Group resources by type in separate files")
	stateExportCmd.Flags().BoolVar(&stateDryRun, "dry-run", false, "Show what would be exported without creating files")
	stateExportCmd.Flags().BoolVar(&stateIncludeAll, "include-all", false, "Include all resources regardless of permissions")
	
	// Compare command flags
	stateCompareCmd.Flags().StringVar(&stateExternalFile, "external", "", "External state file to compare against (required)")
	stateCompareCmd.Flags().StringVar(&stateFormat, "format", "json", "Format of external state file")
	stateCompareCmd.Flags().StringSliceVar(&stateResourceTypes, "resource-types", []string{}, "Specific resource types to compare")
	stateCompareCmd.MarkFlagRequired("external")
	
	// Validate command flags
	stateValidateCmd.Flags().StringVar(&stateFormat, "format", "terraform", "Target format for validation (terraform, ansible)")
	stateValidateCmd.Flags().StringSliceVar(&stateResourceTypes, "resource-types", []string{}, "Specific resource types to validate")
	
	// List command flags
	stateListCmd.Flags().StringSliceVar(&stateResourceTypes, "resource-types", []string{}, "Specific resource types to list")
	stateListCmd.Flags().BoolVar(&stateIncludeAll, "include-all", false, "Include all resources regardless of permissions")
}

func runStateExport(cmd *cobra.Command, args []string) error {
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
	resources, err := stateManager.GetCurrentState(stateResourceTypes)
	if err != nil {
		return fmt.Errorf("failed to get current state: %w", err)
	}
	
	if len(resources) == 0 {
		fmt.Println("No resources found")
		return nil
	}
	
	// Prepare export options
	options := export.ExportOptions{
		Format:      export.ExportFormat(stateFormat),
		OutputFile:  stateOutputFile,
		OutputDir:   stateOutputDir,
		IncludeAll:  stateIncludeAll,
		DryRun:      stateDryRun,
		GroupByType: stateGroupByType,
	}
	
	// Create appropriate exporter
	var exporter export.Exporter
	switch export.ExportFormat(stateFormat) {
	case export.TerraformFormat:
		exporter = export.NewTerraformExporter(export.GetAllFormDefinitions(module))
	case export.AnsibleFormat:
		exporter = export.NewAnsibleExporter(export.GetAllFormDefinitions(module))
	default:
		// For JSON/YAML, use state manager's export
		return stateManager.ExportState(resources, options)
	}
	
	// Export using specific exporter
	result, err := exporter.Export(resources, options)
	if err != nil {
		return fmt.Errorf("export failed: %w", err)
	}
	
	// Display results
	fmt.Printf("Export completed successfully:\n")
	fmt.Printf("  Format: %s\n", result.Format)
	fmt.Printf("  Resources: %d\n", result.Summary.TotalResources)
	fmt.Printf("  Files generated: %d\n", result.Summary.FilesGenerated)
	fmt.Printf("  Duration: %s\n", result.Summary.Duration)
	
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
	
	return nil
}

func runStateCompare(cmd *cobra.Command, args []string) error {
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
	
	// Get current RDB state
	rdbResources, err := stateManager.GetCurrentState(stateResourceTypes)
	if err != nil {
		return fmt.Errorf("failed to get RDB state: %w", err)
	}
	
	// Compare with external state
	comparison, err := stateManager.CompareState(rdbResources, stateExternalFile)
	if err != nil {
		return fmt.Errorf("state comparison failed: %w", err)
	}
	
	// Display comparison results
	fmt.Printf("State Comparison Results:\n")
	fmt.Printf("========================\n\n")
	
	fmt.Printf("Summary:\n")
	fmt.Printf("  Total resources: %d\n", comparison.Summary.TotalResources)
	fmt.Printf("  Identical: %d\n", comparison.Summary.IdenticalResources)
	fmt.Printf("  Different: %d\n", comparison.Summary.DifferentResources)
	fmt.Printf("  RDB only: %d\n", comparison.Summary.RDBOnlyResources)
	fmt.Printf("  External only: %d\n", comparison.Summary.ExternalOnlyResources)
	
	// Show detailed differences if any
	if len(comparison.Different) > 0 {
		fmt.Printf("\nResources with differences:\n")
		for _, diff := range comparison.Different {
			fmt.Printf("  %s (%s):\n", diff.Resource.Name, diff.Resource.Type)
			for field, fieldDiff := range diff.FieldDiffs {
				fmt.Printf("    %s: %v -> %v\n", field, fieldDiff.RDBValue, fieldDiff.ExternalValue)
			}
		}
	}
	
	if len(comparison.InRDBOnly) > 0 {
		fmt.Printf("\nResources only in RDB:\n")
		for _, resource := range comparison.InRDBOnly {
			fmt.Printf("  %s (%s)\n", resource.Name, resource.Type)
		}
	}
	
	if len(comparison.InExternalOnly) > 0 {
		fmt.Printf("\nResources only in external state:\n")
		for _, resource := range comparison.InExternalOnly {
			fmt.Printf("  %s (%s)\n", resource.Name, resource.Type)
		}
	}
	
	// Output JSON if requested
	if cfg.Output.Format == "json" {
		jsonData, err := json.MarshalIndent(comparison, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal comparison result: %w", err)
		}
		fmt.Println(string(jsonData))
	}
	
	return nil
}

func runStateValidate(cmd *cobra.Command, args []string) error {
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
	resources, err := stateManager.GetCurrentState(stateResourceTypes)
	if err != nil {
		return fmt.Errorf("failed to get current state: %w", err)
	}
	
	if len(resources) == 0 {
		fmt.Println("No resources found to validate")
		return nil
	}
	
	// Create appropriate exporter for validation
	var exporter export.Exporter
	switch export.ExportFormat(stateFormat) {
	case export.TerraformFormat:
		exporter = export.NewTerraformExporter(export.GetAllFormDefinitions(module))
	case export.AnsibleFormat:
		exporter = export.NewAnsibleExporter(export.GetAllFormDefinitions(module))
	default:
		return fmt.Errorf("unsupported validation format: %s", stateFormat)
	}
	
	// Validate resources
	if err := exporter.Validate(resources); err != nil {
		fmt.Printf("Validation failed: %v\n", err)
		return err
	}
	
	fmt.Printf("Validation successful!\n")
	fmt.Printf("  Format: %s\n", stateFormat)
	fmt.Printf("  Resources validated: %d\n", len(resources))
	
	// Show supported resource types
	supportedTypes := exporter.GetSupportedResourceTypes()
	fmt.Printf("  Supported resource types: %d\n", len(supportedTypes))
	
	if cfg.Debug.Enabled {
		fmt.Printf("  Supported types: %s\n", strings.Join(supportedTypes, ", "))
	}
	
	return nil
}

func runStateList(cmd *cobra.Command, args []string) error {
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
	resources, err := stateManager.GetCurrentState(stateResourceTypes)
	if err != nil {
		return fmt.Errorf("failed to get current state: %w", err)
	}
	
	if len(resources) == 0 {
		fmt.Println("No resources found")
		return nil
	}
	
	// Output based on format
	if cfg.Output.Format == "json" {
		jsonData, err := json.MarshalIndent(resources, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal resources: %w", err)
		}
		fmt.Println(string(jsonData))
	} else {
		// Table format
		fmt.Printf("RDB Infrastructure State\n")
		fmt.Printf("=======================\n\n")
		
		// Group by type
		resourcesByType := make(map[string][]export.ResourceExport)
		for _, resource := range resources {
			resourcesByType[resource.Type] = append(resourcesByType[resource.Type], resource)
		}
		
		for resourceType, typeResources := range resourcesByType {
			title := strings.ReplaceAll(resourceType, "_", " ")
			if len(title) > 0 {
				title = strings.ToUpper(title[:1]) + title[1:]
			}
			fmt.Printf("%s (%d):\n", title, len(typeResources))
			fmt.Printf("%-20s %-30s %-15s %-20s\n", "ID", "Name", "State", "IP Address")
			fmt.Printf("%s\n", strings.Repeat("-", 85))
			
			for _, resource := range typeResources {
				name := resource.Name
				if name == "" {
					name = "-"
				}
				state := resource.Metadata.State
				if state == "" {
					state = "-"
				}
				ip := resource.Metadata.IPAddress
				if ip == "" {
					ip = "-"
				}
				
				fmt.Printf("%-20s %-30s %-15s %-20s\n", 
					truncateString(resource.ID, 20),
					truncateString(name, 30),
					state,
					ip)
			}
			fmt.Printf("\n")
		}
		
		fmt.Printf("Total: %d resources across %d types\n", len(resources), len(resourcesByType))
	}
	
	return nil
}

// Helper function to truncate strings for table display
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

