package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"rdb-cli/pkg/config"
)

// TestClient_ComprehensiveScenarios covers all edge cases, error conditions, and integration scenarios
func TestClient_ComprehensiveScenarios(t *testing.T) {
	t.Run("Construction", func(t *testing.T) {
		testClientConstruction(t)
	})
	
	t.Run("Request Making", func(t *testing.T) {
		testRequestMaking(t)
	})
	
	t.Run("Error Handling", func(t *testing.T) {
		testErrorHandling(t)
	})
	
	t.Run("Response Processing", func(t *testing.T) {
		testResponseProcessing(t)
	})
	
	t.Run("CRUD Operations", func(t *testing.T) {
		testCRUDOperations(t)
	})
	
	t.Run("Edge Cases", func(t *testing.T) {
		testEdgeCases(t)
	})
	
	t.Run("Debug Logging", func(t *testing.T) {
		testDebugLogging(t)
	})
	
	t.Run("Integration Scenarios", func(t *testing.T) {
		testIntegrationScenarios(t)
	})
}

func testClientConstruction(t *testing.T) {
	t.Run("NewClient_Success", func(t *testing.T) {
		client := NewClient("https://api.example.com", "token123")
		
		if client.BaseURL != "https://api.example.com" {
			t.Errorf("Expected BaseURL to be 'https://api.example.com', got '%s'", client.BaseURL)
		}
		
		if client.BearerToken != "token123" {
			t.Errorf("Expected BearerToken to be 'token123', got '%s'", client.BearerToken)
		}
		
		if client.HTTPClient.Timeout != 10*time.Second {
			t.Errorf("Expected timeout to be 10s, got %v", client.HTTPClient.Timeout)
		}
	})
	
	t.Run("NewClient_TrailingSlashRemoval", func(t *testing.T) {
		client := NewClient("https://api.example.com/", "token123")
		
		if client.BaseURL != "https://api.example.com" {
			t.Errorf("Expected BaseURL trailing slash to be removed, got '%s'", client.BaseURL)
		}
	})
	
	t.Run("NewClientWithConfig_CustomConfig", func(t *testing.T) {
		cfg := &config.Config{
			Debug: config.DebugConfig{Enabled: true},
		}
		
		client := NewClientWithConfig("https://api.example.com", "token123", cfg)
		
		if client.Config != cfg {
			t.Error("Expected custom config to be set")
		}
	})
}

func testRequestMaking(t *testing.T) {
	t.Run("makeRequest_ValidJSON", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status": "ok"}`))
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		data := map[string]interface{}{"key": "value"}
		
		resp, err := client.makeRequest("POST", "/test", data)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}
	})
	
	t.Run("makeRequest_NilBody", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			if len(body) != 0 {
				t.Error("Expected empty body for nil input")
			}
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		
		_, err := client.makeRequest("GET", "/test", nil)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
	})
	
	t.Run("makeRequest_InvalidJSON", func(t *testing.T) {
		client := NewClient("https://api.example.com", "token123")
		
		// Create a value that cannot be marshaled to JSON
		invalidData := make(map[string]interface{})
		invalidData["invalid"] = make(chan int) // channels cannot be marshaled
		
		_, err := client.makeRequest("POST", "/test", invalidData)
		if err == nil {
			t.Error("Expected error for invalid JSON data")
		}
		
		if !strings.Contains(err.Error(), "failed to marshal request body") {
			t.Errorf("Expected marshal error, got: %v", err)
		}
	})
	
	t.Run("makeRequest_InvalidURL", func(t *testing.T) {
		client := NewClient("invalid://url", "token123")
		
		_, err := client.makeRequest("GET", "/test", nil)
		if err == nil {
			t.Error("Expected error for invalid URL")
		}
	})
	
	t.Run("makeRequest_Headers", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Verify headers
			if r.Header.Get("Authorization") != "Bearer token123" {
				t.Errorf("Expected Authorization header, got '%s'", r.Header.Get("Authorization"))
			}
			
			if r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("Expected Content-Type header, got '%s'", r.Header.Get("Content-Type"))
			}
			
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		
		_, err := client.makeRequest("POST", "/test", map[string]string{"key": "value"})
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
	})
}

