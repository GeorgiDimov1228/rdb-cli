package cmd

import (
	"fmt"
	"os"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/config"
	"rdb-cli/pkg/generator"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"

	"github.com/spf13/cobra"
)

var (
	cfg     *config.Config
	rootCmd = &cobra.Command{
		Use:   "rdb",
		Short: "RDB CLI - Command line interface for RDB resources",
		Long: `RDB CLI is a command line interface for managing RDB resources.
It dynamically generates commands from JSON form definitions.`,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return initializeApp(cmd)
		},
	}
)

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().String("output", "table", "Output format (table, json)")
	rootCmd.PersistentFlags().Bool("verbose", false, "Enable verbose output")
	rootCmd.PersistentFlags().Bool("debug", false, "Enable debug output")

	// Load configuration immediately for command generation
	cfg = config.LoadConfig()

	// Generate dynamic commands lazily instead of loading all forms upfront
	generateDynamicCommandsLazy()

}


// generateDynamicCommandsLazy creates lightweight stub commands that load forms on-demand
func generateDynamicCommandsLazy() {
	cfg.DebugPrintf("generateDynamicCommandsLazy called\n")

	// Check if config is valid (if not, skip dynamic generation)
	if cfg == nil {
		cfg.DebugPrintf("cfg is nil\n")
		return
	}

	if cfg.API.BearerToken == "" {
		cfg.DebugPrintf("Bearer token is empty\n")
		return
	}

	cfg.DebugPrintf("Config is valid, creating lazy command stubs\n")

	// Create lazy command stubs for the most common resources
	// These will only load their form definitions when accessed
	lazyResources := []string{
		"ssh_key", "vm", "client_vm", "database", "net", "vpc", 
		"user", "organization", "queue", "product", "domain",
	}

	for _, resourceName := range lazyResources {
		createLazyResourceCommand(rootCmd, resourceName)
	}
}

// createLazyResourceCommand creates a lightweight command stub that loads on-demand
func createLazyResourceCommand(parentCmd *cobra.Command, resourceName string) {
	cfg.DebugPrintf("Creating lazy command for resource: %s\n", resourceName)

	// Create a lightweight stub command
	resourceCmd := &cobra.Command{
		Use:   resourceName,
		Short: fmt.Sprintf("Manage %s resources", resourceName),
		Long:  fmt.Sprintf("Commands for managing %s resources. Subcommands are loaded on-demand.", resourceName),
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// This runs before any subcommand - load the actual resource commands here
			if len(cmd.Commands()) <= 1 { // Only placeholder commands exist
				cfg.DebugPrintf("Loading actual commands for resource: %s\n", resourceName)
				return loadResourceCommands(cmd, resourceName)
			}
			return initializeApp(cmd)
		},
	}

	// Add a placeholder list command that will trigger loading
	listCmd := &cobra.Command{
		Use:   "list",
		Short: fmt.Sprintf("List %s resources", resourceName),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Load the actual commands and execute list
			if err := loadResourceCommands(resourceCmd, resourceName); err != nil {
				return err
			}
			// Find the real list command and execute it
			for _, subCmd := range resourceCmd.Commands() {
				if subCmd.Use == "list" && subCmd != cmd {
					return subCmd.RunE(subCmd, args)
				}
			}
			return fmt.Errorf("list command not found for %s", resourceName)
		},
	}

	resourceCmd.AddCommand(listCmd)
	parentCmd.AddCommand(resourceCmd)
}

// loadResourceCommands loads the actual commands for a specific resource
func loadResourceCommands(resourceCmd *cobra.Command, resourceName string) error {
	cfg.DebugPrintf("Loading actual commands for resource: %s\n", resourceName)

	// Create API client with config
	apiClient := api.NewClientWithConfig(cfg.API.BaseURL, cfg.API.BearerToken, cfg)

	// Create RDB module
	rdbModule := rdb.NewModule(apiClient)

	// Only load the form definition for this specific resource
	formName := findFormNameForResource(resourceName)
	if formName == "" {
		return fmt.Errorf("form definition not found for resource: %s", resourceName)
	}

	formDef, err := loadSingleFormDefinition(formName)
	if err != nil {
		return fmt.Errorf("failed to load form definition for %s: %w", resourceName, err)
	}

	// Clear existing placeholder commands
	resourceCmd.ResetCommands()

	// Create command generator
	cmdGen := generator.NewCommandGenerator(rdbModule, apiClient)

	// Generate commands only for this resource
	return cmdGen.GenerateSingleResourceCommands(resourceCmd, formName, formDef)
}

// findFormNameForResource maps a resource name to its form definition file
func findFormNameForResource(resourceName string) string {
	// Common mappings of resource names to form names
	resourceToFormMap := map[string]string{
		"ssh_key":   "host_ssh_keys",
		"vm":        "host_vms", 
		"client_vm": "client_vms",
		"database":  "host_databases",
		"net":       "host_nets",
		"vpc":       "host_vpcs",
		"user":      "common_users",
		"organization": "common_organizations",
		"queue":     "host_queues",
		"product":   "sell_products",
		"domain":    "host_domains",
	}

	if formName, exists := resourceToFormMap[resourceName]; exists {
		return formName
	}

	// Fallback: try common patterns
	possibleForms := []string{
		"host_" + resourceName + "s",
		"common_" + resourceName + "s", 
		"client_" + resourceName + "s",
		resourceName + "s",
		resourceName,
	}

	for _, formName := range possibleForms {
		if formExists(formName) {
			return formName
		}
	}

	return ""
}

// formExists checks if a form definition file exists
func formExists(formName string) bool {
	paths := []string{
		"modules/rdb/rdb-host-resources/forms/" + formName + ".json",
		"modules/rdb/rdb-common-resources/forms/" + formName + ".json",
		"modules/rdb/rdb-sell-resources/forms/" + formName + ".json",
	}

	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			return true
		}
	}
	return false
}

// loadSingleFormDefinition loads a single form definition by name
func loadSingleFormDefinition(formName string) (*parser.FormDefinition, error) {
	paths := []string{
		"modules/rdb/rdb-host-resources/forms/" + formName + ".json",
		"modules/rdb/rdb-common-resources/forms/" + formName + ".json", 
		"modules/rdb/rdb-sell-resources/forms/" + formName + ".json",
	}

	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			return parser.LoadFormDefinition(path)
		}
	}

	return nil, fmt.Errorf("form definition file not found for: %s", formName)
}


func initializeApp(cmd *cobra.Command) error {
	// Check if debug flag is set and override config
	if debug, _ := cmd.Flags().GetBool("debug"); debug {
		cfg.Debug.Enabled = true
	}

	// Validate configuration
	if err := cfg.ValidateConfig(); err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}

	return nil
}

