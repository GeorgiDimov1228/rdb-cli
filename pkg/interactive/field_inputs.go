package interactive

import (
	"fmt"
	"strconv"
	"strings"

	"rdb-cli/pkg/parser"
)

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

	// Display options with numbers - show Code and Name only
	for i, option := range options {
		if option.Code != "" {
			fmt.Printf("  %d) %s (Code: %s)\n", i+1, option.Name, option.Code)
		} else {
			fmt.Printf("  %d) %s\n", i+1, option.Name)
		}
	}

	fmt.Printf("\nYou can enter:\n")
	fmt.Printf("  - Option number (1-%d)\n", len(options))
	fmt.Printf("  - Option Code directly\n")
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

		// Return the ID (API expects numeric IDs, not codes)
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