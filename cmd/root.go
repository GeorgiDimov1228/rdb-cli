package cmd

import (
	"fmt"
	"os"
	"strings"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/config"
	"rdb-cli/pkg/generator"
	"rdb-cli/pkg/iac"
	"rdb-cli/pkg/modules/rdb"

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
	rootCmd.PersistentFlags().Bool("all", false, "Show all resources regardless of user permissions")

	// Load configuration immediately for command generation
	cfg = config.LoadConfig()

	// Generate dynamic commands eagerly
	generateDynamicCommands()

}


// generateDynamicCommands creates all commands eagerly
func generateDynamicCommands() {
	cfg.DebugPrintf("generateDynamicCommands called\n")

	// Check for --all flag in command line arguments
	for _, arg := range os.Args {
		if strings.Contains(arg, "--all") {
			cfg.MenuFilter.Enabled = false
			break
		}
	}

	// Check if config is valid (if not, skip dynamic generation)
	if cfg == nil {
		cfg.DebugPrintf("cfg is nil\n")
		return
	}

	if cfg.API.BearerToken == "" {
		return
	}

	cfg.DebugPrintf("Config is valid, generating all commands\n")

	// Create API client with config
	apiClient := api.NewClientWithConfig(cfg.API.BaseURL, cfg.API.BearerToken, cfg)

	// Create RDB module
	rdbModule := rdb.NewModule(apiClient)

	// Create command generator
	cmdGen := generator.NewCommandGenerator(rdbModule, apiClient)

	// Generate all commands
	if err := cmdGen.GenerateCommands(rootCmd); err != nil {
		cfg.DebugPrintf("Failed to generate commands: %v\n", err)
	}

	// Add IaC commands
	moduleAdapter := iac.NewModuleAdapter(rdbModule)
	iac.AddIaCCommands(rootCmd, apiClient, moduleAdapter)
}

func initializeApp(cmd *cobra.Command) error {
	// Check if debug flag is set and override config
	if debug, _ := cmd.Flags().GetBool("debug"); debug {
		cfg.Debug.Enabled = true
	}

	// Check if all flag is set and override config
	if showAll, _ := cmd.Flags().GetBool("all"); showAll {
		cfg.MenuFilter.Enabled = false
	}

	// Validate configuration
	if err := cfg.ValidateConfig(); err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}

	return nil
}

