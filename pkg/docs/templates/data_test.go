package templates

import (
	"testing"
	"time"

	"rdb-cli/pkg/parser"
)

func TestBuildResourceData(t *testing.T) {
	// Create a mock form definition
	formDef := &parser.FormDefinition{
		EditFields: make(map[string]parser.Field),
		Actions:    make(map[string]parser.Action),
	}
	formDef.Form.Title = "Test Resource"
	formDef.Form.Code = "test_resource"
	
	// Add some test fields
	formDef.EditFields["hostname"] = parser.Field{
		Type:       "text",
		Validation: "required",
	}
	formDef.EditFields["description"] = parser.Field{
		Type: "text",
	}
	formDef.EditFields["product_id"] = parser.Field{
		Type:       "select",
		Validation: "required",
	}
	
	// Actions will be interface{} - let's skip this for now since it's complex
	
	resourceName := "test_resource"
	format := "markdown"
	
	data := BuildResourceData(formDef, resourceName, format)
	
	// Test resource info
	if data.Resource.Name != resourceName {
		t.Errorf("Expected resource name %s, got %s", resourceName, data.Resource.Name)
	}
	
	if data.Resource.Title != "Test Resource" {
		t.Errorf("Expected resource title 'Test Resource', got %s", data.Resource.Title)
	}
	
	if data.Resource.FormCode != "test_resource" {
		t.Errorf("Expected form code 'test_resource', got %s", data.Resource.FormCode)
	}
	
	if data.Resource.Description == "" {
		t.Error("Expected non-empty description")
	}
	
	// Test fields data
	if data.Fields.Total != 3 {
		t.Errorf("Expected 3 total fields, got %d", data.Fields.Total)
	}
	
	if len(data.Fields.Required) == 0 {
		t.Error("Expected some required fields")
	}
	
	if len(data.Fields.Optional) == 0 {
		t.Error("Expected some optional fields")
	}
	
	// Test commands data
	if len(data.Commands.Standard) == 0 {
		t.Error("Expected standard commands")
	}
	
	if len(data.Commands.Enhanced) == 0 {
		t.Error("Expected enhanced commands")
	}
	
	if len(data.Commands.Interactive) == 0 {
		t.Error("Expected interactive commands")
	}
	
	// Test examples data
	if len(data.Examples.Create) == 0 {
		t.Error("Expected create examples")
	}
	
	if len(data.Examples.List) == 0 {
		t.Error("Expected list examples")
	}
	
	if len(data.Examples.CRUD) == 0 {
		t.Error("Expected CRUD examples")
	}
	
	if len(data.Examples.Fields) == 0 {
		t.Error("Expected fields examples")
	}
	
	// Note: Actions testing skipped due to interface{} complexity
	
	// Test metadata
	if data.Metadata.Generator != "rdb-cli docs generator" {
		t.Errorf("Expected generator 'rdb-cli docs generator', got %s", data.Metadata.Generator)
	}
	
	if data.Metadata.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got %s", data.Metadata.Version)
	}
	
	if data.Metadata.Format != format {
		t.Errorf("Expected format %s, got %s", format, data.Metadata.Format)
	}
	
	// Test that generated timestamp is recent (within last minute)
	if time.Since(data.Metadata.GeneratedAt) > time.Minute {
		t.Error("Generated timestamp should be recent")
	}
}

