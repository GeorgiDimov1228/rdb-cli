package interactive

import (
	"fmt"
	"strconv"
	"strings"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/parser"
)

// Option represents a single option for select fields
type Option struct {
	ID   string
	Name string
	Code string
}

// OptionsFetcher handles fetching options for select fields from the API
type OptionsFetcher struct {
	client *api.Client
}

// NewOptionsFetcher creates a new options fetcher
func NewOptionsFetcher(client *api.Client) *OptionsFetcher {
	return &OptionsFetcher{
		client: client,
	}
}

// FetchOptions fetches available options for a select field
func (of *OptionsFetcher) FetchOptions(field parser.Field) ([]Option, error) {
	// Handle static options from field.Map first
	if len(field.Map) > 0 {
		return of.parseStaticOptions(field.Map), nil
	}

	// Handle API-based options
	if field.InitFunction != "" && field.InitHelper != "" {
		return of.fetchAPIOptions(field.InitFunction, field.InitHelper)
	}

	return nil, fmt.Errorf("no options available for field %s", field.Code)
}

// FetchDependentOptions fetches options for a dependent field based on parent field values
func (of *OptionsFetcher) FetchDependentOptions(field parser.Field, parentValues map[string]string) ([]Option, error) {
	// Handle static options from field.Map first
	if len(field.Map) > 0 {
		return of.parseStaticOptions(field.Map), nil
	}

	// For dependent fields, we need to look for the dependent_function and dependent_helper
	// Since dependent fields don't have their own init_function, we need to find the parent field
	// that has the dependent information pointing to this field
	
	// This is a limitation of the current approach - we'd need access to all fields
	// to find which parent field has dependent info for this field
	return nil, fmt.Errorf("dependent field resolution not fully implemented for %s", field.Code)
}

// ResolveValue resolves a user input value to the API value for a field
// Returns the original value if it's already valid or if resolution fails
func (of *OptionsFetcher) ResolveValue(field parser.Field, userInput string) string {
	if userInput == "" {
		return userInput
	}

	// For non-select fields, return as-is
	if field.Type != "select" && field.Type != "dependentselect" {
		return userInput
	}

	// Try to fetch options for this field
	options, err := of.FetchOptions(field)
	if err != nil || len(options) == 0 {
		// If we can't fetch options, return the original value
		return userInput
	}

	// Try to resolve the input using the same logic as interactive mode
	if resolved := of.resolveUserInput(userInput, options); resolved != nil {
		// Return the code if available, otherwise the ID
		if resolved.Code != "" {
			return resolved.Code
		}
		return resolved.ID
	}

	// If resolution failed, return the original value
	return userInput
}

// ResolveResourceID resolves a user input to a resource ID for operations like delete/view
// This looks for a primary field that can be used to identify the resource
func (of *OptionsFetcher) ResolveResourceID(formDef *parser.FormDefinition, userInput string) string {
	if userInput == "" {
		return userInput
	}

	// Try to find a primary identifier field (usually id, code, name, etc.)
	var primaryField *parser.Field
	
	// Look for common primary fields in list/view fields
	for _, field := range formDef.ListFields {
		if field.Code == "id" || field.Code == "code" || field.Code == "name" {
			primaryField = &field
			break
		}
	}
	
	// If no primary field found in list fields, check view fields
	if primaryField == nil {
		for _, field := range formDef.ViewFields {
			if field.Code == "id" || field.Code == "code" || field.Code == "name" {
				primaryField = &field
				break
			}
		}
	}
	
	// If we can't find a suitable field, return the original input
	if primaryField == nil {
		return userInput
	}
	
	// For select fields, try to resolve using options
	if primaryField.Type == "select" || primaryField.Type == "dependentselect" {
		if resolved := of.ResolveValue(*primaryField, userInput); resolved != userInput {
			return resolved
		}
	}
	
	// For other cases, return the original input (it might already be correct)
	return userInput
}

// parseStaticOptions parses static options from field.Map
func (of *OptionsFetcher) parseStaticOptions(fieldMap map[string]interface{}) []Option {
	var options []Option

	for key, value := range fieldMap {
		if valueMap, ok := value.(map[string]interface{}); ok {
			if optionValue, exists := valueMap["value"]; exists {
				option := Option{
					ID:   key,
					Name: fmt.Sprintf("%v", optionValue),
					Code: key,
				}
				// Use title if available, otherwise use value
				if title, hasTitle := valueMap["title"]; hasTitle {
					option.Name = fmt.Sprintf("%v", title)
				}
				options = append(options, option)
			}
		}
	}

	return options
}

