package jsonschema

import (
	"fmt"
	"strings"

	"rdb-cli/pkg/fields"
	"rdb-cli/pkg/parser"
)

// JSONSchema represents a JSON Schema definition
type JSONSchema struct {
	Schema      string                    `json:"$schema"`
	ID          string                    `json:"$id,omitempty"`
	Title       string                    `json:"title,omitempty"`
	Description string                    `json:"description,omitempty"`
	Type        string                    `json:"type,omitempty"`
	Properties  map[string]*JSONSchema    `json:"properties,omitempty"`
	Required    []string                  `json:"required,omitempty"`
	Items       *JSONSchema               `json:"items,omitempty"`
	Enum        []interface{}             `json:"enum,omitempty"`
	Format      string                    `json:"format,omitempty"`
	Pattern     string                    `json:"pattern,omitempty"`
	MinLength   *int                      `json:"minLength,omitempty"`
	MaxLength   *int                      `json:"maxLength,omitempty"`
	Minimum     *float64                  `json:"minimum,omitempty"`
	Maximum     *float64                  `json:"maximum,omitempty"`
	Default     interface{}               `json:"default,omitempty"`
	Examples    []interface{}             `json:"examples,omitempty"`
	OneOf       []*JSONSchema             `json:"oneOf,omitempty"`
	AllOf       []*JSONSchema             `json:"allOf,omitempty"`
	AnyOf       []*JSONSchema             `json:"anyOf,omitempty"`
	Definitions map[string]*JSONSchema    `json:"definitions,omitempty"`
	Ref         string                    `json:"$ref,omitempty"`
}

// Generator generates JSON Schemas from form definitions
type Generator struct {
	baseURL string
}

// NewGenerator creates a new JSON Schema generator
func NewGenerator(baseURL string) *Generator {
	if baseURL == "" {
		baseURL = "https://api.radibase.com/schemas"
	}
	return &Generator{
		baseURL: baseURL,
	}
}

// GenerateSchemas generates JSON Schemas for all form definitions
func (g *Generator) GenerateSchemas(formDefs map[string]*parser.FormDefinition) map[string]*JSONSchema {
	schemas := make(map[string]*JSONSchema)

	for formName, formDef := range formDefs {
		if formDef == nil {
			continue
		}

		// Generate schemas for create, update, and view operations
		schemas[formName+"_create"] = g.generateCreateSchema(formName, formDef)
		schemas[formName+"_update"] = g.generateUpdateSchema(formName, formDef)
		schemas[formName+"_view"] = g.generateViewSchema(formName, formDef)
		schemas[formName+"_list"] = g.generateListSchema(formName, formDef)
		schemas[formName+"_list_response"] = g.generateListResponseSchema(formName, formDef)
	}

	return schemas
}

// generateCreateSchema generates a JSON Schema for resource creation
func (g *Generator) generateCreateSchema(formName string, formDef *parser.FormDefinition) *JSONSchema {
	schema := &JSONSchema{
		Schema:      "https://json-schema.org/draft/2020-12/schema",
		ID:          fmt.Sprintf("%s/%s_create.json", g.baseURL, formName),
		Title:       fmt.Sprintf("Create %s", formDef.Form.Title),
		Description: fmt.Sprintf("Schema for creating a new %s", formDef.Item.Title),
		Type:        "object",
		Properties:  make(map[string]*JSONSchema),
		Required:    []string{},
	}

	// Add edit fields
	for fieldName, field := range formDef.EditFields {
		fieldSchema := g.fieldToJSONSchema(field)
		schema.Properties[fieldName] = fieldSchema

		// Check if field is required
		if strings.Contains(field.Validation, "required") {
			schema.Required = append(schema.Required, fieldName)
		}
	}

	return schema
}

// generateUpdateSchema generates a JSON Schema for resource updates
func (g *Generator) generateUpdateSchema(formName string, formDef *parser.FormDefinition) *JSONSchema {
	schema := &JSONSchema{
		Schema:      "https://json-schema.org/draft/2020-12/schema",
		ID:          fmt.Sprintf("%s/%s/update", g.baseURL, formName),
		Title:       fmt.Sprintf("Update %s", formDef.Item.Title),
		Description: fmt.Sprintf("Schema for updating an existing %s", formDef.Item.Title),
		Type:        "object",
		Properties:  make(map[string]*JSONSchema),
		// Updates typically don't require all fields
	}

	// Add edit fields (all optional for updates)
	for fieldName, field := range formDef.EditFields {
		schema.Properties[fieldName] = g.fieldToJSONSchema(field)
	}

	return schema
}

