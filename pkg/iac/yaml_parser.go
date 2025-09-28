package iac

import (
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/fields"
	"rdb-cli/pkg/interactive"
	"rdb-cli/pkg/parser"
)

// ResourceSpec represents a single resource definition in YAML
type ResourceSpec struct {
	Type   string                 `yaml:"type"`   // e.g., "client_vm"
	Name   string                 `yaml:"name"`   // resource name/identifier
	Fields map[string]interface{} `yaml:"fields"` // field values
}

// InfrastructureConfig represents the entire YAML configuration
type InfrastructureConfig struct {
	Resources map[string]ResourceSpec `yaml:"resources"`
}

// YAMLParser handles parsing YAML infrastructure definitions and resolving names to IDs
type YAMLParser struct {
	client         *api.Client
	optionsFetcher *interactive.OptionsFetcher
	module         ModuleInterface
}

// ModuleInterface defines what we need from the module system
type ModuleInterface interface {
	GetFormDefinition(resourceType string) (*parser.FormDefinition, error)
}

// NewYAMLParser creates a new YAML parser with API client and module access
func NewYAMLParser(client *api.Client, module ModuleInterface) *YAMLParser {
	return &YAMLParser{
		client:         client,
		optionsFetcher: interactive.NewOptionsFetcher(client),
		module:         module,
	}
}

// ParseYAML parses a YAML byte array into infrastructure configuration
func (yp *YAMLParser) ParseYAML(yamlData []byte) (*InfrastructureConfig, error) {
	var config InfrastructureConfig
	err := yaml.Unmarshal(yamlData, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Set the Name field in each ResourceSpec from the map key
	for name := range config.Resources {
		spec := config.Resources[name]
		spec.Name = name
		config.Resources[name] = spec
	}

	return &config, nil
}

// ResolveResource converts a ResourceSpec with name-based values to ID-based CLI arguments
func (yp *YAMLParser) ResolveResource(spec ResourceSpec) ([]string, error) {
	// Get form definition for this resource type
	formDef, err := yp.module.GetFormDefinition(spec.Type)
	if err != nil {
		return nil, fmt.Errorf("unknown resource type %s: %w", spec.Type, err)
	}

	var args []string
	resolvedData := make(map[string]interface{})

	// Process fields in dependency order: independent fields first, then dependent fields
	fieldOrder := yp.getFieldProcessingOrder(formDef, spec.Fields)
	
	for _, fieldName := range fieldOrder {
		fieldValue := spec.Fields[fieldName]
		
		// Find the field definition
		field, exists := formDef.EditFields[fieldName]
		if !exists {
			return nil, fmt.Errorf("unknown field %s for resource type %s", fieldName, spec.Type)
		}

		resolvedValue, err := yp.resolveFieldValue(field, fieldValue, formDef, resolvedData)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve field %s: %w", fieldName, err)
		}

		resolvedData[fieldName] = resolvedValue

		// Convert to CLI argument
		if field.Type == "checkbox" {
			if resolvedValue == true {
				args = append(args, fmt.Sprintf("--%s", fieldName))
			}
		} else {
			args = append(args, fmt.Sprintf("--%s", fieldName), fmt.Sprintf("%v", resolvedValue))
		}
	}

	return args, nil
}

