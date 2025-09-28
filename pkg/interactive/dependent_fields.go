package interactive

import (
	"fmt"

	"rdb-cli/pkg/fields"
	"rdb-cli/pkg/parser"
)

// fetchDependentOptions fetches options for a dependent field using shared utilities
func (p *Prompter) fetchDependentOptions(field parser.Field, formDef *parser.FormDefinition, existingData map[string]interface{}) ([]Option, error) {
	// Use shared utility to find parent configuration
	depConfig := fields.FindDependentFieldConfig(field, formDef)
	if depConfig == nil {
		return nil, fmt.Errorf("no parent field configuration found for dependent field %s", field.Code)
	}

	// Get parent field value from existing data
	parentValue, exists := existingData[depConfig.Parent]
	if !exists {
		return nil, fmt.Errorf("parent field %s not set yet", depConfig.Parent)
	}

	// Make API call with parent value as parameter
	return p.fetchDependentOptionsFromAPI(depConfig.Function, depConfig.Helper, depConfig.Parent, fmt.Sprintf("%v", parentValue))
}

// fetchDependentOptionsFromAPI makes API call for dependent options using shared utilities
func (p *Prompter) fetchDependentOptionsFromAPI(initFunction, initHelper, parentFieldCode, parentValue string) ([]Option, error) {
	endpoint := fields.BuildAPIEndpoint(initFunction, initHelper)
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