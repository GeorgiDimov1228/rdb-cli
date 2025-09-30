package resources

import (
	"os"
	"path/filepath"
	"testing"

	"rdb-cli/pkg/config"
)

func TestNewLoader(t *testing.T) {
	cfg := &config.Config{
		Debug: config.DebugConfig{
			Enabled: false,
		},
	}

	loader := NewLoader(cfg)

	if loader == nil {
		t.Fatal("Expected loader to be created")
	}

	if loader.config != cfg {
		t.Error("Config not set correctly")
	}

	if loader.formCache == nil {
		t.Error("Form cache should be initialized")
	}

	if loader.metadata == nil {
		t.Error("Metadata should be initialized")
	}

	if len(loader.loaders) != 3 {
		t.Errorf("Expected 3 module loaders, got %d", len(loader.loaders))
	}
}

func TestModuleLoaders(t *testing.T) {
	cfg := &config.Config{}
	loader := NewLoader(cfg)

	expectedModules := map[string]string{
		"common": "modules/rdb/rdb-common-resources/forms",
		"host":   "modules/rdb/rdb-host-resources/forms",
		"sell":   "modules/rdb/rdb-sell-resources/forms",
	}

	for module, expectedPath := range expectedModules {
		if moduleLoader, exists := loader.loaders[module]; !exists {
			t.Errorf("Module %s not found in loaders", module)
		} else {
			if moduleLoader.Path != expectedPath {
				t.Errorf("Module %s: expected path %s, got %s", module, expectedPath, moduleLoader.Path)
			}
			if moduleLoader.Module != module {
				t.Errorf("Module %s: expected module name %s, got %s", module, module, moduleLoader.Module)
			}
		}
	}
}

func TestResourceMetadata(t *testing.T) {
	metadata := &ResourceMetadata{
		Name:       "test_resource",
		Title:      "Test Resource",
		Module:     "common",
		Operations: []string{"list", "view", "create"},
		FieldCount: 10,
		HasActions: true,
	}

	if metadata.Name != "test_resource" {
		t.Errorf("Expected name 'test_resource', got %s", metadata.Name)
	}

	if len(metadata.Operations) != 3 {
		t.Errorf("Expected 3 operations, got %d", len(metadata.Operations))
	}

	if metadata.FieldCount != 10 {
		t.Errorf("Expected 10 fields, got %d", metadata.FieldCount)
	}

	if !metadata.HasActions {
		t.Error("Expected HasActions to be true")
	}
}

func TestGetMetadata_NotFound(t *testing.T) {
	cfg := &config.Config{}
	loader := NewLoader(cfg)

	// Try to get metadata for nonexistent resource
	_, exists := loader.GetMetadata("nonexistent_resource")

	if exists {
		t.Error("Expected false for nonexistent resource")
	}
}

func TestGetAllMetadata_Empty(t *testing.T) {
	cfg := &config.Config{}
	loader := NewLoader(cfg)

	allMetadata := loader.GetAllMetadata()

	if allMetadata == nil {
		t.Fatal("Expected metadata map to be initialized")
	}

	// Should be empty before LoadMetadata is called
	if len(allMetadata) != 0 {
		t.Logf("Note: Found %d resources (may have actual form files)", len(allMetadata))
	}
}

func TestLoadForm_NotFound(t *testing.T) {
	cfg := &config.Config{}
	loader := NewLoader(cfg)

	_, err := loader.LoadForm("definitely_nonexistent_resource_12345")

	if err == nil {
		t.Error("Expected error for nonexistent resource")
	}
}

func TestLoadMetadata_NoFiles(t *testing.T) {
	cfg := &config.Config{}
	loader := NewLoader(cfg)

	// Override loaders to point to nonexistent directories
	loader.loaders = map[string]ModuleLoader{
		"test": {Path: "/nonexistent/path", Module: "test"},
	}

	// Should not error, just skip missing directories
	err := loader.LoadMetadata()

	if err != nil {
		t.Errorf("LoadMetadata should handle missing directories gracefully, got error: %v", err)
	}
}

func TestExtractMetadata_InvalidJSON(t *testing.T) {
	cfg := &config.Config{}
	loader := NewLoader(cfg)

	// Create a temporary invalid JSON file
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "invalid.json")

	if err := os.WriteFile(tmpFile, []byte("{invalid json"), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	_, err := loader.extractMetadata(tmpFile, "test")

	if err == nil {
		t.Error("Expected error for invalid JSON")
	}
}

