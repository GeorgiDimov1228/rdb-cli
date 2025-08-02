package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	baseURL := "https://api.example.com"
	bearerToken := "test-token-123"

	client := NewClient(baseURL, bearerToken)

	if client.BaseURL != baseURL {
		t.Errorf("Expected BaseURL '%s', got '%s'", baseURL, client.BaseURL)
	}

	if client.BearerToken != bearerToken {
		t.Errorf("Expected BearerToken '%s', got '%s'", bearerToken, client.BearerToken)
	}

	if client.HTTPClient == nil {
		t.Error("Expected HTTPClient to be initialized")
	}

	if client.HTTPClient.Timeout != 10*time.Second {
		t.Errorf("Expected timeout 10s, got %v", client.HTTPClient.Timeout)
	}
}

func TestNewClientTrimsTrailingSlash(t *testing.T) {
	baseURL := "https://api.example.com/"
	expected := "https://api.example.com"

	client := NewClient(baseURL, "token")

	if client.BaseURL != expected {
		t.Errorf("Expected BaseURL '%s', got '%s'", expected, client.BaseURL)
	}
}

func TestMakeRequest(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		endpoint       string
		body           interface{}
		serverResponse string
		serverStatus   int
		expectError    bool
	}{
		{
			name:           "GET request success",
			method:         "GET",
			endpoint:       "/test",
			body:           nil,
			serverResponse: `{"data": "test"}`,
			serverStatus:   200,
			expectError:    false,
		},
		{
			name:           "POST request with body",
			method:         "POST",
			endpoint:       "/test",
			body:           map[string]interface{}{"key": "value"},
			serverResponse: `{"data": "created"}`,
			serverStatus:   201,
			expectError:    false,
		},
		{
			name:           "Server error",
			method:         "GET",
			endpoint:       "/test",
			body:           nil,
			serverResponse: `{"error": "server error"}`,
			serverStatus:   500,
			expectError:    false, // makeRequest doesn't check status codes
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Verify headers
				if r.Header.Get("Authorization") != "Bearer test-token" {
					t.Errorf("Expected Authorization header 'Bearer test-token', got '%s'", r.Header.Get("Authorization"))
				}
				if r.Header.Get("Content-Type") != "application/json" {
					t.Errorf("Expected Content-Type 'application/json', got '%s'", r.Header.Get("Content-Type"))
				}
				if r.Header.Get("Accept") != "application/json" {
					t.Errorf("Expected Accept 'application/json', got '%s'", r.Header.Get("Accept"))
				}

				// Verify method
				if r.Method != tt.method {
					t.Errorf("Expected method '%s', got '%s'", tt.method, r.Method)
				}

				// Verify endpoint
				if r.URL.Path != tt.endpoint {
					t.Errorf("Expected path '%s', got '%s'", tt.endpoint, r.URL.Path)
				}

				w.WriteHeader(tt.serverStatus)
				w.Write([]byte(tt.serverResponse))
			}))
			defer server.Close()

			client := NewClient(server.URL, "test-token")
			resp, err := client.makeRequest(tt.method, tt.endpoint, tt.body)

			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if err == nil {
				defer resp.Body.Close()
				if resp.StatusCode != tt.serverStatus {
					t.Errorf("Expected status %d, got %d", tt.serverStatus, resp.StatusCode)
				}
			}
		})
	}
}

func TestMakeRequestWithInvalidJSON(t *testing.T) {
	client := NewClient("http://example.com", "test-token")
	
	// Create a body that can't be marshaled to JSON
	invalidBody := map[string]interface{}{
		"invalid": make(chan int), // channels can't be marshaled to JSON
	}

	_, err := client.makeRequest("POST", "/test", invalidBody)
	if err == nil {
		t.Error("Expected error for invalid JSON body")
	}
	if !strings.Contains(err.Error(), "failed to marshal request body") {
		t.Errorf("Expected marshal error, got: %v", err)
	}
}