// generateViewSchema generates a JSON Schema for resource viewing
func (g *Generator) generateViewSchema(formName string, formDef *parser.FormDefinition) *JSONSchema {
	schema := &JSONSchema{
		Schema:      "https://json-schema.org/draft/2020-12/schema",
		ID:          fmt.Sprintf("%s/%s/view", g.baseURL, formName),
		Title:       fmt.Sprintf("%s View", formDef.Item.Title),
		Description: fmt.Sprintf("Schema for viewing a %s", formDef.Item.Title),
		Type:        "object",
		Properties:  make(map[string]*JSONSchema),
	}

	// Always include ID
	schema.Properties["id"] = &JSONSchema{
		Type:        "string",
		Description: "Unique identifier",
	}

	// Add view fields
	for fieldName, field := range formDef.ViewFields {
		schema.Properties[fieldName] = g.fieldToJSONSchema(field)
	}

	return schema
}

// generateListSchema generates a JSON Schema for resource listing
func (g *Generator) generateListSchema(formName string, formDef *parser.FormDefinition) *JSONSchema {
	schema := &JSONSchema{
		Schema:      "https://json-schema.org/draft/2020-12/schema",
		ID:          fmt.Sprintf("%s/%s_list.json", g.baseURL, formName),
		Title:       fmt.Sprintf("%s List", formDef.Form.Title),
		Description: fmt.Sprintf("Schema for listing %s", formDef.Form.Title),
		Type:        "object",
		Properties:  make(map[string]*JSONSchema),
	}

	// Add list fields
	for fieldName, field := range formDef.ListFields {
		schema.Properties[fieldName] = g.fieldToJSONSchema(field)
	}

	return schema
}

// generateListResponseSchema generates a JSON Schema for resource list response
func (g *Generator) generateListResponseSchema(formName string, formDef *parser.FormDefinition) *JSONSchema {
	itemSchema := &JSONSchema{
		Type:       "object",
		Properties: make(map[string]*JSONSchema),
	}

	// Add list fields to item schema
	for fieldName, field := range formDef.ListFields {
		itemSchema.Properties[fieldName] = g.fieldToJSONSchema(field)
	}

	schema := &JSONSchema{
		Schema:      "https://json-schema.org/draft/2020-12/schema",
		ID:          fmt.Sprintf("%s/%s_list_response.json", g.baseURL, formName),
		Title:       fmt.Sprintf("%s List Response", formDef.Form.Title),
		Description: fmt.Sprintf("Schema for %s list API response", formDef.Form.Title),
		Type:        "object",
		Properties: map[string]*JSONSchema{
			"data": {
				Type:        "array",
				Description: fmt.Sprintf("Array of %s items", formDef.Item.Title),
				Items:       itemSchema,
			},
			"total": {
				Type:        "integer",
				Description: "Total number of items",
				Minimum:     &[]float64{0}[0],
			},
			"page": {
				Type:        "integer",
				Description: "Current page number",
				Minimum:     &[]float64{1}[0],
			},
			"per_page": {
				Type:        "integer",
				Description: "Items per page",
				Minimum:     &[]float64{1}[0],
				Maximum:     &[]float64{100}[0],
			},
		},
		Required: []string{"data", "total"},
	}

	return schema
}

