package iac

import (
	"fmt"
	"rdb-cli/pkg/api"
	"testing"
	"time"
)

// MockAPIClient for testing
type MockAPIClient struct {
	DeleteCalls     []DeleteCall
	DeleteError     error
	DeleteResponse  *api.APIResponse
	DeleteFunc      func(endpoint string, id string) (*api.APIResponse, error)
	CreateCalls     []CreateCall
	CreateError     error
	CreateResponse  *api.APIResponse
	CreateFunc      func(endpoint string, data map[string]interface{}) (*api.APIResponse, error)
	CallCount       int
}

type DeleteCall struct {
	Endpoint string
	ID       string
}

type CreateCall struct {
	Endpoint string
	Data     map[string]interface{}
}

func (m *MockAPIClient) Delete(endpoint string, id string) (*api.APIResponse, error) {
	m.CallCount++
	m.DeleteCalls = append(m.DeleteCalls, DeleteCall{Endpoint: endpoint, ID: id})

	// If custom function provided, use it
	if m.DeleteFunc != nil {
		return m.DeleteFunc(endpoint, id)
	}

	if m.DeleteError != nil {
		return nil, m.DeleteError
	}

	if m.DeleteResponse != nil {
		return m.DeleteResponse, nil
	}

	// Default success response
	return &api.APIResponse{
		Data: map[string]interface{}{
			"message": "Resource deleted successfully",
		},
	}, nil
}

func (m *MockAPIClient) Create(endpoint string, data map[string]interface{}) (*api.APIResponse, error) {
	m.CallCount++
	m.CreateCalls = append(m.CreateCalls, CreateCall{Endpoint: endpoint, Data: data})

	// If custom function provided, use it
	if m.CreateFunc != nil {
		return m.CreateFunc(endpoint, data)
	}

	if m.CreateError != nil {
		return nil, m.CreateError
	}

	if m.CreateResponse != nil {
		return m.CreateResponse, nil
	}

	// Default success response
	return &api.APIResponse{
		Data: map[string]interface{}{
			"message": "Action executed successfully",
		},
	}, nil
}

func TestRollbackManager_RecordAction(t *testing.T) {
	mockAPI := &MockAPIClient{}
	rm := NewRollbackManager(mockAPI, nil)

	action := RollbackAction{
		ResourceType: "client_vm",
		ResourceID:   "12345",
		ResourceName: "test-vm",
		APIEndpoint:  "/host/vms",
		Fields:       map[string]interface{}{"hostname": "test"},
	}

	rm.RecordAction(action)

	if rm.GetActionCount() != 1 {
		t.Errorf("Expected 1 action, got %d", rm.GetActionCount())
	}

	actions := rm.GetActions()
	if len(actions) != 1 {
		t.Fatalf("Expected 1 action in GetActions, got %d", len(actions))
	}

	if actions[0].ResourceID != "12345" {
		t.Errorf("Expected ResourceID 12345, got %s", actions[0].ResourceID)
	}
}

func TestRollbackManager_Rollback(t *testing.T) {
	mockAPI := &MockAPIClient{}
	rm := NewRollbackManager(mockAPI, nil)

	// Record multiple actions
	actions := []RollbackAction{
		{
			ResourceType: "vpc",
			ResourceID:   "vpc-1",
			ResourceName: "test-vpc",
			APIEndpoint:  "/host/vpcs",
		},
		{
			ResourceType: "subnet",
			ResourceID:   "subnet-1",
			ResourceName: "test-subnet",
			APIEndpoint:  "/host/subnets",
		},
		{
			ResourceType: "client_vm",
			ResourceID:   "vm-1",
			ResourceName: "test-vm",
			APIEndpoint:  "/host/vms",
		},
	}

	for _, action := range actions {
		rm.RecordAction(action)
	}

	// Perform rollback
	err := rm.Rollback()
	if err != nil {
		t.Errorf("Rollback failed: %v", err)
	}

	// Verify rollback happened in reverse order (LIFO)
	if len(mockAPI.DeleteCalls) != 3 {
		t.Fatalf("Expected 3 delete calls, got %d", len(mockAPI.DeleteCalls))
	}

	// Check reverse order
	expectedOrder := []string{"vm-1", "subnet-1", "vpc-1"}
	for i, expected := range expectedOrder {
		if mockAPI.DeleteCalls[i].ID != expected {
			t.Errorf("Expected delete call %d to be for %s, got %s",
				i, expected, mockAPI.DeleteCalls[i].ID)
		}
	}

	// Verify actions cleared after rollback
	if rm.GetActionCount() != 0 {
		t.Error("Actions should be cleared after rollback")
	}
}

