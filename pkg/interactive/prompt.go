package interactive

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"rdb-cli/pkg/parser"
)

// Prompter handles interactive field prompting
type Prompter struct {
	reader *bufio.Reader
}

// NewPrompter creates a new interactive prompter
func NewPrompter() *Prompter {
	return &Prompter{
		reader: bufio.NewReader(os.Stdin),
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
		
		value, err := p.promptForField(field)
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
				value, err := p.promptForField(field)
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
	// For now, we'll use a simple text input since we don't have API integration
	// In a real implementation, this would fetch available options from the API
	fmt.Printf("Available options for %s:\n", field.Title)
	fmt.Printf("  (Note: Enter the ID or name of your choice)\n")
	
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
	
	// Sort alphabetically for consistent experience
	for i := 0; i < len(fields)-1; i++ {
		for j := i + 1; j < len(fields); j++ {
			if fields[i].Code > fields[j].Code {
				fields[i], fields[j] = fields[j], fields[i]
			}
		}
	}
	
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
	
	// Sort alphabetically for consistent experience
	for i := 0; i < len(fields)-1; i++ {
		for j := i + 1; j < len(fields); j++ {
			if fields[i].Code > fields[j].Code {
				fields[i], fields[j] = fields[j], fields[i]
			}
		}
	}
	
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