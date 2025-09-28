package openapi

import (
	"fmt"
	"strconv"
	"strings"

	"rdb-cli/pkg/fields"
	"rdb-cli/pkg/parser"
)

// OpenAPISpec represents an OpenAPI 3.0 specification
type OpenAPISpec struct {
	OpenAPI    string                `json:"openapi"`
	Info       Info                  `json:"info"`
	Servers    []Server              `json:"servers"`
	Paths      map[string]PathItem   `json:"paths"`
	Components Components            `json:"components"`
	Security   []SecurityRequirement `json:"security,omitempty"`
}

// Info contains API metadata
type Info struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Version     string  `json:"version"`
	Contact     Contact `json:"contact,omitempty"`
}

// Contact information
type Contact struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
	URL   string `json:"url,omitempty"`
}

// Server represents an API server
type Server struct {
	URL         string                    `json:"url"`
	Description string                    `json:"description,omitempty"`
	Variables   map[string]ServerVariable `json:"variables,omitempty"`
}

// ServerVariable for templated server URLs
type ServerVariable struct {
	Default     string   `json:"default"`
	Description string   `json:"description,omitempty"`
	Enum        []string `json:"enum,omitempty"`
}

// PathItem represents operations on a path
type PathItem struct {
	Get    *Operation `json:"get,omitempty"`
	Post   *Operation `json:"post,omitempty"`
	Put    *Operation `json:"put,omitempty"`
	Delete *Operation `json:"delete,omitempty"`
	Patch  *Operation `json:"patch,omitempty"`
}

// Operation represents an API operation
type Operation struct {
	Tags        []string              `json:"tags,omitempty"`
	Summary     string                `json:"summary,omitempty"`
	Description string                `json:"description,omitempty"`
	OperationID string                `json:"operationId,omitempty"`
	Parameters  []Parameter           `json:"parameters,omitempty"`
	RequestBody *RequestBody          `json:"requestBody,omitempty"`
	Responses   map[string]Response   `json:"responses"`
	Security    []SecurityRequirement `json:"security,omitempty"`
}

// Parameter for operations
type Parameter struct {
	Name        string      `json:"name"`
	In          string      `json:"in"` // query, header, path, cookie
	Description string      `json:"description,omitempty"`
	Required    bool        `json:"required,omitempty"`
	Schema      *Schema     `json:"schema,omitempty"`
	Example     interface{} `json:"example,omitempty"`
}

// RequestBody for operations
type RequestBody struct {
	Description string               `json:"description,omitempty"`
	Required    bool                 `json:"required,omitempty"`
	Content     map[string]MediaType `json:"content"`
}

// Response from operations
type Response struct {
	Description string               `json:"description"`
	Content     map[string]MediaType `json:"content,omitempty"`
}

// MediaType for request/response content
type MediaType struct {
	Schema  *Schema     `json:"schema,omitempty"`
	Example interface{} `json:"example,omitempty"`
}

// Schema for data models
type Schema struct {
	Type        string                 `json:"type,omitempty"`
	Format      string                 `json:"format,omitempty"`
	Properties  map[string]*Schema     `json:"properties,omitempty"`
	Required    []string               `json:"required,omitempty"`
	Items       *Schema                `json:"items,omitempty"`
	Ref         string                 `json:"$ref,omitempty"`
	Description string                 `json:"description,omitempty"`
	Example     interface{}            `json:"example,omitempty"`
	Enum        []interface{}          `json:"enum,omitempty"`
	Default     interface{}            `json:"default,omitempty"`
	MinLength   *int                   `json:"minLength,omitempty"`
	MaxLength   *int                   `json:"maxLength,omitempty"`
	Minimum     *float64               `json:"minimum,omitempty"`
	Maximum     *float64               `json:"maximum,omitempty"`
	Pattern     string                 `json:"pattern,omitempty"`
}

// Components for reusable elements
type Components struct {
	Schemas         map[string]*Schema        `json:"schemas,omitempty"`
	SecuritySchemes map[string]SecurityScheme `json:"securitySchemes,omitempty"`
}