func TestList(t *testing.T) {
	tests := []struct {
		name           string
		endpoint       string
		params         map[string]string
		serverResponse string
		serverStatus   int
		expectError    bool
		expectedTotal  int
	}{
		{
			name:     "successful list",
			endpoint: "/api/vms",
			params:   map[string]string{"limit": "10", "page": "1"},
			serverResponse: `{
				"data": [{"id": 1, "name": "vm1"}, {"id": 2, "name": "vm2"}],
				"total": 2,
				"page": 1,
				"per_page": 10,
				"total_pages": 1
			}`,
			serverStatus:  200,
			expectError:   false,
			expectedTotal: 2,
		},
		{
			name:     "empty list",
			endpoint: "/api/vms",
			params:   map[string]string{},
			serverResponse: `{
				"data": [],
				"total": 0,
				"page": 1,
				"per_page": 10,
				"total_pages": 0
			}`,
			serverStatus:  200,
			expectError:   false,
			expectedTotal: 0,
		},
		{
			name:           "server error",
			endpoint:       "/api/vms",
			params:         map[string]string{},
			serverResponse: `{"error": "server error"}`,
			serverStatus:   500,
			expectError:    true,
			expectedTotal:  0,
		},
		{
			name:           "invalid JSON response",
			endpoint:       "/api/vms",
			params:         map[string]string{},
			serverResponse: `invalid json`,
			serverStatus:   200,
			expectError:    true,
			expectedTotal:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Verify query parameters
				for key, expectedValue := range tt.params {
					if r.URL.Query().Get(key) != expectedValue {
						t.Errorf("Expected query param '%s'='%s', got '%s'", key, expectedValue, r.URL.Query().Get(key))
					}
				}

				w.WriteHeader(tt.serverStatus)
				w.Write([]byte(tt.serverResponse))
			}))
			defer server.Close()

			client := NewClient(server.URL, "test-token")
			resp, err := client.List(tt.endpoint, tt.params)

			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if !tt.expectError && err == nil {
				if resp.Total != tt.expectedTotal {
					t.Errorf("Expected total %d, got %d", tt.expectedTotal, resp.Total)
				}
			}
		})
	}
}

