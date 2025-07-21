package api

import (
	"net/http"
	"rdb-cli/pkg/config"
)

// Client represents the API client
type Client struct {
	BaseURL     string
	BearerToken string
	HTTPClient  *http.Client
	Config      *config.Config
}

// APIResponse represents a generic API response
type APIResponse struct {
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
	Error   string      `json:"error,omitempty"`
	Status  interface{} `json:"status"` // Can be int or string
}

// ListResponse represents a list API response
type ListResponse struct {
	Data       interface{}   `json:"data"`       // Can be []interface{} or map[string]interface{}
	Total      int           `json:"total"`
	Page       int           `json:"page"`
	PerPage    int           `json:"per_page"`
	TotalPages int           `json:"total_pages"`
	Message    string        `json:"message"`
	Status     interface{}   `json:"status"`     // Can be int or string
	Error      interface{}   `json:"error"`      // Can be string or null
}

// ResourceRequest represents a request to create or update a resource
// COMMENTED OUT - UNUSED STRUCT TYPE
// type ResourceRequest struct {
// 	Data map[string]interface{} `json:"data"`
// }

// ActionRequest represents a request to perform an action
type ActionRequest struct {
	Action string                 `json:"action"`
	Data   map[string]interface{} `json:"data,omitempty"`
}
