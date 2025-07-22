package interactive

import (
	"bufio"
	"fmt"
	"os"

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
