package help

import (
	"fmt"
	"strings"

	"rdb-cli/pkg/parser"
)

// ExampleGenerator generates examples for CLI commands
type ExampleGenerator struct{}

// NewExampleGenerator creates a new example generator
func NewExampleGenerator() *ExampleGenerator {
	return &ExampleGenerator{}
}

// GenerateSmartCreateExamples creates intelligent create examples based on field types and validation
func (g *ExampleGenerator) GenerateSmartCreateExamples(formDef *parser.FormDefinition, commandPath string) string {
	resourceName := commandPath
	examples := ""

	// Generate basic create example with required fields
	if len(formDef.EditFields) > 0 {
		createExample := fmt.Sprintf("  rdb %s create", resourceName)
		exampleValues := g.generateExampleValues(formDef)

		requiredCount := 0
		for _, field := range formDef.EditFields {
			if field.Validation == "required" || strings.Contains(field.Validation, "required") {
				if requiredCount < 3 { // Show max 3 required fields in example
					if field.Type == "checkbox" {
						createExample += fmt.Sprintf(" --%s", field.Code)
					} else {
						value := exampleValues[field.Code]
						createExample += fmt.Sprintf(" --%s %s", field.Code, value)
					}
					requiredCount++
				}
			}
		}

		if requiredCount > 0 {
			createExample += "   # Create new resource\n"
			examples += createExample
		}

		// Add a comprehensive example with multiple field types
		if len(formDef.EditFields) >= 3 {
			comprehensiveExample := fmt.Sprintf("  rdb %s create", resourceName)
			fieldCount := 0
			for code, field := range formDef.EditFields {
				if fieldCount >= 4 { // Limit to 4 fields for readability
					break
				}
				if field.Type == "checkbox" {
					comprehensiveExample += fmt.Sprintf(" --%s", code)
				} else {
					value := exampleValues[code]
					comprehensiveExample += fmt.Sprintf(" --%s %s", code, value)
				}
				fieldCount++
			}
			comprehensiveExample += "   # Full example\n"
			examples += comprehensiveExample
		}
	}

	return examples
}

// GenerateUpdateExamples creates update command examples
func (g *ExampleGenerator) GenerateUpdateExamples(formDef *parser.FormDefinition, commandPath string) string {
	resourceName := commandPath
	examples := ""

	if len(formDef.EditFields) > 0 {
		exampleValues := g.generateExampleValues(formDef)

		// Single field update example
		for code, field := range formDef.EditFields {
			if field.Type == "checkbox" {
				examples += fmt.Sprintf("  rdb %s update 123 --%s       # Toggle %s\n", resourceName, code, field.Title)
			} else {
				value := exampleValues[code]
				examples += fmt.Sprintf("  rdb %s update 123 --%s %s   # Update %s\n", resourceName, code, value, field.Title)
			}
			break // Just show one example
		}

		// Multiple field update example
		if len(formDef.EditFields) >= 2 {
			updateExample := fmt.Sprintf("  rdb %s update 123", resourceName)
			fieldCount := 0
			for code, field := range formDef.EditFields {
				if fieldCount >= 2 { // Show 2 fields
					break
				}
				if field.Type == "checkbox" {
					updateExample += fmt.Sprintf(" --%s", code)
				} else {
					value := exampleValues[code]
					updateExample += fmt.Sprintf(" --%s %s", code, value)
				}
				fieldCount++
			}
			updateExample += "   # Update multiple fields\n"
			examples += updateExample
		}
	}

	return examples
}

// GenerateFilterExamples creates list command filter examples
func (g *ExampleGenerator) GenerateFilterExamples(formDef *parser.FormDefinition, commandPath string) string {
	resourceName := commandPath
	examples := ""

	if len(formDef.FilterFields) > 0 {
		examples += fmt.Sprintf("  rdb %s list --page 2 --limit 20      # Pagination\n", resourceName)

		// Show filter examples based on field types
		for code, field := range formDef.FilterFields {
			switch field.Type {
			case "text", "email":
				examples += fmt.Sprintf("  rdb %s list --%s \"search term\"      # Filter by %s\n", resourceName, code, field.Title)
			case "checkbox":
				examples += fmt.Sprintf("  rdb %s list --%s                    # Filter by %s\n", resourceName, code, field.Title)
			case "select":
				examples += fmt.Sprintf("  rdb %s list --%s active              # Filter by %s\n", resourceName, code, field.Title)
			}
			break // Just show one filter example
		}
	}

	return examples
}