// SecurityScheme for authentication
type SecurityScheme struct {
	Type         string `json:"type"`
	Scheme       string `json:"scheme,omitempty"`
	BearerFormat string `json:"bearerFormat,omitempty"`
	Description  string `json:"description,omitempty"`
}

// SecurityRequirement for operations
type SecurityRequirement map[string][]string

// Converter converts RDB form definitions to OpenAPI spec
type Converter struct {
	baseURL string
	version string
}

// NewConverter creates a new OpenAPI converter
func NewConverter(baseURL, version string) *Converter {
	if baseURL == "" {
		baseURL = "https://api.radibase.com"
	}
	if version == "" {
		version = "1.0.0"
	}
	return &Converter{
		baseURL: baseURL,
		version: version,
	}
}

// ConvertToOpenAPI converts form definitions to OpenAPI spec
func (c *Converter) ConvertToOpenAPI(formDefs map[string]*parser.FormDefinition) (*OpenAPISpec, error) {
	spec := &OpenAPISpec{
		OpenAPI: "3.0.3",
		Info: Info{
			Title:       "RDB CLI API",
			Description: "Radibase Cloud Infrastructure Management API - Generated from 402 JSON form definitions",
			Version:     c.version,
			Contact: Contact{
				Name:  "Radibase Support",
				Email: "support@radibase.com",
				URL:   "https://radibase.com",
			},
		},
		Servers: []Server{
			{
				URL:         c.baseURL,
				Description: "Production API Server",
			},
		},
		Paths:      make(map[string]PathItem),
		Components: Components{
			Schemas:         make(map[string]*Schema),
			SecuritySchemes: make(map[string]SecurityScheme),
		},
	}

	// Add bearer token security scheme
	spec.Components.SecuritySchemes["bearerAuth"] = SecurityScheme{
		Type:         "http",
		Scheme:       "bearer",
		BearerFormat: "JWT",
		Description:  "Bearer token authentication",
	}

	// Add global security requirement
	spec.Security = []SecurityRequirement{
		{"bearerAuth": []string{}},
	}

	// Convert each form definition
	for formName, formDef := range formDefs {
		if formDef == nil {
			continue
		}

		// Generate paths for this resource
		c.generateResourcePaths(spec, formName, formDef)

		// Generate schemas for this resource
		c.generateResourceSchemas(spec, formName, formDef)
	}

	return spec, nil
}

