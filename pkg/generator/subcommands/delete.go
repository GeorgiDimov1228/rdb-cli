package subcommands

import (
	"fmt"
	"strings"

	"rdb-cli/pkg/parser"

	"github.com/spf13/cobra"
)

// DeleteGenerator handles delete command generation
type DeleteGenerator struct {
	*BaseGenerator
}

// NewDeleteGenerator creates a new delete command generator
func NewDeleteGenerator(baseGen *BaseGenerator) *DeleteGenerator {
	return &DeleteGenerator{
		BaseGenerator: baseGen,
	}
}

// AddSubcommand adds a delete command for a resource
func (g *DeleteGenerator) AddSubcommand(parentCmd *cobra.Command, formName string, formDef *parser.FormDefinition) {
	// Check if there's a custom delete action with api_function
	// If so, skip the standard delete command (ActionsGenerator will handle it)
	actions := formDef.GetActions()
	if deleteAction, exists := actions["delete"]; exists && deleteAction.APIFunction != "" {
		// Custom delete action exists, skip standard delete command
		return
	}

	deleteCmd := &cobra.Command{
		Use:   "delete <id>",
		Short: fmt.Sprintf("Delete %s (Admin only)", formDef.Item.Title),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := args[0]

			// Ask for confirmation unless --force is used
			if force, _ := cmd.Flags().GetBool("force"); !force {
				fmt.Printf("Are you sure you want to delete %s %s? (y/N): ", formDef.Item.Title, id)
				var response string
				fmt.Scanln(&response)
				if strings.ToLower(response) != "y" && strings.ToLower(response) != "yes" {
					fmt.Println("Deletion cancelled")
					return nil
				}
			}

			endpoint := g.Module.GetAPIEndpoint(formName)
			response, err := g.APIClient.Delete(endpoint, id)
			if err != nil {
				return fmt.Errorf("failed to delete %s: %w", formDef.Item.Title, err)
			}

			// Check if API returned an error in the response
			if response != nil && response.Error != "" {
				return fmt.Errorf("API error: %s", response.Error)
			}

			// Use the message from the API response if available, otherwise use default message
			if response != nil && response.Message != "" {
				fmt.Printf("%s\n", response.Message)
			} else {
				fmt.Printf("Successfully deleted %s %s\n", formDef.Item.Title, id)
			}
			return nil
		},
	}

	deleteCmd.Flags().Bool("force", false, "Force deletion without confirmation")
	parentCmd.AddCommand(deleteCmd)
}
