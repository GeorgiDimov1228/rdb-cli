package fields

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"rdb-cli/pkg/parser"
	"gopkg.in/yaml.v2"
)

// FieldInfo represents comprehensive field information
type FieldInfo struct {
	Code        string `json:"code"`
	Type        string `json:"type"`
	Title       string `json:"title"`
	Required    bool   `json:"required"`
	Validation  string `json:"validation,omitempty"`
	Description string `json:"description,omitempty"`
}

// DisplayEngine handles field display operations
type DisplayEngine struct{}

// NewDisplayEngine creates a new field display engine
func NewDisplayEngine() *DisplayEngine {
	return &DisplayEngine{}
}

// DisplayFields displays comprehensive field information
func (d *DisplayEngine) DisplayFields(formDef *parser.FormDefinition, requiredOnly bool, format string) error {
	// Collect field information
	fieldInfos := d.collectFieldInfos(formDef, requiredOnly)

	switch format {
	case "json":
		return d.displayFieldsJSON(fieldInfos)
	case "yaml":
		return d.displayFieldsYAML(fieldInfos)
	default:
		return d.displayFieldsTable(fieldInfos, formDef.Form.Title)
	}
}

// collectFieldInfos collects detailed field information
func (d *DisplayEngine) collectFieldInfos(formDef *parser.FormDefinition, requiredOnly bool) []FieldInfo {
	var fieldInfos []FieldInfo

	// Sort field codes alphabetically
	fieldCodes := make([]string, 0, len(formDef.EditFields))
	for code := range formDef.EditFields {
		fieldCodes = append(fieldCodes, code)
	}
	sort.Strings(fieldCodes)

	for _, code := range fieldCodes {
		field := formDef.EditFields[code]

		// Check if field is required
		isRequired := field.Validation == "required" || strings.Contains(field.Validation, "required")

		// Skip non-required fields if requiredOnly is true
		if requiredOnly && !isRequired {
			continue
		}

		fieldInfo := FieldInfo{
			Code:       code,
			Type:       field.Type,
			Title:      field.Title,
			Required:   isRequired,
			Validation: field.Validation,
		}

		fieldInfos = append(fieldInfos, fieldInfo)
	}

	return fieldInfos
}

// displayFieldsTable displays fields in a formatted table
func (d *DisplayEngine) displayFieldsTable(fieldInfos []FieldInfo, resourceTitle string) error {
	fmt.Printf("All Available Fields for %s\n", resourceTitle)
	fmt.Printf("=================================\n\n")

	// Separate required and optional fields
	requiredFields := []FieldInfo{}
	optionalFields := []FieldInfo{}

	for _, field := range fieldInfos {
		if field.Required {
			requiredFields = append(requiredFields, field)
		} else {
			optionalFields = append(optionalFields, field)
		}
	}

	// Display required fields
	if len(requiredFields) > 0 {
		fmt.Printf("Required Fields (%d):\n", len(requiredFields))
		fmt.Printf("%-20s %-15s %-30s %s\n", "FIELD", "TYPE", "TITLE", "VALIDATION")
		fmt.Printf("%-20s %-15s %-30s %s\n", "-----", "----", "-----", "----------")
		for _, field := range requiredFields {
			fmt.Printf("%-20s %-15s %-30s %s\n", "--"+field.Code, field.Type, field.Title, field.Validation)
		}
		fmt.Printf("\n")
	}

	// Display optional fields
	if len(optionalFields) > 0 {
		fmt.Printf("Optional Fields (%d):\n", len(optionalFields))
		fmt.Printf("%-20s %-15s %-30s %s\n", "FIELD", "TYPE", "TITLE", "VALIDATION")
		fmt.Printf("%-20s %-15s %-30s %s\n", "-----", "----", "-----", "----------")
		for _, field := range optionalFields {
			validation := field.Validation
			if validation == "" {
				validation = "none"
			}
			fmt.Printf("%-20s %-15s %-30s %s\n", "--"+field.Code, field.Type, field.Title, validation)
		}
		fmt.Printf("\n")
	}

	fmt.Printf("Total Fields: %d (%d required, %d optional)\n", len(fieldInfos), len(requiredFields), len(optionalFields))
	return nil
}

// displayFieldsJSON displays fields in JSON format
func (d *DisplayEngine) displayFieldsJSON(fieldInfos []FieldInfo) error {
	output := map[string]interface{}{
		"fields": fieldInfos,
		"total":  len(fieldInfos),
	}

	jsonData, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	fmt.Println(string(jsonData))
	return nil
}

// displayFieldsYAML displays fields in YAML format
func (d *DisplayEngine) displayFieldsYAML(fieldInfos []FieldInfo) error {
	output := map[string]interface{}{
		"fields": fieldInfos,
		"total":  len(fieldInfos),
	}

	yamlData, err := yaml.Marshal(output)
	if err != nil {
		return fmt.Errorf("failed to marshal YAML: %w", err)
	}

	fmt.Printf("%s", yamlData)
	return nil
}