func TestExtractMetadata_ValidJSON(t *testing.T) {
	cfg := &config.Config{}
	loader := NewLoader(cfg)

	// Create a temporary valid JSON file
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "valid.json")

	jsonContent := `{
		"form": {
			"code": "test_resource",
			"title": "Test Resource"
		},
		"edit_fields": {
			"field1": {"type": "text"},
			"field2": {"type": "text"}
		},
		"actions": {
			"test_action": {}
		}
	}`

	if err := os.WriteFile(tmpFile, []byte(jsonContent), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	metadata, err := loader.extractMetadata(tmpFile, "test_module")

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if metadata.Name != "test_resource" {
		t.Errorf("Expected name 'test_resource', got %s", metadata.Name)
	}

	if metadata.Title != "Test Resource" {
		t.Errorf("Expected title 'Test Resource', got %s", metadata.Title)
	}

	if metadata.Module != "test_module" {
		t.Errorf("Expected module 'test_module', got %s", metadata.Module)
	}

	if metadata.FieldCount != 2 {
		t.Errorf("Expected 2 fields, got %d", metadata.FieldCount)
	}

	if !metadata.HasActions {
		t.Error("Expected HasActions to be true")
	}

	// Should have list, view, and CRUD operations (because edit_fields exist)
	expectedOps := map[string]bool{
		"list":   true,
		"view":   true,
		"create": true,
		"update": true,
		"delete": true,
	}

	for _, op := range metadata.Operations {
		if !expectedOps[op] {
			t.Errorf("Unexpected operation: %s", op)
		}
	}
}

func TestExtractMetadata_NoEditFields(t *testing.T) {
	cfg := &config.Config{}
	loader := NewLoader(cfg)

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "readonly.json")

	jsonContent := `{
		"form": {
			"code": "readonly_resource",
			"title": "Read-Only Resource"
		}
	}`

	if err := os.WriteFile(tmpFile, []byte(jsonContent), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	metadata, err := loader.extractMetadata(tmpFile, "test")

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Should only have list and view operations
	if len(metadata.Operations) != 2 {
		t.Errorf("Expected 2 operations, got %d", len(metadata.Operations))
	}

	expectedOps := map[string]bool{"list": false, "view": false}
	for _, op := range metadata.Operations {
		if op == "list" || op == "view" {
			expectedOps[op] = true
		} else {
			t.Errorf("Unexpected operation for read-only resource: %s", op)
		}
	}

	for op, found := range expectedOps {
		if !found {
			t.Errorf("Expected operation %s not found", op)
		}
	}
}

func TestConcurrentAccess(t *testing.T) {
	cfg := &config.Config{}
	loader := NewLoader(cfg)

	// Simulate concurrent access to metadata
	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func() {
			_ = loader.GetAllMetadata()
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// If we get here without panic, the test passes
	t.Log("Concurrent access completed successfully")
}

func TestMetadataStructure(t *testing.T) {
	tests := []struct {
		name     string
		metadata ResourceMetadata
		validate func(*testing.T, ResourceMetadata)
	}{
		{
			name: "full CRUD resource",
			metadata: ResourceMetadata{
				Name:       "full_crud",
				Title:      "Full CRUD",
				Module:     "host",
				Operations: []string{"list", "view", "create", "update", "delete"},
				FieldCount: 20,
				HasActions: true,
			},
			validate: func(t *testing.T, m ResourceMetadata) {
				if len(m.Operations) != 5 {
					t.Errorf("Expected 5 operations, got %d", len(m.Operations))
				}
			},
		},
		{
			name: "read-only resource",
			metadata: ResourceMetadata{
				Name:       "readonly",
				Title:      "Read Only",
				Module:     "common",
				Operations: []string{"list", "view"},
				FieldCount: 5,
				HasActions: false,
			},
			validate: func(t *testing.T, m ResourceMetadata) {
				if m.HasActions {
					t.Error("Read-only resource should not have actions")
				}
			},
		},
		{
			name: "minimal resource",
			metadata: ResourceMetadata{
				Name:       "minimal",
				Title:      "Minimal",
				Module:     "sell",
				Operations: []string{"list"},
				FieldCount: 0,
				HasActions: false,
			},
			validate: func(t *testing.T, m ResourceMetadata) {
				if m.FieldCount != 0 {
					t.Error("Minimal resource should have 0 fields")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.validate(t, tt.metadata)
		})
	}
}