package interactive

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/parser"
)

// Prompter handles interactive field prompting
type Prompter struct {
	reader         *bufio.Reader
	optionsFetcher *OptionsFetcher
}

// NewPrompter creates a new interactive prompter without API integration
// Note: This will not be able to fetch options for select fields
func NewPrompter() *Prompter {
	return &Prompter{
		reader: bufio.NewReader(os.Stdin),
	}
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

// promptForText prompts for text input
func (p *Prompter) promptForText(field parser.Field) (string, error) {
	example := p.getFieldExample(field)
	prompt := fmt.Sprintf("Enter %s", strings.ToLower(field.Title))
	if example != "" {
		prompt += fmt.Sprintf(" (e.g., %s)", example)
	}
	prompt += ": "

	for {
		fmt.Print(prompt)
		input, err := p.reader.ReadString('\n')
		if err != nil {
			return "", fmt.Errorf("failed to read input: %w", err)
		}

		input = strings.TrimSpace(input)
		if input == "" {
			fmt.Println("This field is required. Please enter a value.")
			continue
		}

		return input, nil
	}
}

// promptForNumber prompts for numeric input
func (p *Prompter) promptForNumber(field parser.Field) (string, error) {
	example := p.getFieldExample(field)
	prompt := fmt.Sprintf("Enter %s", strings.ToLower(field.Title))
	if example != "" {
		prompt += fmt.Sprintf(" (e.g., %s)", example)
	}
	prompt += ": "

	for {
		fmt.Print(prompt)
		input, err := p.reader.ReadString('\n')
		if err != nil {
			return "", fmt.Errorf("failed to read input: %w", err)
		}

		input = strings.TrimSpace(input)
		if input == "" {
			fmt.Println("This field is required. Please enter a value.")
			continue
		}

		// Validate it's a number
		if _, err := strconv.ParseFloat(input, 64); err != nil {
			fmt.Println("Please enter a valid number.")
			continue
		}

		return input, nil
	}
}

// promptForCheckbox prompts for boolean input
func (p *Prompter) promptForCheckbox(field parser.Field) (bool, error) {
	prompt := fmt.Sprintf("Enable %s? [y/N]: ", strings.ToLower(field.Title))

	for {
		fmt.Print(prompt)
		input, err := p.reader.ReadString('\n')
		if err != nil {
			return false, fmt.Errorf("failed to read input: %w", err)
		}

		input = strings.TrimSpace(strings.ToLower(input))

		switch input {
		case "", "n", "no":
			return false, nil
		case "y", "yes":
			return true, nil
		default:
			fmt.Println("Please enter 'y' for yes or 'n' for no.")
		}
	}
}

// promptForSelect prompts for select input with options
func (p *Prompter) promptForSelect(field parser.Field) (string, error) {
	// Try to fetch options if we have an options fetcher
	if p.optionsFetcher != nil {
		if options, err := p.optionsFetcher.FetchOptions(field); err == nil && len(options) > 0 {
			return p.promptWithOptions(field, options)
		} else if err != nil {
			fmt.Printf("Note: Could not fetch options for %s (%v)\n", field.Title, err)
		}
	}

	// Fallback to simple text input
	return p.promptForText(field)
}

// promptForSelectWithContext prompts for select input with context for dependent fields
func (p *Prompter) promptForSelectWithContext(field parser.Field, formDef *parser.FormDefinition, existingData map[string]interface{}) (string, error) {
	// Try to fetch options if we have an options fetcher
	if p.optionsFetcher != nil {
		var options []Option
		var err error

		// For dependent fields, try to find the parent field info and call API with parent values
		if field.Type == "dependentselect" {
			options, err = p.fetchDependentOptions(field, formDef, existingData)
		} else {
			options, err = p.optionsFetcher.FetchOptions(field)
		}

		if err == nil && len(options) > 0 {
			return p.promptWithOptions(field, options)
		} else if err != nil {
			fmt.Printf("Note: Could not fetch options for %s (%v)\n", field.Title, err)
		}
	}

	// Fallback to simple text input
	return p.promptForText(field)
}

// promptWithOptions prompts user to select from a list of options
func (p *Prompter) promptWithOptions(field parser.Field, options []Option) (string, error) {
	fmt.Printf("Available options for %s:\n", field.Title)

	// Display options with numbers
	for i, option := range options {
		if option.Code != "" && option.Code != option.ID {
			fmt.Printf("  %d) %s (ID: %s, Code: %s)\n", i+1, option.Name, option.ID, option.Code)
		} else {
			fmt.Printf("  %d) %s (ID: %s)\n", i+1, option.Name, option.ID)
		}
	}

	fmt.Printf("\nYou can enter:\n")
	fmt.Printf("  - Option number (1-%d)\n", len(options))
	fmt.Printf("  - Option ID or Code directly\n")
	fmt.Printf("  - Option name (partial matching supported)\n")

	prompt := fmt.Sprintf("Select %s: ", strings.ToLower(field.Title))

	for {
		fmt.Print(prompt)
		input, err := p.reader.ReadString('\n')
		if err != nil {
			return "", fmt.Errorf("failed to read input: %w", err)
		}

		input = strings.TrimSpace(input)
		if input == "" {
			fmt.Println("This field is required. Please enter a value.")
			continue
		}

		// Try to resolve the input to an option
		selectedOption := p.resolveOption(input, options)
		if selectedOption == nil {
			fmt.Printf("Invalid selection '%s'. Please try again.\n", input)
			continue
		}

		// Return the ID or Code (prefer code if available)
		if selectedOption.Code != "" {
			fmt.Printf("Selected: %s\n", selectedOption.Name)
			return selectedOption.Code, nil
		}

		fmt.Printf("Selected: %s\n", selectedOption.Name)
		return selectedOption.ID, nil
	}
}

// resolveOption tries to resolve user input to a specific option
func (p *Prompter) resolveOption(input string, options []Option) *Option {
	if p.optionsFetcher != nil {
		return p.optionsFetcher.resolveUserInput(input, options)
	}

	// If no options fetcher, return nil - shouldn't happen in normal operation
	return nil
}

// fetchDependentOptions fetches options for a dependent field by finding the parent field configuration
func (p *Prompter) fetchDependentOptions(field parser.Field, formDef *parser.FormDefinition, existingData map[string]interface{}) ([]Option, error) {
	// Find parent field that has dependent configuration for this field
	for _, parentField := range formDef.EditFields {
		// Check if this parent field has dependent info pointing to our field
		if parentField.DependentCode == field.Code || parentField.DependentCode2 == field.Code {
			// We found the parent field, now make the API call with parent value
			var dependentFunction, dependentHelper string

			if parentField.DependentCode == field.Code {
				dependentFunction = parentField.DependentFunction
				dependentHelper = parentField.DependentHelper
			} else if parentField.DependentCode2 == field.Code {
				dependentFunction = parentField.DependentFunction2
				dependentHelper = parentField.DependentHelper2
			}

			if dependentFunction != "" && dependentHelper != "" {
				// Get parent field value from existing data
				parentValue, exists := existingData[parentField.Code]
				if !exists {
					return nil, fmt.Errorf("parent field %s not set yet", parentField.Code)
				}

				// Make API call with parent value as parameter
				return p.fetchDependentOptionsFromAPI(dependentFunction, dependentHelper, parentField.Code, fmt.Sprintf("%v", parentValue))
			}
		}
	}

	return nil, fmt.Errorf("no parent field configuration found for dependent field %s", field.Code)
}

// fetchDependentOptionsFromAPI makes API call for dependent options
func (p *Prompter) fetchDependentOptionsFromAPI(initFunction, initHelper, parentFieldCode, parentValue string) ([]Option, error) {
	endpoint := p.buildDependentEndpoint(initFunction, initHelper)
	if endpoint == "" {
		return nil, fmt.Errorf("could not determine endpoint for function %s, helper %s", initFunction, initHelper)
	}

	// Add parent field value as parameter
	params := map[string]string{
		"limit":         "0",
		"raw":           "1",
		parentFieldCode: parentValue,
	}

	resp, err := p.optionsFetcher.client.List(endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch dependent options from %s: %w", endpoint, err)
	}

	return p.optionsFetcher.parseAPIResponse(resp.Data)
}

// buildDependentEndpoint builds API endpoint for dependent options
func (p *Prompter) buildDependentEndpoint(initFunction, initHelper string) string {
	// Map init_helper to base path
	var basePath string
	switch initHelper {
	case "host":
		basePath = "/host"
	case "common":
		basePath = "/common"
	case "sell":
		basePath = "/sell"
	default:
		return ""
	}

	// Extract resource name from init_function
	resourceName := p.extractDependentResourceName(initFunction)
	if resourceName == "" {
		return ""
	}

	return basePath + "/" + resourceName
}

// extractDependentResourceName extracts resource name from dependent init_function
func (p *Prompter) extractDependentResourceName(initFunction string) string {
	// Remove "load" prefix and "Options" suffix
	if !strings.HasPrefix(initFunction, "load") || !strings.HasSuffix(initFunction, "Options") {
		return ""
	}

	// Extract middle part: loadDcOptions -> Dc -> dcs
	middle := strings.TrimPrefix(initFunction, "load")
	middle = strings.TrimSuffix(middle, "Options")

	// Convert CamelCase to snake_case and make plural
	snakeCased := p.camelToSnake(middle)

	// Make plural - improved pluralization rules
	if strings.HasSuffix(snakeCased, "y") && !strings.HasSuffix(snakeCased, "ey") {
		return strings.TrimSuffix(snakeCased, "y") + "ies"
	} else if strings.HasSuffix(snakeCased, "s") || strings.HasSuffix(snakeCased, "x") || strings.HasSuffix(snakeCased, "ch") || strings.HasSuffix(snakeCased, "sh") {
		return snakeCased + "es"
	} else {
		return snakeCased + "s"
	}
}

// camelToSnake converts CamelCase to snake_case
func (p *Prompter) camelToSnake(str string) string {
	var result []rune

	for i, r := range str {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result = append(result, '_')
		}
		result = append(result, r)
	}

	return strings.ToLower(string(result))
}

