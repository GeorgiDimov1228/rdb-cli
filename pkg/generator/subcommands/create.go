package subcommands

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/formatter"
	"rdb-cli/pkg/interactive"
	"rdb-cli/pkg/parser"
	"rdb-cli/pkg/validation"
)

// CreateGenerator handles create command generation
type CreateGenerator struct {
	*BaseGenerator
}

// NewCreateGenerator creates a new create command generator
func NewCreateGenerator(baseGen *BaseGenerator) *CreateGenerator {
	return &CreateGenerator{
		BaseGenerator: baseGen,
	}
}

// AddSubcommand adds a create command for a resource
func (g *CreateGenerator) AddSubcommand(parentCmd *cobra.Command, formName string, formDef *parser.FormDefinition) {
	// Count required fields for help text
	requiredCount := 0
	for _, field := range formDef.EditFields {
		if field.Validation == "required" || strings.Contains(field.Validation, "required") {
			requiredCount++
		}
	}
	
	longDesc := fmt.Sprintf("Create a new %s.\n\n", formDef.Item.Title)
	if requiredCount > 0 {
		longDesc += fmt.Sprintf("Required fields: %d\n", requiredCount)
		longDesc += "Optional fields: " + fmt.Sprintf("%d", len(formDef.EditFields)-requiredCount) + "\n\n"
	}
	longDesc += "Examples:\n"
	longDesc += fmt.Sprintf("  # Interactive creation (guided prompts)\n")
	longDesc += fmt.Sprintf("  rdb %s create --interactive\n\n", strings.Replace(parentCmd.CommandPath(), "rdb ", "", 1))
	if requiredCount > 0 && requiredCount <= 3 {
		// Show example with required fields
		longDesc += fmt.Sprintf("  # Create with required fields\n")
		longDesc += fmt.Sprintf("  rdb %s create", strings.Replace(parentCmd.CommandPath(), "rdb ", "", 1))
		
		// Add up to 3 required fields as examples
		count := 0
		for _, field := range formDef.EditFields {
			if count >= 3 { break }
			if field.Validation == "required" || strings.Contains(field.Validation, "required") {
				if field.Type == "checkbox" {
					longDesc += fmt.Sprintf(" --%s", field.Code)
				} else {
					longDesc += fmt.Sprintf(" --%s <value>", field.Code)
				}
				count++
			}
		}
		longDesc += "\n"
	}
	
	createCmd := &cobra.Command{
		Use:   "create",
		Short: fmt.Sprintf("Create a new %s", formDef.Item.Title),
		Long:  longDesc,
		RunE: func(cmd *cobra.Command, args []string) error {
			var data map[string]interface{}
			var err error

			// Check if interactive mode is enabled
			isInteractive, _ := cmd.Flags().GetBool("interactive")

			if isInteractive {
				// Use interactive prompting
				prompter := interactive.NewPrompterWithClient(g.APIClient)
				data, err = prompter.PromptForFields(formDef)
				if err != nil {
					return fmt.Errorf("interactive prompting failed: %w", err)
				}
			} else {
				// Use traditional flag-based approach
				data = make(map[string]interface{})

				// Collect data from flags
				for code, field := range formDef.EditFields {
					switch field.Type {
					case "text", "textarea", "email", "url":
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
					case "select", "dependentselect":
						if value, _ := cmd.Flags().GetString(code); value != "" {
							data[code] = value
						}
					}
				}
			}

			// Validate data using form definition
			validator := validation.NewValidator(formDef)
			result := validator.ValidateCreateData(data)

			if !result.Valid {
				return fmt.Errorf("validation failed:\n%s", result.Error())
			}

			endpoint := g.Module.GetAPIEndpoint(formName)
			resp, err := g.APIClient.Create(endpoint, data)
			if err != nil {
				return fmt.Errorf("failed to create %s: %w", formDef.Item.Title, err)
			}

			// Use the message from the API response if available, otherwise use default message
			if resp != nil && resp.Message != "" {
				fmt.Printf("%s\n", resp.Message)
			} else {
				fmt.Printf("Successfully created %s\n", formDef.Item.Title)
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

	// Add interactive flag
	createCmd.Flags().Bool("interactive", false, "Use interactive prompting for field values")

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
		
		// Determine if this field is required
		isRequired := field.Validation == "required" || strings.Contains(field.Validation, "required")
		
		// Create description with required indicator
		description := field.Title
		if isRequired {
			description += " (required)"
		}
		
		switch field.Type {
		case "text", "textarea", "email", "url":
			createCmd.Flags().String(code, "", description)
		case "number":
			createCmd.Flags().Int(code, 0, description)
		case "checkbox":
			createCmd.Flags().Bool(code, false, description)
		case "select", "dependentselect":
			createCmd.Flags().String(code, "", description)
		}
	}
	
	// Mark required fields as required (only if not using interactive mode)
	// Check if --interactive flag is present in os.Args
	isInteractiveMode := false
	for _, arg := range os.Args {
		if arg == "--interactive" {
			isInteractiveMode = true
			break
		}
	}
	
	// Mark required fields only if not using interactive mode
	if !isInteractiveMode {
		for _, code := range fieldCodes {
			field := formDef.EditFields[code]
			if field.Validation == "required" || strings.Contains(field.Validation, "required") {
				createCmd.MarkFlagRequired(code)
			}
		}
	}

	parentCmd.AddCommand(createCmd)
}