// generateResourcePaths creates API paths for a resource
func (c *Converter) generateResourcePaths(spec *OpenAPISpec, formName string, formDef *parser.FormDefinition) {
	basePath := formDef.URLs.Base
	if basePath == "" {
		basePath = "/api/" + formName
	}

	resourceName := c.getResourceName(formName)
	tag := formDef.Form.Title
	if tag == "" {
		tag = resourceName
	}

	// LIST operation
	spec.Paths[basePath] = PathItem{
		Get: &Operation{
			Tags:        []string{tag},
			Summary:     fmt.Sprintf("List %s", formDef.Form.Title),
			Description: fmt.Sprintf("Retrieve a list of %s with optional filtering", strings.ToLower(formDef.Form.Title)),
			OperationID: fmt.Sprintf("list%s", c.toPascalCase(resourceName)),
			Parameters:  c.generateListParameters(formDef),
			Responses: map[string]Response{
				"200": {
					Description: "Successful response",
					Content: map[string]MediaType{
						"application/json": {
							Schema: &Schema{
								Type: "object",
								Properties: map[string]*Schema{
									"data": {
										Type: "array",
										Items: &Schema{
											Ref: fmt.Sprintf("#/components/schemas/%s", c.toPascalCase(resourceName)),
										},
									},
									"total": {
										Type:        "integer",
										Description: "Total number of items",
									},
								},
							},
						},
					},
				},
			},
		},
		Post: &Operation{
			Tags:        []string{tag},
			Summary:     fmt.Sprintf("Create %s", formDef.Item.Title),
			Description: fmt.Sprintf("Create a new %s", strings.ToLower(formDef.Item.Title)),
			OperationID: fmt.Sprintf("create%s", c.toPascalCase(resourceName)),
			RequestBody: &RequestBody{
				Required:    true,
				Description: fmt.Sprintf("%s data", formDef.Item.Title),
				Content: map[string]MediaType{
					"application/json": {
						Schema: &Schema{
							Ref: fmt.Sprintf("#/components/schemas/%sCreate", c.toPascalCase(resourceName)),
						},
					},
				},
			},
			Responses: map[string]Response{
				"201": {
					Description: "Resource created successfully",
					Content: map[string]MediaType{
						"application/json": {
							Schema: &Schema{
								Ref: fmt.Sprintf("#/components/schemas/%s", c.toPascalCase(resourceName)),
							},
						},
					},
				},
			},
		},
	}

	// Single resource operations
	itemPath := basePath + "/{id}"
	spec.Paths[itemPath] = PathItem{
		Get: &Operation{
			Tags:        []string{tag},
			Summary:     fmt.Sprintf("Get %s", formDef.Item.Title),
			Description: fmt.Sprintf("Retrieve a specific %s by ID", strings.ToLower(formDef.Item.Title)),
			OperationID: fmt.Sprintf("get%s", c.toPascalCase(resourceName)),
			Parameters: []Parameter{
				{
					Name:        "id",
					In:          "path",
					Description: fmt.Sprintf("%s ID", formDef.Item.Title),
					Required:    true,
					Schema: &Schema{
						Type: "string",
					},
				},
			},
			Responses: map[string]Response{
				"200": {
					Description: "Successful response",
					Content: map[string]MediaType{
						"application/json": {
							Schema: &Schema{
								Ref: fmt.Sprintf("#/components/schemas/%s", c.toPascalCase(resourceName)),
							},
						},
					},
				},
				"404": {
					Description: "Resource not found",
				},
			},
		},
		Put: &Operation{
			Tags:        []string{tag},
			Summary:     fmt.Sprintf("Update %s", formDef.Item.Title),
			Description: fmt.Sprintf("Update an existing %s", strings.ToLower(formDef.Item.Title)),
			OperationID: fmt.Sprintf("update%s", c.toPascalCase(resourceName)),
			Parameters: []Parameter{
				{
					Name:        "id",
					In:          "path",
					Description: fmt.Sprintf("%s ID", formDef.Item.Title),
					Required:    true,
					Schema: &Schema{
						Type: "string",
					},
				},
			},
			RequestBody: &RequestBody{
				Required:    true,
				Description: fmt.Sprintf("Updated %s data", formDef.Item.Title),
				Content: map[string]MediaType{
					"application/json": {
						Schema: &Schema{
							Ref: fmt.Sprintf("#/components/schemas/%sUpdate", c.toPascalCase(resourceName)),
						},
					},
				},
			},
			Responses: map[string]Response{
				"200": {
					Description: "Resource updated successfully",
					Content: map[string]MediaType{
						"application/json": {
							Schema: &Schema{
								Ref: fmt.Sprintf("#/components/schemas/%s", c.toPascalCase(resourceName)),
							},
						},
					},
				},
				"404": {
					Description: "Resource not found",
				},
			},
		},
		Delete: &Operation{
			Tags:        []string{tag},
			Summary:     fmt.Sprintf("Delete %s", formDef.Item.Title),
			Description: fmt.Sprintf("Delete a %s", strings.ToLower(formDef.Item.Title)),
			OperationID: fmt.Sprintf("delete%s", c.toPascalCase(resourceName)),
			Parameters: []Parameter{
				{
					Name:        "id",
					In:          "path",
					Description: fmt.Sprintf("%s ID", formDef.Item.Title),
					Required:    true,
					Schema: &Schema{
						Type: "string",
					},
				},
			},
			Responses: map[string]Response{
				"204": {
					Description: "Resource deleted successfully",
				},
				"404": {
					Description: "Resource not found",
				},
			},
		},
	}

	// Add custom actions if available
	if formDef.Actions != nil {
		c.generateActionPaths(spec, basePath, formName, formDef, tag)
	}
}

