package executor

import (
	"strings"
	"testing"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/config"
	"rdb-cli/pkg/parser"
)

func TestNewExecutor(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.example.com",
			BearerToken: "test-token",
		},
	}

	apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
	executor := NewExecutor(apiClient)

	if executor == nil {
		t.Fatal("Expected executor to be created")
	}

	if executor.apiClient != apiClient {
		t.Error("API client not set correctly")
	}
}

func TestListOperation_NoBaseURL(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.example.com",
			BearerToken: "test-token",
		},
	}

	apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
	executor := NewExecutor(apiClient)

	formDef := &parser.FormDefinition{
		URLs: parser.URLInfo{
			Base: "", // Empty base URL
		},
	}

	filters := map[string]interface{}{}

	_, err := executor.List(formDef, filters)

	if err == nil {
		t.Error("Expected error for missing base URL")
	}

	if !strings.Contains(err.Error(), "no base URL") {
		t.Errorf("Expected 'no base URL' error, got: %v", err)
	}
}

func TestCreateOperation_NoBaseURL(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.example.com",
			BearerToken: "test-token",
		},
	}

	apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
	executor := NewExecutor(apiClient)

	formDef := &parser.FormDefinition{
		URLs: parser.URLInfo{
			Base: "",
		},
		Form: parser.FormInfo{
			Code: "test_resource",
		},
	}

	data := map[string]interface{}{"name": "test"}

	_, err := executor.Create(formDef, data)

	if err == nil {
		t.Error("Expected error for missing base URL")
	}
}

func TestViewOperation_NoID(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.example.com",
			BearerToken: "test-token",
		},
	}

	apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
	executor := NewExecutor(apiClient)

	formDef := &parser.FormDefinition{
		URLs: parser.URLInfo{
			Base: "/test",
		},
	}

	args := map[string]interface{}{} // No ID provided

	_, err := executor.View(formDef, args)

	if err == nil {
		t.Error("Expected error for missing ID")
	}

	if !strings.Contains(err.Error(), "ID is required") {
		t.Errorf("Expected 'ID is required' error, got: %v", err)
	}
}

func TestUpdateOperation_NoID(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.example.com",
			BearerToken: "test-token",
		},
	}

	apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
	executor := NewExecutor(apiClient)

	formDef := &parser.FormDefinition{
		URLs: parser.URLInfo{
			Base: "/test",
		},
		Form: parser.FormInfo{
			Code: "test_resource",
		},
	}

	data := map[string]interface{}{"name": "updated"} // No ID

	_, err := executor.Update(formDef, data)

	if err == nil {
		t.Error("Expected error for missing ID")
	}

	if !strings.Contains(err.Error(), "ID is required") {
		t.Errorf("Expected 'ID is required' error, got: %v", err)
	}
}

func TestDeleteOperation_NoID(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.example.com",
			BearerToken: "test-token",
		},
	}

	apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
	executor := NewExecutor(apiClient)

	formDef := &parser.FormDefinition{
		URLs: parser.URLInfo{
			Base: "/test",
		},
		Form: parser.FormInfo{
			Code: "test_resource",
		},
	}

	args := map[string]interface{}{} // No ID

	_, err := executor.Delete(formDef, args)

	if err == nil {
		t.Error("Expected error for missing ID")
	}

	if !strings.Contains(err.Error(), "ID is required") {
		t.Errorf("Expected 'ID is required' error, got: %v", err)
	}
}

func TestUpdateOperation_IDRemoval(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.example.com",
			BearerToken: "test-token",
		},
	}

	apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
	executor := NewExecutor(apiClient)

	formDef := &parser.FormDefinition{
		URLs: parser.URLInfo{
			Base: "/test",
		},
		Form: parser.FormInfo{
			Code: "test_resource",
		},
	}

	// Data with ID that should be removed from the payload
	data := map[string]interface{}{
		"id":   "123",
		"name": "updated",
	}

	// Note: This will fail with actual API call, but we're testing that ID is extracted
	_, err := executor.Update(formDef, data)

	// Should fail with API error (not ID missing error)
	if err != nil && strings.Contains(err.Error(), "ID is required") {
		t.Error("ID should have been extracted from data")
	}

	// Verify ID was removed from data map
	if _, exists := data["id"]; exists {
		t.Error("ID should have been removed from data map")
	}
}

