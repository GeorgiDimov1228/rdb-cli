package interactive

import (
	"errors"
	"strings"
	"testing"

	"rdb-cli/pkg/parser"
)

func TestOptionsFetcher_FetchOptions_Success(t *testing.T) {
	// Create mock API client with test data
	mockClient := NewMockAPIClient()
	
	testData := []interface{}{
		CreateTestOption(1, "opt1", "Option 1"),
		CreateTestOption(2, "opt2", "Option 2"),
		CreateTestOption(3, "opt3", "Option 3"),
	}
	
	mockClient.SetListResponse(CreateTestAPIResponse(testData))
	
	// Use the mock options fetcher directly
	mockFetcher := &MockOptionsFetcher{mockClient: mockClient}
	
	// Create test field
	field := parser.Field{
		Code:         "test_field",
		InitFunction: "loadTestOptions",
		InitHelper:   "host",
	}
	
	// Fetch options
	options, err := mockFetcher.FetchOptions(field)
	
	// Verify results
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}
	
	if len(options) != 3 {
		t.Errorf("Expected 3 options, got: %d", len(options))
	}
	
	// Check first option
	if options[0].ID != "1" {
		t.Errorf("Expected first option ID '1', got: %s", options[0].ID)
	}
	if options[0].Code != "opt1" {
		t.Errorf("Expected first option code 'opt1', got: %s", options[0].Code)
	}
	if options[0].Name != "Option 1" {
		t.Errorf("Expected first option name 'Option 1', got: %s", options[0].Name)
	}
	
	// Verify API call was made correctly
	lastCall := mockClient.GetLastCall()
	if lastCall == nil {
		t.Error("Expected API call to be made")
	} else {
		if lastCall.Endpoint != "/host/tests" {
			t.Errorf("Expected endpoint '/host/tests', got: %s", lastCall.Endpoint)
		}
		if lastCall.Params["limit"] != "0" {
			t.Errorf("Expected limit param '0', got: %s", lastCall.Params["limit"])
		}
		if lastCall.Params["raw"] != "1" {
			t.Errorf("Expected raw param '1', got: %s", lastCall.Params["raw"])
		}
	}
}

func TestOptionsFetcher_FetchOptions_APIError(t *testing.T) {
	// Create mock API client with error
	mockClient := NewMockAPIClient()
	mockClient.SetListError(errors.New("API connection failed"))
	
	// Create mock options fetcher
	mockFetcher := &MockOptionsFetcher{mockClient: mockClient}
	
	// Create test field
	field := parser.Field{
		Code:         "test_field",
		InitFunction: "loadTestOptions",
		InitHelper:   "host",
	}
	
	// Fetch options
	options, err := mockFetcher.FetchOptions(field)
	
	// Verify error handling
	if err == nil {
		t.Error("Expected error due to API failure")
	}
	
	if options != nil {
		t.Error("Expected nil options on error")
	}
	
	if !strings.Contains(err.Error(), "failed to fetch options") {
		t.Errorf("Expected error message to contain 'failed to fetch options', got: %s", err.Error())
	}
}

func TestOptionsFetcher_FetchOptions_MissingInitConfig(t *testing.T) {
	mockClient := NewMockAPIClient()
	mockFetcher := &MockOptionsFetcher{mockClient: mockClient}
	
	testCases := []struct {
		name         string
		field        parser.Field
		expectedError string
	}{
		{
			name: "Missing InitFunction",
			field: parser.Field{
				Code:       "test_field",
				InitHelper: "host",
			},
			expectedError: "does not have init configuration",
		},
		{
			name: "Missing InitHelper",
			field: parser.Field{
				Code:         "test_field",
				InitFunction: "loadTestOptions",
			},
			expectedError: "does not have init configuration",
		},
		{
			name: "Missing both",
			field: parser.Field{
				Code: "test_field",
			},
			expectedError: "does not have init configuration",
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			options, err := mockFetcher.FetchOptions(tc.field)
			
			if err == nil {
				t.Error("Expected error for missing init configuration")
			}
			
			if options != nil {
				t.Error("Expected nil options on error")
			}
			
			if !strings.Contains(err.Error(), tc.expectedError) {
				t.Errorf("Expected error message to contain '%s', got: %s", tc.expectedError, err.Error())
			}
		})
	}
}

