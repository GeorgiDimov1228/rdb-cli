package iac

import (
	"fmt"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/parser"
	"strings"
	"time"
)

// RollbackAction represents an action that can be rolled back
type RollbackAction struct {
	ResourceType string                 // e.g., "client_vm"
	ResourceID   string                 // ID of created resource
	ResourceName string                 // Name for logging
	APIEndpoint  string                 // API endpoint for deletion
	Fields       map[string]interface{} // Original fields for recreation if needed
	CreatedAt    time.Time
	FormDef      *parser.FormDefinition // Form definition for custom actions
}

// APIClientInterface defines the interface for API operations needed by rollback
type APIClientInterface interface {
	Delete(endpoint string, id string) (*api.APIResponse, error)
	Create(endpoint string, data map[string]interface{}) (*api.APIResponse, error)
}

// RollbackManager manages rollback operations for failed infrastructure deployments
type RollbackManager struct {
	actions      []RollbackAction
	apiClient    APIClientInterface
	stateManager *StateManager
	enabled      bool
}

// NewRollbackManager creates a new rollback manager
func NewRollbackManager(apiClient APIClientInterface, stateManager *StateManager) *RollbackManager {
	return &RollbackManager{
		actions:      make([]RollbackAction, 0),
		apiClient:    apiClient,
		stateManager: stateManager,
		enabled:      true,
	}
}

// SetEnabled enables or disables rollback (for --no-rollback flag)
func (rm *RollbackManager) SetEnabled(enabled bool) {
	rm.enabled = enabled
}

// IsEnabled returns whether rollback is enabled
func (rm *RollbackManager) IsEnabled() bool {
	return rm.enabled
}

// RecordAction records a successful resource creation for potential rollback
func (rm *RollbackManager) RecordAction(action RollbackAction) {
	action.CreatedAt = time.Now()
	rm.actions = append(rm.actions, action)

	fmt.Printf("   ✓ Recorded for potential rollback: %s (ID: %s)\n", action.ResourceName, action.ResourceID)
}

// Rollback performs rollback of all recorded actions in reverse order
func (rm *RollbackManager) Rollback() error {
	if !rm.enabled {
		fmt.Printf("\n⚠️  Rollback is disabled. Resources may be left in partial state.\n")
		return nil
	}

	if len(rm.actions) == 0 {
		fmt.Printf("\nNo resources to rollback.\n")
		return nil
	}

	fmt.Printf("\n=== Starting Rollback ===\n")
	fmt.Printf("Rolling back %d resources...\n", len(rm.actions))
	fmt.Printf("Resources to rollback: ")
	for _, action := range rm.actions {
		fmt.Printf("%s (ID: %s) ", action.ResourceName, action.ResourceID)
	}
	fmt.Printf("\n\n")

	var rollbackErrors []error

	// Rollback in reverse order (LIFO)
	for i := len(rm.actions) - 1; i >= 0; i-- {
		action := rm.actions[i]
		fmt.Printf("Rolling back [%d/%d]: %s (Type: %s, ID: %s)\n", len(rm.actions)-i, len(rm.actions), action.ResourceName, action.ResourceType, action.ResourceID)

		if err := rm.rollbackResource(action); err != nil {
			fmt.Printf("  ❌ Failed to rollback: %v\n", err)
			rollbackErrors = append(rollbackErrors, fmt.Errorf("failed to rollback %s: %w", action.ResourceName, err))
		} else {
			fmt.Printf("  ✓ Successfully rolled back\n")
		}
	}

	// Clear actions after rollback attempt
	rm.actions = make([]RollbackAction, 0)

	if len(rollbackErrors) > 0 {
		fmt.Printf("\n⚠️  Rollback completed with %d errors. Manual cleanup may be required.\n", len(rollbackErrors))
		fmt.Printf("Failed rollbacks:\n")
		for _, err := range rollbackErrors {
			fmt.Printf("  - %v\n", err)
		}
		return fmt.Errorf("rollback completed with errors")
	}

	fmt.Printf("\n✓ Rollback completed successfully\n")
	return nil
}

