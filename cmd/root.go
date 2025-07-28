package cmd

import (
	"fmt"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/config"
	"rdb-cli/pkg/generator"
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

	// Load configuration immediately for command generation
	cfg = config.LoadConfig()

	// Generate dynamic commands eagerly
	generateDynamicCommands()

}


// generateDynamicCommands creates all commands eagerly
func generateDynamicCommands() {
	cfg.DebugPrintf("generateDynamicCommands called\n")

	// Check if config is valid (if not, skip dynamic generation)
	if cfg == nil {
		cfg.DebugPrintf("cfg is nil\n")
		return
	}

	if cfg.API.BearerToken == "" {
		cfg.DebugPrintf("Bearer token is empty\n")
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

