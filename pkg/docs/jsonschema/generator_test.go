package jsonschema

import (
	"strings"
	"testing"

	"rdb-cli/pkg/parser"
)

func TestNewGenerator(t *testing.T) {
	// Test with custom base URL
	gen := NewGenerator("https://custom.example.com")
	if gen == nil {
		t.Fatal("Generator should not be nil")
	}
	if gen.baseURL != "https://custom.example.com" {
		t.Errorf("Expected baseURL https://custom.example.com, got %s", gen.baseURL)
	}

	// Test with empty URL (should use default)
	gen2 := NewGenerator("")
	if gen2.baseURL != "https://api.radibase.com/schemas" {
		t.Errorf("Expected default baseURL, got %s", gen2.baseURL)
	}
}

func TestGenerateSchemas(t *testing.T) {
	gen := NewGenerator("https://test.com/schemas")

	formDefs := map[string]*parser.FormDefinition{
		"users": {
			Form: parser.FormInfo{
				Code:  "users",
				Title: "Users",
			},
			EditFields: map[string]parser.Field{
				"name": {
					Code:       "name",
					Title:      "Name",
					Type:       "text",
					Validation: "required|min:3|max:50",
				},
				"email": {
					Code:       "email",
					Title:      "Email",
					Type:       "email",
					Validation: "required|email",
				},
			},
			ListFields: map[string]parser.Field{
				"id": {
					Code:  "id",
					Title: "ID",
					Type:  "number",
				},
				"name": {
					Code:  "name",
					Title: "Name",
					Type:  "text",
				},
			},
			ViewFields: map[string]parser.Field{
				"id": {
					Code:  "id",
					Title: "ID",
					Type:  "number",
				},
				"name": {
					Code:  "name",
					Title: "Name",
					Type:  "text",
				},
				"created_at": {
					Code:  "created_at",
					Title: "Created At",
					Type:  "datetime",
				},
			},
		},
	}

	schemas := gen.GenerateSchemas(formDefs)

	// Check that schemas were generated for each operation
	expectedSchemas := []string{
		"users_create",
		"users_update",
		"users_view",
		"users_list",
		"users_list_response",
	}

	for _, schemaName := range expectedSchemas {
		if _, exists := schemas[schemaName]; !exists {
			t.Errorf("Expected schema %s to be generated", schemaName)
		}
	}

	// Check create schema
	createSchema := schemas["users_create"]
	if createSchema == nil {
		t.Fatal("Create schema should not be nil")
	}
	if createSchema.Type != "object" {
		t.Errorf("Create schema should be object type, got %s", createSchema.Type)
	}
	if len(createSchema.Required) != 2 {
		t.Errorf("Expected 2 required fields, got %d", len(createSchema.Required))
	}

	// Check list response schema
	listResponse := schemas["users_list_response"]
	if listResponse == nil {
		t.Fatal("List response schema should not be nil")
	}
	if listResponse.Properties["data"].Type != "array" {
		t.Error("List response should have data array")
	}
}