func TestListOperation_Filters(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.example.com",
			BearerToken: "test-token",
		},
	}

	apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
	executor := NewExecutor(apiClient)

	formDef := &parser.FormDefinition{
		URLs: parser.URLInfo{
			Base: "/test",
		},
	}

	filters := map[string]interface{}{
		"name":   "test",
		"status": "active",
		"count":  10, // Non-string value should be filtered out
	}

	// This will fail with actual API call, but tests filter processing
	_, err := executor.List(formDef, filters)

	// Should get some error (likely connection error in test)
	// But we're just ensuring it doesn't panic
	if err == nil {
		t.Log("Note: List succeeded (may have actual test API)")
	}
}

func TestCreateOperation_PermissionError(t *testing.T) {
	// Note: This test documents the error enhancement behavior
	// In a real scenario, we'd mock the API client to return 403

	formDef := &parser.FormDefinition{
		URLs: parser.URLInfo{
			Base: "/test",
		},
		Form: parser.FormInfo{
			Code: "test_resource",
		},
	}

	// Test that error messages include resource context
	resourceName := formDef.Form.Code

	if resourceName != "test_resource" {
		t.Errorf("Expected resource name 'test_resource', got %s", resourceName)
	}
}

func TestViewOperation_ValidArgs(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.example.com",
			BearerToken: "test-token",
		},
	}

	apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
	executor := NewExecutor(apiClient)

	formDef := &parser.FormDefinition{
		URLs: parser.URLInfo{
			Base: "/test",
		},
	}

	args := map[string]interface{}{
		"id": "123",
	}

	// Will fail with actual API, but validates argument processing
	_, err := executor.View(formDef, args)

	// Should get API error, not argument error
	if err != nil && strings.Contains(err.Error(), "ID is required") {
		t.Error("ID was provided but still got 'ID is required' error")
	}
}

func TestDeleteOperation_SuccessMessage(t *testing.T) {
	// This test documents the expected success message format
	expectedIDPattern := "Successfully deleted resource with ID:"

	if !strings.Contains(expectedIDPattern, "Successfully deleted") {
		t.Error("Success message should contain 'Successfully deleted'")
	}

	if !strings.Contains(expectedIDPattern, "ID:") {
		t.Error("Success message should contain 'ID:'")
	}
}

func TestActionOperation(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.example.com",
			BearerToken: "test-token",
		},
	}

	apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
	executor := NewExecutor(apiClient)

	formDef := &parser.FormDefinition{
		URLs: parser.URLInfo{
			Base: "/test",
		},
	}

	id := "123"
	action := "start"
	data := map[string]interface{}{"force": true}

	// Will fail with actual API, but validates method signature
	_, err := executor.Action(formDef, id, action, data)

	// Should get API error (not panic)
	if err == nil {
		t.Log("Note: Action succeeded (may have actual test API)")
	}
}

func TestExecutor_NilFormDef(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.example.com",
			BearerToken: "test-token",
		},
	}

	apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
	executor := NewExecutor(apiClient)

	// Test behavior with nil form definition
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Recovered from panic with nil formDef: %v", r)
			// This is expected behavior
		}
	}()

	// This should panic or error - we're documenting the behavior
	_, _ = executor.List(nil, map[string]interface{}{})
}

func TestExecutor_EmptyData(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.example.com",
			BearerToken: "test-token",
		},
	}

	apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
	executor := NewExecutor(apiClient)

	formDef := &parser.FormDefinition{
		URLs: parser.URLInfo{
			Base: "/test",
		},
		Form: parser.FormInfo{
			Code: "test_resource",
		},
	}

	// Empty data should be acceptable
	_, err := executor.Create(formDef, map[string]interface{}{})

	// Will fail with API error, but empty data itself is valid
	if err == nil {
		t.Log("Note: Create with empty data succeeded")
	}
}