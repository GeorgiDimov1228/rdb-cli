package interactive

import (
	"fmt"
	"strings"

	"rdb-cli/pkg/parser"
)

// fetchDependentOptions fetches options for a dependent field by finding the parent field configuration
func (p *Prompter) fetchDependentOptions(field parser.Field, formDef *parser.FormDefinition, existingData map[string]interface{}) ([]Option, error) {
	// Find parent field that has dependent configuration for this field
	for _, parentField := range formDef.EditFields {
		// Check if this parent field has dependent info pointing to our field
		// Check all possible dependent code fields (both camelCase and underscore variants)
		var dependentFunction, dependentHelper string
		
		if parentField.DependentCode == field.Code {
			dependentFunction = parentField.DependentFunction
			dependentHelper = parentField.DependentHelper
		} else if parentField.DependentCode2 == field.Code {
			dependentFunction = parentField.DependentFunction2
			dependentHelper = parentField.DependentHelper2
		} else if parentField.DependentCode2Alt == field.Code {
			dependentFunction = parentField.DependentFunction2Alt
			dependentHelper = parentField.DependentHelper2Alt
		} else if parentField.DependentCode3 == field.Code {
			dependentFunction = parentField.DependentFunction3
			dependentHelper = parentField.DependentHelper3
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

	return nil, fmt.Errorf("no parent field configuration found for dependent field %s", field.Code)
}

// fetchDependentOptionsFromAPI makes API call for dependent options
func (p *Prompter) fetchDependentOptionsFromAPI(initFunction, initHelper, parentFieldCode, parentValue string) ([]Option, error) {
	endpoint := p.buildDependentEndpoint(initFunction, initHelper)
	if endpoint == "" {
		return nil, fmt.Errorf("could not determine endpoint for function %s, helper %s", initFunction, initHelper)
	}

	// Add standard parameters only - don't automatically add parent field
	params := map[string]string{
		"limit": "0",
		"raw":   "1",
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