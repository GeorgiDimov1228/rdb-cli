package fields

import (
	"testing"
)

func TestGetActionConfirmationText(t *testing.T) {
	tests := []struct {
		name     string
		action   ActionInfo
		expected string
	}{
		{
			name: "action requires confirmation",
			action: ActionInfo{
				Code:            "delete",
				RequiresConfirm: true,
				ConfirmString:   "DELETE",
			},
			expected: "(requires typing 'DELETE' to confirm)",
		},
		{
			name: "immediate action",
			action: ActionInfo{
				Code:        "start",
				IsImmediate: true,
			},
			expected: "(immediate action)",
		},
		{
			name: "regular action",
			action: ActionInfo{
				Code: "create",
			},
			expected: "",
		},
		{
			name: "confirmation without confirm string",
			action: ActionInfo{
				Code:            "delete",
				RequiresConfirm: true,
				ConfirmString:   "",
			},
			expected: "(requires typing '' to confirm)",
		},
		{
			name: "both confirmation and immediate (confirmation takes precedence)",
			action: ActionInfo{
				Code:            "force_delete",
				RequiresConfirm: true,
				ConfirmString:   "FORCE",
				IsImmediate:     true,
			},
			expected: "(requires typing 'FORCE' to confirm)",
		},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := GetActionConfirmationText(test.action)
			if result != test.expected {
				t.Errorf("GetActionConfirmationText(%+v) = %s, expected %s", test.action, result, test.expected)
			}
		})
	}
}

func TestGetActionExampleComment(t *testing.T) {
	tests := []struct {
		name     string
		action   ActionInfo
		expected string
	}{
		{
			name: "simple action with title",
			action: ActionInfo{
				Code:  "create",
				Title: "Create Resource",
			},
			expected: "Create Resource",
		},
		{
			name: "action with confirmation",
			action: ActionInfo{
				Code:            "delete",
				Title:           "Delete Resource",
				RequiresConfirm: true,
				ConfirmString:   "DELETE",
			},
			expected: "Delete Resource (requires typing 'DELETE' to confirm)",
		},
		{
			name: "immediate action",
			action: ActionInfo{
				Code:        "start",
				Title:       "Start Service",
				IsImmediate: true,
			},
			expected: "Start Service (immediate action)",
		},
		{
			name: "action with empty title",
			action: ActionInfo{
				Code:  "test",
				Title: "",
			},
			expected: "",
		},
		{
			name: "complex action with all properties",
			action: ActionInfo{
				Code:            "force_restart",
				Title:           "Force Restart",
				RequiresConfirm: true,
				ConfirmString:   "RESTART",
				IsImmediate:     true,
			},
			expected: "Force Restart (requires typing 'RESTART' to confirm)",
		},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := GetActionExampleComment(test.action)
			if result != test.expected {
				t.Errorf("GetActionExampleComment(%+v) = %s, expected %s", test.action, result, test.expected)
			}
		})
	}
}

func TestActionInfoStructure(t *testing.T) {
	actionInfo := ActionInfo{
		Code:            "delete_vm",
		Title:           "Delete Virtual Machine",
		Type:            "confirm_api",
		RequiresConfirm: true,
		ConfirmString:   "DELETE",
		IsImmediate:     false,
		HasFields:       true,
		FieldCount:      3,
	}
	
	// Test that all fields are set correctly
	if actionInfo.Code != "delete_vm" {
		t.Errorf("Expected Code 'delete_vm', got %s", actionInfo.Code)
	}
	if actionInfo.Title != "Delete Virtual Machine" {
		t.Errorf("Expected Title 'Delete Virtual Machine', got %s", actionInfo.Title)
	}
	if actionInfo.Type != "confirm_api" {
		t.Errorf("Expected Type 'confirm_api', got %s", actionInfo.Type)
	}
	if !actionInfo.RequiresConfirm {
		t.Error("Expected RequiresConfirm to be true")
	}
	if actionInfo.ConfirmString != "DELETE" {
		t.Errorf("Expected ConfirmString 'DELETE', got %s", actionInfo.ConfirmString)
	}
	if actionInfo.IsImmediate {
		t.Error("Expected IsImmediate to be false")
	}
	if !actionInfo.HasFields {
		t.Error("Expected HasFields to be true")
	}
	if actionInfo.FieldCount != 3 {
		t.Errorf("Expected FieldCount 3, got %d", actionInfo.FieldCount)
	}
}

func TestActionInfoDefaults(t *testing.T) {
	// Test zero value ActionInfo
	actionInfo := ActionInfo{}
	
	if actionInfo.Code != "" {
		t.Errorf("Expected default Code to be empty, got %s", actionInfo.Code)
	}
	if actionInfo.Title != "" {
		t.Errorf("Expected default Title to be empty, got %s", actionInfo.Title)
	}
	if actionInfo.Type != "" {
		t.Errorf("Expected default Type to be empty, got %s", actionInfo.Type)
	}
	if actionInfo.RequiresConfirm {
		t.Error("Expected default RequiresConfirm to be false")
	}
	if actionInfo.ConfirmString != "" {
		t.Errorf("Expected default ConfirmString to be empty, got %s", actionInfo.ConfirmString)
	}
	if actionInfo.IsImmediate {
		t.Error("Expected default IsImmediate to be false")
	}
	if actionInfo.HasFields {
		t.Error("Expected default HasFields to be false")
	}
	if actionInfo.FieldCount != 0 {
		t.Errorf("Expected default FieldCount to be 0, got %d", actionInfo.FieldCount)
	}
}

func TestGetActionConfirmationTextEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		action   ActionInfo
		expected string
	}{
		{
			name:     "empty action",
			action:   ActionInfo{},
			expected: "",
		},
		{
			name: "action with special characters in confirm string",
			action: ActionInfo{
				RequiresConfirm: true,
				ConfirmString:   "YES I'M SURE!",
			},
			expected: "(requires typing 'YES I'M SURE!' to confirm)",
		},
		{
			name: "action with unicode in confirm string",
			action: ActionInfo{
				RequiresConfirm: true,
				ConfirmString:   "確認",
			},
			expected: "(requires typing '確認' to confirm)",
		},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := GetActionConfirmationText(test.action)
			if result != test.expected {
				t.Errorf("GetActionConfirmationText(%+v) = %s, expected %s", test.action, result, test.expected)
			}
		})
	}
}

func TestGetActionExampleCommentEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		action   ActionInfo
		expected string
	}{
		{
			name:     "completely empty action",
			action:   ActionInfo{},
			expected: "",
		},
		{
			name: "action with only confirmation text",
			action: ActionInfo{
				RequiresConfirm: true,
				ConfirmString:   "DELETE",
			},
			expected: " (requires typing 'DELETE' to confirm)",
		},
		{
			name: "action with only immediate flag",
			action: ActionInfo{
				IsImmediate: true,
			},
			expected: " (immediate action)",
		},
		{
			name: "action with unicode title",
			action: ActionInfo{
				Title: "リソースを削除",
			},
			expected: "リソースを削除",
		},
		{
			name: "action with title and spaces in confirm string",
			action: ActionInfo{
				Title:           "Dangerous Action",
				RequiresConfirm: true,
				ConfirmString:   "I understand the risks",
			},
			expected: "Dangerous Action (requires typing 'I understand the risks' to confirm)",
		},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := GetActionExampleComment(test.action)
			if result != test.expected {
				t.Errorf("GetActionExampleComment(%+v) = %s, expected %s", test.action, result, test.expected)
			}
		})
	}
}