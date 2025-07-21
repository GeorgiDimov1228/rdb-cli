package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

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

	// Generate dynamic commands now (if config is available)
	generateDynamicCommands()

}

// generateDynamicCommands generates commands from form definitions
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

	cfg.DebugPrintf("Config is valid, proceeding with generation\n")

	// Check if we've already generated dynamic commands
	hasVmCommand := false
	for _, existingCmd := range rootCmd.Commands() {
		if existingCmd.Use == "vm" {
			hasVmCommand = true
			break
		}
	}

	if !hasVmCommand {
		cfg.DebugPrintf("No VM command found, generating dynamic commands\n")

		// Create API client with config
		apiClient := api.NewClientWithConfig(cfg.API.BaseURL, cfg.API.BearerToken, cfg)

		// Create RDB module
		rdbModule := rdb.NewModule(apiClient)

		// Create command generator
		cmdGen := generator.NewCommandGenerator(rdbModule, apiClient)

		// Generate commands
		cfg.DebugPrintf("Calling GenerateCommands\n")
		if err := cmdGen.GenerateCommands(rootCmd); err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: Failed to generate dynamic commands: %v\n", err)
		} else {
			cfg.DebugPrintf("Successfully generated dynamic commands\n")
		}
	} else {
		cfg.DebugPrintf("VM command already exists, skipping generation\n")
	}
}


func generateCommands() error {
	// Validate configuration
	if err := cfg.ValidateConfig(); err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}

	// Create API client with config
	apiClient := api.NewClientWithConfig(cfg.API.BaseURL, cfg.API.BearerToken, cfg)

	// Create RDB module
	rdbModule := rdb.NewModule(apiClient)

	// Create command generator
	cmdGen := generator.NewCommandGenerator(rdbModule, apiClient)

	// Generate commands
	return cmdGen.GenerateCommands(rootCmd)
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

// executeAPICall makes an actual API call and formats the output
func executeAPICall(endpoint, params, resourceName string) error {
	// Create API client with current config
	apiClient := api.NewClientWithConfig(cfg.API.BaseURL, cfg.API.BearerToken, cfg)

	// Build the full URL exactly like the browser does
	fullURL := endpoint
	if params != "" {
		fullURL += "?" + params
	}

	// Make a raw HTTP GET request (like the browser)
	resp, err := makeRawAPICall(apiClient, fullURL)
	if err != nil {
		return fmt.Errorf("API call failed: %w", err)
	}

	// Use config output format for now (we'll improve this later)
	outputFormat := cfg.Output.Format

	// Format output based on requested format
	if outputFormat == "json" {
		// Pretty print JSON
		prettyJSON, err := json.MarshalIndent(resp, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to format JSON: %w", err)
		}
		fmt.Println(string(prettyJSON))
	} else {
		// Table format - simple for now
		fmt.Printf("=== %s ===\n", resourceName)

		// The response might have different structures, let's handle common ones
		if data, ok := resp["data"].([]interface{}); ok {
			fmt.Printf("Total items: %d\n", len(data))

			// Show first few items
			for i, item := range data {
				if i >= 5 {
					fmt.Printf("... and %d more items\n", len(data)-5)
					break
				}

				// Try to show name and id fields
				if itemMap, ok := item.(map[string]interface{}); ok {
					if name, ok := itemMap["name"].(string); ok {
						if id, ok := itemMap["id"]; ok {
							fmt.Printf("- %s (ID: %v)\n", name, id)
						} else {
							fmt.Printf("- %s\n", name)
						}
					} else if id, ok := itemMap["id"]; ok {
						fmt.Printf("- ID: %v\n", id)
					} else {
						fmt.Printf("- %v\n", item)
					}
				} else {
					fmt.Printf("- %v\n", item)
				}
			}
		} else {
			// If it's not a data array, just show the raw response
			fmt.Printf("Response: %v\n", resp)
		}
	}

	return nil
}

// makeRawAPICall makes a direct HTTP GET request (like the browser does)
func makeRawAPICall(apiClient *api.Client, endpoint string) (map[string]interface{}, error) {
	// Build the full URL
	fullURL := apiClient.BaseURL + endpoint

	// Create the HTTP request
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add authentication headers (same as browser)
	req.Header.Set("Authorization", "Bearer "+apiClient.BearerToken)
	req.Header.Set("Accept", "application/json")

	// Make the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Check status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d", resp.StatusCode)
	}

	// Parse the JSON response
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}