// generateActionPaths creates paths for custom actions
func (c *Converter) generateActionPaths(spec *OpenAPISpec, basePath, formName string, formDef *parser.FormDefinition, tag string) {
	// Actions can be either a map or a struct
	if actions, ok := formDef.Actions.(map[string]interface{}); ok {
		for actionName, actionDef := range actions {
			if actionMap, ok := actionDef.(map[string]interface{}); ok {
				actionPath := basePath + "/{id}/" + actionName

				title := ""
				if t, ok := actionMap["title"].(string); ok {
					title = t
				}

				spec.Paths[actionPath] = PathItem{
					Post: &Operation{
						Tags:        []string{tag},
						Summary:     title,
						Description: fmt.Sprintf("Execute %s action", actionName),
						OperationID: fmt.Sprintf("%s_%s", formName, actionName),
						Parameters: []Parameter{
							{
								Name:        "id",
								In:          "path",
								Description: "Resource ID",
								Required:    true,
								Schema:      &Schema{Type: "string"},
							},
						},
						Responses: map[string]Response{
							"200": {
								Description: "Action executed successfully",
							},
						},
					},
				}
			}
		}
	}
}

// generateListParameters creates parameters for list operations
func (c *Converter) generateListParameters(formDef *parser.FormDefinition) []Parameter {
	params := []Parameter{
		{
			Name:        "limit",
			In:          "query",
			Description: "Number of items to return",
			Schema: &Schema{
				Type:    "integer",
				Default: 20,
			},
		},
		{
			Name:        "offset",
			In:          "query",
			Description: "Number of items to skip",
			Schema: &Schema{
				Type:    "integer",
				Default: 0,
			},
		},
	}

	// Add filter fields as query parameters
	for fieldName, field := range formDef.FilterFields {
		param := Parameter{
			Name:        fieldName,
			In:          "query",
			Description: field.Title,
			Schema:      c.fieldToSchema(field),
		}
		params = append(params, param)
	}

	return params
}

// generateResourceSchemas creates schemas for a resource
func (c *Converter) generateResourceSchemas(spec *OpenAPISpec, formName string, formDef *parser.FormDefinition) {
	resourceName := c.toPascalCase(c.getResourceName(formName))

	// Main resource schema (for viewing)
	viewSchema := &Schema{
		Type:       "object",
		Properties: make(map[string]*Schema),
	}

	// Add view fields
	for fieldName, field := range formDef.ViewFields {
		viewSchema.Properties[fieldName] = c.fieldToSchema(field)
	}

	// Always include ID field
	if _, hasID := viewSchema.Properties["id"]; !hasID {
		viewSchema.Properties["id"] = &Schema{
			Type:        "string",
			Description: "Unique identifier",
		}
	}

	spec.Components.Schemas[resourceName] = viewSchema

	// Create schema (for POST requests)
	createSchema := &Schema{
		Type:       "object",
		Properties: make(map[string]*Schema),
		Required:   []string{},
	}

	for fieldName, field := range formDef.EditFields {
		createSchema.Properties[fieldName] = c.fieldToSchema(field)

		// Check if field is required
		if strings.Contains(field.Validation, "required") {
			createSchema.Required = append(createSchema.Required, fieldName)
		}
	}

	spec.Components.Schemas[resourceName+"Create"] = createSchema

	// Update schema (for PUT requests)
	updateSchema := &Schema{
		Type:       "object",
		Properties: make(map[string]*Schema),
	}

	for fieldName, field := range formDef.EditFields {
		updateSchema.Properties[fieldName] = c.fieldToSchema(field)
	}

	spec.Components.Schemas[resourceName+"Update"] = updateSchema
}

