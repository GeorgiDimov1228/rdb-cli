package interactive

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/parser"
)

// Prompter handles interactive field prompting
type Prompter struct {
	reader         *bufio.Reader
	optionsFetcher *OptionsFetcher
}

// NewPrompterWithClient creates a new interactive prompter with API client
func NewPrompterWithClient(client *api.Client) *Prompter {
	return &Prompter{
		reader:         bufio.NewReader(os.Stdin),
		optionsFetcher: NewOptionsFetcher(client),
	}
}

// PromptForFields prompts user for all required fields interactively
func (p *Prompter) PromptForFields(formDef *parser.FormDefinition) (map[string]interface{}, error) {
	fmt.Printf("=== Interactive %s Creation ===\n\n", formDef.Form.Title)

	data := make(map[string]interface{})

	// Get required fields and sort them
	requiredFields := p.getRequiredFields(formDef)

	// Prompt for each required field
	for i, field := range requiredFields {
		fmt.Printf("Field %d/%d: %s\n", i+1, len(requiredFields), field.Title)

		value, err := p.promptForFieldWithContext(field, formDef, data)
		if err != nil {
			return nil, fmt.Errorf("failed to get value for %s: %w", field.Code, err)
		}

		data[field.Code] = value
		fmt.Printf("✓ Set %s: %v\n\n", field.Code, value)
	}

	// Ask if user wants to add optional fields
	if p.askYesNo("Add optional fields?") {
		optionalFields := p.getOptionalFields(formDef)

		for _, field := range optionalFields {
			if p.askYesNo(fmt.Sprintf("Set %s (%s)?", field.Title, field.Code)) {
				value, err := p.promptForFieldWithContext(field, formDef, data)
				if err != nil {
					fmt.Printf("Warning: Failed to get value for %s: %v\n", field.Code, err)
					continue
				}
				data[field.Code] = value
				fmt.Printf("✓ Set %s: %v\n\n", field.Code, value)
			}
		}
	}

	// Show summary
	fmt.Printf("=== Summary ===\n")
	for key, value := range data {
		fmt.Printf("  %s: %v\n", key, value)
	}

	if !p.askYesNo("\nProceed with creation?") {
		return nil, fmt.Errorf("user cancelled creation")
	}

	return data, nil
}

// PromptForUpdateFields prompts user for fields to update interactively
func (p *Prompter) PromptForUpdateFields(formDef *parser.FormDefinition) (map[string]interface{}, error) {
	fmt.Printf("=== Interactive %s Update ===\n\n", formDef.Item.Title)

	data := make(map[string]interface{})

	// Get all edit fields and sort them
	allFields := make([]parser.Field, 0, len(formDef.EditFields))
	for _, field := range formDef.EditFields {
		allFields = append(allFields, field)
	}

	// Sort alphabetically by code for consistent experience
	sort.Slice(allFields, func(i, j int) bool {
		return allFields[i].Code < allFields[j].Code
	})

	// Prompt for each field the user wants to update
	fmt.Println("Select fields to update (you can skip fields you don't want to change):")
	fmt.Println()

	for _, field := range allFields {
		// Ask if user wants to update this field
		if p.askYesNo(fmt.Sprintf("Update %s (%s)?", field.Title, field.Code)) {
			value, err := p.promptForFieldWithContext(field, formDef, data)
			if err != nil {
				fmt.Printf("Warning: Failed to get value for %s: %v\n", field.Code, err)
				continue
			}
			data[field.Code] = value
			fmt.Printf("✓ Set %s: %v\n\n", field.Code, value)
		}
	}

	if len(data) == 0 {
		fmt.Println("No fields selected for update.")
		return nil, fmt.Errorf("no fields selected for update")
	}

	// Show summary
	fmt.Printf("=== Update Summary ===\n")
	for key, value := range data {
		fmt.Printf("  %s: %v\n", key, value)
	}

	if !p.askYesNo("\nProceed with update?") {
		return nil, fmt.Errorf("user cancelled update")
	}

	return data, nil
}

// PromptForActionFields prompts user for action fields interactively
func (p *Prompter) PromptForActionFields(action parser.Action) (map[string]interface{}, error) {
	if len(action.ActionFields) == 0 {
		// No fields to prompt for
		return make(map[string]interface{}), nil
	}

	fmt.Printf("=== Interactive %s Action ===\n\n", action.Title)

	data := make(map[string]interface{})

	// Convert ActionFields to a slice for sorting
	fields := make([]parser.Field, 0, len(action.ActionFields))
	for _, field := range action.ActionFields {
		fields = append(fields, field)
	}

	// Sort alphabetically by code for consistent experience
	sort.Slice(fields, func(i, j int) bool {
		return fields[i].Code < fields[j].Code
	})

	// Create a dummy form definition for context (actions don't have full form context)
	dummyFormDef := &parser.FormDefinition{
		EditFields: action.ActionFields,
	}

	// Prompt for each action field
	for i, field := range fields {
		// Determine if field is required
		isRequired := field.Validation == "required" || strings.Contains(field.Validation, "required")

		if isRequired {
			fmt.Printf("Field %d/%d: %s (required)\n", i+1, len(fields), field.Title)

			value, err := p.promptForFieldWithContext(field, dummyFormDef, data)
			if err != nil {
				return nil, fmt.Errorf("failed to get value for %s: %w", field.Code, err)
			}
			data[field.Code] = value
			fmt.Printf("✓ Set %s: %v\n\n", field.Code, value)
		} else {
			// Optional field - ask if user wants to set it
			if p.askYesNo(fmt.Sprintf("Set %s (%s)?", field.Title, field.Code)) {
				value, err := p.promptForFieldWithContext(field, dummyFormDef, data)
				if err != nil {
					fmt.Printf("Warning: Failed to get value for %s: %v\n", field.Code, err)
					continue
				}
				data[field.Code] = value
				fmt.Printf("✓ Set %s: %v\n\n", field.Code, value)
			}
		}
	}

	// Show summary if there are fields
	if len(data) > 0 {
		fmt.Printf("=== Action Parameters Summary ===\n")
		for key, value := range data {
			fmt.Printf("  %s: %v\n", key, value)
		}
		fmt.Println()
	} else {
		fmt.Println("No action parameters set.")
	}

	if !p.askYesNo(fmt.Sprintf("Proceed with %s action?", action.Title)) {
		return nil, fmt.Errorf("user cancelled action")
	}

	return data, nil
}

// promptForField prompts for a single field value
func (p *Prompter) promptForField(field parser.Field) (interface{}, error) {
	switch field.Type {
	case "checkbox":
		return p.promptForCheckbox(field)
	case "text", "textarea", "email", "url":
		return p.promptForText(field)
	case "number":
		return p.promptForNumber(field)
	case "select", "dependentselect":
		return p.promptForSelect(field)
	default:
		return p.promptForText(field)
	}
}

// promptForFieldWithContext prompts for a single field value with form context for dependent fields
func (p *Prompter) promptForFieldWithContext(field parser.Field, formDef *parser.FormDefinition, existingData map[string]interface{}) (interface{}, error) {
	switch field.Type {
	case "checkbox":
		return p.promptForCheckbox(field)
	case "text", "textarea", "email", "url":
		return p.promptForText(field)
	case "number":
		return p.promptForNumber(field)
	case "select", "dependentselect":
		return p.promptForSelectWithContext(field, formDef, existingData)
	default:
		return p.promptForText(field)
	}
}
