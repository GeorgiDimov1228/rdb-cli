package help

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"rdb-cli/pkg/parser"
)

// HelpOptions configures help text generation
type HelpOptions struct {
	Verbose  bool // Show all fields without truncation
	Fields   bool // Show only fields list without examples
	Examples bool // Show comprehensive examples
}

// Generator handles help text generation for CLI commands
type Generator struct{}

// NewGenerator creates a new help generator
func NewGenerator() *Generator {
	return &Generator{}
}

// GenerateResourceHelpText generates detailed help text for a resource command
func (g *Generator) GenerateResourceHelpText(formDef *parser.FormDefinition, opts HelpOptions, commandPath string) string {
	var helpText string
	
	// Generate help mode indicator
	modeIndicator := ""
	if opts.Examples {
		modeIndicator = " [Examples Mode]"
	} else if opts.Fields {
		modeIndicator = " [Fields Mode]"
	} else if opts.Verbose {
		modeIndicator = " [Verbose Mode]"
	}
	
	// For fields-only mode, show only fields without header or commands
	if opts.Fields {
		helpText = fmt.Sprintf("Available Fields for %s%s:\n\n", formDef.Form.Title, modeIndicator)
	} else {
		helpText = fmt.Sprintf("%s%s\n\n", formDef.Form.Title, modeIndicator)
	}

	// Skip actions section in fields-only mode
	if !opts.Fields {
		// Add actions if they exist
		if formDef.Actions != nil {
			if actionMap, ok := formDef.Actions.(map[string]interface{}); ok {
				for actionName := range actionMap {
					if actionName != "" {
						helpText += fmt.Sprintf("  %s <id>                   Perform %s action\n", actionName, actionName)
					}
				}
			}
		}
		helpText += "\n"
	}

	// Add common fields section
	if len(formDef.EditFields) > 0 {
		if opts.Fields {
			helpText += "Fields:\n"
		} else {
			helpText += "Common Fields:\n"
		}

		// Show required fields first
		requiredFields := []string{}
		optionalFields := []string{}

		// Sort field codes alphabetically for consistent ordering
		fieldCodes := make([]string, 0, len(formDef.EditFields))
		for code := range formDef.EditFields {
			fieldCodes = append(fieldCodes, code)
		}
		sort.Strings(fieldCodes)

		for _, code := range fieldCodes {
			field := formDef.EditFields[code]
			fieldFlag := fmt.Sprintf("  --%s", field.Code)

			// Add type information
			var typeInfo string
			if field.Type == "text" || field.Type == "textarea" {
				typeInfo = " string"
			} else if field.Type == "number" {
				typeInfo = " int"
			} else if field.Type == "checkbox" {
				// Boolean flags don't need a value
				typeInfo = ""
			} else {
				typeInfo = " string"
			}

			// Format with proper spacing: flag + type, then spaces, then title
			fieldWithType := fieldFlag + typeInfo
			spacingNeeded := max(1, 30-len(fieldWithType)) // Ensure at least 1 space
			fieldInfo := fieldWithType + strings.Repeat(" ", spacingNeeded) + field.Title

			if field.Validation == "required" || strings.Contains(field.Validation, "required") {
				fieldInfo += " (required)"
				requiredFields = append(requiredFields, fieldInfo)
			} else {
				optionalFields = append(optionalFields, fieldInfo)
			}
		}

		// Sort required and optional fields alphabetically within their groups
		sort.Strings(requiredFields)
		sort.Strings(optionalFields)

		// Show required fields first with clear grouping
		if len(requiredFields) > 0 {
			if !opts.Fields {
				helpText += fmt.Sprintf("\nRequired Fields (%d):\n", len(requiredFields))
			}
			for _, field := range requiredFields {
				helpText += field + "\n"
			}
		}

		// Show optional fields with count and better organization
		if len(optionalFields) > 0 {
			if !opts.Fields {
				helpText += fmt.Sprintf("\nOptional Fields (%d):\n", len(optionalFields))
			}
			// In non-verbose mode, limit optional fields to first 10
			limitedFields := optionalFields
			if !opts.Verbose && !opts.Fields && len(optionalFields) > 10 {
				limitedFields = optionalFields[:10]
				helpText += "  (showing first 10 of " + fmt.Sprintf("%d", len(optionalFields)) + " optional fields - use --verbose to see all)\n"
			}
			for _, field := range limitedFields {
				helpText += field + "\n"
			}
			if !opts.Verbose && !opts.Fields && len(optionalFields) > 10 {
				helpText += "\n"
			}
		}

		helpText += "\n"
	}

	// Add help discovery hints (skip if fields-only mode)
	if !opts.Fields {
		helpText += "Enhanced Help Options:\n"
		helpText += "  --examples    Show comprehensive usage examples\n"
		helpText += "  --verbose     Show all fields without truncation\n"
		helpText += "  --fields      Show only field list without examples\n\n"
		
		helpText += "For comprehensive documentation:\n"
		helpText += "  rdb docs generate --resource " + strings.Split(commandPath, " ")[len(strings.Split(commandPath, " "))-1] + "\n\n"

		// Add comprehensive examples if specifically requested
		if opts.Examples {
			exampleGen := NewExampleGenerator()
			helpText += exampleGen.GenerateComprehensiveExamples(formDef, commandPath)
		}
	}

	return helpText
}

// GenerateEnhancedHelp generates help text with enhanced flags support
func (g *Generator) GenerateEnhancedHelp(formDef *parser.FormDefinition, commandPath string, verbose, fields, examples bool) {
	opts := HelpOptions{
		Verbose:  verbose,
		Fields:   fields,
		Examples: examples,
	}

	// Generate help text with options
	helpText := g.GenerateResourceHelpText(formDef, opts, commandPath)

	// Print help text
	fmt.Fprint(os.Stdout, helpText)
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