func TestOptionsFetcher_buildEndpoint_HostHelper(t *testing.T) {
	mockFetcher := &MockOptionsFetcher{mockClient: NewMockAPIClient()}
	
	testCases := []struct {
		initFunction string
		expected     string
	}{
		{"loadVmOptions", "/host/vms"},
		{"loadUserOptions", "/host/users"},
		{"loadSshKeyOptions", "/host/ssh_keys"},
		{"loadCloudProviderOptions", "/host/cloud_providers"},
		{"loadDbTypeOptions", "/host/db_types"},
		{"loadVmImageOptions", "/host/vm_images"},
		{"loadDcOptions", "/host/dcs"},
	}
	
	for _, tc := range testCases {
		t.Run(tc.initFunction, func(t *testing.T) {
			endpoint := mockFetcher.buildEndpoint(tc.initFunction, "host")
			if endpoint != tc.expected {
				t.Errorf("Expected endpoint '%s', got: '%s'", tc.expected, endpoint)
			}
		})
	}
}

func TestOptionsFetcher_buildEndpoint_CommonHelper(t *testing.T) {
	mockFetcher := &MockOptionsFetcher{mockClient: NewMockAPIClient()}
	
	testCases := []struct {
		initFunction string
		expected     string
	}{
		{"loadUserOptions", "/common/users"},
		{"loadRoleOptions", "/common/roles"},
		{"loadOrgOptions", "/common/orgs"},
		{"loadQueueOptions", "/common/queues"},
	}
	
	for _, tc := range testCases {
		t.Run(tc.initFunction, func(t *testing.T) {
			endpoint := mockFetcher.buildEndpoint(tc.initFunction, "common")
			if endpoint != tc.expected {
				t.Errorf("Expected endpoint '%s', got: '%s'", tc.expected, endpoint)
			}
		})
	}
}

func TestOptionsFetcher_buildEndpoint_SellHelper(t *testing.T) {
	mockFetcher := &MockOptionsFetcher{mockClient: NewMockAPIClient()}
	
	testCases := []struct {
		initFunction string
		expected     string
	}{
		{"loadProductOptions", "/sell/products"},
		{"loadProductGroupOptions", "/sell/product_groups"},
		{"loadCompanyOptions", "/sell/companies"},
	}
	
	for _, tc := range testCases {
		t.Run(tc.initFunction, func(t *testing.T) {
			endpoint := mockFetcher.buildEndpoint(tc.initFunction, "sell")
			if endpoint != tc.expected {
				t.Errorf("Expected endpoint '%s', got: '%s'", tc.expected, endpoint)
			}
		})
	}
}

func TestOptionsFetcher_buildEndpoint_InvalidHelper(t *testing.T) {
	mockFetcher := &MockOptionsFetcher{mockClient: NewMockAPIClient()}
	
	endpoint := mockFetcher.buildEndpoint("loadTestOptions", "invalid")
	if endpoint != "" {
		t.Errorf("Expected empty endpoint for invalid helper, got: '%s'", endpoint)
	}
}

func TestOptionsFetcher_extractResourceName_Pluralization(t *testing.T) {
	mockFetcher := &MockOptionsFetcher{mockClient: NewMockAPIClient()}
	
	testCases := []struct {
		initFunction string
		expected     string
	}{
		// Regular pluralization
		{"loadVmOptions", "vms"},
		{"loadUserOptions", "users"},
		{"loadRoleOptions", "roles"},
		
		// Y to IES
		{"loadCompanyOptions", "companies"},
		{"loadCityOptions", "cities"},
		
		// Already ends with S
		{"loadDbOptions", "dbs"}, // Should add ES
		
		// Complex words
		{"loadSshKeyOptions", "ssh_keys"},
		{"loadVmImageOptions", "vm_images"},
		{"loadCloudProviderOptions", "cloud_providers"},
		{"loadProductGroupOptions", "product_groups"},
	}
	
	for _, tc := range testCases {
		t.Run(tc.initFunction, func(t *testing.T) {
			resourceName := mockFetcher.extractResourceName(tc.initFunction)
			if resourceName != tc.expected {
				t.Errorf("Expected resource name '%s', got: '%s'", tc.expected, resourceName)
			}
		})
	}
}

