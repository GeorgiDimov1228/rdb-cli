package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/config"
	"rdb-cli/pkg/export"
	"rdb-cli/pkg/modules/rdb"
)

// validateCmd represents the validate command
var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate RDB resources for external tool compatibility",
	Long: `Validate that RDB resources can be properly exported for external tools.

This command checks that resources have required fields for successful export
to formats like Terraform or Ansible, and validates consistency between
different states.

Examples:
  rdb validate terraform
  rdb validate ansible
  rdb validate state --external terraform.tfstate`,
}

// validateTerraformCmd represents the terraform validation command
var validateTerraformCmd = &cobra.Command{
	Use:   "terraform",
	Short: "Validate resources for Terraform compatibility",
	Long: `Validate that RDB resources can be exported to Terraform format.

This checks that resources have the required fields and structure needed
for successful Terraform provider implementation and configuration generation.

Examples:
  rdb validate terraform
  rdb validate terraform --resource-types client_vms,client_lxcs
  rdb validate terraform --show-issues`,
	RunE: runValidateTerraform,
}

// validateAnsibleCmd represents the ansible validation command
var validateAnsibleCmd = &cobra.Command{
	Use:   "ansible",
	Short: "Validate resources for Ansible compatibility",
	Long: `Validate that RDB resources can be used with Ansible.

This checks that manageable resources have connection information (IP addresses,
hostnames) and proper grouping metadata for Ansible inventory generation.

Examples:
  rdb validate ansible
  rdb validate ansible --resource-types client_vms
  rdb validate ansible --show-issues --show-warnings`,
	RunE: runValidateAnsible,
}

// validateStateCmd represents the state validation command
var validateStateCmd = &cobra.Command{
	Use:   "state",
	Short: "Validate state consistency",
	Long: `Validate consistency between RDB state and external tool state.

This compares RDB resources with external state files to identify
discrepancies, missing resources, or configuration drift.

Examples:
  rdb validate state --external terraform.tfstate
  rdb validate state --external ansible-inventory.json --format ansible
  rdb validate state --external backup-state.json --show-differences`,
	RunE: runValidateState,
}

// Command flags for validate
var (
	validateResourceTypes []string
	validateExternalFile  string
	validateFormat        string
	validateShowIssues    bool
	validateShowWarnings  bool
	validateShowDiffs     bool
	validateFailOnError   bool
)

func init() {
	rootCmd.AddCommand(validateCmd)
	
	// Add subcommands
	validateCmd.AddCommand(validateTerraformCmd)
	validateCmd.AddCommand(validateAnsibleCmd)
	validateCmd.AddCommand(validateStateCmd)
	
	// Common flags
	validateCmd.PersistentFlags().StringSliceVar(&validateResourceTypes, "resource-types", []string{}, "Specific resource types to validate")
	validateCmd.PersistentFlags().BoolVar(&validateShowIssues, "show-issues", false, "Show detailed validation issues")
	validateCmd.PersistentFlags().BoolVar(&validateShowWarnings, "show-warnings", false, "Show validation warnings")
	validateCmd.PersistentFlags().BoolVar(&validateFailOnError, "fail-on-error", false, "Exit with error code if validation fails")
	
	// Terraform-specific flags
	// (none currently)
	
	// Ansible-specific flags
	// (none currently)
	
	// State validation flags
	validateStateCmd.Flags().StringVar(&validateExternalFile, "external", "", "External state file to compare against (required)")
	validateStateCmd.Flags().StringVar(&validateFormat, "format", "json", "Format of external state file (json, terraform, ansible)")
	validateStateCmd.Flags().BoolVar(&validateShowDiffs, "show-differences", false, "Show detailed differences between states")
	validateStateCmd.MarkFlagRequired("external")
}

