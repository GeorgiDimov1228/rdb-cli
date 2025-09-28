package fields

import (
	"strings"
	"rdb-cli/pkg/parser"
)

// DependentField represents a dependent field configuration
type DependentField struct {
	Function string
	Helper   string
	Parent   string
}

// FindDependentFieldConfig finds the parent field configuration for a dependent field
// This consolidates the repeated logic from both interactive and YAML systems
func FindDependentFieldConfig(targetField parser.Field, formDef *parser.FormDefinition) *DependentField {
	for parentFieldName, parentField := range formDef.EditFields {
		var function, helper string

		// Check all possible dependent code fields
		switch targetField.Code {
		case parentField.DependentCode:
			function = parentField.DependentFunction
			helper = parentField.DependentHelper
		case parentField.DependentCode2:
			function = parentField.DependentFunction2
			helper = parentField.DependentHelper2
		case parentField.DependentCode3:
			function = parentField.DependentFunction3
			helper = parentField.DependentHelper3
		}

		if function != "" && helper != "" {
			return &DependentField{
				Function: function,
				Helper:   helper,
				Parent:   parentFieldName,
			}
		}
	}

	return nil
}

// BuildAPIEndpoint builds API endpoint from init function and helper
// Consolidates identical logic from both interactive and YAML systems
func BuildAPIEndpoint(initFunction, initHelper string) string {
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

	resourceName := ExtractResourceName(initFunction)
	if resourceName == "" {
		return ""
	}

	return basePath + "/" + resourceName
}

// ExtractResourceName extracts resource name from init_function
// Consolidates identical logic from both systems
func ExtractResourceName(initFunction string) string {
	if !strings.HasPrefix(initFunction, "load") || !strings.HasSuffix(initFunction, "Options") {
		return ""
	}

	middle := strings.TrimPrefix(initFunction, "load")
	middle = strings.TrimSuffix(middle, "Options")

	snakeCased := CamelToSnake(middle)

	// Make plural - improved pluralization rules
	if strings.HasSuffix(snakeCased, "y") && !strings.HasSuffix(snakeCased, "ey") {
		return strings.TrimSuffix(snakeCased, "y") + "ies"
	} else if strings.HasSuffix(snakeCased, "s") || strings.HasSuffix(snakeCased, "x") || strings.HasSuffix(snakeCased, "ch") || strings.HasSuffix(snakeCased, "sh") {
		return snakeCased + "es"
	} else {
		return snakeCased + "s"
	}
}

// CamelToSnake converts CamelCase to snake_case
// Consolidates identical logic from both systems
func CamelToSnake(str string) string {
	var result []rune
	for i, r := range str {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result = append(result, '_')
		}
		result = append(result, r)
	}
	return strings.ToLower(string(result))
}