// GenerateActionExamples creates action command examples
func (g *ExampleGenerator) GenerateActionExamples(formDef *parser.FormDefinition, actions map[string]parser.Action, commandPath string) string {
	resourceName := commandPath
	examples := ""

	for actionCode, action := range actions {
		// Skip form-type actions as they're not implemented as commands
		if action.Type == "form" {
			continue
		}

		switch action.Type {
		case "confirm_api":
			examples += fmt.Sprintf("  rdb %s %s 123                      # %s (requires confirmation)\n", resourceName, actionCode, action.Title)
		case "api":
			examples += fmt.Sprintf("  rdb %s %s 123                      # %s\n", resourceName, actionCode, action.Title)
		default:
			examples += fmt.Sprintf("  rdb %s %s 123                      # %s\n", resourceName, actionCode, action.Title)
		}

		// Limit to 2 action examples to avoid overwhelming output
		if len(examples) > 150 {
			break
		}
	}

	return examples
}

// generateActionFieldValues creates example values for action fields
func (g *ExampleGenerator) generateActionFieldValues(actionFields map[string]parser.Field) map[string]string {
	values := make(map[string]string)

	for code, field := range actionFields {
		switch field.Type {
		case "text", "textarea":
			values[code] = g.generateTextExample(code, field)
		case "email":
			values[code] = "user@example.com"
		case "url":
			values[code] = "https://example.com"
		case "number":
			values[code] = g.generateNumberExample(code, field)
		case "select", "dependentselect":
			values[code] = g.generateSelectExample(code, field)
		default:
			values[code] = "\"example value\""
		}
	}

	return values
}

// GenerateComprehensiveExamples generates detailed usage examples
func (g *ExampleGenerator) GenerateComprehensiveExamples(formDef *parser.FormDefinition, commandPath string) string {
	resourceName := commandPath
	examples := "\nComprehensive Examples:\n"

	// Advanced create examples with multiple field combinations
	if len(formDef.EditFields) > 0 {
		examples += "\nCreate Examples:\n"
		exampleValues := g.generateExampleValues(formDef)

		// Show examples for different field types
		textFields := []string{}
		checkboxFields := []string{}
		selectFields := []string{}

		for code, field := range formDef.EditFields {
			switch field.Type {
			case "text", "textarea", "email", "url":
				textFields = append(textFields, code)
			case "checkbox":
				checkboxFields = append(checkboxFields, code)
			case "select", "dependentselect":
				selectFields = append(selectFields, code)
			}
		}

		// Text field examples
		if len(textFields) > 0 {
			examples += fmt.Sprintf("  rdb %s create", resourceName)
			for i, field := range textFields {
				if i >= 3 {
					break
				} // Limit to 3 fields
				value := exampleValues[field]
				examples += fmt.Sprintf(" --%s %s", field, value)
			}
			examples += "\n"
		}

		// Checkbox field examples
		if len(checkboxFields) > 0 {
			examples += fmt.Sprintf("  rdb %s create", resourceName)
			for i, field := range checkboxFields {
				if i >= 2 {
					break
				} // Limit to 2 fields
				examples += fmt.Sprintf(" --%s", field)
			}
			examples += "\n"
		}

		// Select field examples
		if len(selectFields) > 0 {
			examples += fmt.Sprintf("  rdb %s create", resourceName)
			for i, field := range selectFields {
				if i >= 2 {
					break
				} // Limit to 2 fields
				value := exampleValues[field]
				examples += fmt.Sprintf(" --%s %s", field, value)
			}
			examples += "\n"
		}
	}

	// Advanced filter examples
	if len(formDef.FilterFields) > 0 {
		examples += "\nAdvanced Filter Examples:\n"
		examples += fmt.Sprintf("  rdb %s list --page 1 --limit 50\n", resourceName)

		// Show multiple filter combinations
		filterCount := 0
		for code, field := range formDef.FilterFields {
			if filterCount >= 3 {
				break
			} // Limit examples

			switch field.Type {
			case "text":
				examples += fmt.Sprintf("  rdb %s list --%s \"partial match\" --page 1\n", resourceName, code)
			case "checkbox":
				examples += fmt.Sprintf("  rdb %s list --%s --limit 100\n", resourceName, code)
			case "select":
				examples += fmt.Sprintf("  rdb %s list --%s active --output json\n", resourceName, code)
			}
			filterCount++
		}
	}

	// Action examples with detailed explanations
	actions := formDef.GetActions()
	if len(actions) > 0 {
		examples += "\nAction Examples:\n"
		for actionCode, action := range actions {
			if action.Type == "form" {
				continue
			}

			// Build action example with ActionFields if present
			actionExample := fmt.Sprintf("  rdb %s %s 123", resourceName, actionCode)
			
			// Add ActionFields flags if they exist
			if len(action.ActionFields) > 0 {
				exampleValues := g.generateActionFieldValues(action.ActionFields)
				for fieldCode, value := range exampleValues {
					if action.ActionFields[fieldCode].Type == "checkbox" {
						actionExample += fmt.Sprintf(" --%s", fieldCode)
					} else {
						actionExample += fmt.Sprintf(" --%s %s", fieldCode, value)
					}
				}
			}

			switch action.Type {
			case "confirm_api":
				actionExample += fmt.Sprintf("  # %s (requires typing '%s' to confirm)", action.Title, action.ConfirmString)
			case "api":
				actionExample += fmt.Sprintf("  # %s (immediate action)", action.Title)
			default:
				actionExample += fmt.Sprintf("  # %s", action.Title)
			}
			
			examples += actionExample + "\n"
		}
	}

	return examples
}

