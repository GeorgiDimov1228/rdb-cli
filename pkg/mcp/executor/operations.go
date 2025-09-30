package executor

import (
	"encoding/json"
	"fmt"
	"strings"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/parser"
)

// Executor handles CRUD operations on resources
type Executor struct {
	apiClient *api.Client
}

// NewExecutor creates a new operations executor
func NewExecutor(apiClient *api.Client) *Executor {
	return &Executor{
		apiClient: apiClient,
	}
}

// List executes a list operation on a resource
func (e *Executor) List(formDef *parser.FormDefinition, filters map[string]interface{}) (string, error) {
	url := formDef.URLs.Base
	if url == "" {
		return "", fmt.Errorf("no base URL defined for resource")
	}

	// Build query parameters from filter fields
	queryParams := make(map[string]string)
	for key, value := range filters {
		if v, ok := value.(string); ok {
			queryParams[key] = v
		}
	}

	// Make API request using List method
	response, err := e.apiClient.List(url, queryParams)
	if err != nil {
		return "", err
	}

	result, _ := json.MarshalIndent(response, "", "  ")
	return string(result), nil
}

// Create executes a create operation on a resource
func (e *Executor) Create(formDef *parser.FormDefinition, data map[string]interface{}) (string, error) {
	url := formDef.URLs.Base
	if url == "" {
		return "", fmt.Errorf("no base URL defined for resource")
	}

	// Make API request using Create method
	response, err := e.apiClient.Create(url, data)
	if err != nil {
		// Enhance error message with operation context
		if strings.Contains(err.Error(), "permission denied (403)") {
			resourceName := formDef.Form.Code
			return "", fmt.Errorf("permission denied: You don't have permission to create %s resources", resourceName)
		}
		return "", fmt.Errorf("failed to create resource: %w", err)
	}

	result, _ := json.MarshalIndent(response, "", "  ")
	return string(result), nil
}

// View executes a view operation on a resource
func (e *Executor) View(formDef *parser.FormDefinition, args map[string]interface{}) (string, error) {
	id, ok := args["id"].(string)
	if !ok {
		return "", fmt.Errorf("ID is required")
	}

	// Use Get method with endpoint and ID
	response, err := e.apiClient.Get(formDef.URLs.Base, id)
	if err != nil {
		return "", err
	}

	result, _ := json.MarshalIndent(response, "", "  ")
	return string(result), nil
}

// Update executes an update operation on a resource
func (e *Executor) Update(formDef *parser.FormDefinition, data map[string]interface{}) (string, error) {
	id, ok := data["id"].(string)
	if !ok {
		return "", fmt.Errorf("ID is required")
	}
	delete(data, "id")

	// Use Update method with endpoint, ID, and data
	response, err := e.apiClient.Update(formDef.URLs.Base, id, data)
	if err != nil {
		// Enhance error message with operation context
		if strings.Contains(err.Error(), "permission denied (403)") {
			resourceName := formDef.Form.Code
			return "", fmt.Errorf("permission denied: You don't have permission to update %s with ID %s", resourceName, id)
		}
		if strings.Contains(err.Error(), "not found (404)") {
			resourceName := formDef.Form.Code
			return "", fmt.Errorf("resource not found: %s with ID %s doesn't exist or you don't have access to it", resourceName, id)
		}
		return "", fmt.Errorf("failed to update resource: %w", err)
	}

	result, _ := json.MarshalIndent(response, "", "  ")
	return string(result), nil
}

// Delete executes a delete operation on a resource
func (e *Executor) Delete(formDef *parser.FormDefinition, args map[string]interface{}) (string, error) {
	id, ok := args["id"].(string)
	if !ok {
		return "", fmt.Errorf("ID is required")
	}

	// Use Delete method with endpoint and ID
	_, err := e.apiClient.Delete(formDef.URLs.Base, id)
	if err != nil {
		// Enhance error message with operation context
		if strings.Contains(err.Error(), "permission denied (403)") {
			resourceName := formDef.Form.Code
			return "", fmt.Errorf("permission denied: You don't have permission to delete %s with ID %s", resourceName, id)
		}
		if strings.Contains(err.Error(), "not found (404)") {
			resourceName := formDef.Form.Code
			return "", fmt.Errorf("resource not found: %s with ID %s doesn't exist or you don't have access to it", resourceName, id)
		}
		return "", fmt.Errorf("failed to delete resource: %w", err)
	}

	return fmt.Sprintf("Successfully deleted resource with ID: %s", id), nil
}

// Action executes a custom action on a resource
func (e *Executor) Action(formDef *parser.FormDefinition, id, action string, data map[string]interface{}) (string, error) {
	response, err := e.apiClient.Action(formDef.URLs.Base, id, action, data)
	if err != nil {
		return "", err
	}

	result, _ := json.MarshalIndent(response, "", "  ")
	return string(result), nil
}