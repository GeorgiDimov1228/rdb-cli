package rdb

import (
	"testing"
	"time"

	"rdb-cli/pkg/api"
)

func TestNewMenuFilter(t *testing.T) {
	apiClient := &api.Client{}
	module := &Module{}
	
	filter := NewMenuFilter(apiClient, module)
	
	if filter.apiClient != apiClient {
		t.Error("Expected APIClient to be set")
	}
	
	if filter.module != module {
		t.Error("Expected module to be set")
	}
	
	if filter.cache == nil {
		t.Error("Expected cache to be initialized")
	}
	
	if filter.cacheTimeout != 15*time.Minute {
		t.Errorf("Expected cache timeout to be 15 minutes, got %v", filter.cacheTimeout)
	}
	
	if filter.hasCached {
		t.Error("Expected hasCached to be false initially")
	}
}

func TestParseMenuItem(t *testing.T) {
	filter := &MenuFilter{}
	
	tests := []struct {
		name     string
		input    map[string]interface{}
		expected MenuItem
	}{
		{
			name: "basic menu item",
			input: map[string]interface{}{
				"code":   "common_orgs",
				"name":   "Organizations",
				"url":    "/common/orgs",
				"active": float64(1),
				"show":   float64(1),
			},
			expected: MenuItem{
				Code:   "common_orgs",
				Name:   "Organizations",
				URL:    "/common/orgs",
				Active: true,
				Show:   true,
			},
		},
		{
			name: "inactive menu item",
			input: map[string]interface{}{
				"code":   "common_disabled",
				"name":   "Disabled",
				"url":    "/common/disabled",
				"active": float64(0),
				"show":   float64(0),
			},
			expected: MenuItem{
				Code:   "common_disabled",
				Name:   "Disabled",
				URL:    "/common/disabled",
				Active: false,
				Show:   false,
			},
		},
		{
			name: "boolean active/show fields",
			input: map[string]interface{}{
				"code":   "common_test",
				"name":   "Test",
				"url":    "/common/test",
				"active": true,
				"show":   false,
			},
			expected: MenuItem{
				Code:   "common_test",
				Name:   "Test",
				URL:    "/common/test",
				Active: true,
				Show:   false,
			},
		},
		{
			name: "missing fields should default to zero values",
			input: map[string]interface{}{
				"code": "minimal_item",
			},
			expected: MenuItem{
				Code:   "minimal_item",
				Name:   "",
				URL:    "",
				Active: false,
				Show:   false,
			},
		},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := filter.parseMenuItem(test.input)
			
			if result.Code != test.expected.Code {
				t.Errorf("Expected code '%s', got '%s'", test.expected.Code, result.Code)
			}
			if result.Name != test.expected.Name {
				t.Errorf("Expected name '%s', got '%s'", test.expected.Name, result.Name)
			}
			if result.URL != test.expected.URL {
				t.Errorf("Expected URL '%s', got '%s'", test.expected.URL, result.URL)
			}
			if result.Active != test.expected.Active {
				t.Errorf("Expected active %v, got %v", test.expected.Active, result.Active)
			}
			if result.Show != test.expected.Show {
				t.Errorf("Expected show %v, got %v", test.expected.Show, result.Show)
			}
		})
	}
}

func TestParseMenuItemsOldFormat(t *testing.T) {
	filter := &MenuFilter{}
	
	// Test old flat array format
	resp := &api.ListResponse{
		Data: []interface{}{
			map[string]interface{}{
				"code":   "common_orgs",
				"name":   "Organizations",
				"url":    "/common/orgs",
				"active": float64(1),
				"show":   float64(1),
			},
			map[string]interface{}{
				"code":   "common_disabled",
				"name":   "Disabled",
				"url":    "/common/disabled",
				"active": float64(0),
				"show":   float64(1),
			},
		},
	}
	
	items, err := filter.parseMenuItems(resp)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}
	
	if len(items) != 2 {
		t.Errorf("Expected 2 items, got %d", len(items))
	}
	
	if items[0].Code != "common_orgs" {
		t.Errorf("Expected first item code 'common_orgs', got '%s'", items[0].Code)
	}
	
	if items[1].Code != "common_disabled" {
		t.Errorf("Expected second item code 'common_disabled', got '%s'", items[1].Code)
	}
}

func TestParseMenuItemsNewGroupedFormat(t *testing.T) {
	filter := &MenuFilter{}
	
	// Test new grouped format
	resp := &api.ListResponse{
		Data: map[string]interface{}{
			"group_common": map[string]interface{}{
				"1801": map[string]interface{}{
					"code":   "common_orgs",
					"name":   "Organizations",
					"url":    "/common/orgs",
					"active": float64(1),
					"show":   float64(1),
				},
				"4531": map[string]interface{}{
					"code":   "common_client_system_log",
					"name":   "System Log",
					"url":    "/common/client_system_log",
					"active": float64(1),
					"show":   float64(1),
				},
			},
			"group_sell": map[string]interface{}{
				"301": map[string]interface{}{
					"code":   "sell_product_groups",
					"name":   "Product Groups",
					"url":    "/sell/product_groups",
					"active": float64(1),
					"show":   float64(1),
				},
			},
		},
	}
	
	items, err := filter.parseMenuItems(resp)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}
	
	if len(items) != 3 {
		t.Errorf("Expected 3 items, got %d", len(items))
	}
	
	// Check that all expected items are present (order doesn't matter)
	codes := make(map[string]bool)
	for _, item := range items {
		codes[item.Code] = true
	}
	
	expectedCodes := []string{"common_orgs", "common_client_system_log", "sell_product_groups"}
	for _, expectedCode := range expectedCodes {
		if !codes[expectedCode] {
			t.Errorf("Expected to find item with code '%s'", expectedCode)
		}
	}
}

