package iac

import (
	"fmt"
	"io/ioutil"
	"os"
	"strings"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/parser"

	"github.com/spf13/cobra"
)

// AddIaCCommands adds Infrastructure as Code commands to the root command
func AddIaCCommands(rootCmd *cobra.Command, apiClient *api.Client, module ModuleInterface) {
	iacCmd := &cobra.Command{
		Use:   "iac",
		Short: "Infrastructure as Code operations",
		Long: `Infrastructure as Code (IaC) operations for managing resources using YAML definitions.

This command allows you to define your infrastructure in YAML files and automatically
resolve resource names to IDs using the same logic as the interactive mode.`,
	}

	// Add apply command
	applyCmd := &cobra.Command{
		Use:   "apply [yaml-file]",
		Short: "Apply infrastructure from YAML file",
		Long: `Apply infrastructure changes from a YAML configuration file.

This command will:
1. Parse the YAML file
2. Resolve any name-based references to IDs (e.g., cloud_region: "sof" → cloud_region_id: 631)
3. Generate and execute the appropriate CLI commands
4. Show you what commands would be executed before running them

Example YAML file:
---
resources:
  host-test1:
    type: client_vm
    name: host-test1
    fields:
      hostname: host-test1
      cloud_provider: radibase
      cloud_region: sof
      dc: SOF1
      product_group: VPS-SOF1
      product: Z1-VM2-SOF1
      vpc: rdb
      net0: 79.124.42.0/24
      ssh_key: my-key

Usage:
  rdb iac apply infrastructure.yaml
  rdb iac apply --dry-run infrastructure.yaml  # Show commands without executing
`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			yamlFile := args[0]
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			return applyInfrastructure(yamlFile, apiClient, module, dryRun)
		},
	}
	applyCmd.Flags().Bool("dry-run", false, "Show what commands would be executed without running them")

	// Add validate command
	validateCmd := &cobra.Command{
		Use:   "validate [yaml-file]",
		Short: "Validate YAML infrastructure file",
		Long: `Validate a YAML infrastructure file without applying changes.

This command will:
1. Parse the YAML file for syntax errors
2. Validate that all resource types exist
3. Check that all fields are valid for their resource types
4. Attempt to resolve all name-based references to IDs
5. Show what CLI commands would be generated

Usage:
  rdb iac validate infrastructure.yaml
`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			yamlFile := args[0]
			return validateInfrastructure(yamlFile, apiClient, module)
		},
	}

	iacCmd.AddCommand(applyCmd, validateCmd)
	rootCmd.AddCommand(iacCmd)
}

// applyInfrastructure applies infrastructure from a YAML file
func applyInfrastructure(yamlFile string, apiClient *api.Client, module ModuleInterface, dryRun bool) error {
	// First run validation to show user what's being validated
	fmt.Printf("=== Validating Infrastructure ===\n")
	fmt.Printf("File: %s\n\n", yamlFile)

	// Parse YAML file
	config, err := parseYAMLFile(yamlFile, apiClient, module)
	if err != nil {
		fmt.Printf("❌ YAML parsing failed: %v\n", err)
		return fmt.Errorf("failed to parse YAML file: %w", err)
	}

	fmt.Printf("✓ YAML syntax is valid\n")
	fmt.Printf("✓ Found %d resources\n\n", len(config.Resources))

	parser := NewYAMLParser(apiClient, module)

	// Validate each resource before proceeding
	var commands []string
	for resourceName, spec := range config.Resources {
		fmt.Printf("Validating resource: %s (type: %s)\n", resourceName, spec.Type)

		command, err := parser.GenerateCLICommand(spec)
		if err != nil {
			fmt.Printf("  ❌ Validation failed: %v\n", err)
			return fmt.Errorf("failed to generate command for resource %s: %w", resourceName, err)
		}

		commands = append(commands, command)
		fmt.Printf("  ✓ All fields valid\n")
		fmt.Printf("  ✓ Generated command: %s\n\n", command)
	}

	fmt.Printf("=== Validation Complete ===\n")
	fmt.Printf("✓ All resources are valid and ready to deploy\n\n")

	// Show execution plan
	if !dryRun {
		fmt.Printf("=== Execution Plan ===\n")
		fmt.Printf("The following commands will be executed:\n")
		for i, cmd := range commands {
			fmt.Printf("  %d. %s\n", i+1, cmd)
		}
		fmt.Printf("\n")
	}

	if dryRun {
		fmt.Printf("=== Dry Run Complete ===\n")
		fmt.Printf("Commands that would be executed:\n")
		for _, cmd := range commands {
			fmt.Printf("  %s\n", cmd)
		}
		return nil
	}

	// Ask for confirmation
	fmt.Printf("=== Ready to Apply ===\n")
	fmt.Printf("This will execute %d commands. Continue? [y/N]: ", len(commands))

	var response string
	fmt.Scanln(&response)

	if response != "y" && response != "yes" && response != "Y" && response != "Yes" {
		fmt.Println("Operation cancelled.")
		return nil
	}

	// Execute commands for real
	fmt.Printf("=== Applying Infrastructure ===\n")
	for i, command := range commands {
		fmt.Printf("Executing %d/%d: %s\n", i+1, len(commands), command)

		err := executeRealCommand(command, apiClient, module)
		if err != nil {
			fmt.Printf("  ❌ Failed: %v\n", err)
			return fmt.Errorf("command %d failed: %w", i+1, err)
		}

		fmt.Printf("✓ Success\n")
	}

	fmt.Printf("=== Apply Complete ===\n")
	return nil
}

