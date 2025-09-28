package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"rdb-cli/pkg/config"
	"strings"
	"time"
)

// NewClient creates a new API client
func NewClient(baseURL, bearerToken string) *Client {
	return NewClientWithConfig(baseURL, bearerToken, config.GetConfig())
}

// NewClientWithConfig creates a new API client with provided config
func NewClientWithConfig(baseURL, bearerToken string, cfg *config.Config) *Client {
	// Create optimized HTTP transport with connection pooling
	transport := &http.Transport{
		MaxIdleConns:        20,             // Increase from default 100
		MaxIdleConnsPerHost: 10,             // Increase from default 2
		IdleConnTimeout:     90 * time.Second, // Default is 90s
		DisableCompression:  false,          // Enable compression for better performance
	}

	return &Client{
		BaseURL:     strings.TrimRight(baseURL, "/"),
		BearerToken: bearerToken,
		HTTPClient: &http.Client{
			Transport: transport,
			Timeout:   10 * time.Second, // Reduced from 30s to 10s
		},
		Config: cfg,
	}
}

// logDebug logs debug information if debug mode is enabled
func (c *Client) logDebug(format string, args ...interface{}) {
	// Use the stored config if available, otherwise get cached config
	if c.Config != nil && c.Config.Debug.Enabled {
		c.Config.DebugPrintf(format, args...)
	} else if cfg := config.GetConfig(); cfg.Debug.Enabled {
		cfg.DebugPrintf(format, args...)
	}
}

// readAndLogResponseBody reads the response body and logs it for debugging
func (c *Client) readAndLogResponseBody(resp *http.Response) ([]byte, error) {
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		c.logDebug("Error reading response body: %v\n", err)
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	c.logDebug("Response Body: %s\n", string(bodyBytes))
	c.logDebug("====================\n")

	return bodyBytes, nil
}

// validateStatusCode checks if the response status code is in the list of valid codes
func (c *Client) validateStatusCode(resp *http.Response, validCodes ...int) error {
	for _, code := range validCodes {
		if resp.StatusCode == code {
			return nil
		}
	}

	// Provide more specific error messages based on status code
	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return fmt.Errorf("authentication failed (401): Invalid or expired token")
	case http.StatusForbidden:
		return fmt.Errorf("permission denied (403): You don't have permission to perform this operation")
	case http.StatusNotFound:
		return fmt.Errorf("resource not found (404): The resource doesn't exist or you don't have access to it")
	case http.StatusBadRequest:
		return fmt.Errorf("bad request (400): Invalid parameters or request format")
	case http.StatusUnprocessableEntity:
		return fmt.Errorf("validation error (422): The provided data doesn't meet requirements")
	default:
		return fmt.Errorf("API request failed with status %d", resp.StatusCode)
	}
}

// processResponse handles common response processing (logging, validation, body reading)
func (c *Client) processResponse(resp *http.Response, validCodes ...int) ([]byte, error) {
	defer resp.Body.Close()

	// Log response details
	c.logDebug("=== API RESPONSE ===\n")
	c.logDebug("Status: %s\n", resp.Status)
	c.logDebug("Headers:\n")
	for key, values := range resp.Header {
		for _, value := range values {
			c.logDebug("  %s: %s\n", key, value)
		}
	}

	if err := c.validateStatusCode(resp, validCodes...); err != nil {
		c.logDebug("====================\n")
		return nil, err
	}

	bodyBytes, err := c.readAndLogResponseBody(resp)
	if err != nil {
		return nil, err
	}

	return bodyBytes, nil
}

// processAPIResponse processes a standard API response with validation and error checking
func (c *Client) processAPIResponse(resp *http.Response, validCodes ...int) (*APIResponse, error) {
	bodyBytes, err := c.processResponse(resp, validCodes...)
	if err != nil {
		return nil, err
	}

	// Handle empty response body for 204 No Content
	if resp.StatusCode == http.StatusNoContent {
		return &APIResponse{}, nil
	}

	var apiResp APIResponse
	if err := json.Unmarshal(bodyBytes, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Check if the API returned an error in the JSON response
	if apiResp.Error != "" {
		return nil, fmt.Errorf("API error: %s", apiResp.Error)
	}

	return &apiResp, nil
}

// processListResponse processes a list API response with validation
func (c *Client) processListResponse(resp *http.Response) (*ListResponse, error) {
	bodyBytes, err := c.processResponse(resp, http.StatusOK)
	if err != nil {
		return nil, err
	}

	var listResp ListResponse
	if err := json.Unmarshal(bodyBytes, &listResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Handle ListResponse error field (interface{} type)
	if listResp.Error != nil {
		if errStr, ok := listResp.Error.(string); ok && errStr != "" {
			return nil, fmt.Errorf("API error: %s", errStr)
		}
	}

	return &listResp, nil
}

// setStandardHeaders sets the standard headers for API requests
func (c *Client) setStandardHeaders(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+c.BearerToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
}

// makeRequest makes an HTTP request with bearer token authentication
func (c *Client) makeRequest(method, endpoint string, body interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	var bodyBytes []byte

	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyBytes = jsonBody
		bodyReader = bytes.NewReader(jsonBody)
	}

	url := c.BaseURL + endpoint
	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add standard headers
	c.setStandardHeaders(req)

	// Log request details
	c.logDebug("=== API REQUEST ===\n")
	c.logDebug("Method: %s\n", method)
	c.logDebug("URL: %s\n", url)
	c.logDebug("Headers:\n")
	for key, values := range req.Header {
		for _, value := range values {
			// Don't log the actual bearer token for security
			if key == "Authorization" {
				c.logDebug("  %s: Bearer [REDACTED]\n", key)
			} else {
				c.logDebug("  %s: %s\n", key, value)
			}
		}
	}
	if len(bodyBytes) > 0 {
		c.logDebug("Body: %s\n", string(bodyBytes))
	}
	c.logDebug("===================\n")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}

	// Log response details (but don't read body here since other functions need it)
	c.logDebug("=== API RESPONSE ===\n")
	c.logDebug("Status: %s\n", resp.Status)
	c.logDebug("Headers:\n")
	for key, values := range resp.Header {
		for _, value := range values {
			c.logDebug("  %s: %s\n", key, value)
		}
	}
	c.logDebug("====================\n")

	return resp, nil
}

