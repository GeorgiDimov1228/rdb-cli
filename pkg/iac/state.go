package iac

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// StateVersion represents the current version of the state file format
const StateVersion = "1.0"

// StateFile represents the entire state of managed infrastructure
type StateFile struct {
	Version   string                   `json:"version"`
	Resources map[string]StateResource `json:"resources"`
	Metadata  StateMetadata            `json:"metadata"`
}

// StateResource represents a single resource in the state
type StateResource struct {
	Type      string                 `json:"type"`      // Resource type (e.g., "client_vm")
	ID        string                 `json:"id"`        // Resource ID from API
	Name      string                 `json:"name"`      // Resource name from YAML
	Fields    map[string]interface{} `json:"fields"`    // Field values used to create
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
	Status    string                 `json:"status"` // "created", "updated", "failed"
}

// StateMetadata contains metadata about the state file
type StateMetadata struct {
	LastModified time.Time `json:"last_modified"`
	Checksum     string    `json:"checksum"`
	RDBCLIVersion string   `json:"rdb_cli_version"`
}

// StateManager handles reading and writing state files
type StateManager struct {
	statePath string
}

// NewStateManager creates a new state manager
func NewStateManager(statePath string) *StateManager {
	if statePath == "" {
		// Default to ~/.rdb-cli/state/ directory
		homeDir, err := os.UserHomeDir()
		if err != nil {
			// Fallback to current directory if can't get home
			statePath = "."
			fmt.Fprintf(os.Stderr, "Warning: Unable to get home directory, using current directory for state\n")
		} else {
			statePath = filepath.Join(homeDir, ".rdb-cli", "state")
			// Ensure directory exists
			if err := os.MkdirAll(statePath, 0755); err != nil {
				// If we can't create the directory, fall back to current directory
				fmt.Fprintf(os.Stderr, "Warning: Unable to create %s: %v\n", statePath, err)
				statePath = "."
			}
		}
	} else {
		// Ensure custom state path exists
		if err := os.MkdirAll(statePath, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Unable to create state directory %s: %v\n", statePath, err)
		}
	}

	return &StateManager{
		statePath: statePath,
	}
}

// LoadState loads the state file from disk
func (sm *StateManager) LoadState(name string) (*StateFile, error) {
	stateFile := sm.getStateFilePath(name)

	// If file doesn't exist, return empty state
	if _, err := os.Stat(stateFile); os.IsNotExist(err) {
		return &StateFile{
			Version:   StateVersion,
			Resources: make(map[string]StateResource),
			Metadata: StateMetadata{
				LastModified: time.Now(),
				RDBCLIVersion: "1.0.3", // TODO: Get from cmd.version
			},
		}, nil
	}

	file, err := os.Open(stateFile)
	if err != nil {
		return nil, fmt.Errorf("failed to open state file: %w", err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read state file: %w", err)
	}

	var state StateFile
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("failed to parse state file: %w", err)
	}

	// Check version compatibility
	if state.Version != StateVersion {
		return nil, fmt.Errorf("incompatible state version: %s (expected %s)", state.Version, StateVersion)
	}

	return &state, nil
}

// SaveState saves the state file to disk
func (sm *StateManager) SaveState(name string, state *StateFile) error {
	// Ensure state directory exists
	if err := os.MkdirAll(sm.statePath, 0755); err != nil {
		return fmt.Errorf("failed to create state directory: %w", err)
	}

	// Update metadata
	state.Metadata.LastModified = time.Now()

	// Marshal to JSON with indentation for readability
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	stateFile := sm.getStateFilePath(name)

	// Write to temporary file first, then rename (atomic operation)
	tempFile := stateFile + ".tmp"
	if err := os.WriteFile(tempFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write state file: %w", err)
	}

	// Atomic rename
	if err := os.Rename(tempFile, stateFile); err != nil {
		os.Remove(tempFile) // Clean up temp file
		return fmt.Errorf("failed to save state file: %w", err)
	}

	return nil
}

// BackupState creates a backup of the current state file
func (sm *StateManager) BackupState(name string) error {
	stateFile := sm.getStateFilePath(name)

	// Check if state file exists
	if _, err := os.Stat(stateFile); os.IsNotExist(err) {
		return nil // No state to backup
	}

	// Read current state
	data, err := os.ReadFile(stateFile)
	if err != nil {
		return fmt.Errorf("failed to read state for backup: %w", err)
	}

	// Create backup with timestamp
	backupFile := fmt.Sprintf("%s.backup.%s", stateFile, time.Now().Format("20060102-150405"))
	if err := os.WriteFile(backupFile, data, 0644); err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}

	return nil
}

// LockState creates a lock file to prevent concurrent modifications
func (sm *StateManager) LockState(name string) error {
	lockFile := sm.getStateFilePath(name) + ".lock"

	// Check if lock exists
	if info, err := os.Stat(lockFile); err == nil {
		// Check if lock is stale (older than 5 minutes)
		if time.Since(info.ModTime()) > 5*time.Minute {
			// Remove stale lock
			os.Remove(lockFile)
			// Log that we removed a stale lock
			fmt.Printf("⚠️  Removed stale lock file (older than 5 minutes)\n")
		} else {
			// Lock is fresh, check if process still exists
			data, _ := os.ReadFile(lockFile)
			lines := strings.Split(string(data), "\n")
			if len(lines) > 0 {
				if pid, err := strconv.Atoi(lines[0]); err == nil {
					// Check if process exists (cross-platform)
					if !isProcessRunning(pid) {
						// Process doesn't exist, remove stale lock
						os.Remove(lockFile)
						fmt.Printf("⚠️  Removed stale lock file (process %d no longer exists)\n", pid)
					} else {
						return fmt.Errorf("state is locked by process %d", pid)
					}
				}
			} else {
				return fmt.Errorf("state is locked by another process")
			}
		}
	}

	// Create lock file with process info
	lockData := fmt.Sprintf("%d\n%s\n", os.Getpid(), time.Now().Format(time.RFC3339))
	if err := os.WriteFile(lockFile, []byte(lockData), 0644); err != nil {
		return fmt.Errorf("failed to create lock: %w", err)
	}

	return nil
}

// UnlockState removes the lock file
func (sm *StateManager) UnlockState(name string) error {
	lockFile := sm.getStateFilePath(name) + ".lock"

	if err := os.Remove(lockFile); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove lock: %w", err)
	}

	return nil
}

// AddResource adds or updates a resource in the state
func (state *StateFile) AddResource(key string, resource StateResource) {
	if state.Resources == nil {
		state.Resources = make(map[string]StateResource)
	}
	state.Resources[key] = resource
}

// RemoveResource removes a resource from the state
func (state *StateFile) RemoveResource(key string) {
	delete(state.Resources, key)
}

// GetResource retrieves a resource from the state
func (state *StateFile) GetResource(key string) (StateResource, bool) {
	resource, exists := state.Resources[key]
	return resource, exists
}

// HasResource checks if a resource exists in the state
func (state *StateFile) HasResource(key string) bool {
	_, exists := state.Resources[key]
	return exists
}

// getStateFilePath returns the full path to the state file
func (sm *StateManager) getStateFilePath(name string) string {
	if name == "" {
		name = "rdb-state"
	}
	return filepath.Join(sm.statePath, name+".json")
}

// GetStatePath returns the state directory path
func (sm *StateManager) GetStatePath() string {
	return sm.statePath
}