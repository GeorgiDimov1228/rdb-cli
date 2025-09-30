package tools

import (
	"encoding/json"
	"testing"
)

func TestWorkflowAutomation_DeployStack(t *testing.T) {
	args := map[string]interface{}{
		"workflow": "deploy_stack",
		"dry_run":  true,
	}

	result, err := WorkflowAutomation(args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	var workflow map[string]interface{}
	if err := json.Unmarshal([]byte(result), &workflow); err != nil {
		t.Fatalf("Failed to parse workflow result: %v", err)
	}

	if workflow["workflow"] != "deploy_stack" {
		t.Errorf("Expected workflow 'deploy_stack', got %v", workflow["workflow"])
	}

	if workflow["dry_run"] != true {
		t.Error("Expected dry_run to be true")
	}

	if workflow["status"] != "dry_run_complete" {
		t.Errorf("Expected status 'dry_run_complete', got %v", workflow["status"])
	}

	steps, ok := workflow["steps"].([]interface{})
	if !ok {
		t.Fatal("Expected steps to be an array")
	}

	if len(steps) != 5 {
		t.Errorf("Expected 5 steps for deploy_stack, got %d", len(steps))
	}
}

func TestWorkflowAutomation_CleanupResources(t *testing.T) {
	args := map[string]interface{}{
		"workflow": "cleanup_resources",
		"dry_run":  true,
	}

	result, err := WorkflowAutomation(args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	var workflow map[string]interface{}
	if err := json.Unmarshal([]byte(result), &workflow); err != nil {
		t.Fatalf("Failed to parse workflow result: %v", err)
	}

	steps, ok := workflow["steps"].([]interface{})
	if !ok {
		t.Fatal("Expected steps to be an array")
	}

	if len(steps) != 3 {
		t.Errorf("Expected 3 steps for cleanup_resources, got %d", len(steps))
	}
}

func TestWorkflowAutomation_BackupAll(t *testing.T) {
	args := map[string]interface{}{
		"workflow": "backup_all",
		"dry_run":  true,
	}

	result, err := WorkflowAutomation(args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	var workflow map[string]interface{}
	if err := json.Unmarshal([]byte(result), &workflow); err != nil {
		t.Fatalf("Failed to parse workflow result: %v", err)
	}

	steps, ok := workflow["steps"].([]interface{})
	if !ok {
		t.Fatal("Expected steps to be an array")
	}

	if len(steps) != 3 {
		t.Errorf("Expected 3 steps for backup_all, got %d", len(steps))
	}
}

func TestWorkflowAutomation_MigrateVM(t *testing.T) {
	args := map[string]interface{}{
		"workflow": "migrate_vm",
		"dry_run":  true,
	}

	result, err := WorkflowAutomation(args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	var workflow map[string]interface{}
	if err := json.Unmarshal([]byte(result), &workflow); err != nil {
		t.Fatalf("Failed to parse workflow result: %v", err)
	}

	steps, ok := workflow["steps"].([]interface{})
	if !ok {
		t.Fatal("Expected steps to be an array")
	}

	if len(steps) != 5 {
		t.Errorf("Expected 5 steps for migrate_vm, got %d", len(steps))
	}
}

func TestWorkflowAutomation_UnknownWorkflow(t *testing.T) {
	args := map[string]interface{}{
		"workflow": "unknown_workflow",
		"dry_run":  true,
	}

	_, err := WorkflowAutomation(args)

	if err == nil {
		t.Error("Expected error for unknown workflow")
	}

	expectedError := "unknown workflow: unknown_workflow"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

func TestWorkflowAutomation_DryRunFalse(t *testing.T) {
	args := map[string]interface{}{
		"workflow": "deploy_stack",
		"dry_run":  false,
	}

	result, err := WorkflowAutomation(args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	var workflow map[string]interface{}
	if err := json.Unmarshal([]byte(result), &workflow); err != nil {
		t.Fatalf("Failed to parse workflow result: %v", err)
	}

	if workflow["status"] != "would_execute" {
		t.Errorf("Expected status 'would_execute', got %v", workflow["status"])
	}

	if workflow["dry_run"] != false {
		t.Error("Expected dry_run to be false")
	}
}

func TestWorkflowAutomation_AllWorkflows(t *testing.T) {
	workflows := []string{"deploy_stack", "cleanup_resources", "backup_all", "migrate_vm"}

	for _, workflow := range workflows {
		t.Run(workflow, func(t *testing.T) {
			args := map[string]interface{}{
				"workflow": workflow,
				"dry_run":  true,
			}

			result, err := WorkflowAutomation(args)

			if err != nil {
				t.Fatalf("Workflow %s failed: %v", workflow, err)
			}

			var wf map[string]interface{}
			if err := json.Unmarshal([]byte(result), &wf); err != nil {
				t.Fatalf("Failed to parse workflow %s: %v", workflow, err)
			}

			if wf["workflow"] != workflow {
				t.Errorf("Expected workflow '%s', got %v", workflow, wf["workflow"])
			}

			if wf["steps"] == nil {
				t.Errorf("Workflow %s should have steps", workflow)
			}
		})
	}
}

func TestWorkflowAutomation_StepFormat(t *testing.T) {
	args := map[string]interface{}{
		"workflow": "deploy_stack",
		"dry_run":  true,
	}

	result, err := WorkflowAutomation(args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	var workflow map[string]interface{}
	if err := json.Unmarshal([]byte(result), &workflow); err != nil {
		t.Fatalf("Failed to parse workflow result: %v", err)
	}

	steps, ok := workflow["steps"].([]interface{})
	if !ok {
		t.Fatal("Expected steps to be an array")
	}

	if len(steps) == 0 {
		t.Fatal("Expected at least one step")
	}

	// Check first step format
	step0, ok := steps[0].(map[string]interface{})
	if !ok {
		t.Fatal("Expected step to be a map")
	}

	expectedFields := []string{"step", "action", "resource", "status"}
	for _, field := range expectedFields {
		if _, exists := step0[field]; !exists {
			t.Errorf("Step missing field: %s", field)
		}
	}

	// Verify step number
	if stepNum, ok := step0["step"].(float64); !ok {
		t.Error("Step number should be a number")
	} else if int(stepNum) != 1 {
		t.Errorf("First step should be 1, got %d", int(stepNum))
	}

	// Verify status is "pending"
	if status, ok := step0["status"].(string); !ok {
		t.Error("Status should be a string")
	} else if status != "pending" {
		t.Errorf("Expected status 'pending', got %s", status)
	}
}

func TestWorkflowAutomation_WithParameters(t *testing.T) {
	args := map[string]interface{}{
		"workflow": "deploy_stack",
		"dry_run":  true,
		"parameters": map[string]interface{}{
			"region": "us-west-2",
			"size":   "large",
		},
	}

	result, err := WorkflowAutomation(args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Parameters are accepted but not yet used in implementation
	var workflow map[string]interface{}
	if err := json.Unmarshal([]byte(result), &workflow); err != nil {
		t.Fatalf("Failed to parse workflow result: %v", err)
	}

	if workflow["workflow"] != "deploy_stack" {
		t.Error("Workflow should still execute with parameters")
	}
}

func TestWorkflowAutomation_MessageContent(t *testing.T) {
	tests := []struct {
		name      string
		workflow  string
		dryRun    bool
		wantMsg   string
	}{
		{
			name:     "dry run complete",
			workflow: "deploy_stack",
			dryRun:   true,
			wantMsg:  "Workflow validated successfully",
		},
		{
			name:     "would execute",
			workflow: "deploy_stack",
			dryRun:   false,
			wantMsg:  "This would execute the steps",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := map[string]interface{}{
				"workflow": tt.workflow,
				"dry_run":  tt.dryRun,
			}

			result, err := WorkflowAutomation(args)

			if err != nil {
				t.Fatalf("Expected no error, got: %v", err)
			}

			var workflow map[string]interface{}
			if err := json.Unmarshal([]byte(result), &workflow); err != nil {
				t.Fatalf("Failed to parse workflow result: %v", err)
			}

			message, ok := workflow["message"].(string)
			if !ok {
				t.Fatal("Expected message to be a string")
			}

			if message == "" {
				t.Error("Message should not be empty")
			}
		})
	}
}

func TestWorkflowAutomation_NilArgs(t *testing.T) {
	// Test behavior with minimal args
	args := map[string]interface{}{
		"workflow": "deploy_stack",
		// dry_run omitted - should default to false
	}

	result, err := WorkflowAutomation(args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	var workflow map[string]interface{}
	if err := json.Unmarshal([]byte(result), &workflow); err != nil {
		t.Fatalf("Failed to parse workflow result: %v", err)
	}

	// Should default to false
	if workflow["dry_run"] != false {
		t.Error("Expected dry_run to default to false")
	}
}