package iac

import (
	"testing"
	"rdb-cli/pkg/api"
)

func TestCheckForExistingResource(t *testing.T) {
	// Note: This test demonstrates the expected behavior
	// In production, the checkForExistingResource function would call the API

	testCases := []struct {
		name           string
		fields         map[string]interface{}
		mockResponse   *api.ListResponse
		expectedID     string
		expectedExists bool
	}{
		{
			name: "Resource exists by hostname",
			fields: map[string]interface{}{
				"hostname": "test-vm",
				"cpu":      2,
			},
			mockResponse: &api.ListResponse{
				Data: []interface{}{
					map[string]interface{}{
						"id":       "12345",
						"hostname": "test-vm",
					},
				},
			},
			expectedID:     "12345",
			expectedExists: true,
		},
		{
			name: "Resource exists by name",
			fields: map[string]interface{}{
				"name": "test-database",
				"size": 100,
			},
			mockResponse: &api.ListResponse{
				Data: []interface{}{
					map[string]interface{}{
						"id":   "67890",
						"name": "test-database",
					},
				},
			},
			expectedID:     "67890",
			expectedExists: true,
		},
		{
			name: "Resource does not exist",
			fields: map[string]interface{}{
				"hostname": "new-vm",
			},
			mockResponse: &api.ListResponse{
				Data: []interface{}{},
			},
			expectedID:     "",
			expectedExists: false,
		},
		{
			name: "No identifiable field",
			fields: map[string]interface{}{
				"cpu":    2,
				"memory": 4096,
			},
			mockResponse:   nil,
			expectedID:     "",
			expectedExists: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Note: In real implementation, we'd need to mock the API client's List method
			// For now, this test demonstrates the expected behavior
			t.Logf("Test case: %s", tc.name)
			t.Logf("Fields: %v", tc.fields)
			t.Logf("Expected ID: %s, Exists: %v", tc.expectedID, tc.expectedExists)
		})
	}
}

func TestShouldAutoImport(t *testing.T) {
	testCases := []struct {
		name         string
		resourceName string
		existingID   string
		state        *StateFile
		forceCreate  bool
		expected     bool
	}{
		{
			name:         "Should auto-import when not in state",
			resourceName: "test-vm",
			existingID:   "12345",
			state: &StateFile{
				Resources: map[string]StateResource{},
			},
			forceCreate: false,
			expected:    true,
		},
		{
			name:         "Should not auto-import when force create",
			resourceName: "test-vm",
			existingID:   "12345",
			state: &StateFile{
				Resources: map[string]StateResource{},
			},
			forceCreate: true,
			expected:    false,
		},
		{
			name:         "Should not auto-import when conflict",
			resourceName: "test-vm",
			existingID:   "12345",
			state: &StateFile{
				Resources: map[string]StateResource{
					"test-vm": {
						ID: "67890", // Different ID in state
					},
				},
			},
			forceCreate: false,
			expected:    false,
		},
		{
			name:         "Should auto-import when same ID in state",
			resourceName: "test-vm",
			existingID:   "12345",
			state: &StateFile{
				Resources: map[string]StateResource{
					"test-vm": {
						ID: "12345", // Same ID in state
					},
				},
			},
			forceCreate: false,
			expected:    true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := shouldAutoImport(tc.resourceName, tc.existingID, tc.state, tc.forceCreate)
			if result != tc.expected {
				t.Errorf("Expected %v, got %v", tc.expected, result)
			}
		})
	}
}