func runValidateTerraform(cmd *cobra.Command, args []string) error {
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
	resources, err := stateManager.GetCurrentState(validateResourceTypes)
	if err != nil {
		return fmt.Errorf("failed to get current state: %w", err)
	}
	
	if len(resources) == 0 {
		fmt.Println("No resources found to validate")
		return nil
	}
	
	// Create Terraform exporter for validation
	exporter := export.NewTerraformExporter(export.GetAllFormDefinitions(module))
	
	// Validate resources
	fmt.Printf("Validating %d resources for Terraform compatibility...\n", len(resources))
	
	validationResult := validateResourcesForFormat(resources, exporter, "Terraform")
	
	// Display results
	return displayValidationResults(validationResult, "Terraform")
}

func runValidateAnsible(cmd *cobra.Command, args []string) error {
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
	resources, err := stateManager.GetCurrentState(validateResourceTypes)
	if err != nil {
		return fmt.Errorf("failed to get current state: %w", err)
	}
	
	if len(resources) == 0 {
		fmt.Println("No resources found to validate")
		return nil
	}
	
	// Create Ansible exporter for validation
	exporter := export.NewAnsibleExporter(export.GetAllFormDefinitions(module))
	
	// Validate resources
	fmt.Printf("Validating %d resources for Ansible compatibility...\n", len(resources))
	
	validationResult := validateResourcesForFormat(resources, exporter, "Ansible")
	
	// Add Ansible-specific validation
	ansibleValidation := validateAnsibleSpecific(resources)
	validationResult.Warnings = append(validationResult.Warnings, ansibleValidation.Warnings...)
	validationResult.Issues = append(validationResult.Issues, ansibleValidation.Issues...)
	
	// Display results
	return displayValidationResults(validationResult, "Ansible")
}

func runValidateState(cmd *cobra.Command, args []string) error {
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
	rdbResources, err := stateManager.GetCurrentState(validateResourceTypes)
	if err != nil {
		return fmt.Errorf("failed to get RDB state: %w", err)
	}
	
	// Compare with external state
	fmt.Printf("Comparing RDB state with external file: %s\n", validateExternalFile)
	
	comparison, err := stateManager.CompareState(rdbResources, validateExternalFile)
	if err != nil {
		return fmt.Errorf("state comparison failed: %w", err)
	}
	
	// Display comparison results
	return displayStateComparison(comparison)
}

// ValidationResult holds the results of resource validation
type ValidationResult struct {
	TotalResources    int
	ValidResources    int
	Issues           []ValidationIssue
	Warnings         []ValidationWarning
	SupportedTypes   []string
	UnsupportedTypes []string
}

// ValidationIssue represents a validation problem
type ValidationIssue struct {
	ResourceID   string
	ResourceType string
	Field        string
	Issue        string
	Severity     string
}

// ValidationWarning represents a validation warning
type ValidationWarning struct {
	ResourceID   string
	ResourceType string
	Message      string
}

// validateResourcesForFormat validates resources against a specific exporter
func validateResourcesForFormat(resources []export.ResourceExport, exporter export.Exporter, formatName string) *ValidationResult {
	result := &ValidationResult{
		TotalResources: len(resources),
		Issues:        []ValidationIssue{},
		Warnings:      []ValidationWarning{},
	}
	
	// Get supported types
	supportedTypes := exporter.GetSupportedResourceTypes()
	supportedMap := make(map[string]bool)
	for _, t := range supportedTypes {
		supportedMap[t] = true
	}
	result.SupportedTypes = supportedTypes
	
	// Validate each resource
	validCount := 0
	for _, resource := range resources {
		// Check if resource type is supported
		if !supportedMap[resource.Type] {
			result.UnsupportedTypes = append(result.UnsupportedTypes, resource.Type)
			result.Issues = append(result.Issues, ValidationIssue{
				ResourceID:   resource.ID,
				ResourceType: resource.Type,
				Issue:        fmt.Sprintf("Resource type '%s' not supported for %s", resource.Type, formatName),
				Severity:     "error",
			})
			continue
		}
		
		// Validate individual resource
		resourceIssues := validateIndividualResource(resource, formatName)
		result.Issues = append(result.Issues, resourceIssues...)
		
		if len(resourceIssues) == 0 {
			validCount++
		}
	}
	
	result.ValidResources = validCount
	return result
}