// askYesNo prompts for a yes/no question
func (p *Prompter) askYesNo(question string) bool {
	for {
		fmt.Printf("%s [y/N]: ", question)
		input, err := p.reader.ReadString('\n')
		if err != nil {
			return false
		}

		input = strings.TrimSpace(strings.ToLower(input))

		switch input {
		case "", "n", "no":
			return false
		case "y", "yes":
			return true
		default:
			fmt.Println("Please enter 'y' for yes or 'n' for no.")
		}
	}
}

// getRequiredFields returns sorted list of required fields
func (p *Prompter) getRequiredFields(formDef *parser.FormDefinition) []parser.Field {
	var fields []parser.Field

	for _, field := range formDef.EditFields {
		if field.Validation == "required" || strings.Contains(field.Validation, "required") {
			fields = append(fields, field)
		}
	}

	// Sort alphabetically by code for consistent experience
	sort.Slice(fields, func(i, j int) bool {
		return fields[i].Code < fields[j].Code
	})

	return fields
}

// getOptionalFields returns sorted list of optional fields
func (p *Prompter) getOptionalFields(formDef *parser.FormDefinition) []parser.Field {
	var fields []parser.Field

	for _, field := range formDef.EditFields {
		if field.Validation != "required" && !strings.Contains(field.Validation, "required") {
			fields = append(fields, field)
		}
	}

	// Sort alphabetically by code for consistent experience
	sort.Slice(fields, func(i, j int) bool {
		return fields[i].Code < fields[j].Code
	})

	return fields
}

// getFieldExample generates contextual examples for fields
func (p *Prompter) getFieldExample(field parser.Field) string {
	switch {
	case strings.Contains(field.Code, "hostname"):
		return "web-server-01"
	case strings.Contains(field.Code, "name"):
		return "my-resource"
	case strings.Contains(field.Code, "port"):
		return "8080"
	case strings.Contains(field.Code, "ip"):
		return "192.168.1.100"
	case strings.Contains(field.Code, "cpu"):
		return "4"
	case strings.Contains(field.Code, "ram") || strings.Contains(field.Code, "memory"):
		return "8192"
	case strings.Contains(field.Code, "disk"):
		return "100"
	case field.Type == "email":
		return "user@example.com"
	case field.Type == "url":
		return "https://example.com"
	case field.Type == "number":
		return "100"
	default:
		return ""
	}
}