func TestGet(t *testing.T) {
	tests := []struct {
		name           string
		endpoint       string
		id             string
		serverResponse string
		serverStatus   int
		expectError    bool
	}{
		{
			name:           "successful get",
			endpoint:       "/api/vms",
			id:             "123",
			serverResponse: `{"data": {"id": 123, "name": "vm1"}}`,
			serverStatus:   200,
			expectError:    false,
		},
		{
			name:           "not found",
			endpoint:       "/api/vms",
			id:             "999",
			serverResponse: `{"error": "not found"}`,
			serverStatus:   404,
			expectError:    true,
		},
		{
			name:           "invalid JSON response",
			endpoint:       "/api/vms",
			id:             "123",
			serverResponse: `invalid json`,
			serverStatus:   200,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				expectedPath := tt.endpoint + "/" + tt.id
				if r.URL.Path != expectedPath {
					t.Errorf("Expected path '%s', got '%s'", expectedPath, r.URL.Path)
				}

				w.WriteHeader(tt.serverStatus)
				w.Write([]byte(tt.serverResponse))
			}))
			defer server.Close()

			client := NewClient(server.URL, "test-token")
			resp, err := client.Get(tt.endpoint, tt.id)

			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if !tt.expectError && err == nil {
				if resp.Data == nil {
					t.Error("Expected data to be non-nil")
				}
			}
		})
	}
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name           string
		endpoint       string
		data           map[string]interface{}
		serverResponse string
		serverStatus   int
		expectError    bool
	}{
		{
			name:           "successful create with 201",
			endpoint:       "/api/vms",
			data:           map[string]interface{}{"name": "test-vm"},
			serverResponse: `{"data": {"id": 123, "name": "test-vm"}}`,
			serverStatus:   201,
			expectError:    false,
		},
		{
			name:           "successful create with 200",
			endpoint:       "/api/vms",
			data:           map[string]interface{}{"name": "test-vm"},
			serverResponse: `{"data": {"id": 123, "name": "test-vm"}}`,
			serverStatus:   200,
			expectError:    false,
		},
		{
			name:           "validation error",
			endpoint:       "/api/vms",
			data:           map[string]interface{}{"name": ""},
			serverResponse: `{"error": "validation failed"}`,
			serverStatus:   400,
			expectError:    true,
		},
		{
			name:           "invalid JSON response",
			endpoint:       "/api/vms",
			data:           map[string]interface{}{"name": "test-vm"},
			serverResponse: `invalid json`,
			serverStatus:   201,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Verify it's a POST request
				if r.Method != "POST" {
					t.Errorf("Expected POST method, got %s", r.Method)
				}

				// Verify request body - data is sent directly, not wrapped
				var reqBody map[string]interface{}
				if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
					t.Errorf("Failed to decode request body: %v", err)
				}

				if len(reqBody) != len(tt.data) {
					t.Errorf("Expected %d data fields, got %d", len(tt.data), len(reqBody))
				}

				w.WriteHeader(tt.serverStatus)
				w.Write([]byte(tt.serverResponse))
			}))
			defer server.Close()

			client := NewClient(server.URL, "test-token")
			resp, err := client.Create(tt.endpoint, tt.data)

			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if !tt.expectError && err == nil {
				if resp.Data == nil {
					t.Error("Expected data to be non-nil")
				}
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	tests := []struct {
		name           string
		endpoint       string
		id             string
		data           map[string]interface{}
		serverResponse string
		serverStatus   int
		expectError    bool
	}{
		{
			name:           "successful update",
			endpoint:       "/api/vms",
			id:             "123",
			data:           map[string]interface{}{"name": "updated-vm"},
			serverResponse: `{"data": {"id": 123, "name": "updated-vm"}}`,
			serverStatus:   200,
			expectError:    false,
		},
		{
			name:           "not found",
			endpoint:       "/api/vms",
			id:             "999",
			data:           map[string]interface{}{"name": "updated-vm"},
			serverResponse: `{"error": "not found"}`,
			serverStatus:   404,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Verify it's a POST request
				if r.Method != "POST" {
					t.Errorf("Expected POST method, got %s", r.Method)
				}

				expectedPath := tt.endpoint + "/" + tt.id
				if r.URL.Path != expectedPath {
					t.Errorf("Expected path '%s', got '%s'", expectedPath, r.URL.Path)
				}

				w.WriteHeader(tt.serverStatus)
				w.Write([]byte(tt.serverResponse))
			}))
			defer server.Close()

			client := NewClient(server.URL, "test-token")
			resp, err := client.Update(tt.endpoint, tt.id, tt.data)

			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if !tt.expectError && err == nil {
				if resp.Data == nil {
					t.Error("Expected data to be non-nil")
				}
			}
		})
	}
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name           string
		endpoint       string
		id             string
		serverResponse string
		serverStatus   int
		expectError    bool
	}{
		{
			name:           "successful delete with 200",
			endpoint:       "/api/vms",
			id:             "123",
			serverResponse: `{"message": "deleted"}`,
			serverStatus:   200,
			expectError:    false,
		},
		{
			name:           "successful delete with 204",
			endpoint:       "/api/vms",
			id:             "123",
			serverResponse: ``,
			serverStatus:   204,
			expectError:    false,
		},
		{
			name:           "not found",
			endpoint:       "/api/vms",
			id:             "999",
			serverResponse: `{"error": "not found"}`,
			serverStatus:   404,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Verify it's a DELETE request
				if r.Method != "DELETE" {
					t.Errorf("Expected DELETE method, got %s", r.Method)
				}

				expectedPath := tt.endpoint + "/" + tt.id
				if r.URL.Path != expectedPath {
					t.Errorf("Expected path '%s', got '%s'", expectedPath, r.URL.Path)
				}

				w.WriteHeader(tt.serverStatus)
				w.Write([]byte(tt.serverResponse))
			}))
			defer server.Close()

			client := NewClient(server.URL, "test-token")
			_, err := client.Delete(tt.endpoint, tt.id)

			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestAction(t *testing.T) {
	tests := []struct {
		name           string
		endpoint       string
		id             string
		action         string
		data           map[string]interface{}
		serverResponse string
		serverStatus   int
		expectError    bool
	}{
		{
			name:           "successful action",
			endpoint:       "/api/vms",
			id:             "123",
			action:         "start",
			data:           map[string]interface{}{"force": true},
			serverResponse: `{"data": {"id": 123, "status": "running"}}`,
			serverStatus:   200,
			expectError:    false,
		},
		{
			name:           "action failed",
			endpoint:       "/api/vms",
			id:             "123",
			action:         "start",
			data:           map[string]interface{}{},
			serverResponse: `{"error": "action failed"}`,
			serverStatus:   400,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Verify it's a POST request
				if r.Method != "POST" {
					t.Errorf("Expected POST method, got %s", r.Method)
				}

				expectedPath := fmt.Sprintf("%s/%s/actions", tt.endpoint, tt.id)
				if r.URL.Path != expectedPath {
					t.Errorf("Expected path '%s', got '%s'", expectedPath, r.URL.Path)
				}

				// Verify request body
				var reqBody ActionRequest
				if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
					t.Errorf("Failed to decode request body: %v", err)
				}

				if reqBody.Action != tt.action {
					t.Errorf("Expected action '%s', got '%s'", tt.action, reqBody.Action)
				}

				w.WriteHeader(tt.serverStatus)
				w.Write([]byte(tt.serverResponse))
			}))
			defer server.Close()

			client := NewClient(server.URL, "test-token")
			resp, err := client.Action(tt.endpoint, tt.id, tt.action, tt.data)

			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if !tt.expectError && err == nil {
				if resp.Data == nil {
					t.Error("Expected data to be non-nil")
				}
			}
		})
	}
}

func TestClientWithNetworkError(t *testing.T) {
	// Test with unreachable server
	client := NewClient("http://unreachable.server.local", "test-token")
	
	_, err := client.List("/api/test", map[string]string{})
	if err == nil {
		t.Error("Expected network error but got none")
	}
}

func TestListWithInvalidURL(t *testing.T) {
	client := NewClient("http://[::1]:namedport", "test-token") // Invalid URL
	
	_, err := client.List("/api/test", map[string]string{})
	if err == nil {
		t.Error("Expected URL parsing error but got none")
	}
}