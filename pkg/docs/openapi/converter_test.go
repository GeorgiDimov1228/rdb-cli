package openapi

import (
	"testing"

	"rdb-cli/pkg/parser"
)

func TestNewConverter(t *testing.T) {
	converter := NewConverter("https://api.test.com", "test-token")

	if converter == nil {
		t.Fatal("Converter should not be nil")
	}

	// We can't test private fields, but we can verify the converter was created
	// The actual functionality will be tested through the public ConvertToOpenAPI method
}

func TestConvertToOpenAPI(t *testing.T) {
	converter := NewConverter("https://api.test.com", "test-token")

	// Create test form definitions
	formDefs := map[string]*parser.FormDefinition{
		"test_resource": {
			Form: parser.FormInfo{
				Code:  "test_resource",
				Title: "Test Resource",
			},
			URLs: parser.URLInfo{
				Base: "/test/resources",
			},
			EditFields: map[string]parser.Field{
				"name": {
					Code:       "name",
					Title:      "Name",
					Type:       "text",
					Validation: "required",
				},
				"description": {
					Code:  "description",
					Title: "Description",
					Type:  "textarea",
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
		},
	}

	spec, err := converter.ConvertToOpenAPI(formDefs)
	if err != nil {
		t.Fatalf("ConvertToOpenAPI failed: %v", err)
	}

	if spec == nil {
		t.Fatal("Spec should not be nil")
	}

	if spec.OpenAPI != "3.0.3" {
		t.Errorf("Expected OpenAPI 3.0.3, got %s", spec.OpenAPI)
	}

	if spec.Info.Title != "RDB CLI API" {
		t.Errorf("Expected title RDB CLI API, got %s", spec.Info.Title)
	}

	// Check that paths were generated
	if len(spec.Paths) == 0 {
		t.Error("No paths were generated")
	}

	// Check that the base path exists
	if _, exists := spec.Paths["/test/resources"]; !exists {
		t.Error("Expected path /test/resources to exist")
	}

	// Check that schemas were generated
	if len(spec.Components.Schemas) == 0 {
		t.Error("No schemas were generated")
	}
}

func TestConvertToOpenAPIWithMultipleResources(t *testing.T) {
	converter := NewConverter("https://api.test.com", "test-token")

	// Create test form definitions with different types
	formDefs := map[string]*parser.FormDefinition{
		"users": {
			Form: parser.FormInfo{
				Code:  "users",
				Title: "Users",
			},
			URLs: parser.URLInfo{
				Base: "/users",
			},
			EditFields: map[string]parser.Field{
				"email": {
					Code:       "email",
					Title:      "Email",
					Type:       "email",
					Validation: "required|email",
				},
				"password": {
					Code:       "password",
					Title:      "Password",
					Type:       "password",
					Validation: "required|min:8",
				},
			},
		},
		"products": {
			Form: parser.FormInfo{
				Code:  "products",
				Title: "Products",
			},
			URLs: parser.URLInfo{
				Base: "/products",
			},
			EditFields: map[string]parser.Field{
				"price": {
					Code:       "price",
					Title:      "Price",
					Type:       "number",
					Validation: "required|min:0",
				},
				"in_stock": {
					Code:  "in_stock",
					Title: "In Stock",
					Type:  "checkbox",
				},
			},
		},
	}

	spec, err := converter.ConvertToOpenAPI(formDefs)
	if err != nil {
		t.Fatalf("ConvertToOpenAPI failed: %v", err)
	}

	// Check that multiple paths were generated
	if len(spec.Paths) < 2 {
		t.Errorf("Expected at least 2 paths, got %d", len(spec.Paths))
	}

	// Check that user paths exist
	if _, exists := spec.Paths["/users"]; !exists {
		t.Error("Expected path /users to exist")
	}

	// Check that product paths exist
	if _, exists := spec.Paths["/products"]; !exists {
		t.Error("Expected path /products to exist")
	}

	// Check that multiple schemas were generated
	if len(spec.Components.Schemas) < 2 {
		t.Errorf("Expected at least 2 schemas, got %d", len(spec.Components.Schemas))
	}
}

func TestConvertToOpenAPIEmptyInput(t *testing.T) {
	converter := NewConverter("https://api.test.com", "test-token")

	// Test with empty form definitions
	spec, err := converter.ConvertToOpenAPI(map[string]*parser.FormDefinition{})
	if err != nil {
		t.Fatalf("ConvertToOpenAPI should handle empty input: %v", err)
	}

	if spec == nil {
		t.Fatal("Spec should not be nil even with empty input")
	}

	if len(spec.Paths) != 0 {
		t.Errorf("Expected 0 paths for empty input, got %d", len(spec.Paths))
	}
}

func TestConvertToOpenAPIWithActions(t *testing.T) {
	converter := NewConverter("https://api.test.com", "test-token")

	formDefs := map[string]*parser.FormDefinition{
		"vms": {
			Form: parser.FormInfo{
				Code:  "vms",
				Title: "Virtual Machines",
			},
			URLs: parser.URLInfo{
				Base: "/vms",
			},
			Actions: map[string]interface{}{
				"start": map[string]interface{}{
					"code":  "start",
					"title": "Start VM",
					"type":  "action",
				},
				"stop": map[string]interface{}{
					"code":  "stop",
					"title": "Stop VM",
					"type":  "action",
				},
			},
		},
	}

	spec, err := converter.ConvertToOpenAPI(formDefs)
	if err != nil {
		t.Fatalf("ConvertToOpenAPI failed: %v", err)
	}

	// Check that action paths were generated
	startPath := "/vms/{id}/start"
	if _, exists := spec.Paths[startPath]; !exists {
		t.Errorf("Expected action path %s to exist", startPath)
	}

	stopPath := "/vms/{id}/stop"
	if _, exists := spec.Paths[stopPath]; !exists {
		t.Errorf("Expected action path %s to exist", stopPath)
	}
}