func TestRollbackManager_RollbackWithErrors(t *testing.T) {
	mockAPI := &MockAPIClient{}
	rm := NewRollbackManager(mockAPI, nil)

	// Record actions
	rm.RecordAction(RollbackAction{
		ResourceType: "vpc",
		ResourceID:   "vpc-1",
		ResourceName: "test-vpc",
		APIEndpoint:  "/host/vpcs",
	})
	rm.RecordAction(RollbackAction{
		ResourceType: "subnet",
		ResourceID:   "subnet-fail",
		ResourceName: "test-subnet",
		APIEndpoint:  "/host/subnets",
	})

	// Create a new mock that fails on first call
	failingMock := &MockAPIClient{}
	callIndex := 0
	failingMock.DeleteFunc = func(endpoint string, id string) (*api.APIResponse, error) {
		callIndex++
		// Fail on first call (which would be the last resource due to LIFO)
		if callIndex == 1 {
			return nil, fmt.Errorf("delete failed")
		}
		// Subsequent calls succeed
		return &api.APIResponse{
			Data: map[string]interface{}{"message": "success"},
		}, nil
	}

	// Create new manager with failing mock
	rm = NewRollbackManager(failingMock, nil)

	// Re-add the actions to the new manager
	rm.RecordAction(RollbackAction{
		ResourceType: "vpc",
		ResourceID:   "vpc-1",
		ResourceName: "test-vpc",
		APIEndpoint:  "/host/vpcs",
	})
	rm.RecordAction(RollbackAction{
		ResourceType: "subnet",
		ResourceID:   "subnet-fail",
		ResourceName: "test-subnet",
		APIEndpoint:  "/host/subnets",
	})

	// Perform rollback
	err := rm.Rollback()
	if err == nil {
		t.Error("Rollback should return error when some deletions fail")
	}

	// Actions should still be cleared
	if rm.GetActionCount() != 0 {
		t.Error("Actions should be cleared even after failed rollback")
	}
}

func TestRollbackManager_DisabledRollback(t *testing.T) {
	mockAPI := &MockAPIClient{}
	rm := NewRollbackManager(mockAPI, nil)

	// Disable rollback
	rm.SetEnabled(false)

	if rm.IsEnabled() {
		t.Error("Rollback should be disabled")
	}

	// Record action
	rm.RecordAction(RollbackAction{
		ResourceType: "vpc",
		ResourceID:   "vpc-1",
		ResourceName: "test-vpc",
		APIEndpoint:  "/host/vpcs",
	})

	// Attempt rollback
	err := rm.Rollback()
	if err != nil {
		t.Errorf("Disabled rollback should not error: %v", err)
	}

	// Verify no delete calls were made
	if len(mockAPI.DeleteCalls) != 0 {
		t.Error("No delete calls should be made when rollback is disabled")
	}
}

func TestRollbackManager_Clear(t *testing.T) {
	rm := NewRollbackManager(nil, nil)

	// Record actions
	rm.RecordAction(RollbackAction{ResourceID: "1"})
	rm.RecordAction(RollbackAction{ResourceID: "2"})

	if rm.GetActionCount() != 2 {
		t.Errorf("Expected 2 actions, got %d", rm.GetActionCount())
	}

	// Clear actions
	rm.Clear()

	if rm.GetActionCount() != 0 {
		t.Error("Actions should be cleared")
	}
}

func TestRollbackManager_StateIntegration(t *testing.T) {
	tempDir := t.TempDir()
	sm := NewStateManager(tempDir)
	rm := NewRollbackManager(nil, sm)

	// Record actions
	actions := []RollbackAction{
		{
			ResourceType: "vpc",
			ResourceID:   "vpc-1",
			ResourceName: "test-vpc",
			APIEndpoint:  "/host/vpcs",
			Fields:       map[string]interface{}{"name": "vpc"},
			CreatedAt:    time.Now(),
		},
		{
			ResourceType: "subnet",
			ResourceID:   "subnet-1",
			ResourceName: "test-subnet",
			APIEndpoint:  "/host/subnets",
			Fields:       map[string]interface{}{"name": "subnet"},
			CreatedAt:    time.Now(),
		},
	}

	for _, action := range actions {
		rm.RecordAction(action)
	}

	// Save to state
	err := rm.SaveToState("test")
	if err != nil {
		t.Fatalf("SaveToState failed: %v", err)
	}

	// Load state and verify
	state, err := sm.LoadState("test")
	if err != nil {
		t.Fatalf("LoadState failed: %v", err)
	}

	if len(state.Resources) != 2 {
		t.Errorf("Expected 2 resources in state, got %d", len(state.Resources))
	}

	// Check resources are marked as rollback_pending
	for _, resource := range state.Resources {
		if resource.Status != "rollback_pending" {
			t.Errorf("Expected status rollback_pending, got %s", resource.Status)
		}
	}

	// Create new rollback manager and load from state
	rm2 := NewRollbackManager(nil, sm)
	err = rm2.LoadFromState("test")
	if err != nil {
		t.Fatalf("LoadFromState failed: %v", err)
	}

	if rm2.GetActionCount() != 2 {
		t.Errorf("Expected 2 loaded actions, got %d", rm2.GetActionCount())
	}
}