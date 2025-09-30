package protocol

import (
	"encoding/json"
	"testing"
)

func TestMessage_Marshal(t *testing.T) {
	msg := Message{
		Jsonrpc: "2.0",
		ID:      1,
		Method:  "test_method",
		Params:  map[string]string{"key": "value"},
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("Failed to marshal message: %v", err)
	}

	var decoded Message
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal message: %v", err)
	}

	if decoded.Jsonrpc != "2.0" {
		t.Errorf("Expected jsonrpc 2.0, got %s", decoded.Jsonrpc)
	}
	if decoded.Method != "test_method" {
		t.Errorf("Expected method test_method, got %s", decoded.Method)
	}
}

func TestError_Marshal(t *testing.T) {
	err := Error{
		Code:    -32600,
		Message: "Invalid Request",
		Data:    "Additional error data",
	}

	data, marshalErr := json.Marshal(err)
	if marshalErr != nil {
		t.Fatalf("Failed to marshal error: %v", marshalErr)
	}

	var decoded Error
	if unmarshalErr := json.Unmarshal(data, &decoded); unmarshalErr != nil {
		t.Fatalf("Failed to unmarshal error: %v", unmarshalErr)
	}

	if decoded.Code != -32600 {
		t.Errorf("Expected code -32600, got %d", decoded.Code)
	}
	if decoded.Message != "Invalid Request" {
		t.Errorf("Expected message 'Invalid Request', got %s", decoded.Message)
	}
}

func TestTool_Complete(t *testing.T) {
	tool := Tool{
		Name:        "test_tool",
		Description: "Test tool description",
		InputSchema: InputSchema{
			Type: "object",
			Properties: map[string]Property{
				"param1": {
					Type:        "string",
					Description: "First parameter",
				},
				"param2": {
					Type:        "number",
					Description: "Second parameter",
				},
			},
			Required: []string{"param1"},
		},
		Annotations: &Annotations{
			ReadOnly:    true,
			Category:    "test",
			CostImpact:  "low",
			Destructive: false,
		},
	}

	if tool.Name != "test_tool" {
		t.Errorf("Expected name 'test_tool', got %s", tool.Name)
	}

	if len(tool.InputSchema.Properties) != 2 {
		t.Errorf("Expected 2 properties, got %d", len(tool.InputSchema.Properties))
	}

	if len(tool.InputSchema.Required) != 1 {
		t.Errorf("Expected 1 required field, got %d", len(tool.InputSchema.Required))
	}

	if !tool.Annotations.ReadOnly {
		t.Error("Expected ReadOnly to be true")
	}
}

func TestProperty_Types(t *testing.T) {
	tests := []struct {
		name     string
		property Property
		wantType string
	}{
		{
			name: "string property",
			property: Property{
				Type:        "string",
				Description: "A string",
			},
			wantType: "string",
		},
		{
			name: "number property",
			property: Property{
				Type:        "number",
				Description: "A number",
			},
			wantType: "number",
		},
		{
			name: "boolean property",
			property: Property{
				Type:        "boolean",
				Description: "A boolean",
			},
			wantType: "boolean",
		},
		{
			name: "property with enum",
			property: Property{
				Type:        "string",
				Description: "Choice",
				Enum:        []string{"option1", "option2", "option3"},
			},
			wantType: "string",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.property.Type != tt.wantType {
				t.Errorf("Expected type %s, got %s", tt.wantType, tt.property.Type)
			}

			if tt.name == "property with enum" && len(tt.property.Enum) != 3 {
				t.Errorf("Expected 3 enum values, got %d", len(tt.property.Enum))
			}
		})
	}
}

func TestResource_Complete(t *testing.T) {
	resource := Resource{
		URI:         "rdb://forms/test_resource",
		Name:        "Test Resource",
		Description: "A test resource",
		MimeType:    "application/json",
	}

	if resource.URI != "rdb://forms/test_resource" {
		t.Errorf("Expected URI 'rdb://forms/test_resource', got %s", resource.URI)
	}

	if resource.MimeType != "application/json" {
		t.Errorf("Expected MimeType 'application/json', got %s", resource.MimeType)
	}
}

func TestAnnotations_AllFields(t *testing.T) {
	annotations := Annotations{
		ReadOnly:             true,
		Destructive:          false,
		RequiresConfirmation: true,
		CostImpact:           "high",
		Category:             "operations",
	}

	if !annotations.ReadOnly {
		t.Error("Expected ReadOnly to be true")
	}

	if annotations.Destructive {
		t.Error("Expected Destructive to be false")
	}

	if !annotations.RequiresConfirmation {
		t.Error("Expected RequiresConfirmation to be true")
	}

	if annotations.CostImpact != "high" {
		t.Errorf("Expected CostImpact 'high', got %s", annotations.CostImpact)
	}

	if annotations.Category != "operations" {
		t.Errorf("Expected Category 'operations', got %s", annotations.Category)
	}
}

func TestMessage_WithError(t *testing.T) {
	msg := Message{
		Jsonrpc: "2.0",
		ID:      1,
		Error: &Error{
			Code:    -32601,
			Message: "Method not found",
		},
	}

	if msg.Error == nil {
		t.Fatal("Expected error to be set")
	}

	if msg.Error.Code != -32601 {
		t.Errorf("Expected error code -32601, got %d", msg.Error.Code)
	}

	if msg.Error.Message != "Method not found" {
		t.Errorf("Expected error message 'Method not found', got %s", msg.Error.Message)
	}
}

func TestMessage_WithResult(t *testing.T) {
	msg := Message{
		Jsonrpc: "2.0",
		ID:      1,
		Result: map[string]interface{}{
			"status": "success",
			"data":   []string{"item1", "item2"},
		},
	}

	if msg.Result == nil {
		t.Fatal("Expected result to be set")
	}

	result, ok := msg.Result.(map[string]interface{})
	if !ok {
		t.Fatal("Expected result to be a map")
	}

	if result["status"] != "success" {
		t.Errorf("Expected status 'success', got %v", result["status"])
	}
}

func TestInputSchema_EmptyRequired(t *testing.T) {
	schema := InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"optional": {Type: "string"},
		},
		Required: []string{},
	}

	if len(schema.Required) != 0 {
		t.Errorf("Expected 0 required fields, got %d", len(schema.Required))
	}
}

func TestInputSchema_MultipleRequired(t *testing.T) {
	schema := InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"field1": {Type: "string"},
			"field2": {Type: "string"},
			"field3": {Type: "string"},
		},
		Required: []string{"field1", "field2", "field3"},
	}

	if len(schema.Required) != 3 {
		t.Errorf("Expected 3 required fields, got %d", len(schema.Required))
	}

	expectedRequired := map[string]bool{
		"field1": true,
		"field2": true,
		"field3": true,
	}

	for _, field := range schema.Required {
		if !expectedRequired[field] {
			t.Errorf("Unexpected required field: %s", field)
		}
	}
}