// generateExampleValues creates realistic example values based on field types and names
func (g *ExampleGenerator) generateExampleValues(formDef *parser.FormDefinition) map[string]string {
	values := make(map[string]string)

	for code, field := range formDef.EditFields {
		switch field.Type {
		case "text", "textarea":
			values[code] = g.generateTextExample(code, field)
		case "email":
			values[code] = "user@example.com"
		case "url":
			values[code] = "https://example.com"
		case "number":
			values[code] = g.generateNumberExample(code, field)
		case "select", "dependentselect":
			values[code] = g.generateSelectExample(code, field)
		default:
			values[code] = "\"example value\""
		}
	}

	return values
}

// generateTextExample creates contextual text examples based on field names
func (g *ExampleGenerator) generateTextExample(code string, field parser.Field) string {
	switch {
	case strings.Contains(code, "hostname"):
		return "\"server-01\""
	case strings.Contains(code, "username"):
		return "\"username\""
	case strings.Contains(code, "password"):
		return "\"secure123\""
	case strings.Contains(code, "description"):
		return "\"Brief description\""
	case strings.Contains(code, "title"):
		return "\"Sample Title\""
	case strings.Contains(code, "ip"):
		return "\"192.168.1.100\""
	case strings.Contains(code, "name"): // Keep this after more specific patterns
		return "\"John Doe\""
	case strings.Contains(code, "user"):
		return "\"username\""
	default:
		return "\"example\""
	}
}

// generateNumberExample creates contextual number examples
func (g *ExampleGenerator) generateNumberExample(code string, field parser.Field) string {
	switch {
	case strings.Contains(code, "port"):
		return "8080"
	case strings.Contains(code, "storage"):
		return "100"
	case strings.Contains(code, "disk"):
		return "100"
	case strings.Contains(code, "ram") || strings.Contains(code, "memory"):
		return "8192"
	case strings.Contains(code, "cpu"):
		return "4"
	case strings.Contains(code, "count") || strings.Contains(code, "limit"):
		return "10"
	case strings.Contains(code, "price") || strings.Contains(code, "cost"):
		return "99.99"
	case strings.Contains(code, "age"): // Keep after storage to avoid conflict
		return "25"
	default:
		return "100"
	}
}

// generateSelectExample creates select field examples
func (g *ExampleGenerator) generateSelectExample(code string, field parser.Field) string {
	switch {
	case strings.Contains(code, "status"):
		return "active"
	case strings.Contains(code, "role"):
		return "admin"
	case strings.Contains(code, "type"):
		return "standard"
	case strings.Contains(code, "category"):
		return "general"
	case strings.Contains(code, "product_id"):
		return "1"
	case strings.Contains(code, "ssh_key_id"):
		return "1"
	case strings.Contains(code, "vm_image_id"):
		return "1"
	case strings.Contains(code, "dc_id"):
		return "1"
	case strings.Contains(code, "net0_id"):
		return "1"
	case strings.Contains(code, "vm_group_id"):
		return "1"
	case strings.Contains(code, "cloud_provider_id"):
		return "1"
	case strings.Contains(code, "queue_slot_id"):
		return "1"
	case strings.Contains(code, "_id"):
		return "1"
	default:
		return "1"
	}
}