// validateIndividualResource validates a single resource
func validateIndividualResource(resource export.ResourceExport, _ string) []ValidationIssue {
	var issues []ValidationIssue
	
	// Check required fields
	if resource.ID == "" {
		issues = append(issues, ValidationIssue{
			ResourceID:   resource.ID,
			ResourceType: resource.Type,
			Field:        "id",
			Issue:        "Missing required ID field",
			Severity:     "error",
		})
	}
	
	if resource.Name == "" {
		issues = append(issues, ValidationIssue{
			ResourceID:   resource.ID,
			ResourceType: resource.Type,
			Field:        "name",
			Issue:        "Missing name field - resource may be difficult to identify",
			Severity:     "warning",
		})
	}
	
	// Check for empty properties
	if len(resource.Properties) == 0 {
		issues = append(issues, ValidationIssue{
			ResourceID:   resource.ID,
			ResourceType: resource.Type,
			Issue:        "Resource has no properties",
			Severity:     "error",
		})
	}
	
	return issues
}

// validateAnsibleSpecific performs Ansible-specific validation
func validateAnsibleSpecific(resources []export.ResourceExport) *ValidationResult {
	result := &ValidationResult{}
	
	manageableTypes := []string{"vm", "lxc", "database", "lb"}
	
	for _, resource := range resources {
		isManageable := false
		for _, manageable := range manageableTypes {
			if strings.Contains(resource.Type, manageable) {
				isManageable = true
				break
			}
		}
		
		if isManageable {
			// Check for connection information
			if resource.Metadata.IPAddress == "" && resource.Metadata.Hostname == "" {
				result.Issues = append(result.Issues, ValidationIssue{
					ResourceID:   resource.ID,
					ResourceType: resource.Type,
					Issue:        "Manageable resource missing connection information (IP address or hostname)",
					Severity:     "error",
				})
			}
			
			if resource.Metadata.SSHUser == "" {
				result.Warnings = append(result.Warnings, ValidationWarning{
					ResourceID:   resource.ID,
					ResourceType: resource.Type,
					Message:      "No SSH user specified for manageable resource",
				})
			}
		}
	}
	
	return result
}

// displayValidationResults shows validation results to the user
func displayValidationResults(result *ValidationResult, formatName string) error {
	fmt.Printf("\n%s Validation Results:\n", formatName)
	fmt.Printf("========================\n")
	
	fmt.Printf("Total resources: %d\n", result.TotalResources)
	fmt.Printf("Valid resources: %d\n", result.ValidResources)
	fmt.Printf("Resources with issues: %d\n", result.TotalResources-result.ValidResources)
	
	if len(result.Issues) > 0 {
		errorCount := 0
		warningCount := 0
		
		for _, issue := range result.Issues {
			if issue.Severity == "error" {
				errorCount++
			} else {
				warningCount++
			}
		}
		
		fmt.Printf("Errors: %d\n", errorCount)
		fmt.Printf("Warnings: %d\n", warningCount)
		
		if validateShowIssues {
			fmt.Printf("\nIssues:\n")
			for _, issue := range result.Issues {
				if issue.Severity == "error" || validateShowWarnings {
					fmt.Printf("  [%s] %s (%s): %s\n", 
						strings.ToUpper(issue.Severity), 
						issue.ResourceType, 
						issue.ResourceID, 
						issue.Issue)
				}
			}
		}
	}
	
	if len(result.Warnings) > 0 && validateShowWarnings {
		fmt.Printf("\nWarnings:\n")
		for _, warning := range result.Warnings {
			fmt.Printf("  [WARNING] %s (%s): %s\n", 
				warning.ResourceType, 
				warning.ResourceID, 
				warning.Message)
		}
	}
	
	if len(result.UnsupportedTypes) > 0 {
		fmt.Printf("\nUnsupported resource types: %s\n", strings.Join(result.UnsupportedTypes, ", "))
	}
	
	// Provide recommendations
	fmt.Printf("\nRecommendations:\n")
	if result.ValidResources == result.TotalResources {
		fmt.Printf("  ✓ All resources are valid for %s export\n", formatName)
	} else {
		fmt.Printf("  • Fix validation issues before exporting to %s\n", formatName)
		if validateShowIssues {
			fmt.Printf("  • Use --show-issues flag for detailed issue information\n")
		}
	}
	
	// Return error if validation failed and fail-on-error is set
	if validateFailOnError && result.ValidResources < result.TotalResources {
		return fmt.Errorf("validation failed: %d resources have issues", result.TotalResources-result.ValidResources)
	}
	
	return nil
}

