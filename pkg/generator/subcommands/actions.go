package subcommands

import (
	"fmt"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/interactive"
	"rdb-cli/pkg/parser"
)

// ActionsGenerator handles action command generation
type ActionsGenerator struct {
	*BaseGenerator
}

// NewActionsGenerator creates a new action command generator
func NewActionsGenerator(baseGen *BaseGenerator) *ActionsGenerator {
	return &ActionsGenerator{
		BaseGenerator: baseGen,
	}
}

// AddSubcommand adds action commands for a resource
func (g *ActionsGenerator) AddSubcommand(parentCmd *cobra.Command, formName string, formDef *parser.FormDefinition) {
	for actionCode, action := range formDef.GetActions() {
		// Skip form-type actions for now
		if action.Type == "form" {
			continue
		}

		actionCmd := &cobra.Command{
			Use:   fmt.Sprintf("%s <id>", actionCode),
			Short: action.Title,
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				id := args[0]
				var data map[string]interface{}
				var err error

				// Check if interactive mode is enabled
				isInteractive, _ := cmd.Flags().GetBool("interactive")

				if isInteractive && len(action.ActionFields) > 0 {
					// Use interactive prompting
					prompter := interactive.NewPrompterWithClient(g.APIClient)
					data, err = prompter.PromptForActionFields(action)
					if err != nil {
						return fmt.Errorf("interactive prompting failed: %w", err)
					}
				} else {
					// Use traditional flag-based approach
					data = make(map[string]interface{})

					// Collect data from action field flags
					for code, field := range action.ActionFields {
						switch field.Type {
						case "text", "textarea", "email", "url", "select", "dependentselect":
							if value, _ := cmd.Flags().GetString(code); value != "" {
								data[code] = value
							}
						case "number":
							if value, _ := cmd.Flags().GetInt(code); value != 0 {
								data[code] = value
							}
						case "checkbox":
							if value, _ := cmd.Flags().GetBool(code); value {
								data[code] = true
							}
						}
					}
				}

				// Handle confirmation for confirm_api type actions
				if action.Type == "confirm_api" && action.ConfirmString != "" {
					fmt.Printf("Type '%s' to confirm %s for %s %s: ",
						action.ConfirmString, action.Title, formDef.Item.Title, id)
					var response string
					fmt.Scanln(&response)
					if response != action.ConfirmString {
						fmt.Println("Action cancelled")
						return nil
					}
				}

				endpoint := g.Module.GetAPIEndpoint(formName)

				// Check if action has specific API function
				if action.APIFunction != "" {
					// Use specific API function endpoint (like UI does)
					specificEndpoint := fmt.Sprintf("%s/%s/%s", endpoint, id, action.APIFunction)
					_, err := g.APIClient.PostRequest(specificEndpoint, data)
					if err != nil {
						return fmt.Errorf("failed to %s %s: %w", action.Title, formDef.Item.Title, err)
					}
				} else {
					// Fall back to generic actions endpoint
					_, err := g.APIClient.Action(endpoint, id, actionCode, data)
					if err != nil {
						return fmt.Errorf("failed to %s %s: %w", action.Title, formDef.Item.Title, err)
					}
				}

				fmt.Printf("Successfully executed %s for %s %s\n", action.Title, formDef.Item.Title, id)
				return nil
			},
		}

		// Add interactive flag if action has fields
		if len(action.ActionFields) > 0 {
			actionCmd.Flags().Bool("interactive", false, "Use interactive prompting for field values")
		}

		// Add flags based on action fields
		for code, field := range action.ActionFields {
			switch field.Type {
			case "text", "textarea", "email", "url":
				actionCmd.Flags().String(code, "", field.Title)
			case "number":
				actionCmd.Flags().Int(code, 0, field.Title)
			case "checkbox":
				actionCmd.Flags().Bool(code, false, field.Title)
			case "select", "dependentselect":
				actionCmd.Flags().String(code, "", field.Title)
			}
		}

		parentCmd.AddCommand(actionCmd)
	}
}