func TestBuildCommandsData(t *testing.T) {
	resourceName := "vm"
	commands := buildCommandsData(resourceName)
	
	// Test standard commands
	expectedStandard := []string{
		"rdb vm list",
		"rdb vm view <id>",
		"rdb vm create",
		"rdb vm update <id>",
		"rdb vm delete <id>",
		"rdb vm fields",
	}
	
	if len(commands.Standard) != len(expectedStandard) {
		t.Errorf("Expected %d standard commands, got %d", len(expectedStandard), len(commands.Standard))
	}
	
	for i, expected := range expectedStandard {
		if i < len(commands.Standard) && commands.Standard[i].Command != expected {
			t.Errorf("Standard command %d: expected %s, got %s", i, expected, commands.Standard[i].Command)
		}
	}
	
	// Test enhanced commands
	expectedEnhanced := []string{
		"rdb vm --help",
		"rdb vm --verbose --help",
		"rdb vm --fields --help",
		"rdb vm --examples --help",
	}
	
	if len(commands.Enhanced) != len(expectedEnhanced) {
		t.Errorf("Expected %d enhanced commands, got %d", len(expectedEnhanced), len(commands.Enhanced))
	}
	
	for i, expected := range expectedEnhanced {
		if i < len(commands.Enhanced) && commands.Enhanced[i].Command != expected {
			t.Errorf("Enhanced command %d: expected %s, got %s", i, expected, commands.Enhanced[i].Command)
		}
	}
	
	// Test interactive commands
	if len(commands.Interactive) != 1 {
		t.Errorf("Expected 1 interactive command, got %d", len(commands.Interactive))
	}
	
	expectedInteractive := "rdb vm create --interactive"
	if commands.Interactive[0].Command != expectedInteractive {
		t.Errorf("Interactive command: expected %s, got %s", expectedInteractive, commands.Interactive[0].Command)
	}
	
	// Test that all commands have descriptions
	allCommands := append(commands.Standard, commands.Enhanced...)
	allCommands = append(allCommands, commands.Interactive...)
	
	for i, cmd := range allCommands {
		if cmd.Description == "" {
			t.Errorf("Command %d should have a description: %s", i, cmd.Command)
		}
	}
}

func TestBuildExamplesData(t *testing.T) {
	// Create a form definition with required fields
	formDef := &parser.FormDefinition{
		EditFields: make(map[string]parser.Field),
	}
	formDef.Form.Title = "VM"
	formDef.Form.Code = "vm"
	
	// Add required fields
	formDef.EditFields["hostname"] = parser.Field{
		Type:       "text",
		Validation: "required",
	}
	formDef.EditFields["product_id"] = parser.Field{
		Type:       "select",
		Validation: "required",
	}
	formDef.EditFields["description"] = parser.Field{
		Type: "text",
	}
	
	resourceName := "vm"
	examples := buildExamplesData(formDef, resourceName)
	
	// Test create examples
	if len(examples.Create) == 0 {
		t.Error("Expected create examples")
	}
	
	// Check that the create command includes required fields
	createCmd := examples.Create[0].Command
	if !contains(createCmd, "--hostname") {
		t.Error("Create command should include --hostname")
	}
	if !contains(createCmd, "--product_id") {
		t.Error("Create command should include --product_id")
	}
	if contains(createCmd, "--description") {
		t.Error("Create command should not include optional --description")
	}
	
	// Check for interactive example
	hasInteractive := false
	for _, example := range examples.Create {
		if contains(example.Command, "--interactive") {
			hasInteractive = true
			break
		}
	}
	if !hasInteractive {
		t.Error("Expected interactive create example")
	}
	
	// Test list examples
	if len(examples.List) == 0 {
		t.Error("Expected list examples")
	}
	
	expectedListCommands := []string{
		"rdb vm list",
		"rdb vm list --page 1 --limit 50",
		"rdb vm list --output json",
	}
	
	for _, expected := range expectedListCommands {
		found := false
		for _, example := range examples.List {
			if example.Command == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected list command %s not found", expected)
		}
	}
	
	// Test CRUD examples
	if len(examples.CRUD) == 0 {
		t.Error("Expected CRUD examples")
	}
	
	expectedCRUDCommands := []string{
		"rdb vm view 123",
		"rdb vm update 123 --field value",
		"rdb vm delete 123",
	}
	
	for _, expected := range expectedCRUDCommands {
		found := false
		for _, example := range examples.CRUD {
			if example.Command == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected CRUD command %s not found", expected)
		}
	}
	
	// Test fields examples
	if len(examples.Fields) == 0 {
		t.Error("Expected fields examples")
	}
	
	expectedFieldsCommands := []string{
		"rdb vm fields",
		"rdb vm fields --required",
		"rdb vm fields --format json",
	}
	
	for _, expected := range expectedFieldsCommands {
		found := false
		for _, example := range examples.Fields {
			if example.Command == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected fields command %s not found", expected)
		}
	}
	
	// Test that all examples have comments and categories
	allExamples := append(examples.Create, examples.List...)
	allExamples = append(allExamples, examples.CRUD...)
	allExamples = append(allExamples, examples.Fields...)
	
	for i, example := range allExamples {
		if example.Comment == "" {
			t.Errorf("Example %d should have a comment: %s", i, example.Command)
		}
		if example.Category == "" {
			t.Errorf("Example %d should have a category: %s", i, example.Command)
		}
	}
}