// rollbackResource performs the actual deletion of a single resource
func (rm *RollbackManager) rollbackResource(action RollbackAction) error {
	// First, try to use custom delete action if available (for non-admin users)
	deleted := false

	if action.FormDef != nil && action.FormDef.Actions != nil {
		// Check for custom delete actions in the form definition
		if actionsMap, ok := action.FormDef.Actions.(map[string]interface{}); ok {
			// Look for delete actions (e.g., delete_vm, start_delete_vm)
			for actionCode, actionData := range actionsMap {
				if strings.Contains(actionCode, "delete") {
					if actionMap, ok := actionData.(map[string]interface{}); ok {
						if apiFunc, exists := actionMap["api_function"]; exists {
							// Use the custom delete action
							endpoint := fmt.Sprintf("%s/%s/%s", action.APIEndpoint, action.ResourceID, apiFunc)
							fmt.Printf("  → Trying custom delete action: %s (endpoint: %s)\n", actionCode, endpoint)

							// For confirm_api actions, no data needs to be sent
							data := map[string]interface{}{}

							resp, err := rm.apiClient.Create(endpoint, data)
							if err != nil {
								// Check if it's the "Unauthorized access!" error which actually means deletion is queued
								if strings.Contains(err.Error(), "Unauthorized access!") {
									fmt.Printf("  → Delete queued (API returned 'Unauthorized' but deletion proceeds)\n")
									deleted = true
									return nil
								}
								// If custom action fails, we'll try standard DELETE as fallback
								fmt.Printf("  → Custom action %s failed: %v\n", actionCode, err)
							} else {
								deleted = true
								// Log response for debugging
								if resp != nil && resp.Data != nil {
									fmt.Printf("  → Delete API response: %v\n", resp.Data)
								} else {
									fmt.Printf("  → Delete API returned success with no data\n")
								}
								return nil
							}
						}
					}
				}
			}
		}
	}

	// Fallback to standard DELETE if no custom action found or it failed
	if !deleted {
		response, err := rm.apiClient.Delete(action.APIEndpoint, action.ResourceID)
		if err != nil {
			return fmt.Errorf("API delete failed: %w", err)
		}

		// Check if deletion was successful
		if response == nil {
			return fmt.Errorf("no response from delete operation")
		}

		// Check response data
		if response.Data != nil {
			// Check for success message in response data
			if dataMap, ok := response.Data.(map[string]interface{}); ok {
				if msg, exists := dataMap["message"]; exists && msg != "" {
					// Success - message exists
					return nil
				}
			}
		}
	}

	// If we get here, assume success (DELETE often returns empty response)
	return nil
}

// GetActionCount returns the number of recorded actions
func (rm *RollbackManager) GetActionCount() int {
	return len(rm.actions)
}

// GetActions returns a copy of the recorded actions
func (rm *RollbackManager) GetActions() []RollbackAction {
	actionsCopy := make([]RollbackAction, len(rm.actions))
	copy(actionsCopy, rm.actions)
	return actionsCopy
}

// Clear clears all recorded actions
func (rm *RollbackManager) Clear() {
	rm.actions = make([]RollbackAction, 0)
}

// SaveToState saves the rollback actions to state file for recovery
func (rm *RollbackManager) SaveToState(stateName string) error {
	if rm.stateManager == nil {
		return fmt.Errorf("state manager not configured")
	}

	state, err := rm.stateManager.LoadState(stateName)
	if err != nil {
		return fmt.Errorf("failed to load state: %w", err)
	}

	// Store rollback actions in state metadata for disaster recovery
	for _, action := range rm.actions {
		resource := StateResource{
			Type:      action.ResourceType,
			ID:        action.ResourceID,
			Name:      action.ResourceName,
			Fields:    action.Fields,
			CreatedAt: action.CreatedAt,
			UpdatedAt: time.Now(),
			Status:    "rollback_pending",
		}
		state.AddResource(action.ResourceName, resource)
	}

	if err := rm.stateManager.SaveState(stateName, state); err != nil {
		return fmt.Errorf("failed to save rollback state: %w", err)
	}

	return nil
}

// LoadFromState loads rollback actions from state file for recovery
func (rm *RollbackManager) LoadFromState(stateName string) error {
	if rm.stateManager == nil {
		return fmt.Errorf("state manager not configured")
	}

	state, err := rm.stateManager.LoadState(stateName)
	if err != nil {
		return fmt.Errorf("failed to load state: %w", err)
	}

	// Load resources marked as rollback_pending
	for name, resource := range state.Resources {
		if resource.Status == "rollback_pending" {
			action := RollbackAction{
				ResourceType: resource.Type,
				ResourceID:   resource.ID,
				ResourceName: name,
				Fields:       resource.Fields,
				CreatedAt:    resource.CreatedAt,
				// Note: APIEndpoint needs to be reconstructed from resource type
				// This would need integration with form definitions
			}
			rm.actions = append(rm.actions, action)
		}
	}

	if len(rm.actions) > 0 {
		fmt.Printf("⚠️  Found %d resources pending rollback from previous session\n", len(rm.actions))
	}

	return nil
}