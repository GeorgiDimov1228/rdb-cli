package interactive

import (
	"bufio"
	"strings"
	"testing"

	"rdb-cli/pkg/parser"
)

// Helper function to create a test prompter
func createTestPrompter() *Prompter {
	return &Prompter{
		reader: bufio.NewReader(strings.NewReader("")),
	}
}

// Helper function to create test fields
func createTestField(code, fieldType, validation, dependentCode, dependentCode2 string) parser.Field {
	return parser.Field{
		Code:           code,
		Title:          "Test " + code,
		Type:           fieldType,
		Validation:     validation,
		DependentCode:  dependentCode,
		DependentCode2: dependentCode2,
	}
}

// Helper function to create form definition with given fields
func createTestFormDefinition(fields []parser.Field) *parser.FormDefinition {
	editFields := make(map[string]parser.Field)
	for _, field := range fields {
		editFields[field.Code] = field
	}
	
	return &parser.FormDefinition{
		EditFields: editFields,
	}
}

func TestGetRequiredFields_SimpleRequired(t *testing.T) {
	prompter := createTestPrompter()
	
	fields := []parser.Field{
		createTestField("field_a", "text", "required", "", ""),
		createTestField("field_b", "text", "optional", "", ""),
		createTestField("field_c", "text", "required", "", ""),
	}
	
	formDef := createTestFormDefinition(fields)
	
	result := prompter.getRequiredFields(formDef)
	
	if len(result) != 2 {
		t.Errorf("Expected 2 required fields, got %d", len(result))
	}
	
	// Check that only required fields are returned
	for _, field := range result {
		if field.Validation != "required" {
			t.Errorf("Expected only required fields, got field %s with validation %s", field.Code, field.Validation)
		}
	}
}

func TestGetRequiredFields_RequiredWithContains(t *testing.T) {
	prompter := createTestPrompter()
	
	fields := []parser.Field{
		createTestField("field_a", "text", "required|min:5", "", ""),
		createTestField("field_b", "text", "max:10|required", "", ""),
		createTestField("field_c", "text", "optional", "", ""),
	}
	
	formDef := createTestFormDefinition(fields)
	
	result := prompter.getRequiredFields(formDef)
	
	if len(result) != 2 {
		t.Errorf("Expected 2 required fields, got %d", len(result))
	}
	
	// Verify both fields with "required" in validation are included
	foundA, foundB := false, false
	for _, field := range result {
		if field.Code == "field_a" {
			foundA = true
		}
		if field.Code == "field_b" {
			foundB = true
		}
	}
	
	if !foundA || !foundB {
		t.Error("Both fields with 'required' in validation should be included")
	}
}

func TestSortFieldsByDependencies_SimpleDependency(t *testing.T) {
	prompter := createTestPrompter()
	
	// Create fields: field_b depends on field_a
	fields := []parser.Field{
		createTestField("field_b", "dependentselect", "required", "", ""),
		createTestField("field_a", "select", "required", "field_b", ""), // field_a declares field_b as dependent
	}
	
	formDef := createTestFormDefinition(fields)
	
	result := prompter.sortFieldsByDependencies(fields, formDef)
	
	if len(result) != 2 {
		t.Errorf("Expected 2 fields, got %d", len(result))
	}
	
	// field_a should come before field_b
	if result[0].Code != "field_a" || result[1].Code != "field_b" {
		t.Errorf("Expected order: field_a, field_b; got: %s, %s", result[0].Code, result[1].Code)
	}
}