func TestFieldToJSONSchema(t *testing.T) {
	gen := NewGenerator("https://test.com")

	testCases := []struct {
		name         string
		field        parser.Field
		expectedType string
		expectedFormat string
	}{
		{
			name: "text field",
			field: parser.Field{
				Code:  "name",
				Title: "Name",
				Type:  "text",
			},
			expectedType: "string",
		},
		{
			name: "email field",
			field: parser.Field{
				Code:  "email",
				Title: "Email",
				Type:  "email",
			},
			expectedType:   "string",
			expectedFormat: "email",
		},
		{
			name: "url field",
			field: parser.Field{
				Code:  "website",
				Title: "Website",
				Type:  "url",
			},
			expectedType:   "string",
			expectedFormat: "uri",
		},
		{
			name: "number field",
			field: parser.Field{
				Code:  "age",
				Title: "Age",
				Type:  "number",
			},
			expectedType: "number",
		},
		{
			name: "checkbox field",
			field: parser.Field{
				Code:  "active",
				Title: "Active",
				Type:  "checkbox",
			},
			expectedType: "boolean",
		},
		{
			name: "select field",
			field: parser.Field{
				Code:  "status",
				Title: "Status",
				Type:  "select",
			},
			expectedType: "string",
		},
		{
			name: "textarea field",
			field: parser.Field{
				Code:  "description",
				Title: "Description",
				Type:  "textarea",
			},
			expectedType: "string",
		},
		{
			name: "password field",
			field: parser.Field{
				Code:  "password",
				Title: "Password",
				Type:  "password",
			},
			expectedType:   "string",
			expectedFormat: "password",
		},
		{
			name: "datetime field",
			field: parser.Field{
				Code:  "created",
				Title: "Created",
				Type:  "datetime",
			},
			expectedType:   "string",
			expectedFormat: "date-time",
		},
		{
			name: "date field",
			field: parser.Field{
				Code:  "birthday",
				Title: "Birthday",
				Type:  "date",
			},
			expectedType:   "string",
			expectedFormat: "date",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			schema := gen.fieldToJSONSchema(tc.field)

			if schema.Type != tc.expectedType {
				t.Errorf("Expected type %s, got %s", tc.expectedType, schema.Type)
			}

			if tc.expectedFormat != "" && schema.Format != tc.expectedFormat {
				t.Errorf("Expected format %s, got %s", tc.expectedFormat, schema.Format)
			}

			if schema.Title != tc.field.Title {
				t.Errorf("Expected title %s, got %s", tc.field.Title, schema.Title)
			}
		})
	}
}

func TestApplyValidationRules(t *testing.T) {
	gen := NewGenerator("https://test.com")

	testCases := []struct {
		name         string
		validation   string
		checkFunc    func(*JSONSchema) bool
		description  string
	}{
		{
			name:       "required",
			validation: "required",
			checkFunc: func(s *JSONSchema) bool {
				// Required is handled at parent level, not on individual schema
				return true
			},
		},
		{
			name:       "min length",
			validation: "min:5",
			checkFunc: func(s *JSONSchema) bool {
				return s.MinLength != nil && *s.MinLength == 5
			},
		},
		{
			name:       "max length",
			validation: "max:100",
			checkFunc: func(s *JSONSchema) bool {
				return s.MaxLength != nil && *s.MaxLength == 100
			},
		},
		{
			name:       "email pattern",
			validation: "email",
			checkFunc: func(s *JSONSchema) bool {
				return s.Format == "email"
			},
		},
		{
			name:       "url pattern",
			validation: "url",
			checkFunc: func(s *JSONSchema) bool {
				return s.Format == "uri"
			},
		},
		{
			name:       "numeric",
			validation: "numeric",
			checkFunc: func(s *JSONSchema) bool {
				return s.Pattern == "^[0-9]+$"
			},
		},
		{
			name:       "multiple rules",
			validation: "required|min:3|max:50|email",
			checkFunc: func(s *JSONSchema) bool {
				return s.MinLength != nil && *s.MinLength == 3 &&
					s.MaxLength != nil && *s.MaxLength == 50 &&
					s.Format == "email"
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			schema := &JSONSchema{Type: "string"}
			gen.applyValidationRules(schema, tc.validation)

			if !tc.checkFunc(schema) {
				t.Errorf("Validation rule %s not applied correctly", tc.validation)
			}
		})
	}
}

func TestGenerateFieldDescription(t *testing.T) {
	gen := NewGenerator("https://test.com")

	testCases := []struct {
		name     string
		field    parser.Field
		contains []string
	}{
		{
			name: "required field",
			field: parser.Field{
				Code:       "name",
				Title:      "Name",
				Type:       "text",
				Validation: "required",
			},
			contains: []string{"Name", "Required"},
		},
		{
			name: "field with validation",
			field: parser.Field{
				Code:       "email",
				Title:      "Email Address",
				Type:       "email",
				Validation: "required|email|min:5|max:100",
			},
			contains: []string{"Email Address", "Required", "Min length: 5", "Max length: 100"},
		},
		{
			name: "field with default",
			field: parser.Field{
				Code:         "status",
				Title:        "Status",
				Type:         "select",
				DefaultValue: "active",
			},
			contains: []string{"Status", "Default: active"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			desc := gen.generateFieldDescription(tc.field)

			for _, expected := range tc.contains {
				if !contains(desc, expected) {
					t.Errorf("Description should contain '%s', got: %s", expected, desc)
				}
			}
		})
	}
}