// displayStateComparison shows state comparison results
func displayStateComparison(comparison *export.StateComparison) error {
	fmt.Printf("\nState Comparison Results:\n")
	fmt.Printf("=========================\n")
	
	fmt.Printf("Total resources: %d\n", comparison.Summary.TotalResources)
	fmt.Printf("Identical: %d\n", comparison.Summary.IdenticalResources)
	fmt.Printf("Different: %d\n", comparison.Summary.DifferentResources)
	fmt.Printf("RDB only: %d\n", comparison.Summary.RDBOnlyResources)
	fmt.Printf("External only: %d\n", comparison.Summary.ExternalOnlyResources)
	
	// Calculate consistency percentage
	if comparison.Summary.TotalResources > 0 {
		consistency := float64(comparison.Summary.IdenticalResources) / float64(comparison.Summary.TotalResources) * 100
		fmt.Printf("Consistency: %.1f%%\n", consistency)
	}
	
	if validateShowDiffs && len(comparison.Different) > 0 {
		fmt.Printf("\nResources with differences:\n")
		for _, diff := range comparison.Different {
			fmt.Printf("  %s (%s):\n", diff.Resource.Name, diff.Resource.Type)
			for field, fieldDiff := range diff.FieldDiffs {
				fmt.Printf("    %s: %v → %v\n", field, fieldDiff.RDBValue, fieldDiff.ExternalValue)
			}
		}
	}
	
	if len(comparison.InRDBOnly) > 0 {
		fmt.Printf("\nResources only in RDB (%d):\n", len(comparison.InRDBOnly))
		for _, resource := range comparison.InRDBOnly {
			fmt.Printf("  %s (%s)\n", resource.Name, resource.Type)
		}
	}
	
	if len(comparison.InExternalOnly) > 0 {
		fmt.Printf("\nResources only in external state (%d):\n", len(comparison.InExternalOnly))
		for _, resource := range comparison.InExternalOnly {
			fmt.Printf("  %s (%s)\n", resource.Name, resource.Type)
		}
	}
	
	// Provide recommendations
	fmt.Printf("\nRecommendations:\n")
	if comparison.Summary.DifferentResources == 0 && comparison.Summary.RDBOnlyResources == 0 && comparison.Summary.ExternalOnlyResources == 0 {
		fmt.Printf("  ✓ States are fully synchronized\n")
	} else {
		if comparison.Summary.DifferentResources > 0 {
			fmt.Printf("  • Review and resolve configuration differences\n")
		}
		if comparison.Summary.RDBOnlyResources > 0 {
			fmt.Printf("  • Consider exporting RDB-only resources to external tool\n")
		}
		if comparison.Summary.ExternalOnlyResources > 0 {
			fmt.Printf("  • Consider importing external resources to RDB\n")
		}
	}
	
	// Return error if validation failed and fail-on-error is set
	if validateFailOnError && (comparison.Summary.DifferentResources > 0 || comparison.Summary.RDBOnlyResources > 0 || comparison.Summary.ExternalOnlyResources > 0) {
		return fmt.Errorf("state validation failed: states are not consistent")
	}
	
	return nil
}