func TestSortFieldsByDependencies_TransitiveDependency(t *testing.T) {
	prompter := createTestPrompter()
	
	// Create transitive dependency: field_a -> field_b -> field_c
	fields := []parser.Field{
		createTestField("field_c", "dependentselect", "required", "", ""),
		createTestField("field_a", "select", "required", "field_b", ""),     // field_a declares field_b as dependent
		createTestField("field_b", "dependentselect", "required", "", ""),
	}
	
	// Need to add field that declares field_c as dependent of field_b
	allFields := []parser.Field{
		createTestField("field_c", "dependentselect", "required", "", ""),
		createTestField("field_a", "select", "required", "field_b", ""),
		createTestField("field_b", "dependentselect", "required", "field_c", ""), // field_b declares field_c as dependent
	}
	
	formDef := createTestFormDefinition(allFields)
	
	result := prompter.sortFieldsByDependencies(fields, formDef)
	
	if len(result) != 3 {
		t.Errorf("Expected 3 fields, got %d", len(result))
	}
	
	// Expected order: field_a, field_b, field_c
	expectedOrder := []string{"field_a", "field_b", "field_c"}
	for i, expected := range expectedOrder {
		if result[i].Code != expected {
			t.Errorf("At position %d, expected %s, got %s", i, expected, result[i].Code)
		}
	}
}

func TestSortFieldsByDependencies_VMScenario(t *testing.T) {
	prompter := createTestPrompter()
	
	// Real-world VM scenario: cloud_provider_id -> cloud_region_id -> dc_id
	fields := []parser.Field{
		createTestField("dc_id", "dependentselect", "required", "", ""),
		createTestField("cloud_region_id", "dependentselect", "required", "", ""),
		createTestField("cloud_provider_id", "select", "required", "cloud_region_id", ""),
		createTestField("vm_name", "text", "required", "", ""),
	}
	
	// Create all fields including the dependency declarations
	allFields := []parser.Field{
		createTestField("dc_id", "dependentselect", "required", "", ""),
		createTestField("cloud_region_id", "dependentselect", "required", "dc_id", ""),    // declares dc_id as dependent
		createTestField("cloud_provider_id", "select", "required", "cloud_region_id", ""), // declares cloud_region_id as dependent
		createTestField("vm_name", "text", "required", "", ""),
	}
	
	formDef := createTestFormDefinition(allFields)
	
	result := prompter.sortFieldsByDependencies(fields, formDef)
	
	if len(result) != 4 {
		t.Errorf("Expected 4 fields, got %d", len(result))
	}
	
	// Find positions of dependency chain fields
	positions := make(map[string]int)
	for i, field := range result {
		positions[field.Code] = i
	}
	
	// cloud_provider_id should come before cloud_region_id
	if positions["cloud_provider_id"] >= positions["cloud_region_id"] {
		t.Error("cloud_provider_id should come before cloud_region_id")
	}
	
	// cloud_region_id should come before dc_id
	if positions["cloud_region_id"] >= positions["dc_id"] {
		t.Error("cloud_region_id should come before dc_id")
	}
	
	// vm_name has no dependencies, so it can be anywhere, but should be included
	if _, exists := positions["vm_name"]; !exists {
		t.Error("vm_name should be included in result")
	}
}

func TestSortFieldsByDependencies_DependentCode2(t *testing.T) {
	prompter := createTestPrompter()
	
	// Test DependentCode2 scenario with immediate parent lookup
	fields := []parser.Field{
		createTestField("field_c", "dependentselect", "required", "", ""),
		createTestField("field_b", "dependentselect", "required", "", ""),
		createTestField("field_a", "select", "required", "field_b", "field_c"), // field_a declares field_b as DependentCode and field_c as DependentCode2
	}
	
	formDef := createTestFormDefinition(fields)
	
	result := prompter.sortFieldsByDependencies(fields, formDef)
	
	if len(result) != 3 {
		t.Errorf("Expected 3 fields, got %d", len(result))
	}
	
	// field_a should come first, then field_b, then field_c (field_c depends on field_b via DependentCode2 logic)
	positions := make(map[string]int)
	for i, field := range result {
		positions[field.Code] = i
	}
	
	if positions["field_a"] >= positions["field_b"] {
		t.Error("field_a should come before field_b")
	}
	
	if positions["field_b"] >= positions["field_c"] {
		t.Error("field_b should come before field_c (field_c uses DependentCode2 with immediate parent lookup)")
	}
}