func TestGenerateCreateSchema(t *testing.T) {
	gen := NewGenerator("https://test.com/schemas")

	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Code:  "products",
			Title: "Products",
		},
		EditFields: map[string]parser.Field{
			"name": {
				Code:       "name",
				Title:      "Product Name",
				Type:       "text",
				Validation: "required|min:3",
			},
			"price": {
				Code:       "price",
				Title:      "Price",
				Type:       "number",
				Validation: "required|min:0",
			},
			"description": {
				Code:  "description",
				Title: "Description",
				Type:  "textarea",
			},
		},
	}

	schema := gen.generateCreateSchema("products", formDef)

	if schema == nil {
		t.Fatal("Schema should not be nil")
	}

	if schema.ID != "https://test.com/schemas/products_create.json" {
		t.Errorf("Unexpected schema ID: %s", schema.ID)
	}

	if schema.Title != "Create Products" {
		t.Errorf("Expected title 'Create Products', got %s", schema.Title)
	}

	if len(schema.Properties) != 3 {
		t.Errorf("Expected 3 properties, got %d", len(schema.Properties))
	}

	// Check required fields
	if len(schema.Required) != 2 {
		t.Errorf("Expected 2 required fields, got %d", len(schema.Required))
	}

	// Check individual properties
	if nameProp, exists := schema.Properties["name"]; exists {
		if nameProp.Type != "string" {
			t.Errorf("Name should be string type, got %s", nameProp.Type)
		}
		if nameProp.MinLength == nil || *nameProp.MinLength != 3 {
			t.Error("Name should have minLength 3")
		}
	} else {
		t.Error("Name property should exist")
	}

	if priceProp, exists := schema.Properties["price"]; exists {
		if priceProp.Type != "number" {
			t.Errorf("Price should be number type, got %s", priceProp.Type)
		}
		if priceProp.Minimum == nil || *priceProp.Minimum != 0 {
			t.Error("Price should have minimum 0")
		}
	} else {
		t.Error("Price property should exist")
	}
}

func TestGenerateListResponseSchema(t *testing.T) {
	gen := NewGenerator("https://test.com/schemas")

	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Code:  "users",
			Title: "Users",
		},
		ListFields: map[string]parser.Field{
			"id": {
				Code:  "id",
				Title: "ID",
				Type:  "number",
			},
			"name": {
				Code:  "name",
				Title: "Name",
				Type:  "text",
			},
		},
	}

	schemas := gen.GenerateSchemas(map[string]*parser.FormDefinition{
		"users": formDef,
	})

	listResponse := schemas["users_list_response"]
	if listResponse == nil {
		t.Fatal("List response schema should exist")
	}

	// Check structure
	if listResponse.Type != "object" {
		t.Errorf("List response should be object, got %s", listResponse.Type)
	}

	// Check data property
	dataProp := listResponse.Properties["data"]
	if dataProp == nil {
		t.Fatal("Data property should exist")
	}
	if dataProp.Type != "array" {
		t.Errorf("Data should be array, got %s", dataProp.Type)
	}
	if dataProp.Items == nil {
		t.Error("Data should have items schema")
	}

	// Check pagination properties
	expectedProps := []string{"data", "total", "page", "per_page"}
	for _, prop := range expectedProps {
		if _, exists := listResponse.Properties[prop]; !exists {
			t.Errorf("Property %s should exist in list response", prop)
		}
	}
}

func TestParseIntAndFloat(t *testing.T) {
	gen := NewGenerator("https://test.com")

	// Test parseInt
	if gen.parseInt("5") != 5 {
		t.Error("parseInt should parse '5' as 5")
	}
	if gen.parseInt("invalid") != 0 {
		t.Error("parseInt should return 0 for invalid input")
	}

	// Test parseFloat
	if gen.parseFloat("3.14") != 3.14 {
		t.Error("parseFloat should parse '3.14' as 3.14")
	}
	if gen.parseFloat("invalid") != 0 {
		t.Error("parseFloat should return 0 for invalid input")
	}
}

// Helper function
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

// Additional helper for string comparison
func stringSliceContains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}