// getFieldProcessingOrder determines the order to process fields based on dependencies
// This implements topological sorting to handle multi-level dependencies
func (yp *YAMLParser) getFieldProcessingOrder(formDef *parser.FormDefinition, fields map[string]interface{}) []string {
	// Build dependency graph
	dependencies := make(map[string][]string) // field -> list of fields it depends on
	dependents := make(map[string][]string)   // field -> list of fields that depend on it
	
	for fieldName := range fields {
		dependencies[fieldName] = []string{}
	}
	
	// Find dependencies by scanning all fields for dependent_code references
	for fieldName := range fields {
		field, exists := formDef.EditFields[fieldName]
		if !exists {
			continue
		}
		
		if field.Type == "dependentselect" {
			// Find which field(s) this depends on
			for parentFieldName, parentField := range formDef.EditFields {
				if _, parentInFields := fields[parentFieldName]; !parentInFields {
					continue // Parent field not in our YAML
				}
				
				// Check if parent field declares this field as dependent
				if parentField.DependentCode == fieldName ||
				   parentField.DependentCode2 == fieldName ||
				   parentField.DependentCode2Alt == fieldName ||
				   parentField.DependentCode3 == fieldName {
					dependencies[fieldName] = append(dependencies[fieldName], parentFieldName)
					dependents[parentFieldName] = append(dependents[parentFieldName], fieldName)
				}
			}
		}
	}
	
	// Topological sort using Kahn's algorithm
	var result []string
	indegree := make(map[string]int)
	
	// Calculate indegrees
	for fieldName := range fields {
		indegree[fieldName] = len(dependencies[fieldName])
	}
	
	// Find fields with no dependencies
	var queue []string
	for fieldName, degree := range indegree {
		if degree == 0 {
			queue = append(queue, fieldName)
		}
	}
	
	// Process queue
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)
		
		// Reduce indegree of dependents
		for _, dependent := range dependents[current] {
			indegree[dependent]--
			if indegree[dependent] == 0 {
				queue = append(queue, dependent)
			}
		}
	}
	
	// If we didn't process all fields, there's a cycle (shouldn't happen in well-formed data)
	if len(result) != len(fields) {
		// Fallback: add remaining fields in any order
		for fieldName := range fields {
			found := false
			for _, processed := range result {
				if processed == fieldName {
					found = true
					break
				}
			}
			if !found {
				result = append(result, fieldName)
			}
		}
	}
	
	return result
}

// resolveFieldValue resolves a single field value from name to ID if needed
func (yp *YAMLParser) resolveFieldValue(field parser.Field, value interface{}, formDef *parser.FormDefinition, resolvedData map[string]interface{}) (interface{}, error) {
	switch field.Type {
	case "select", "dependentselect":
		return yp.resolveSelectField(field, value, formDef, resolvedData)
	case "checkbox":
		return yp.resolveBooleanValue(value)
	case "number":
		return yp.resolveNumberValue(value)
	default:
		// Text fields, return as-is
		return value, nil
	}
}

// resolveSelectField resolves a select field value from name/code to ID
func (yp *YAMLParser) resolveSelectField(field parser.Field, value interface{}, formDef *parser.FormDefinition, resolvedData map[string]interface{}) (string, error) {
	valueStr := fmt.Sprintf("%v", value)

	// If it's already numeric (looks like an ID), return it
	if _, err := strconv.Atoi(valueStr); err == nil {
		return valueStr, nil
	}

	// Fetch options for this field
	var options []interactive.Option
	var err error

	if field.Type == "dependentselect" {
		options, err = yp.fetchDependentOptions(field, formDef, resolvedData)
	} else {
		options, err = yp.optionsFetcher.FetchOptions(field)
	}

	if err != nil {
		return "", fmt.Errorf("failed to fetch options for field %s: %w", field.Code, err)
	}

	// Use the existing resolution logic from interactive system
	selectedOption := yp.resolveUserInput(valueStr, options)
	if selectedOption == nil {
		return "", fmt.Errorf("could not resolve '%s' to a valid option for field %s", valueStr, field.Code)
	}

	return selectedOption.ID, nil
}