// fieldToJSONSchema converts a parser.Field to a JSON Schema
func (g *Generator) fieldToJSONSchema(field parser.Field) *JSONSchema {
	schema := &JSONSchema{
		Title:       field.Title,
		Description: g.generateFieldDescription(field),
	}

	// Map field type to JSON Schema type
	switch field.Type {
	case "text", "textarea", "password", "email", "url", "select":
		schema.Type = "string"
	case "number":
		schema.Type = "number"
	case "checkbox":
		schema.Type = "boolean"
	case "date":
		schema.Type = "string"
		schema.Format = "date"
	case "datetime":
		schema.Type = "string"
		schema.Format = "date-time"
	default:
		schema.Type = "string"
	}

	// Add format for specific types
	switch field.Type {
	case "email":
		schema.Format = "email"
	case "url":
		schema.Format = "uri"
	case "password":
		schema.Format = "password"
	}

	// Parse and apply validation rules
	if field.Validation != "" {
		g.applyValidationRules(schema, field.Validation)
	}

	// Add default value if present
	if field.DefaultValue != nil {
		schema.Default = field.DefaultValue
	}

	// Generate example
	if example := fields.GenerateExampleValue(field.Code, field); example != "" {
		schema.Examples = []interface{}{example}
	}

	// Handle select fields with init functions
	if field.Type == "select" {
		if field.InitFunction != "" {
			// Add note about dynamic loading
			schema.Description = fmt.Sprintf("%s (values dynamically loaded via %s)",
				schema.Description, field.InitFunction)
		}
		// If we have dependent fields, document them
		if field.DependentCode != "" {
			schema.Description = fmt.Sprintf("%s [depends on: %s]",
				schema.Description, field.DependentCode)
		}
	}

	return schema
}

// generateFieldDescription creates a comprehensive field description
func (g *Generator) generateFieldDescription(field parser.Field) string {
	desc := field.Title

	// Add validation hints
	validationHints := []string{}
	if field.Validation != "" {
		rules := strings.Split(field.Validation, "|")
		for _, rule := range rules {
			parts := strings.SplitN(rule, ":", 2)
			switch parts[0] {
			case "required":
				validationHints = append(validationHints, "Required")
			case "min":
				if len(parts) > 1 {
					if field.Type == "number" {
						validationHints = append(validationHints, fmt.Sprintf("Minimum: %s", parts[1]))
					} else {
						validationHints = append(validationHints, fmt.Sprintf("Min length: %s", parts[1]))
					}
				}
			case "max":
				if len(parts) > 1 {
					if field.Type == "number" {
						validationHints = append(validationHints, fmt.Sprintf("Maximum: %s", parts[1]))
					} else {
						validationHints = append(validationHints, fmt.Sprintf("Max length: %s", parts[1]))
					}
				}
			case "email":
				validationHints = append(validationHints, "Must be valid email")
			case "url":
				validationHints = append(validationHints, "Must be valid URL")
			case "numeric":
				validationHints = append(validationHints, "Must be numeric")
			}
		}
	}

	if len(validationHints) > 0 {
		desc = fmt.Sprintf("%s. %s", desc, strings.Join(validationHints, ", "))
	}

	// Add default value if present
	if field.DefaultValue != nil {
		desc = fmt.Sprintf("%s. Default: %v", desc, field.DefaultValue)
	}

	return desc
}

// applyValidationRules applies validation rules to the schema
func (g *Generator) applyValidationRules(schema *JSONSchema, validation string) {
	rules := strings.Split(validation, "|")

	for _, rule := range rules {
		parts := strings.SplitN(rule, ":", 2)
		ruleName := parts[0]

		switch ruleName {
		case "min":
			if len(parts) > 1 {
				if schema.Type == "string" {
					minLen := g.parseInt(parts[1])
					schema.MinLength = &minLen
				} else if schema.Type == "integer" || schema.Type == "number" {
					minVal := g.parseFloat(parts[1])
					schema.Minimum = &minVal
				}
			}
		case "max":
			if len(parts) > 1 {
				if schema.Type == "string" {
					maxLen := g.parseInt(parts[1])
					schema.MaxLength = &maxLen
				} else if schema.Type == "integer" || schema.Type == "number" {
					maxVal := g.parseFloat(parts[1])
					schema.Maximum = &maxVal
				}
			}
		case "regex", "pattern":
			if len(parts) > 1 && schema.Type == "string" {
				schema.Pattern = parts[1]
			}
		case "email":
			if schema.Type == "string" {
				schema.Format = "email"
			}
		case "url":
			if schema.Type == "string" {
				schema.Format = "uri"
			}
		case "numeric":
			if schema.Type == "string" {
				schema.Pattern = "^[0-9]+$"
			}
		}
	}
}

// Helper functions

func (g *Generator) parseInt(s string) int {
	var val int
	fmt.Sscanf(s, "%d", &val)
	return val
}

func (g *Generator) parseFloat(s string) float64 {
	var val float64
	fmt.Sscanf(s, "%f", &val)
	return val
}