// validateInfrastructure validates a YAML infrastructure file
func validateInfrastructure(yamlFile string, apiClient *api.Client, module ModuleInterface) error {
	fmt.Printf("=== Validating Infrastructure ===\n")
	fmt.Printf("File: %s\n\n", yamlFile)

	config, err := parseYAMLFile(yamlFile, apiClient, module)
	if err != nil {
		fmt.Printf("❌ Validation failed: %v\n", err)
		return err
	}

	parser := NewYAMLParser(apiClient, module)

	fmt.Printf("✓ YAML syntax is valid\n")
	fmt.Printf("✓ Found %d resources\n\n", len(config.Resources))

	// Validate each resource
	for resourceName, spec := range config.Resources {
		fmt.Printf("Validating resource: %s (type: %s)\n", resourceName, spec.Type)

		// Try to generate the command to validate all fields
		command, err := parser.GenerateCLICommand(spec)
		if err != nil {
			fmt.Printf("  ❌ Validation failed: %v\n", err)
			return err
		}

		fmt.Printf("  ✓ All fields valid\n")
		fmt.Printf("  ✓ Generated command: %s\n\n", command)
	}

	fmt.Printf("=== Validation Complete ===\n")
	fmt.Printf("✓ All resources are valid and ready to deploy\n")
	return nil
}

// executeRealCommand parses and executes a CLI command string
func executeRealCommand(commandStr string, apiClient *api.Client, module ModuleInterface) error {
	// Parse command: "rdb client_vm create --hostname test --vpc_id 2 ..."
	parts := strings.Fields(commandStr)
	if len(parts) < 3 {
		return fmt.Errorf("invalid command format: %s", commandStr)
	}

	// Extract: resource_type (e.g. "client_vm", "databases", "users"), action = "create"
	resourceType := parts[1] // client_vm, databases, users, etc.
	action := parts[2]       // create

	if action != "create" {
		return fmt.Errorf("only 'create' action is currently supported, got: %s", action)
	}

	// Parse arguments: --hostname test --vpc_id 2 → map[hostname:test vpc_id:2]
	args, err := parseCommandArgs(parts[3:])
	if err != nil {
		return fmt.Errorf("failed to parse command arguments: %w", err)
	}

	// Get form definition
	formDef, err := module.GetFormDefinition(resourceType)
	if err != nil {
		return fmt.Errorf("unknown resource type %s: %w", resourceType, err)
	}

	// Make API call to create the resource
	return createResource(formDef, args, apiClient)
}

// parseCommandArgs converts CLI args to map: ["--hostname", "test", "--vpc_id", "2"] → {"hostname": "test", "vpc_id": "2"}
func parseCommandArgs(args []string) (map[string]string, error) {
	result := make(map[string]string)

	for i := 0; i < len(args); i++ {
		if !strings.HasPrefix(args[i], "--") {
			continue
		}

		key := strings.TrimPrefix(args[i], "--")

		// Handle boolean flags (no value)
		if i+1 >= len(args) || strings.HasPrefix(args[i+1], "--") {
			result[key] = "true"
			continue
		}

		// Handle key-value pairs
		value := args[i+1]
		result[key] = value
		i++ // Skip the value
	}

	return result, nil
}

// createResource makes the API call to actually create the resource
func createResource(formDef *parser.FormDefinition, args map[string]string, apiClient *api.Client) error {
	// Build request data
	data := make(map[string]interface{})
	for key, value := range args {
		data[key] = value
	}

	// Make API POST call to create the resource
	endpoint := formDef.URLs.Base
	resp, err := apiClient.Create(endpoint, data)
	if err != nil {
		return fmt.Errorf("API create failed: %w", err)
	}

	// Check response for errors
	if resp.Error != "" {
		return fmt.Errorf("API returned error: %s", resp.Error)
	}

	return nil
}

// parseYAMLFile reads and parses a YAML file
func parseYAMLFile(yamlFile string, apiClient *api.Client, module ModuleInterface) (*InfrastructureConfig, error) {
	// Check if file exists
	if _, err := os.Stat(yamlFile); os.IsNotExist(err) {
		return nil, fmt.Errorf("file does not exist: %s", yamlFile)
	}

	// Read file
	yamlData, err := ioutil.ReadFile(yamlFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", yamlFile, err)
	}

	// Parse YAML
	parser := NewYAMLParser(apiClient, module)
	config, err := parser.ParseYAML(yamlData)
	if err != nil {
		return nil, err
	}

	return config, nil
}