// fetchAPIOptions fetches options from the API based on init_function and init_helper
func (of *OptionsFetcher) fetchAPIOptions(initFunction, initHelper string) ([]Option, error) {
	endpoint := of.buildEndpoint(initFunction, initHelper)
	if endpoint == "" {
		return nil, fmt.Errorf("could not determine endpoint for function %s, helper %s", initFunction, initHelper)
	}

	// Use limit=0 to get all results, raw=1 for simplified response
	params := map[string]string{
		"limit": "0",
		"raw":   "1",
	}

	resp, err := of.client.List(endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch options from %s: %w", endpoint, err)
	}

	return of.parseAPIResponse(resp.Data)
}

// buildEndpoint converts init_function and init_helper to API endpoint
func (of *OptionsFetcher) buildEndpoint(initFunction, initHelper string) string {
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
	// Examples: loadCloudProviderOptions -> cloud_providers
	//          loadVmImageOptions -> vm_images
	//          loadQueueOptions -> queues
	resourceName := of.extractResourceName(initFunction)
	if resourceName == "" {
		return ""
	}

	return basePath + "/" + resourceName
}

// extractResourceName extracts the resource name from init_function
func (of *OptionsFetcher) extractResourceName(initFunction string) string {
	// Remove "load" prefix and "Options" suffix
	if !strings.HasPrefix(initFunction, "load") || !strings.HasSuffix(initFunction, "Options") {
		return ""
	}

	// Extract middle part: loadCloudProviderOptions -> CloudProvider
	middle := strings.TrimPrefix(initFunction, "load")
	middle = strings.TrimSuffix(middle, "Options")

	// Convert CamelCase to snake_case and make plural
	snakeCased := of.camelToSnake(middle)
	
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
func (of *OptionsFetcher) camelToSnake(str string) string {
	var result []rune
	
	for i, r := range str {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result = append(result, '_')
		}
		result = append(result, r)
	}
	
	return strings.ToLower(string(result))
}

// parseAPIResponse parses the API response data into options
func (of *OptionsFetcher) parseAPIResponse(data interface{}) ([]Option, error) {
	var options []Option

	// Handle different response formats
	switch v := data.(type) {
	case []interface{}:
		// Array of objects
		for _, item := range v {
			if itemMap, ok := item.(map[string]interface{}); ok {
				option := of.parseOptionFromMap(itemMap)
				if option.ID != "" {
					options = append(options, option)
				}
			}
		}
	case map[string]interface{}:
		// Single object or map of objects
		if _, hasID := v["id"]; hasID {
			// Single object
			option := of.parseOptionFromMap(v)
			if option.ID != "" {
				options = append(options, option)
			}
		} else {
			// Map of objects
			for key, item := range v {
				if itemMap, ok := item.(map[string]interface{}); ok {
					option := of.parseOptionFromMap(itemMap)
					if option.ID == "" {
						option.ID = key
					}
					if option.ID != "" {
						options = append(options, option)
					}
				}
			}
		}
	}

	return options, nil
}

// parseOptionFromMap parses a single option from a map
func (of *OptionsFetcher) parseOptionFromMap(itemMap map[string]interface{}) Option {
	option := Option{}

	// Extract ID (try multiple field names)
	if id, ok := itemMap["id"]; ok {
		option.ID = fmt.Sprintf("%v", id)
	} else if id, ok := itemMap["ID"]; ok {
		option.ID = fmt.Sprintf("%v", id)
	}

	// Extract Name (try multiple field names)
	if name, ok := itemMap["name"]; ok {
		option.Name = fmt.Sprintf("%v", name)
	} else if title, ok := itemMap["title"]; ok {
		option.Name = fmt.Sprintf("%v", title)
	} else if label, ok := itemMap["label"]; ok {
		option.Name = fmt.Sprintf("%v", label)
	} else {
		option.Name = option.ID // Fallback to ID
	}

	// Extract Code if available
	if code, ok := itemMap["code"]; ok {
		option.Code = fmt.Sprintf("%v", code)
	}

	return option
}

// resolveUserInput tries to resolve user input to a specific option (shared logic)
func (of *OptionsFetcher) resolveUserInput(input string, options []Option) *Option {
	// Try parsing as number (1-based index)
	if num, err := strconv.Atoi(input); err == nil {
		if num >= 1 && num <= len(options) {
			return &options[num-1]
		}
	}
	
	inputLower := strings.ToLower(input)
	
	// Try exact match with ID or Code
	for _, option := range options {
		if strings.EqualFold(option.ID, input) || strings.EqualFold(option.Code, input) {
			return &option
		}
	}
	
	// Try exact match with name
	for _, option := range options {
		if strings.EqualFold(option.Name, input) {
			return &option
		}
	}
	
	// Try partial match with name
	for _, option := range options {
		if strings.Contains(strings.ToLower(option.Name), inputLower) {
			return &option
		}
	}
	
	return nil
}