func TestBuildExamplesDataWithNoRequiredFields(t *testing.T) {
	// Create a form definition with no required fields
	formDef := &parser.FormDefinition{
		EditFields: make(map[string]parser.Field),
	}
	formDef.Form.Title = "Tag"
	formDef.Form.Code = "tag"
	
	// Add only optional fields
	formDef.EditFields["name"] = parser.Field{
		Type: "text",
	}
	formDef.EditFields["color"] = parser.Field{
		Type: "text",
	}
	
	resourceName := "tag"
	examples := buildExamplesData(formDef, resourceName)
	
	// Should still have create examples (interactive at minimum)
	if len(examples.Create) == 0 {
		t.Error("Expected create examples even with no required fields")
	}
	
	// Should have interactive example
	hasInteractive := false
	for _, example := range examples.Create {
		if contains(example.Command, "--interactive") {
			hasInteractive = true
			break
		}
	}
	if !hasInteractive {
		t.Error("Expected interactive create example")
	}
}

func TestResourceInfoStructure(t *testing.T) {
	resourceInfo := ResourceInfo{
		Name:        "vm",
		Title:       "Virtual Machine",
		FormCode:    "vm",
		Description: "Test description",
	}
	
	// Test that all fields are set correctly
	if resourceInfo.Name != "vm" {
		t.Errorf("Expected Name 'vm', got %s", resourceInfo.Name)
	}
	if resourceInfo.Title != "Virtual Machine" {
		t.Errorf("Expected Title 'Virtual Machine', got %s", resourceInfo.Title)
	}
	if resourceInfo.FormCode != "vm" {
		t.Errorf("Expected FormCode 'vm', got %s", resourceInfo.FormCode)
	}
	if resourceInfo.Description != "Test description" {
		t.Errorf("Expected Description 'Test description', got %s", resourceInfo.Description)
	}
}

func TestMetadataInfoStructure(t *testing.T) {
	now := time.Now()
	metadata := MetadataInfo{
		GeneratedAt: now,
		Generator:   "test-generator",
		Version:     "2.0.0",
		Format:      "html",
	}
	
	// Test that all fields are set correctly
	if !metadata.GeneratedAt.Equal(now) {
		t.Errorf("Expected GeneratedAt %v, got %v", now, metadata.GeneratedAt)
	}
	if metadata.Generator != "test-generator" {
		t.Errorf("Expected Generator 'test-generator', got %s", metadata.Generator)
	}
	if metadata.Version != "2.0.0" {
		t.Errorf("Expected Version '2.0.0', got %s", metadata.Version)
	}
	if metadata.Format != "html" {
		t.Errorf("Expected Format 'html', got %s", metadata.Format)
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || 
		(len(substr) > 0 && len(s) > len(substr) && 
		 (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || 
		  func() bool {
			  for i := 1; i < len(s)-len(substr)+1; i++ {
				  if s[i:i+len(substr)] == substr {
					  return true
				  }
			  }
			  return false
		  }())))
}