func testErrorHandling(t *testing.T) {
	t.Run("HTTP_StatusCodes", func(t *testing.T) {
		testCases := []struct {
			statusCode int
			expectError bool
		}{
			{http.StatusOK, false}, // GET should only return 200
			{http.StatusCreated, true}, // GET shouldn't return 201
			{http.StatusNoContent, true}, // GET shouldn't return 204
			{http.StatusBadRequest, true},
			{http.StatusUnauthorized, true},
			{http.StatusForbidden, true},
			{http.StatusNotFound, true},
			{http.StatusInternalServerError, true},
		}
		
		for _, tc := range testCases {
			t.Run(fmt.Sprintf("Status_%d", tc.statusCode), func(t *testing.T) {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(tc.statusCode)
					if tc.statusCode == http.StatusOK {
						w.Write([]byte(`{"data": {"id": 123, "name": "test"}}`))
					} else {
						w.Write([]byte(`{"error": "test error"}`))
					}
				}))
				defer server.Close()
				
				client := NewClient(server.URL, "token123")
				
				_, err := client.Get("/test", "123")
				
				if tc.expectError {
					if err == nil {
						t.Errorf("Expected error for status code %d", tc.statusCode)
					}
				} else {
					if err != nil {
						t.Errorf("Unexpected error for status code %d: %v", tc.statusCode, err)
					}
				}
			})
		}
	})
	
	t.Run("Network_Failures", func(t *testing.T) {
		// Test with non-existent server
		client := NewClient("http://localhost:99999", "token123")
		
		_, err := client.Get("/test", "123")
		if err == nil {
			t.Error("Expected network error")
		}
	})
	
	t.Run("Timeout_Handling", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Simulate slow response
			time.Sleep(50 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		client.HTTPClient.Timeout = 10 * time.Millisecond // Very short timeout
		
		_, err := client.Get("/test", "123")
		if err == nil {
			t.Error("Expected timeout error")
		}
	})
	
	t.Run("Malformed_JSON_Response", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"invalid": json}`)) // Invalid JSON
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		
		_, err := client.Get("/test", "123")
		if err == nil {
			t.Error("Expected JSON parsing error")
		}
	})
}

func testResponseProcessing(t *testing.T) {
	t.Run("Empty_Response_Body", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
			// No body
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		
		resp, err := client.Delete("/test", "123")
		if err != nil {
			t.Fatalf("Expected no error for empty response, got %v", err)
		}
		
		if resp == nil {
			t.Error("Expected non-nil response for 204 status")
		}
	})
	
	t.Run("Large_Response_Body", func(t *testing.T) {
		largeData := strings.Repeat("x", 1024*1024) // 1MB
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(fmt.Sprintf(`{"data": "%s"}`, largeData)))
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		
		resp, err := client.Get("/test", "123")
		if err != nil {
			t.Fatalf("Expected no error for large response, got %v", err)
		}
		
		if resp == nil {
			t.Error("Expected non-nil response")
		}
	})
	
	t.Run("Response_Headers_Validation", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Custom-Header", "test-value")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status": "ok"}`))
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		
		_, err := client.Get("/test", "123")
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
	})
}