func TestOptionsFetcher_extractResourceName_InvalidFormat(t *testing.T) {
	mockFetcher := &MockOptionsFetcher{mockClient: NewMockAPIClient()}
	
	invalidCases := []string{
		"notLoadFunction",
		"loadWithoutOptions",
		"Options",
		"load",
		"",
		"loadOptions", // Missing middle part
	}
	
	for _, invalidFunc := range invalidCases {
		t.Run(invalidFunc, func(t *testing.T) {
			resourceName := mockFetcher.extractResourceName(invalidFunc)
			if resourceName != "" {
				t.Errorf("Expected empty resource name for invalid function '%s', got: '%s'", invalidFunc, resourceName)
			}
		})
	}
}

func TestOptionsFetcher_parseAPIResponse_ValidData(t *testing.T) {
	mockFetcher := &MockOptionsFetcher{mockClient: NewMockAPIClient()}
	
	testData := []interface{}{
		map[string]interface{}{
			"id":    1,
			"code":  "test1",
			"title": "Test Option 1",
		},
		map[string]interface{}{
			"id":   "2",
			"code": "test2",
			"name": "Test Option 2", // Using 'name' instead of 'title'
		},
		map[string]interface{}{
			"id":    3,
			"title": "Test Option 3", // Missing code
		},
	}
	
	options, err := mockFetcher.parseAPIResponse(testData)
	
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}
	
	if len(options) != 3 {
		t.Errorf("Expected 3 options, got: %d", len(options))
	}
	
	// Check first option
	if options[0].ID != "1" {
		t.Errorf("Expected first option ID '1', got: %s", options[0].ID)
	}
	if options[0].Code != "test1" {
		t.Errorf("Expected first option code 'test1', got: %s", options[0].Code)
	}
	if options[0].Name != "Test Option 1" {
		t.Errorf("Expected first option name 'Test Option 1', got: %s", options[0].Name)
	}
	
	// Check second option (uses 'name' field)
	if options[1].Name != "Test Option 2" {
		t.Errorf("Expected second option name 'Test Option 2', got: %s", options[1].Name)
	}
}

func TestOptionsFetcher_parseAPIResponse_InvalidData(t *testing.T) {
	mockFetcher := &MockOptionsFetcher{mockClient: NewMockAPIClient()}
	
	testCases := []struct {
		name string
		data []interface{}
		expectedCount int
	}{
		{
			name: "Non-map items",
			data: []interface{}{
				"invalid string",
				123,
				[]string{"array"},
			},
			expectedCount: 0,
		},
		{
			name: "Missing ID field",
			data: []interface{}{
				map[string]interface{}{
					"code":  "test1",
					"title": "Test Option 1",
				},
			},
			expectedCount: 0,
		},
		{
			name: "Empty data",
			data: []interface{}{},
			expectedCount: 0,
		},
		{
			name: "Mixed valid and invalid",
			data: []interface{}{
				map[string]interface{}{
					"id":    1,
					"title": "Valid Option",
				},
				"invalid string",
				map[string]interface{}{
					"code": "no-id",
				},
			},
			expectedCount: 1,
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			options, err := mockFetcher.parseAPIResponse(tc.data)
			
			if err != nil {
				t.Errorf("Expected no error, got: %v", err)
			}
			
			if len(options) != tc.expectedCount {
				t.Errorf("Expected %d options, got: %d", tc.expectedCount, len(options))
			}
		})
	}
}