func TestSortFieldsByDependencies_CircularDependency(t *testing.T) {
	prompter := createTestPrompter()
	
	// Create circular dependency: field_a -> field_b -> field_a
	fields := []parser.Field{
		createTestField("field_a", "dependentselect", "required", "", ""),
		createTestField("field_b", "dependentselect", "required", "", ""),
	}
	
	allFields := []parser.Field{
		createTestField("field_a", "dependentselect", "required", "field_b", ""), // field_a declares field_b as dependent
		createTestField("field_b", "dependentselect", "required", "field_a", ""), // field_b declares field_a as dependent (circular)
	}
	
	formDef := createTestFormDefinition(allFields)
	
	result := prompter.sortFieldsByDependencies(fields, formDef)
	
	// Should handle circular dependency gracefully and return all fields
	if len(result) != 2 {
		t.Errorf("Expected 2 fields despite circular dependency, got %d", len(result))
	}
	
	// Both fields should be present
	foundA, foundB := false, false
	for _, field := range result {
		if field.Code == "field_a" {
			foundA = true
		}
		if field.Code == "field_b" {
			foundB = true
		}
	}
	
	if !foundA || !foundB {
		t.Error("Both fields should be present despite circular dependency")
	}
}

func TestSortFieldsByDependencies_MissingParent(t *testing.T) {
	prompter := createTestPrompter()
	
	// field_b depends on field_missing, but field_missing is not in the required fields list
	fields := []parser.Field{
		createTestField("field_b", "dependentselect", "required", "", ""),
		createTestField("field_a", "text", "required", "", ""),
	}
	
	allFields := []parser.Field{
		createTestField("field_b", "dependentselect", "required", "", ""),
		createTestField("field_a", "text", "required", "", ""),
		createTestField("field_missing", "select", "optional", "field_b", ""), // field_missing declares field_b as dependent, but field_missing is optional
	}
	
	formDef := createTestFormDefinition(allFields)
	
	result := prompter.sortFieldsByDependencies(fields, formDef)
	
	if len(result) != 2 {
		t.Errorf("Expected 2 fields, got %d", len(result))
	}
	
	// Both fields should be present, dependency should be ignored since parent is not in required fields
	foundA, foundB := false, false
	for _, field := range result {
		if field.Code == "field_a" {
			foundA = true
		}
		if field.Code == "field_b" {
			foundB = true
		}
	}
	
	if !foundA || !foundB {
		t.Error("Both fields should be present")
	}
}

func TestSortFieldsByDependencies_NoDependencies(t *testing.T) {
	prompter := createTestPrompter()
	
	// Fields with no dependencies should be sorted alphabetically
	fields := []parser.Field{
		createTestField("field_z", "text", "required", "", ""),
		createTestField("field_a", "text", "required", "", ""),
		createTestField("field_m", "text", "required", "", ""),
	}
	
	formDef := createTestFormDefinition(fields)
	
	result := prompter.sortFieldsByDependencies(fields, formDef)
	
	if len(result) != 3 {
		t.Errorf("Expected 3 fields, got %d", len(result))
	}
	
	// With no dependencies, fields might be in any order, but all should be present
	codes := make([]string, len(result))
	for i, field := range result {
		codes[i] = field.Code
	}
	
	expectedCodes := []string{"field_a", "field_m", "field_z"}
	for _, expected := range expectedCodes {
		found := false
		for _, actual := range codes {
			if actual == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected to find field %s in result", expected)
		}
	}
}

func TestSortFieldsByDependencies_EmptyFields(t *testing.T) {
	prompter := createTestPrompter()
	
	fields := []parser.Field{}
	formDef := createTestFormDefinition(fields)
	
	result := prompter.sortFieldsByDependencies(fields, formDef)
	
	if len(result) != 0 {
		t.Errorf("Expected 0 fields, got %d", len(result))
	}
}