// fieldToSchema converts a parser.Field to an OpenAPI schema
func (c *Converter) fieldToSchema(field parser.Field) *Schema {
	schema := &Schema{
		Type:        c.mapFieldType(field.Type),
		Description: field.Title,
	}

	// Add validation constraints
	if field.Validation != "" {
		constraints := c.parseValidation(field.Validation)
		if min, ok := constraints["min"]; ok {
			if schema.Type == "string" {
				minLen, _ := strconv.Atoi(min)
				schema.MinLength = &minLen
			} else if schema.Type == "number" || schema.Type == "integer" {
				minVal, _ := strconv.ParseFloat(min, 64)
				schema.Minimum = &minVal
			}
		}
		if max, ok := constraints["max"]; ok {
			if schema.Type == "string" {
				maxLen, _ := strconv.Atoi(max)
				schema.MaxLength = &maxLen
			} else if schema.Type == "number" || schema.Type == "integer" {
				maxVal, _ := strconv.ParseFloat(max, 64)
				schema.Maximum = &maxVal
			}
		}
		if pattern, ok := constraints["regex"]; ok {
			schema.Pattern = pattern
		}
	}

	// Add format based on field type
	switch field.Type {
	case "email":
		schema.Format = "email"
	case "url":
		schema.Format = "uri"
	case "date":
		schema.Format = "date"
	case "datetime":
		schema.Format = "date-time"
	case "password":
		schema.Format = "password"
	}

	// Add default value if present
	if field.DefaultValue != nil {
		schema.Default = field.DefaultValue
	}

	// Generate example value for the field
	if exampleValue := c.generateFieldExample(field); exampleValue != nil {
		schema.Example = exampleValue
	}

	// If field is a select with init function, note it in description
	if field.Type == "select" && field.InitFunction != "" {
		schema.Description = fmt.Sprintf("%s (dynamically loaded via %s)", field.Title, field.InitFunction)
	}

	return schema
}

// mapFieldType maps form field types to OpenAPI types
func (c *Converter) mapFieldType(fieldType string) string {
	switch fieldType {
	case "text", "textarea", "password", "email", "url", "select", "date", "datetime":
		return "string"
	case "number":
		return "integer"
	case "checkbox":
		return "boolean"
	default:
		return "string"
	}
}

// parseValidation parses validation rules into a map
func (c *Converter) parseValidation(validation string) map[string]string {
	constraints := make(map[string]string)
	rules := strings.Split(validation, "|")

	for _, rule := range rules {
		parts := strings.SplitN(rule, ":", 2)
		if len(parts) == 2 {
			constraints[parts[0]] = parts[1]
		} else {
			constraints[parts[0]] = "true"
		}
	}

	return constraints
}

// generateFieldExample generates an example value for a field
func (c *Converter) generateFieldExample(field parser.Field) interface{} {
	// Use the existing GenerateExampleValue function from fields package
	exampleStr := fields.GenerateExampleValue(field.Code, field)
	if exampleStr == "" {
		return nil
	}

	// Convert to appropriate type based on field type
	switch c.mapFieldType(field.Type) {
	case "integer":
		if val, err := strconv.Atoi(exampleStr); err == nil {
			return val
		}
	case "number":
		if val, err := strconv.ParseFloat(exampleStr, 64); err == nil {
			return val
		}
	case "boolean":
		return exampleStr == "true" || exampleStr == "1"
	}

	return exampleStr
}

// Helper methods

func (c *Converter) getResourceName(formName string) string {
	// Remove prefixes and suffixes to get clean resource name
	name := strings.TrimPrefix(formName, "host_")
	name = strings.TrimPrefix(name, "client_")
	name = strings.TrimPrefix(name, "sell_")
	name = strings.TrimPrefix(name, "common_")

	// Handle plurals more carefully
	if strings.HasSuffix(name, "ies") {
		name = strings.TrimSuffix(name, "ies") + "y"
	} else if strings.HasSuffix(name, "es") {
		name = strings.TrimSuffix(name, "es")
	} else if strings.HasSuffix(name, "s") {
		name = strings.TrimSuffix(name, "s")
	}

	return name
}

func (c *Converter) toPascalCase(s string) string {
	words := strings.Split(s, "_")
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(word[0:1]) + word[1:]
		}
	}
	return strings.Join(words, "")
}

// contains checks if a string contains a substring
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}