package subcommands

import (
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/formatter"
	"rdb-cli/pkg/interactive"
	"rdb-cli/pkg/parser"
	"rdb-cli/pkg/validation"
)

// UpdateGenerator handles update command generation
type UpdateGenerator struct {
	*BaseGenerator
}

// NewUpdateGenerator creates a new update command generator
func NewUpdateGenerator(baseGen *BaseGenerator) *UpdateGenerator {
	return &UpdateGenerator{
		BaseGenerator: baseGen,
	}
}

// AddSubcommand adds an update command for a resource
func (g *UpdateGenerator) AddSubcommand(parentCmd *cobra.Command, formName string, formDef *parser.FormDefinition) {
	updateCmd := &cobra.Command{
		Use:   "update <id>",
		Short: fmt.Sprintf("Update %s", formDef.Item.Title),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := args[0]
			var data map[string]interface{}
			var err error

			// Check if interactive mode is enabled
			isInteractive, _ := cmd.Flags().GetBool("interactive")

			if isInteractive {
				// Use interactive prompting
				prompter := interactive.NewPrompterWithClient(g.APIClient)
				data, err = prompter.PromptForUpdateFields(formDef)
				if err != nil {
					return fmt.Errorf("interactive prompting failed: %w", err)
				}
			} else {
				// Use traditional flag-based approach
				data = make(map[string]interface{})

				// Collect data from flags
				for code, field := range formDef.EditFields {
					switch field.Type {
					case "text", "textarea", "email", "url", "number":
						if value, _ := cmd.Flags().GetString(code); value != "" {
							data[code] = value
						}
					case "checkbox":
						if cmd.Flags().Changed(code) {
							value, _ := cmd.Flags().GetBool(code)
							data[code] = value
						}
					case "select", "dependentselect":
						if value, _ := cmd.Flags().GetString(code); value != "" {
							data[code] = value
						}
					}
				}

				if len(data) == 0 {
					return fmt.Errorf("no fields to update")
				}
			}

			// Validate data using form definition
			validator := validation.NewValidator(formDef)
			result := validator.ValidateUpdateData(data)

			if !result.Valid {
				return fmt.Errorf("validation failed:\n%s", result.Error())
			}

			endpoint := g.Module.GetAPIEndpoint(formName)
			resp, err := g.APIClient.Update(endpoint, id, data)
			if err != nil {
				return fmt.Errorf("failed to update %s: %w", formDef.Item.Title, err)
			}

			// Use the message from the API response if available, otherwise use default message
			if resp != nil && resp.Message != "" {
				fmt.Printf("%s\n", resp.Message)
			} else {
				fmt.Printf("Successfully updated %s\n", formDef.Item.Title)
			}
			if resp.Data != nil {
				output, _ := cmd.Flags().GetString("output")
				format, err := formatter.ValidateFormat(output)
				if err != nil {
					return err
				}
				return formatter.FormatSingle(resp, formDef, format)
			}

			return nil
		},
	}

	// Add flags based on edit fields (sorted alphabetically)
	// Sort field codes alphabetically for better organization
	fieldCodes := make([]string, 0, len(formDef.EditFields))
	for code := range formDef.EditFields {
		fieldCodes = append(fieldCodes, code)
	}
	sort.Strings(fieldCodes)
	
	// Add flags in alphabetical order
	for _, code := range fieldCodes {
		field := formDef.EditFields[code]
		
		// Determine if this field is required for creates (informational only)
		isRequired := field.Validation == "required" || strings.Contains(field.Validation, "required")
		
		// Create description with required indicator (for user info)
		description := field.Title
		if isRequired {
			description += " (required for create)"
		}
		
		switch field.Type {
		case "text", "textarea", "email", "url", "number":
			updateCmd.Flags().String(code, "", description)
		case "checkbox":
			updateCmd.Flags().Bool(code, false, description)
		case "select", "dependentselect":
			updateCmd.Flags().String(code, "", description)
		}
	}

	// Add interactive flag
	updateCmd.Flags().Bool("interactive", false, "Use interactive prompting for field values")

	parentCmd.AddCommand(updateCmd)
}