func TestMapMenuItemToResourceNames(t *testing.T) {
	// Create a mock module that implements the GetResourceNameFromForm method
	mockModule := &Module{}
	
	filter := &MenuFilter{
		module: mockModule,
	}
	
	tests := []struct {
		menuItemCode string
		expected     string
	}{
		{"common_orgs", "org"},
		{"host_client_vms", "client_vm"},
		{"sell_products", "product"},
	}
	
	for _, test := range tests {
		t.Run(test.menuItemCode, func(t *testing.T) {
			result := filter.mapMenuItemToResourceNames(test.menuItemCode)
			
			if len(result) != 1 {
				t.Errorf("Expected 1 resource name, got %d", len(result))
			}
			
			// The actual conversion logic is tested in the module tests
			// Here we just verify that the method calls the module's method
			if result[0] != mockModule.GetResourceNameFromForm(test.menuItemCode) {
				t.Errorf("Expected mapMenuItemToResourceNames to use module's GetResourceNameFromForm")
			}
		})
	}
}

func TestClearCache(t *testing.T) {
	filter := &MenuFilter{
		cache:       map[string]bool{"test": true},
		cacheExpiry: time.Now().Add(time.Hour),
		hasCached:   true,
	}
	
	filter.ClearCache()
	
	if len(filter.cache) != 0 {
		t.Error("Expected cache to be empty after ClearCache")
	}
	
	if !filter.cacheExpiry.IsZero() {
		t.Error("Expected cacheExpiry to be zero after ClearCache")
	}
	
	if filter.hasCached {
		t.Error("Expected hasCached to be false after ClearCache")
	}
}

func TestGetAccessibleResourcesWithFallback(t *testing.T) {
	// Test with nil API client to simulate error condition
	filter := &MenuFilter{
		apiClient: nil, // This will cause an error when trying to make API calls
	}
	
	allResources := []string{"vm", "ssh_key", "org", "product"}
	
	// This should fail and return fallback
	result, success, err := filter.GetAccessibleResourcesWithFallback(allResources)
	
	// Should return false for success since API call will fail
	if success {
		t.Error("Expected success to be false with nil API client")
	}
	
	// Should return all resources as fallback
	if len(result) != len(allResources) {
		t.Errorf("Expected fallback to return all %d resources, got %d", len(allResources), len(result))
	}
	
	for i, resource := range allResources {
		if result[i] != resource {
			t.Errorf("Expected fallback resource %d to be '%s', got '%s'", i, resource, result[i])
		}
	}
	
	if err == nil {
		t.Error("Expected error to be returned when filtering fails")
	}
}

func TestExtractMenuItemsFromSlice(t *testing.T) {
	filter := &MenuFilter{}
	
	dataSlice := []interface{}{
		map[string]interface{}{
			"code":   "common_orgs",
			"name":   "Organizations",
			"active": float64(1),
			"show":   float64(1),
		},
		map[string]interface{}{
			"code":   "common_disabled",
			"name":   "Disabled",
			"active": float64(0),
			"show":   float64(1),
		},
	}
	
	items := filter.extractMenuItemsFromSlice(dataSlice)
	
	if len(items) != 2 {
		t.Errorf("Expected 2 items, got %d", len(items))
	}
	
	if items[0].Code != "common_orgs" {
		t.Errorf("Expected first item code 'common_orgs', got '%s'", items[0].Code)
	}
	
	if items[1].Code != "common_disabled" {
		t.Errorf("Expected second item code 'common_disabled', got '%s'", items[1].Code)
	}
}

func TestExtractMenuItemsFromGroupedData(t *testing.T) {
	filter := &MenuFilter{}
	
	dataMap := map[string]interface{}{
		"group_common": map[string]interface{}{
			"1801": map[string]interface{}{
				"code":   "common_orgs",
				"name":   "Organizations",
				"active": float64(1),
				"show":   float64(1),
			},
		},
		"group_sell": map[string]interface{}{
			"301": map[string]interface{}{
				"code":   "sell_products",
				"name":   "Products",
				"active": float64(1),
				"show":   float64(1),
			},
		},
	}
	
	items := filter.extractMenuItemsFromGroupedData(dataMap)
	
	if len(items) != 2 {
		t.Errorf("Expected 2 items, got %d", len(items))
	}
	
	codes := make(map[string]bool)
	for _, item := range items {
		codes[item.Code] = true
	}
	
	if !codes["common_orgs"] {
		t.Error("Expected to find common_orgs in results")
	}
	
	if !codes["sell_products"] {
		t.Error("Expected to find sell_products in results")
	}
}