// resolveUserInput uses the same logic as the interactive system for resolving user input
func (yp *YAMLParser) resolveUserInput(input string, options []interactive.Option) *interactive.Option {
	// Try parsing as number (1-based index)
	if num, err := strconv.Atoi(input); err == nil {
		if num >= 1 && num <= len(options) {
			return &options[num-1]
		}
	}

	inputLower := strings.ToLower(input)

	// Try exact match with Code
	for _, option := range options {
		if strings.EqualFold(option.Code, input) {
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

// fetchDependentOptions handles dependent field resolution using shared utilities
func (yp *YAMLParser) fetchDependentOptions(field parser.Field, formDef *parser.FormDefinition, resolvedData map[string]interface{}) ([]interactive.Option, error) {
	// Use shared utility to find parent configuration
	depConfig := fields.FindDependentFieldConfig(field, formDef)
	if depConfig == nil {
		return nil, fmt.Errorf("no parent field configuration found for dependent field %s", field.Code)
	}

	// Check that parent field has been resolved
	if _, exists := resolvedData[depConfig.Parent]; !exists {
		return nil, fmt.Errorf("dependent field %s requires parent field %s to be resolved first", field.Code, depConfig.Parent)
	}

	return yp.fetchDependentOptionsFromAPI(depConfig.Function, depConfig.Helper)
}

// fetchDependentOptionsFromAPI fetches options for dependent fields
func (yp *YAMLParser) fetchDependentOptionsFromAPI(initFunction, initHelper string) ([]interactive.Option, error) {
	endpoint := fields.BuildAPIEndpoint(initFunction, initHelper)
	if endpoint == "" {
		return nil, fmt.Errorf("could not determine endpoint for function %s, helper %s", initFunction, initHelper)
	}

	params := map[string]string{
		"limit": "0",
		"raw":   "1",
	}

	resp, err := yp.client.List(endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch dependent options from %s: %w", endpoint, err)
	}

	return yp.parseAPIResponse(resp.Data)
}


// resolveBooleanValue converts various boolean representations
func (yp *YAMLParser) resolveBooleanValue(value interface{}) (bool, error) {
	switch v := value.(type) {
	case bool:
		return v, nil
	case string:
		switch strings.ToLower(v) {
		case "true", "yes", "1", "on":
			return true, nil
		case "false", "no", "0", "off":
			return false, nil
		default:
			return false, fmt.Errorf("invalid boolean value: %s", v)
		}
	case int:
		return v != 0, nil
	default:
		return false, fmt.Errorf("cannot convert %T to boolean", value)
	}
}

// resolveNumberValue converts various number representations
func (yp *YAMLParser) resolveNumberValue(value interface{}) (interface{}, error) {
	switch v := value.(type) {
	case int:
		return v, nil
	case float64:
		return int(v), nil
	case string:
		if num, err := strconv.Atoi(v); err == nil {
			return num, nil
		}
		return nil, fmt.Errorf("invalid number value: %s", v)
	default:
		return nil, fmt.Errorf("cannot convert %T to number", value)
	}
}

// parseAPIResponse parses the API response data into options (copied from interactive/options.go)
func (yp *YAMLParser) parseAPIResponse(data interface{}) ([]interactive.Option, error) {
	var options []interactive.Option

	// Handle different response formats
	switch v := data.(type) {
	case []interface{}:
		// Array of objects
		for _, item := range v {
			if itemMap, ok := item.(map[string]interface{}); ok {
				option := yp.parseOptionFromMap(itemMap)
				if option.ID != "" {
					options = append(options, option)
				}
			}
		}
	case map[string]interface{}:
		// Single object or map of objects
		if _, hasID := v["id"]; hasID {
			// Single object
			option := yp.parseOptionFromMap(v)
			if option.ID != "" {
				options = append(options, option)
			}
		} else {
			// Map of objects
			for key, item := range v {
				if itemMap, ok := item.(map[string]interface{}); ok {
					option := yp.parseOptionFromMap(itemMap)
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

// parseOptionFromMap parses a single option from a map (copied from interactive/options.go)
func (yp *YAMLParser) parseOptionFromMap(itemMap map[string]interface{}) interactive.Option {
	option := interactive.Option{}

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

	// Extract Code if available (multiple possible fields for different resource types)
	if code, ok := itemMap["code"]; ok {
		option.Code = fmt.Sprintf("%v", code)
	} else if cidr, ok := itemMap["cidr"]; ok {
		// For network resources, CIDR can be used as code
		option.Code = fmt.Sprintf("%v", cidr)
	}

	return option
}

// ResolveFieldsToData converts ResourceSpec fields to API-ready data with name resolution
func (yp *YAMLParser) ResolveFieldsToData(spec ResourceSpec) (map[string]interface{}, error) {
	// Get form definition for this resource type
	formDef, err := yp.module.GetFormDefinition(spec.Type)
	if err != nil {
		return nil, fmt.Errorf("unknown resource type %s: %w", spec.Type, err)
	}

	resolvedData := make(map[string]interface{})

	// Process fields in dependency order
	fieldOrder := yp.getFieldProcessingOrder(formDef, spec.Fields)

	for _, fieldName := range fieldOrder {
		fieldValue := spec.Fields[fieldName]

		// Find the field definition
		field, exists := formDef.EditFields[fieldName]
		if !exists {
			return nil, fmt.Errorf("unknown field %s for resource type %s", fieldName, spec.Type)
		}

		resolvedValue, err := yp.resolveFieldValue(field, fieldValue, formDef, resolvedData)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve field %s: %w", fieldName, err)
		}

		resolvedData[fieldName] = resolvedValue
	}

	return resolvedData, nil
}