// List retrieves a list of resources
func (c *Client) List(endpoint string, params map[string]string) (*ListResponse, error) {
	// Add query parameters
	u, err := url.Parse(c.BaseURL + endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint: %w", err)
	}

	q := u.Query()
	for key, value := range params {
		q.Set(key, value)
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set only Accept header for GET requests (Content-Type not needed)
	req.Header.Set("Authorization", "Bearer "+c.BearerToken)
	req.Header.Set("Accept", "application/json")

	// Log request details
	c.logDebug("=== API REQUEST ===\n")
	c.logDebug("Method: GET\n")
	c.logDebug("URL: %s\n", u.String())
	c.logDebug("Headers:\n")
	for key, values := range req.Header {
		for _, value := range values {
			// Don't log the actual bearer token for security
			if key == "Authorization" {
				c.logDebug("  %s: Bearer [REDACTED]\n", key)
			} else {
				c.logDebug("  %s: %s\n", key, value)
			}
		}
	}
	c.logDebug("===================\n")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}

	return c.processListResponse(resp)
}

// Get retrieves a single resource by ID
func (c *Client) Get(endpoint string, id string) (*APIResponse, error) {
	fullEndpoint := fmt.Sprintf("%s/%s", endpoint, id)

	resp, err := c.makeRequest("GET", fullEndpoint, nil)
	if err != nil {
		return nil, err
	}

	return c.processAPIResponse(resp, http.StatusOK)
}

// Create creates a new resource
func (c *Client) Create(endpoint string, data map[string]interface{}) (*APIResponse, error) {
	// Send data directly without wrapper
	resp, err := c.makeRequest("POST", endpoint, data)
	if err != nil {
		return nil, err
	}

	return c.processAPIResponse(resp, http.StatusCreated, http.StatusOK)
}

// Update updates an existing resource
func (c *Client) Update(endpoint string, id string, data map[string]interface{}) (*APIResponse, error) {
	// Send data directly without wrapper
	fullEndpoint := fmt.Sprintf("%s/%s", endpoint, id)

	resp, err := c.makeRequest("POST", fullEndpoint, data)
	if err != nil {
		return nil, err
	}

	return c.processAPIResponse(resp, http.StatusOK)
}

// Delete deletes a resource
func (c *Client) Delete(endpoint string, id string) (*APIResponse, error) {
	fullEndpoint := fmt.Sprintf("%s/%s", endpoint, id)

	resp, err := c.makeRequest("DELETE", fullEndpoint, nil)
	if err != nil {
		return nil, err
	}

	return c.processAPIResponse(resp, http.StatusOK, http.StatusNoContent)
}

// Action performs an action on a resource
func (c *Client) Action(endpoint string, id string, action string, data map[string]interface{}) (*APIResponse, error) {
	req := ActionRequest{Action: action, Data: data}
	fullEndpoint := fmt.Sprintf("%s/%s/actions", endpoint, id)

	resp, err := c.makeRequest("POST", fullEndpoint, req)
	if err != nil {
		return nil, err
	}

	return c.processAPIResponse(resp, http.StatusOK)
}

// PostRequest performs a direct POST request to a specific endpoint
func (c *Client) PostRequest(endpoint string, data map[string]interface{}) (*APIResponse, error) {
	resp, err := c.makeRequest("POST", endpoint, data)
	if err != nil {
		return nil, err
	}

	return c.processAPIResponse(resp, http.StatusOK)
}

// GetMenuItems retrieves the list of menu items accessible to the current user
func (c *Client) GetMenuItems() (*ListResponse, error) {
	return c.List("/common/menu_items/prepare_navigation", nil)
}
