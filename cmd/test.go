package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/config"
)

var testCmd = &cobra.Command{
	Use:   "test",
	Short: "Test command to check form loading",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.LoadConfig()
		apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
		rdbModule := rdb.NewModule(apiClient)
		
		if err := rdbModule.LoadFormDefinitions(); err != nil {
			return fmt.Errorf("failed to load form definitions: %w", err)
		}
		
		names := rdbModule.GetResourceNames()
		fmt.Printf("Loaded %d resources\n", len(names))
		
		for i, name := range names {
			if i < 10 {
				fmt.Printf("- %s\n", name)
			}
		}
		
		if len(names) > 10 {
			fmt.Printf("... and %d more\n", len(names)-10)
		}
		
		return nil
	},
}

func init() {
	rootCmd.AddCommand(testCmd)
}