func testCRUDOperations(t *testing.T) {
	t.Run("Create_Success", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" {
				t.Errorf("Expected POST, got %s", r.Method)
			}
			
			var body map[string]interface{}
			json.NewDecoder(r.Body).Decode(&body)
			
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(`{"data": {"id": 123}, "message": "Created successfully"}`))
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		data := map[string]interface{}{"name": "test"}
		
		resp, err := client.Create("/test", data)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		
		if resp.Message != "Created successfully" {
			t.Errorf("Expected success message, got '%s'", resp.Message)
		}
	})
	
	t.Run("Update_Success", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" {
				t.Errorf("Expected POST, got %s", r.Method)
			}
			
			if r.URL.Path != "/test/123" {
				t.Errorf("Expected path /test/123, got %s", r.URL.Path)
			}
			
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"data": {"id": 123}, "message": "Updated successfully"}`))
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		data := map[string]interface{}{"name": "updated"}
		
		resp, err := client.Update("/test", "123", data)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		
		if resp.Message != "Updated successfully" {
			t.Errorf("Expected success message, got '%s'", resp.Message)
		}
	})
	
	t.Run("List_WithParams", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			query := r.URL.Query()
			if query.Get("page") != "2" {
				t.Errorf("Expected page=2, got %s", query.Get("page"))
			}
			if query.Get("limit") != "50" {
				t.Errorf("Expected limit=50, got %s", query.Get("limit"))
			}
			
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"data": [], "total": 0, "page": 2}`))
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		params := map[string]string{
			"page":  "2",
			"limit": "50",
		}
		
		resp, err := client.List("/test", params)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		
		if resp == nil {
			t.Error("Expected non-nil response")
		}
	})
	
	t.Run("Delete_Success", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "DELETE" {
				t.Errorf("Expected DELETE, got %s", r.Method)
			}
			
			if r.URL.Path != "/test/123" {
				t.Errorf("Expected path /test/123, got %s", r.URL.Path)
			}
			
			w.WriteHeader(http.StatusNoContent)
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		
		resp, err := client.Delete("/test", "123")
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		
		if resp == nil {
			t.Error("Expected non-nil response")
		}
	})
	
	t.Run("Action_Success", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" {
				t.Errorf("Expected POST, got %s", r.Method)
			}
			
			if r.URL.Path != "/test/123/actions" {
				t.Errorf("Expected path /test/123/actions, got %s", r.URL.Path)
			}
			
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"message": "Action completed"}`))
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		data := map[string]interface{}{"force": true}
		
		resp, err := client.Action("/test", "123", "reboot", data)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		
		if resp.Message != "Action completed" {
			t.Errorf("Expected action message, got '%s'", resp.Message)
		}
	})
}

func testEdgeCases(t *testing.T) {
	t.Run("Empty_Endpoint", func(t *testing.T) {
		client := NewClient("https://api.example.com", "token123")
		
		_, err := client.Get("", "123")
		if err == nil {
			t.Error("Expected error for empty endpoint")
		}
	})
	
	t.Run("Special_Characters_In_Data", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body map[string]interface{}
			json.NewDecoder(r.Body).Decode(&body)
			
			// Verify special characters are preserved
			if body["special"] != "test@#$%^&*()" {
				t.Errorf("Special characters not preserved: %v", body["special"])
			}
			
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status": "ok"}`))
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		data := map[string]interface{}{
			"special": "test@#$%^&*()",
		}
		
		_, err := client.Create("/test", data)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
	})
	
	t.Run("Unicode_Data", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body map[string]interface{}
			json.NewDecoder(r.Body).Decode(&body)
			
			// Verify unicode is preserved
			if body["unicode"] != "测试数据🚀" {
				t.Errorf("Unicode not preserved: %v", body["unicode"])
			}
			
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status": "ok"}`))
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		data := map[string]interface{}{
			"unicode": "测试数据🚀",
		}
		
		_, err := client.Create("/test", data)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
	})
	
	t.Run("Very_Long_ID", func(t *testing.T) {
		longID := strings.Repeat("a", 1000)
		
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			expectedPath := "/test/" + longID
			if r.URL.Path != expectedPath {
				t.Errorf("Long ID not preserved in path")
			}
			
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status": "ok"}`))
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		
		_, err := client.Get("/test", longID)
		if err != nil {
			t.Fatalf("Expected no error for long ID, got %v", err)
		}
	})
	
	t.Run("Concurrent_Requests", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Simulate processing time
			time.Sleep(10 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status": "ok"}`))
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		
		// Make concurrent requests
		errChan := make(chan error, 10)
		for i := 0; i < 10; i++ {
			go func() {
				_, err := client.Get("/test", "123")
				errChan <- err
			}()
		}
		
		// Check all requests succeeded
		for i := 0; i < 10; i++ {
			if err := <-errChan; err != nil {
				t.Errorf("Concurrent request failed: %v", err)
			}
		}
	})
}