func TestGetOptionalFields_Sorting(t *testing.T) {
	prompter := createTestPrompter()
	
	fields := []parser.Field{
		createTestField("field_z", "text", "optional", "", ""),
		createTestField("field_a", "text", "", "", ""), // empty validation is considered optional
		createTestField("field_m", "text", "max:10", "", ""),
		createTestField("field_required", "text", "required", "", ""),
	}
	
	formDef := createTestFormDefinition(fields)
	
	result := prompter.getOptionalFields(formDef)
	
	if len(result) != 3 {
		t.Errorf("Expected 3 optional fields, got %d", len(result))
	}
	
	// Should be sorted alphabetically
	expectedOrder := []string{"field_a", "field_m", "field_z"}
	for i, expected := range expectedOrder {
		if result[i].Code != expected {
			t.Errorf("At position %d, expected %s, got %s", i, expected, result[i].Code)
		}
	}
}

func TestGetRequiredFields_Integration(t *testing.T) {
	prompter := createTestPrompter()
	
	// Full integration test with the VM scenario
	allFields := []parser.Field{
		createTestField("vm_name", "text", "required", "", ""),
		createTestField("dc_id", "dependentselect", "required", "", ""),
		createTestField("cloud_region_id", "dependentselect", "required", "dc_id", ""),
		createTestField("cloud_provider_id", "select", "required", "cloud_region_id", ""),
		createTestField("optional_field", "text", "optional", "", ""),
		createTestField("cpu_count", "number", "required", "", ""),
	}
	
	formDef := createTestFormDefinition(allFields)
	
	result := prompter.getRequiredFields(formDef)
	
	// Should have 4 required fields (vm_name, dc_id, cloud_region_id, cloud_provider_id, cpu_count = 5 total, but only 4 expected)
	// Actually we have: vm_name, dc_id, cloud_region_id, cloud_provider_id, cpu_count = 5 required fields
	if len(result) != 5 {
		t.Errorf("Expected 5 required fields, got %d", len(result))
	}
	
	// Check dependency ordering
	positions := make(map[string]int)
	for i, field := range result {
		positions[field.Code] = i
	}
	
	// Verify dependency chain order
	if positions["cloud_provider_id"] >= positions["cloud_region_id"] {
		t.Error("cloud_provider_id should come before cloud_region_id")
	}
	
	if positions["cloud_region_id"] >= positions["dc_id"] {
		t.Error("cloud_region_id should come before dc_id")
	}
	
	// vm_name and cpu_count should be included (no specific order requirements)
	if _, exists := positions["vm_name"]; !exists {
		t.Error("vm_name should be included")
	}
	
	if _, exists := positions["cpu_count"]; !exists {
		t.Error("cpu_count should be included")
	}
}

func TestSortFieldsByDependencies_OnlyDependentSelectFields(t *testing.T) {
	prompter := createTestPrompter()
	
	// Test that only dependentselect fields participate in dependency logic
	fields := []parser.Field{
		createTestField("normal_field", "text", "required", "", ""),
		createTestField("dependent_field", "dependentselect", "required", "", ""),
		createTestField("parent_field", "select", "required", "dependent_field", ""),
	}
	
	formDef := createTestFormDefinition(fields)
	
	result := prompter.sortFieldsByDependencies(fields, formDef)
	
	if len(result) != 3 {
		t.Errorf("Expected 3 fields, got %d", len(result))
	}
	
	// parent_field should come before dependent_field
	positions := make(map[string]int)
	for i, field := range result {
		positions[field.Code] = i
	}
	
	if positions["parent_field"] >= positions["dependent_field"] {
		t.Error("parent_field should come before dependent_field")
	}
	
	// normal_field should be included somewhere
	if _, exists := positions["normal_field"]; !exists {
		t.Error("normal_field should be included")
	}
}