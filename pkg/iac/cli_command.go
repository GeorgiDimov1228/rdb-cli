package iac

import (
	"fmt"
	"os"
	"strings"
	"time"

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
2. Validate all resources and their dependencies
3. Resolve any name-based references to IDs
4. Create resources in the correct dependency order
5. Track state and provide rollback on failure

Example YAML file:
---
resources:
  my-vpc:
    type: vpc
    fields:
      name: production-vpc

  my-subnet:
    type: subnet
    fields:
      vpc_id: my-vpc
      name: web-subnet

Usage:
  rdb iac apply infrastructure.yaml
  rdb iac apply --dry-run infrastructure.yaml  # Show plan without executing
  rdb iac apply --no-rollback infrastructure.yaml  # Disable rollback (dangerous)
`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			yamlFile := args[0]
			return applyInfrastructure(cmd, yamlFile, apiClient, module)
		},
	}
	applyCmd.Flags().Bool("dry-run", false, "Show what would be created without executing")
	applyCmd.Flags().Bool("no-rollback", false, "Disable rollback on failure (dangerous)")
	applyCmd.Flags().Bool("force", false, "Force create resources even if they exist (may create duplicates)")
	applyCmd.Flags().String("state", "infrastructure", "State file name (without extension)")

	// Add validate command
	validateCmd := &cobra.Command{
		Use:   "validate [yaml-file]",
		Short: "Validate YAML infrastructure file",
		Long: `Validate a YAML infrastructure file without applying changes.

This command will:
1. Parse the YAML file for syntax errors
2. Validate that all resource types exist
3. Check that all fields are valid for their resource types
4. Validate field values for security issues
5. Check for circular dependencies
6. Show the execution order

Usage:
  rdb iac validate infrastructure.yaml
`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			yamlFile := args[0]
			return validateInfrastructure(yamlFile, apiClient, module)
		},
	}

	// Add destroy command
	destroyCmd := &cobra.Command{
		Use:   "destroy [yaml-file]",
		Short: "Destroy infrastructure from YAML file",
		Long: `Destroy infrastructure resources defined in a YAML configuration file.

This command will:
1. Parse the YAML file to identify resources
2. Check the state file for existing resources
3. Show a plan of what will be destroyed
4. Delete resources in reverse dependency order
5. Update the state file

WARNING: This operation is destructive and cannot be undone!

Usage:
  rdb iac destroy infrastructure.yaml
  rdb iac destroy --dry-run infrastructure.yaml  # Show plan without executing
  rdb iac destroy --force infrastructure.yaml    # Skip confirmation prompt
`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			yamlFile := args[0]
			return destroyInfrastructure(cmd, yamlFile, apiClient, module)
		},
	}
	destroyCmd.Flags().Bool("dry-run", false, "Show what would be destroyed without executing")
	destroyCmd.Flags().Bool("force", false, "Skip confirmation prompt")
	destroyCmd.Flags().String("state", "infrastructure", "State file name (without extension)")

	// Add plan command (like terraform plan)
	planCmd := &cobra.Command{
		Use:   "plan [yaml-file]",
		Short: "Show execution plan for infrastructure",
		Long: `Show what actions would be taken to apply the infrastructure configuration.

This is equivalent to 'apply --dry-run' but with a more familiar interface.

Usage:
  rdb iac plan infrastructure.yaml
`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			yamlFile := args[0]
			// Create a new command with the dry-run flag set
			applyFlags := applyCmd.Flags()
			applyFlags.Set("dry-run", "true")
			// Copy state flag value if set
			if state, _ := cmd.Flags().GetString("state"); state != "" {
				applyFlags.Set("state", state)
			}
			return applyInfrastructure(applyCmd, yamlFile, apiClient, module)
		},
	}
	planCmd.Flags().String("state", "infrastructure", "State file name (without extension)")

	// Add import command
	importCmd := &cobra.Command{
		Use:   "import [resource-name] [resource-type] [resource-id]",
		Short: "Import existing resources into state",
		Long: `Import existing infrastructure resources into the state file.

This command allows you to bring existing resources under IaC management
without recreating them.

Usage:
  rdb iac import my-vpc vpc 12345
  rdb iac import web-server client_vm vm-67890

The imported resource will be added to the state file and can then be
managed using the standard apply/destroy commands.

To generate YAML configuration for imported resources, use:
  rdb iac import my-vpc vpc 12345 --generate-config >> infrastructure.yaml
`,
		Args: cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			resourceName := args[0]
			resourceType := args[1]
			resourceID := args[2]
			return importResource(cmd, resourceName, resourceType, resourceID, apiClient, module)
		},
	}
	importCmd.Flags().String("state", "infrastructure", "State file name (without extension)")
	importCmd.Flags().Bool("generate-config", false, "Generate YAML configuration for the imported resource")

	iacCmd.AddCommand(applyCmd, validateCmd, destroyCmd, planCmd, importCmd)
	rootCmd.AddCommand(iacCmd)
}

// applyInfrastructure applies infrastructure with all safety features
func applyInfrastructure(cmd *cobra.Command, yamlFile string, apiClient *api.Client, module ModuleInterface) error {
	// Get flags
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	noRollback, _ := cmd.Flags().GetBool("no-rollback")
	forceCreate, _ := cmd.Flags().GetBool("force")
	stateName, _ := cmd.Flags().GetString("state")

	// Display current feature status
	fmt.Printf("=== IaC Safety Features ===\n")
	fmt.Printf("✅ Rollback mechanism: %s\n", boolToStatus(!noRollback))
	fmt.Printf("✅ State management: Enabled\n")
	fmt.Printf("✅ Input validation: Enabled\n")
	fmt.Printf("✅ Dependency resolution: Enabled\n")
	fmt.Printf("\n")
	fmt.Printf("Supported operations:\n")
	fmt.Printf("  • Create: iac apply\n")
	fmt.Printf("  • Destroy: iac destroy\n")
	fmt.Printf("  • Import: iac import\n")
	fmt.Printf("  • Plan: iac plan (dry-run)\n")
	fmt.Printf("  ⚠️  Update: Not yet implemented (destroy + recreate required)\n\n")

	// Initialize components
	stateManager := NewStateManager("")
	rollbackManager := NewRollbackManager(apiClient, stateManager)
	validator := NewFieldValidator()
	depGraph := NewDependencyGraph()

	// Configure rollback
	if noRollback {
		rollbackManager.SetEnabled(false)
		fmt.Printf("⚠️  WARNING: Rollback is disabled. Failures may leave partial resources.\n\n")
	}

	// Load existing state
	state, err := stateManager.LoadState(stateName)
	if err != nil {
		return fmt.Errorf("failed to load state: %w", err)
	}

	// Lock state to prevent concurrent modifications
	if err := stateManager.LockState(stateName); err != nil {
		return fmt.Errorf("failed to lock state: %w", err)
	}
	defer stateManager.UnlockState(stateName)

	// Parse YAML file
	fmt.Printf("=== Parsing Infrastructure Definition ===\n")
	config, err := parseYAMLFile(yamlFile, apiClient, module)
	if err != nil {
		return fmt.Errorf("failed to parse YAML: %w", err)
	}

	fmt.Printf("✓ Found %d resources\n\n", len(config.Resources))

	// Validate all resources
	fmt.Printf("=== Validating Resources ===\n")
	for name, spec := range config.Resources {
		// Get form definition
		formDef, err := module.GetFormDefinition(spec.Type)
		if err != nil {
			return fmt.Errorf("resource %s: unknown type %s", name, spec.Type)
		}

		// Validate resource
		if err := validator.ValidateResource(spec, formDef); err != nil {
			return fmt.Errorf("resource %s: validation failed: %w", name, err)
		}

		// Add to dependency graph
		if err := depGraph.AddResource(name, spec); err != nil {
			return fmt.Errorf("resource %s: %w", name, err)
		}

		fmt.Printf("✓ %s (type: %s) - valid\n", name, spec.Type)
	}

	// Resolve dependencies after all resources are added
	depGraph.ResolveDependencies()

	// Check for dependency issues
	fmt.Printf("\n=== Checking Dependencies ===\n")
	if err := depGraph.ValidateDependencies(); err != nil {
		return fmt.Errorf("dependency validation failed: %w", err)
	}

	// Get execution order
	executionOrder, err := depGraph.GetExecutionOrder()
	if err != nil {
		return fmt.Errorf("failed to determine execution order: %w", err)
	}

	fmt.Printf("✓ Dependencies resolved\n")
	fmt.Printf("✓ Execution order: %s\n\n", strings.Join(executionOrder, " → "))

	// Check for existing resources in state
	var toCreate []string
	for _, resourceName := range executionOrder {
		if state.HasResource(resourceName) {
			fmt.Printf("ℹ️  Resource %s already exists in state (skipping)\n", resourceName)
		} else {
			toCreate = append(toCreate, resourceName)
		}
	}

	if len(toCreate) == 0 {
		fmt.Printf("No new resources to create.\n")
		return nil
	}

	// Show execution plan
	fmt.Printf("=== Execution Plan ===\n")
	fmt.Printf("Resources to create (%d):\n", len(toCreate))
	for i, name := range toCreate {
		spec := config.Resources[name]
		fmt.Printf("  %d. %s (type: %s)\n", i+1, name, spec.Type)
	}
	fmt.Printf("\n")

	if dryRun {
		fmt.Printf("=== Dry Run Mode - Detailed Plan ===\n\n")

		// Show detailed plan for each resource
		for _, resourceName := range toCreate {
			spec := config.Resources[resourceName]
			fmt.Printf("Resource: %s\n", resourceName)
			fmt.Printf("  Type: %s\n", spec.Type)

			// Get form definition to show API endpoint
			formDef, _ := module.GetFormDefinition(spec.Type)
			if formDef != nil {
				fmt.Printf("  API Endpoint: %s\n", formDef.URLs.Base)
			}

			// For dry-run, check if fields contain internal references
			hasInternalRefs := false
			internalRefs := make(map[string]string)
			for fieldName, fieldValue := range spec.Fields {
				valueStr := fmt.Sprintf("%v", fieldValue)
				// Check if this value references another resource in the config
				if _, isInternalRef := config.Resources[valueStr]; isInternalRef {
					hasInternalRefs = true
					internalRefs[fieldName] = valueStr
				}
			}

			// Only try to resolve fields if there are no internal references,
			// or show a more informative message
			if !hasInternalRefs {
				// Resolve fields to show what would be sent
				parser := NewYAMLParser(apiClient, module)
				resolvedData, err := parser.ResolveFieldsToData(spec)
				if err != nil {
					// Only show warning if it's not about internal references
					if !strings.Contains(err.Error(), "could not resolve") {
						fmt.Printf("  ⚠️  Warning: %v\n", err)
					}
					fmt.Printf("  Fields:\n")
					for k, v := range spec.Fields {
						fmt.Printf("    %s: %v\n", k, v)
					}
				} else {
					fmt.Printf("  Resolved Fields:\n")
					for k, v := range resolvedData {
						// Show original value if it was resolved from a name
						if originalVal, exists := spec.Fields[k]; exists {
							if fmt.Sprintf("%v", originalVal) != fmt.Sprintf("%v", v) {
								fmt.Printf("    %s: %v (resolved from: %v)\n", k, v, originalVal)
							} else {
								fmt.Printf("    %s: %v\n", k, v)
							}
						} else {
							fmt.Printf("    %s: %v\n", k, v)
						}
					}
				}
			} else {
				// Show fields with notation for internal references
				fmt.Printf("  Fields:\n")
				for k, v := range spec.Fields {
					if ref, isRef := internalRefs[k]; isRef {
						fmt.Printf("    %s: %v (→ %s)\n", k, v, ref)
					} else {
						fmt.Printf("    %s: %v\n", k, v)
					}
				}
			}

			// Show dependencies
			if deps, exists := depGraph.dependencies[resourceName]; exists && len(deps) > 0 {
				fmt.Printf("  Dependencies: %v\n", deps)
			}

			fmt.Printf("\n")
		}

		fmt.Printf("=== Dry Run Summary ===\n")
		fmt.Printf("✓ Resources to create: %d\n", len(toCreate))
		fmt.Printf("✓ No actual changes were made\n")
		fmt.Printf("✓ Run 'rdb iac apply %s' to create these resources\n", yamlFile)
		return nil
	}

	// Ask for confirmation
	fmt.Printf("Continue with resource creation? [y/N]: ")
	var response string
	fmt.Scanln(&response)
	if response != "y" && response != "yes" {
		fmt.Printf("Operation cancelled.\n")
		return nil
	}

	// Backup state before making changes
	if err := stateManager.BackupState(stateName); err != nil {
		fmt.Printf("⚠️  Warning: Failed to backup state: %v\n", err)
	}

	// Execute resource creation
	fmt.Printf("\n=== Creating Resources ===\n")
	createdCount := 0

	for _, resourceName := range toCreate {
		spec := config.Resources[resourceName]
		fmt.Printf("Creating %s (type: %s)...\n", resourceName, spec.Type)

		// Get form definition
		formDef, err := module.GetFormDefinition(spec.Type)
		if err != nil {
			fmt.Printf("  ❌ Failed: %v\n", err)
			if rollbackManager.IsEnabled() {
				fmt.Printf("\n=== Initiating Rollback ===\n")
				rollbackManager.Rollback()
			}
			return fmt.Errorf("failed to get form definition: %w", err)
		}

		// Resolve fields with name-to-ID resolution
		parser := NewYAMLParser(apiClient, module)
		resolvedData, err := parser.ResolveFieldsToData(spec)
		if err != nil {
			fmt.Printf("  ❌ Failed to resolve fields: %v\n", err)
			if rollbackManager.IsEnabled() {
				fmt.Printf("\n=== Initiating Rollback ===\n")
				rollbackManager.Rollback()
			}
			return fmt.Errorf("failed to resolve fields for %s: %w", resourceName, err)
		}

		// Check for existing resource to prevent duplicates
		// Use original fields (not resolved) for checking to match by hostname/name
		existingID, exists, _ := checkForExistingResource(formDef, spec.Fields, apiClient)
		if exists && !forceCreate {
			// Resource already exists - decide what to do
			if shouldAutoImport(resourceName, existingID, state, forceCreate) {
				fmt.Printf("  ℹ️  Resource already exists with ID: %s\n", existingID)
				fmt.Printf("  🔄 Auto-importing into state...\n")

				// Add to state
				state.AddResource(resourceName, StateResource{
					Type:      spec.Type,
					ID:        existingID,
					Name:      resourceName,
					Fields:    resolvedData,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
					Status:    "imported",
				})

				// Save state
				if err := stateManager.SaveState(stateName, state); err != nil {
					fmt.Printf("  ⚠️  Warning: Failed to save state: %v\n", err)
				}

				fmt.Printf("  ✓ Imported existing resource\n")
				createdCount++
				continue
			} else {
				// Conflict or user needs to handle manually
				fmt.Printf("  ⚠️  Resource with same name already exists (ID: %s)\n", existingID)
				fmt.Printf("     Use --force to create duplicate or 'rdb iac import %s %s %s' to import\n",
					resourceName, spec.Type, existingID)
				if rollbackManager.IsEnabled() {
					fmt.Printf("\n=== Initiating Rollback ===\n")
					rollbackManager.Rollback()
				}
				return fmt.Errorf("resource %s already exists", resourceName)
			}
		}

		// Create the resource with resolved data
		var resourceID string
		if exists && forceCreate {
			fmt.Printf("  ⚠️  Creating duplicate (--force flag used)\n")
		}
		resourceID, err = createResource(formDef, resolvedData, apiClient)
		if err != nil {
			fmt.Printf("  ❌ Failed: %v\n", err)
			if rollbackManager.IsEnabled() {
				fmt.Printf("\n=== Initiating Rollback ===\n")
				rollbackManager.Rollback()
			}
			return fmt.Errorf("failed to create %s: %w", resourceName, err)
		}

		fmt.Printf("  ✓ Created with ID: %s\n", resourceID)
		createdCount++

		// Record for rollback with resolved fields
		rollbackManager.RecordAction(RollbackAction{
			ResourceType: spec.Type,
			ResourceID:   resourceID,
			ResourceName: resourceName,
			APIEndpoint:  formDef.URLs.Base,
			Fields:       resolvedData,
			FormDef:      formDef,
		})

		// Update state with resolved fields
		state.AddResource(resourceName, StateResource{
			Type:   spec.Type,
			ID:     resourceID,
			Name:   resourceName,
			Fields: resolvedData,
			Status: "created",
		})

		// Save state after each successful creation
		if err := stateManager.SaveState(stateName, state); err != nil {
			fmt.Printf("  ⚠️  Warning: Failed to save state: %v\n", err)
		}
	}

	fmt.Printf("\n=== Summary ===\n")
	fmt.Printf("✓ Successfully created %d resources\n", createdCount)
	fmt.Printf("✓ State saved to: %s\n", stateManager.GetStatePath())

	return nil
}

// validateInfrastructure validates infrastructure with all safety checks
func validateInfrastructure(yamlFile string, apiClient *api.Client, module ModuleInterface) error {
	validator := NewFieldValidator()
	depGraph := NewDependencyGraph()

	fmt.Printf("=== Validating Infrastructure ===\n")
	fmt.Printf("File: %s\n\n", yamlFile)

	// Parse YAML
	config, err := parseYAMLFile(yamlFile, apiClient, module)
	if err != nil {
		return fmt.Errorf("failed to parse YAML: %w", err)
	}

	fmt.Printf("✓ YAML syntax valid\n")
	fmt.Printf("✓ Found %d resources\n\n", len(config.Resources))

	// Validate each resource
	fmt.Printf("=== Resource Validation ===\n")
	for name, spec := range config.Resources {
		// Get form definition
		formDef, err := module.GetFormDefinition(spec.Type)
		if err != nil {
			fmt.Printf("  ❌ %s: unknown type %s\n", name, spec.Type)
			return fmt.Errorf("validation failed")
		}

		// Validate fields
		if err := validator.ValidateResource(spec, formDef); err != nil {
			fmt.Printf("  ❌ %s: %v\n", name, err)
			return fmt.Errorf("validation failed")
		}

		// Check for dangerous content
		for fieldName, fieldValue := range spec.Fields {
			if field, exists := formDef.EditFields[fieldName]; exists {
				if err := validator.ValidateFieldValue(fieldName, fieldValue, field); err != nil {
					fmt.Printf("  ❌ %s.%s: %v\n", name, fieldName, err)
					return fmt.Errorf("validation failed")
				}
			}
		}

		// Add to dependency graph
		if err := depGraph.AddResource(name, spec); err != nil {
			fmt.Printf("  ❌ %s: %v\n", name, err)
			return fmt.Errorf("validation failed")
		}

		fmt.Printf("  ✓ %s (type: %s)\n", name, spec.Type)
	}

	// Validate dependencies
	// Resolve dependencies after all resources are added
	depGraph.ResolveDependencies()

	fmt.Printf("\n=== Dependency Validation ===\n")
	if err := depGraph.ValidateDependencies(); err != nil {
		fmt.Printf("  ❌ %v\n", err)
		return fmt.Errorf("validation failed")
	}

	// Get execution order
	executionOrder, err := depGraph.GetExecutionOrder()
	if err != nil {
		fmt.Printf("  ❌ Failed to determine execution order: %v\n", err)
		return fmt.Errorf("validation failed")
	}

	fmt.Printf("  ✓ No circular dependencies\n")
	fmt.Printf("  ✓ Execution order: %s\n", strings.Join(executionOrder, " → "))

	fmt.Printf("\n=== Validation Complete ===\n")
	fmt.Printf("✓ All checks passed\n")

	return nil
}

// createResource creates a resource and returns its ID
func createResource(formDef *parser.FormDefinition, fields map[string]interface{}, apiClient *api.Client) (string, error) {
	// Sanitize field values
	data := make(map[string]any)
	for key, value := range fields {
		data[key] = SanitizeFieldValue(value)
	}

	// Make API call
	endpoint := formDef.URLs.Base
	resp, err := apiClient.Create(endpoint, data)
	if err != nil {
		return "", fmt.Errorf("API create failed: %w", err)
	}

	// Check for errors
	if resp.Error != "" {
		return "", fmt.Errorf("API error: %s", resp.Error)
	}

	// Extract ID from response
	if resp.Data != nil {
		if dataMap, ok := resp.Data.(map[string]interface{}); ok {
			if id, exists := dataMap["id"]; exists {
				return fmt.Sprintf("%v", id), nil
			}
		}
	}

	// If no ID in response, return a placeholder
	return "created", nil
}

// parseYAMLFile reads and parses a YAML file
func parseYAMLFile(yamlFile string, apiClient *api.Client, module ModuleInterface) (*InfrastructureConfig, error) {
	// Check if file exists
	if _, err := os.Stat(yamlFile); os.IsNotExist(err) {
		return nil, fmt.Errorf("file does not exist: %s", yamlFile)
	}

	// Read file
	yamlData, err := os.ReadFile(yamlFile)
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

// destroyInfrastructure destroys infrastructure resources
func destroyInfrastructure(cmd *cobra.Command, yamlFile string, apiClient *api.Client, module ModuleInterface) error {
	// Get flags
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	force, _ := cmd.Flags().GetBool("force")
	stateName, _ := cmd.Flags().GetString("state")

	fmt.Printf("=== Destroy Infrastructure ===\n")
	fmt.Printf("File: %s\n", yamlFile)
	fmt.Printf("State: %s\n\n", stateName)

	// Initialize state manager
	stateManager := NewStateManager("")

	// Load existing state
	state, err := stateManager.LoadState(stateName)
	if err != nil {
		return fmt.Errorf("failed to load state: %w", err)
	}

	if len(state.Resources) == 0 {
		fmt.Printf("No resources found in state. Nothing to destroy.\n")
		return nil
	}

	// Parse YAML to get resource specifications
	config, err := parseYAMLFile(yamlFile, apiClient, module)
	if err != nil {
		return fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Build dependency graph to determine deletion order
	depGraph := NewDependencyGraph()
	for name, spec := range config.Resources {
		if state.HasResource(name) {
			if err := depGraph.AddResource(name, spec); err != nil {
				return fmt.Errorf("failed to add resource %s to dependency graph: %w", name, err)
			}
		}
	}

	// Resolve dependencies after all resources are added
	depGraph.ResolveDependencies()

	// Get resources in reverse dependency order (dependents first)
	executionOrder, err := depGraph.GetExecutionOrder()
	if err != nil {
		// If we can't determine order, just use the resources as they are in state
		executionOrder = make([]string, 0)
		for name := range state.Resources {
			if _, exists := config.Resources[name]; exists {
				executionOrder = append(executionOrder, name)
			}
		}
	}

	// Reverse the order for deletion (delete dependents first)
	toDestroy := make([]string, 0)
	for i := len(executionOrder) - 1; i >= 0; i-- {
		if state.HasResource(executionOrder[i]) {
			toDestroy = append(toDestroy, executionOrder[i])
		}
	}

	if len(toDestroy) == 0 {
		fmt.Printf("No matching resources found in state. Nothing to destroy.\n")
		return nil
	}

	// Show destruction plan
	fmt.Printf("=== Resources to Destroy ===\n")
	fmt.Printf("The following resources will be destroyed (in order):\n\n")
	for i, name := range toDestroy {
		resource, _ := state.GetResource(name)
		fmt.Printf("  %d. %s (type: %s, id: %s)\n", i+1, name, resource.Type, resource.ID)
	}
	fmt.Printf("\n")

	if dryRun {
		fmt.Printf("=== Dry Run Complete ===\n")
		fmt.Printf("✓ Would destroy %d resources\n", len(toDestroy))

		// Show which delete method would be used for each resource
		fmt.Printf("\nDelete methods to be used:\n")
		for _, name := range toDestroy {
			resource, _ := state.GetResource(name)
			formDef, err := module.GetFormDefinition(resource.Type)
			if err != nil {
				fmt.Printf("  - %s: Unable to determine (form definition not found)\n", name)
				continue
			}

			// Check for custom delete action
			hasCustomDelete := false
			if formDef.Actions != nil {
				if actionsMap, ok := formDef.Actions.(map[string]interface{}); ok {
					for actionCode, actionData := range actionsMap {
						if strings.Contains(actionCode, "delete") {
							if actionMap, ok := actionData.(map[string]interface{}); ok {
								if apiFunc, exists := actionMap["api_function"]; exists {
									fmt.Printf("  - %s: POST %s/%s/%s (custom action)\n",
										name, formDef.URLs.Base, resource.ID, apiFunc)
									hasCustomDelete = true
									break
								}
							}
						}
					}
				}
			}

			if !hasCustomDelete {
				fmt.Printf("  - %s: DELETE %s/%s (standard)\n", name, formDef.URLs.Base, resource.ID)
			}
		}

		fmt.Printf("\n✓ No actual changes were made\n")
		fmt.Printf("✓ Remove --dry-run flag to destroy these resources\n")
		return nil
	}

	// Ask for confirmation unless --force is used
	if !force {
		fmt.Printf("⚠️  WARNING: This action will permanently destroy %d resources!\n", len(toDestroy))
		fmt.Printf("Type 'yes' to confirm destruction: ")
		var response string
		fmt.Scanln(&response)
		if response != "yes" {
			fmt.Printf("Destruction cancelled.\n")
			return nil
		}
	}

	// Lock state to prevent concurrent modifications
	if err := stateManager.LockState(stateName); err != nil {
		return fmt.Errorf("failed to lock state: %w", err)
	}
	defer stateManager.UnlockState(stateName)

	// Backup state before making changes
	if err := stateManager.BackupState(stateName); err != nil {
		fmt.Printf("⚠️  Warning: Failed to backup state: %v\n", err)
	}

	// Execute resource destruction
	fmt.Printf("\n=== Destroying Resources ===\n")
	destroyedCount := 0
	failedResources := make([]string, 0)

	for _, resourceName := range toDestroy {
		resource, _ := state.GetResource(resourceName)
		fmt.Printf("Destroying %s (type: %s, id: %s)...", resourceName, resource.Type, resource.ID)

		// Get form definition for API endpoint
		formDef, err := module.GetFormDefinition(resource.Type)
		if err != nil {
			fmt.Printf(" ❌ Failed: %v\n", err)
			failedResources = append(failedResources, resourceName)
			continue
		}

		// Check for custom delete action (e.g., delete_vm for VMs)
		deleted := false

		if formDef.Actions != nil {
			// Try to find a delete action
			if actionsMap, ok := formDef.Actions.(map[string]interface{}); ok {
				for actionCode, actionData := range actionsMap {
					if strings.Contains(actionCode, "delete") {
						if actionMap, ok := actionData.(map[string]interface{}); ok {
							if apiFunc, exists := actionMap["api_function"]; exists {
								// Use the custom delete action
								endpoint := fmt.Sprintf("%s/%s/%s", formDef.URLs.Base, resource.ID, apiFunc)
								_, err = apiClient.Create(endpoint, map[string]interface{}{})
								if err == nil {
									deleted = true
									break
								} else {
									// Log the error but try fallback
									fmt.Printf("\n  ⚠️  Custom action failed: %v\n  Trying standard DELETE...", err)
								}
							}
						}
					}
				}
			}
		}

		// Fallback to standard DELETE if no custom action found or failed
		if !deleted {
			endpoint := formDef.URLs.Base
			_, err = apiClient.Delete(endpoint, resource.ID)
			if err != nil {
				fmt.Printf(" ❌ Failed: %v\n", err)
				failedResources = append(failedResources, resourceName)
				continue
			}
		}

		fmt.Printf(" ✓ Destroyed\n")
		destroyedCount++

		// Remove from state
		state.RemoveResource(resourceName)

		// Save state after each successful deletion
		if err := stateManager.SaveState(stateName, state); err != nil {
			fmt.Printf("  ⚠️  Warning: Failed to save state: %v\n", err)
		}
	}

	fmt.Printf("\n=== Summary ===\n")
	if len(failedResources) > 0 {
		fmt.Printf("⚠️  Destroyed %d resources with %d failures\n", destroyedCount, len(failedResources))
		fmt.Printf("Failed to destroy:\n")
		for _, name := range failedResources {
			fmt.Printf("  - %s\n", name)
		}
		return fmt.Errorf("failed to destroy %d resources", len(failedResources))
	} else {
		fmt.Printf("✓ Successfully destroyed %d resources\n", destroyedCount)
		fmt.Printf("✓ State updated: %s\n", stateManager.GetStatePath())
	}

	return nil
}

// importResource imports an existing resource into state
func importResource(cmd *cobra.Command, resourceName, resourceType, resourceID string, apiClient *api.Client, module ModuleInterface) error {
	stateName, _ := cmd.Flags().GetString("state")
	generateConfig, _ := cmd.Flags().GetBool("generate-config")

	fmt.Printf("=== Import Resource ===\n")
	fmt.Printf("Name: %s\n", resourceName)
	fmt.Printf("Type: %s\n", resourceType)
	fmt.Printf("ID: %s\n\n", resourceID)

	// Get form definition to validate resource type
	formDef, err := module.GetFormDefinition(resourceType)
	if err != nil {
		return fmt.Errorf("unknown resource type %s: %w", resourceType, err)
	}

	// Initialize state manager
	stateManager := NewStateManager("")

	// Load existing state
	state, err := stateManager.LoadState(stateName)
	if err != nil {
		return fmt.Errorf("failed to load state: %w", err)
	}

	// Check if resource already exists in state
	if state.HasResource(resourceName) {
		existingResource, _ := state.GetResource(resourceName)
		return fmt.Errorf("resource %s already exists in state (type: %s, id: %s)",
			resourceName, existingResource.Type, existingResource.ID)
	}

	// Fetch resource details from API
	fmt.Printf("Fetching resource details from API...\n")
	endpoint := formDef.URLs.Base
	resp, err := apiClient.Get(endpoint, resourceID)
	if err != nil {
		return fmt.Errorf("failed to fetch resource: %w", err)
	}

	if resp.Error != "" {
		return fmt.Errorf("API error: %s", resp.Error)
	}

	// Extract resource fields from response
	fields := make(map[string]interface{})
	if data, ok := resp.Data.(map[string]interface{}); ok {
		// Filter fields to only include those defined in the form
		for fieldName, fieldDef := range formDef.EditFields {
			if value, exists := data[fieldName]; exists {
				// Skip read-only or system fields
				if !isImportableField(fieldDef) {
					continue
				}
				fields[fieldName] = value
			}
		}
	}

	// Lock state to prevent concurrent modifications
	if err := stateManager.LockState(stateName); err != nil {
		return fmt.Errorf("failed to lock state: %w", err)
	}
	defer stateManager.UnlockState(stateName)

	// Add resource to state
	state.AddResource(resourceName, StateResource{
		Type:      resourceType,
		ID:        resourceID,
		Name:      resourceName,
		Fields:    fields,
		Status:    "imported",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})

	// Save state
	if err := stateManager.SaveState(stateName, state); err != nil {
		return fmt.Errorf("failed to save state: %w", err)
	}

	fmt.Printf("\n✓ Successfully imported resource %s into state\n", resourceName)
	fmt.Printf("✓ State file: %s\n", stateManager.GetStatePath())

	// Generate YAML configuration if requested
	if generateConfig {
		fmt.Printf("\n# Generated YAML configuration:\n")
		fmt.Printf("---\n")
		fmt.Printf("resources:\n")
		fmt.Printf("  %s:\n", resourceName)
		fmt.Printf("    type: %s\n", resourceType)
		if len(fields) > 0 {
			fmt.Printf("    fields:\n")
			for fieldName, fieldValue := range fields {
				// Format value appropriately for YAML
				switch v := fieldValue.(type) {
				case string:
					if strings.Contains(v, "\n") || strings.Contains(v, ": ") {
						fmt.Printf("      %s: |\n", fieldName)
						lines := strings.Split(v, "\n")
						for _, line := range lines {
							fmt.Printf("        %s\n", line)
						}
					} else {
						fmt.Printf("      %s: \"%s\"\n", fieldName, v)
					}
				case bool:
					fmt.Printf("      %s: %v\n", fieldName, v)
				case nil:
					fmt.Printf("      %s: null\n", fieldName)
				default:
					fmt.Printf("      %s: %v\n", fieldName, v)
				}
			}
		}
	}

	return nil
}

// isImportableField checks if a field should be imported
func isImportableField(field parser.Field) bool {
	// Skip system fields and read-only fields
	skipFields := []string{"id", "created_at", "updated_at", "deleted_at"}
	for _, skip := range skipFields {
		if field.Code == skip {
			return false
		}
	}

	// Skip password fields
	if field.Type == "password" {
		return false
	}

	// Skip computed or derived fields (usually have specific validation rules)
	if strings.Contains(field.Validation, "readonly") {
		return false
	}

	return true
}

// boolToStatus converts a boolean to a status string
func boolToStatus(enabled bool) string {
	if enabled {
		return "Enabled"
	}
	return "Disabled"
}

// checkForExistingResource checks if a resource with the given name/hostname already exists
func checkForExistingResource(formDef *parser.FormDefinition, fields map[string]interface{}, apiClient *api.Client) (string, bool, error) {
	// Determine the key field to check (usually hostname, name, or code)
	keyField := ""
	keyValue := ""

	// Priority order for identifying fields
	checkFields := []string{"hostname", "name", "code", "title"}
	for _, field := range checkFields {
		if val, exists := fields[field]; exists && val != nil && val != "" {
			keyField = field
			keyValue = fmt.Sprintf("%v", val)
			break
		}
	}

	if keyField == "" {
		// No identifiable field to check
		return "", false, nil
	}

	// List existing resources with filter
	url := formDef.URLs.Base
	params := map[string]string{
		keyField: keyValue,
		"limit": "10",
	}

	response, err := apiClient.List(url, params)
	if err != nil {
		// If listing fails, we can't check for duplicates - proceed with caution
		return "", false, nil
	}

	// Check if we found an existing resource
	if response != nil && response.Data != nil {
		// Data can be either array or map depending on the endpoint
		switch data := response.Data.(type) {
		case []interface{}:
			// Array format
			if len(data) > 0 {
				if resource, ok := data[0].(map[string]interface{}); ok {
					if id, ok := resource["id"]; ok {
						return fmt.Sprintf("%v", id), true, nil
					}
				}
			}
		case map[string]interface{}:
			// Map format (ID as key)
			if len(data) > 0 {
				// Get the first key (ID)
				for idKey := range data {
					// The key itself is the ID
					return idKey, true, nil
				}
			}
		}
	}

	return "", false, nil
}

// shouldAutoImport determines if we should automatically import an existing resource
func shouldAutoImport(resourceName string, existingID string, state *StateFile, forceCreate bool) bool {
	// If force create is specified, don't auto-import
	if forceCreate {
		return false
	}

	// If resource is already in state with different ID, don't auto-import (conflict)
	if stateResource, exists := state.GetResource(resourceName); exists {
		if stateResource.ID != existingID {
			return false // Conflict - let user handle manually
		}
	}

	// Auto-import if not in state
	return true
}
