package iac

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStateManager_LoadSave(t *testing.T) {
	// Create temp directory for testing
	tempDir := t.TempDir()
	sm := NewStateManager(tempDir)

	// Test loading non-existent state returns empty state
	state, err := sm.LoadState("test")
	if err != nil {
		t.Fatalf("LoadState should not error for non-existent file: %v", err)
	}
	if state == nil {
		t.Fatal("LoadState should return empty state, not nil")
	}
	if len(state.Resources) != 0 {
		t.Errorf("Expected 0 resources, got %d", len(state.Resources))
	}
	if state.Version != StateVersion {
		t.Errorf("Expected version %s, got %s", StateVersion, state.Version)
	}

	// Add a resource and save
	resource := StateResource{
		Type:      "client_vm",
		ID:        "12345",
		Name:      "test-vm",
		Fields:    map[string]interface{}{"hostname": "test"},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Status:    "created",
	}
	state.AddResource("test-vm", resource)

	err = sm.SaveState("test", state)
	if err != nil {
		t.Fatalf("SaveState failed: %v", err)
	}

	// Verify file was created
	stateFile := filepath.Join(tempDir, "test.state")
	if _, err := os.Stat(stateFile); os.IsNotExist(err) {
		t.Fatal("State file was not created")
	}

	// Load state back and verify
	loadedState, err := sm.LoadState("test")
	if err != nil {
		t.Fatalf("LoadState failed: %v", err)
	}

	if len(loadedState.Resources) != 1 {
		t.Errorf("Expected 1 resource, got %d", len(loadedState.Resources))
	}

	loadedResource, exists := loadedState.GetResource("test-vm")
	if !exists {
		t.Fatal("Resource test-vm not found in loaded state")
	}

	if loadedResource.ID != "12345" {
		t.Errorf("Expected ID 12345, got %s", loadedResource.ID)
	}
}

func TestStateManager_Backup(t *testing.T) {
	tempDir := t.TempDir()
	sm := NewStateManager(tempDir)

	// Create and save initial state
	state := &StateFile{
		Version:   StateVersion,
		Resources: make(map[string]StateResource),
		Metadata:  StateMetadata{},
	}
	state.AddResource("resource1", StateResource{
		Type: "vpc",
		ID:   "123",
	})

	err := sm.SaveState("test", state)
	if err != nil {
		t.Fatalf("SaveState failed: %v", err)
	}

	// Create backup
	err = sm.BackupState("test")
	if err != nil {
		t.Fatalf("BackupState failed: %v", err)
	}

	// Verify backup file exists
	files, err := os.ReadDir(tempDir)
	if err != nil {
		t.Fatalf("Failed to read directory: %v", err)
	}

	backupFound := false
	for _, file := range files {
		// Look for backup files with .backup. pattern
		if strings.Contains(file.Name(), ".backup.") {
			backupFound = true
			break
		}
	}

	if !backupFound {
		t.Error("Backup file was not created")
	}
}

func TestStateManager_Lock(t *testing.T) {
	tempDir := t.TempDir()
	sm := NewStateManager(tempDir)

	// Create lock
	err := sm.LockState("test")
	if err != nil {
		t.Fatalf("LockState failed: %v", err)
	}

	// Verify lock file exists
	lockFile := filepath.Join(tempDir, "test.state.lock")
	if _, err := os.Stat(lockFile); os.IsNotExist(err) {
		t.Fatal("Lock file was not created")
	}

	// Try to lock again - should fail
	err = sm.LockState("test")
	if err == nil {
		t.Fatal("Second LockState should have failed")
	}

	// Unlock
	err = sm.UnlockState("test")
	if err != nil {
		t.Fatalf("UnlockState failed: %v", err)
	}

	// Verify lock file removed
	if _, err := os.Stat(lockFile); err == nil {
		t.Fatal("Lock file was not removed")
	}

	// Lock again should succeed
	err = sm.LockState("test")
	if err != nil {
		t.Fatalf("LockState after unlock failed: %v", err)
	}
}

func TestStateFile_ResourceOperations(t *testing.T) {
	state := &StateFile{
		Version:   StateVersion,
		Resources: make(map[string]StateResource),
	}

	// Test AddResource
	resource1 := StateResource{
		Type: "client_vm",
		ID:   "vm1",
		Name: "test-vm-1",
	}
	state.AddResource("vm1", resource1)

	if !state.HasResource("vm1") {
		t.Error("HasResource should return true for added resource")
	}

	// Test GetResource
	retrieved, exists := state.GetResource("vm1")
	if !exists {
		t.Error("GetResource should find added resource")
	}
	if retrieved.ID != "vm1" {
		t.Errorf("Retrieved resource has wrong ID: %s", retrieved.ID)
	}

	// Test RemoveResource
	state.RemoveResource("vm1")
	if state.HasResource("vm1") {
		t.Error("HasResource should return false after removal")
	}

	_, exists = state.GetResource("vm1")
	if exists {
		t.Error("GetResource should not find removed resource")
	}
}

func TestStateManager_DefaultPath(t *testing.T) {
	// Test with empty path - should use default
	sm := NewStateManager("")

	path := sm.GetStatePath()
	if path == "" {
		t.Error("GetStatePath should not return empty string")
	}

	// Should contain .rdb-cli/state or .rdb-state
	if !filepath.IsAbs(path) && path != ".rdb-state" {
		t.Errorf("Expected absolute path or .rdb-state, got %s", path)
	}
}

func TestStateFile_VersionCompatibility(t *testing.T) {
	tempDir := t.TempDir()
	sm := NewStateManager(tempDir)

	// Create state with wrong version
	badState := `{
		"version": "2.0",
		"resources": {},
		"metadata": {}
	}`

	stateFile := filepath.Join(tempDir, "test.state")
	err := os.WriteFile(stateFile, []byte(badState), 0644)
	if err != nil {
		t.Fatalf("Failed to write test state: %v", err)
	}

	// Try to load - should fail
	_, err = sm.LoadState("test")
	if err == nil {
		t.Error("LoadState should fail for incompatible version")
	}
}