func testDebugLogging(t *testing.T) {
	t.Run("Debug_Enabled", func(t *testing.T) {
		cfg := &config.Config{
			Debug: config.DebugConfig{Enabled: true},
		}
		
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status": "ok"}`))
		}))
		defer server.Close()
		
		client := NewClientWithConfig(server.URL, "token123", cfg)
		
		// This should trigger debug logging (we can't easily test output, but we can ensure no panic)
		_, err := client.Get("/test", "123")
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
	})
	
	t.Run("Debug_Disabled", func(t *testing.T) {
		cfg := &config.Config{
			Debug: config.DebugConfig{Enabled: false},
		}
		
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status": "ok"}`))
		}))
		defer server.Close()
		
		client := NewClientWithConfig(server.URL, "token123", cfg)
		
		_, err := client.Get("/test", "123")
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
	})
}

func testIntegrationScenarios(t *testing.T) {
	t.Run("Full_CRUD_Workflow", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == "POST" && r.URL.Path == "/users":
				w.WriteHeader(http.StatusCreated)
				w.Write([]byte(`{"data": {"id": 123, "name": "test"}, "message": "User created"}`))
			case r.Method == "GET" && r.URL.Path == "/users":
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"data": [{"id": 123, "name": "test"}], "total": 1}`))
			case r.Method == "GET" && r.URL.Path == "/users/123":
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"data": {"id": 123, "name": "test"}}`))
			case r.Method == "POST" && r.URL.Path == "/users/123":
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"data": {"id": 123, "name": "updated"}, "message": "User updated"}`))
			case r.Method == "DELETE" && r.URL.Path == "/users/123":
				w.WriteHeader(http.StatusNoContent)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		
		// Create
		createResp, err := client.Create("/users", map[string]interface{}{"name": "test"})
		if err != nil {
			t.Fatalf("Create failed: %v", err)
		}
		if createResp.Message != "User created" {
			t.Error("Create response incorrect")
		}
		
		// List
		_, err = client.List("/users", nil)
		if err != nil {
			t.Fatalf("List failed: %v", err)
		}
		
		// Get
		_, err = client.Get("/users", "123")
		if err != nil {
			t.Fatalf("Get failed: %v", err)
		}
		
		// Update
		updateResp, err := client.Update("/users", "123", map[string]interface{}{"name": "updated"})
		if err != nil {
			t.Fatalf("Update failed: %v", err)
		}
		if updateResp.Message != "User updated" {
			t.Error("Update response incorrect")
		}
		
		// Delete
		_, err = client.Delete("/users", "123")
		if err != nil {
			t.Fatalf("Delete failed: %v", err)
		}
	})
	
	t.Run("Error_Recovery_Workflow", func(t *testing.T) {
		attemptCount := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			attemptCount++
			if attemptCount < 3 {
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(`{"error": "Server error"}`))
			} else {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"data": {"status": "recovered"}}`))
			}
		}))
		defer server.Close()
		
		client := NewClient(server.URL, "token123")
		
		// First attempts should fail
		_, err1 := client.Get("/test", "123")
		if err1 == nil {
			t.Error("Expected first attempt to fail")
		}
		
		_, err2 := client.Get("/test", "123")
		if err2 == nil {
			t.Error("Expected second attempt to fail")
		}
		
		// Third attempt should succeed
		resp, err3 := client.Get("/test", "123")
		if err3 != nil {
			t.Fatalf("Expected third attempt to succeed, got %v", err3)
		}
		
		if resp == nil {
			t.Error("Expected successful response")
		}
	})
}