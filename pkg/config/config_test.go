package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfig_Defaults(t *testing.T) {
	// Clear environment variables to test defaults
	originalVars := clearConfigEnvVars()
	defer restoreConfigEnvVars(originalVars)

	// Change to temp directory to avoid loading actual config.yaml
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	config := RefreshConfig() // Use RefreshConfig to ensure fresh config for each test

	// Test defaults
	if config.API.BaseURL != "https://box.radibase.com/api" {
		t.Errorf("Expected default API BaseURL 'https://box.radibase.com/api', got '%s'", config.API.BaseURL)
	}

	if config.Output.Format != "table" {
		t.Errorf("Expected default output format 'table', got '%s'", config.Output.Format)
	}

	if config.Debug.Enabled {
		t.Error("Expected debug to be disabled by default")
	}

	// TODO: SSH auto-detection tests commented out - feature removed as unused dead code
	// SSH paths should be set to defaults
	// if config.SSH.PublicKeyPath == "" {
	//	t.Error("Expected SSH public key path to be set to default")
	// }
	//
	// if config.SSH.PrivateKeyPath == "" {
	//	t.Error("Expected SSH private key path to be set to default")
	// }
}

func TestLoadConfig_FromYAMLFile(t *testing.T) {
	// Clear environment variables
	originalVars := clearConfigEnvVars()
	defer restoreConfigEnvVars(originalVars)

	// Create temp directory with config.yaml
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	configYAML := `
api:
  base_url: "https://test.example.com"
  bearer_token: "test-token"
output:
  format: "json"
ssh:
  public_key_path: "/test/path/id_rsa.pub"
  private_key_path: "/test/path/id_rsa"
debug:
  enabled: true
`

	err := os.WriteFile("config.yaml", []byte(configYAML), 0644)
	if err != nil {
		t.Fatalf("Failed to create test config.yaml: %v", err)
	}

	config := RefreshConfig() // Use RefreshConfig to ensure fresh config for each test

	// Test YAML values are loaded
	if config.API.BaseURL != "https://test.example.com" {
		t.Errorf("Expected API BaseURL from YAML 'https://test.example.com', got '%s'", config.API.BaseURL)
	}

	if config.API.BearerToken != "test-token" {
		t.Errorf("Expected bearer token from YAML 'test-token', got '%s'", config.API.BearerToken)
	}

	if config.Output.Format != "json" {
		t.Errorf("Expected output format from YAML 'json', got '%s'", config.Output.Format)
	}

	if config.SSH.PublicKeyPath != "/test/path/id_rsa.pub" {
		t.Errorf("Expected SSH public key path from YAML '/test/path/id_rsa.pub', got '%s'", config.SSH.PublicKeyPath)
	}

	if !config.Debug.Enabled {
		t.Error("Expected debug to be enabled from YAML")
	}
}

func TestLoadConfig_EnvironmentVariableOverrides(t *testing.T) {
	// Clear environment variables first
	originalVars := clearConfigEnvVars()
	defer restoreConfigEnvVars(originalVars)

	// Change to temp directory
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Set environment variables
	os.Setenv("RDB_API_BASE_URL", "https://env.example.com")
	os.Setenv("RDB_API_BEARER_TOKEN", "env-token")
	os.Setenv("RDB_OUTPUT_FORMAT", "json")
	os.Setenv("RDB_SSH_PUBLIC_KEY_PATH", "/env/path/id_rsa.pub")
	os.Setenv("RDB_SSH_PRIVATE_KEY_PATH", "/env/path/id_rsa")
	os.Setenv("RDB_DEBUG", "true")

	config := RefreshConfig() // Use RefreshConfig to ensure fresh config for each test

	// Test environment variable overrides
	if config.API.BaseURL != "https://env.example.com" {
		t.Errorf("Expected API BaseURL from env 'https://env.example.com', got '%s'", config.API.BaseURL)
	}

	if config.API.BearerToken != "env-token" {
		t.Errorf("Expected bearer token from env 'env-token', got '%s'", config.API.BearerToken)
	}

	if config.Output.Format != "json" {
		t.Errorf("Expected output format from env 'json', got '%s'", config.Output.Format)
	}

	if config.SSH.PublicKeyPath != "/env/path/id_rsa.pub" {
		t.Errorf("Expected SSH public key path from env '/env/path/id_rsa.pub', got '%s'", config.SSH.PublicKeyPath)
	}

	if !config.Debug.Enabled {
		t.Error("Expected debug to be enabled from env variable")
	}
}

func TestLoadConfig_DebugEnvironmentVariables(t *testing.T) {
	originalVars := clearConfigEnvVars()
	defer restoreConfigEnvVars(originalVars)

	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	tests := []struct {
		envValue string
		expected bool
	}{
		{"true", true},
		{"1", true},
		{"false", false},
		{"0", false},
		{"", false},
		{"invalid", false},
	}

	for _, test := range tests {
		os.Setenv("RDB_DEBUG", test.envValue)
		config := RefreshConfig() // Use RefreshConfig to ensure fresh config for each test

		if config.Debug.Enabled != test.expected {
			t.Errorf("With RDB_DEBUG='%s', expected debug enabled=%v, got %v", test.envValue, test.expected, config.Debug.Enabled)
		}

		os.Unsetenv("RDB_DEBUG")
	}
}

func TestValidateConfig_Valid(t *testing.T) {
	config := &Config{
		API: APIConfig{
			BaseURL:     "https://api.example.com",
			BearerToken: "valid-token",
		},
		Output: OutputConfig{
			Format: "table",
		},
	}

	err := config.ValidateConfig()
	if err != nil {
		t.Errorf("Expected valid config to pass validation, got error: %v", err)
	}
}

func TestValidateConfig_MissingBaseURL(t *testing.T) {
	config := &Config{
		API: APIConfig{
			BaseURL:     "", // Empty
			BearerToken: "valid-token",
		},
		Output: OutputConfig{
			Format: "table",
		},
	}

	err := config.ValidateConfig()
	if err == nil {
		t.Error("Expected validation error for missing base URL")
	}

	if !strings.Contains(err.Error(), "API base URL is required") {
		t.Errorf("Expected base URL error message, got: %v", err)
	}
}

func TestValidateConfig_MissingBearerToken(t *testing.T) {
	config := &Config{
		API: APIConfig{
			BaseURL:     "https://api.example.com",
			BearerToken: "", // Empty
		},
		Output: OutputConfig{
			Format: "table",
		},
	}

	err := config.ValidateConfig()
	if err == nil {
		t.Error("Expected validation error for missing bearer token")
	}

	if !strings.Contains(err.Error(), "API bearer token is required") {
		t.Errorf("Expected bearer token error message, got: %v", err)
	}
}

func TestValidateConfig_InvalidOutputFormat(t *testing.T) {
	config := &Config{
		API: APIConfig{
			BaseURL:     "https://api.example.com",
			BearerToken: "valid-token",
		},
		Output: OutputConfig{
			Format: "xml", // Invalid format
		},
	}

	err := config.ValidateConfig()
	if err == nil {
		t.Error("Expected validation error for invalid output format")
	}

	if !strings.Contains(err.Error(), "invalid output format") {
		t.Errorf("Expected output format error message, got: %v", err)
	}
}

func TestDebugPrintf(t *testing.T) {
	// Test debug enabled
	config := &Config{Debug: DebugConfig{Enabled: true}}

	// Capture output (this is a simple test - in practice we'd redirect stdout)
	// For now, just test that it doesn't crash
	config.DebugPrintf("Test debug message: %s", "value")

	// Test debug disabled
	config.Debug.Enabled = false
	config.DebugPrintf("This should not print")

	// No error means test passed
}

func TestExpandPath(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"/absolute/path", "/absolute/path"},
		{"relative/path", "relative/path"},
		{"~/relative/path", ""}, // Will be set below
	}

	// Get home directory for tilde expansion test
	homeDir, err := os.UserHomeDir()
	if err != nil {
		t.Skipf("Cannot get home directory: %v", err)
	}
	tests[2].expected = homeDir + "/relative/path"

	for _, test := range tests {
		result := expandPath(test.input)
		if result != test.expected {
			t.Errorf("expandPath(%s) = %s, expected %s", test.input, result, test.expected)
		}
	}
}

func TestGetPublicKey(t *testing.T) {
	// Create a temporary public key file
	tempDir := t.TempDir()
	pubKeyPath := filepath.Join(tempDir, "test_key.pub")
	pubKeyContent := "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQ... test@example.com"

	err := os.WriteFile(pubKeyPath, []byte(pubKeyContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test public key file: %v", err)
	}

	config := &Config{
		SSH: SSHConfig{
			PublicKeyPath: pubKeyPath,
		},
	}

	// Test successful read
	result, err := config.GetPublicKey()
	if err != nil {
		t.Errorf("Expected successful public key read, got error: %v", err)
	}

	if result != pubKeyContent {
		t.Errorf("Expected public key content '%s', got '%s'", pubKeyContent, result)
	}

	// Test file not found
	config.SSH.PublicKeyPath = "/nonexistent/file"
	_, err = config.GetPublicKey()
	if err == nil {
		t.Error("Expected error for nonexistent public key file")
	}
}

// func TestDetectSSHPublicKey(t *testing.T) {
// 	// Create a temporary SSH directory structure
// 	tempDir := t.TempDir()
// 	sshDir := filepath.Join(tempDir, ".ssh")
// 	err := os.MkdirAll(sshDir, 0700)
// 	if err != nil {
// 		t.Fatalf("Failed to create SSH directory: %v", err)
// 	}

// 	// Test with no keys present (should return default)
// 	result := detectSSHPublicKey()
// 	if !strings.Contains(result, "~/.ssh/") {
// 		t.Errorf("Expected default SSH key path with ~/, got: %s", result)
// 	}

// 	// Test with ed25519 key present (highest priority)
// 	ed25519Path := filepath.Join(sshDir, "id_ed25519.pub")
// 	err = os.WriteFile(ed25519Path, []byte("test key"), 0644)
// 	if err != nil {
// 		t.Fatalf("Failed to create test key: %v", err)
// 	}

// 	// We can't easily test the actual detection without changing the home directory
// 	// but we can test that the function returns a valid path format
// 	result = detectSSHPublicKey()
// 	if !strings.HasPrefix(result, "~/.ssh/") || !strings.HasSuffix(result, ".pub") {
// 		t.Errorf("Expected SSH public key path format, got: %s", result)
// 	}
// }

// func TestDetectSSHPrivateKey(t *testing.T) {
// 	// Similar to public key test
// 	result := detectSSHPrivateKey()

// 	// Should return a path starting with ~/.ssh/ and not ending with .pub
// 	if !strings.HasPrefix(result, "~/.ssh/") {
// 		t.Errorf("Expected SSH private key path to start with ~/.ssh/, got: %s", result)
// 	}

// 	if strings.HasSuffix(result, ".pub") {
// 		t.Errorf("Expected SSH private key path to not end with .pub, got: %s", result)
// 	}
// }

// Helper functions

func clearConfigEnvVars() map[string]string {
	envVars := []string{
		"RDB_API_BASE_URL",
		"RDB_API_BEARER_TOKEN",
		"RDB_OUTPUT_FORMAT",
		"RDB_SSH_PUBLIC_KEY_PATH",
		"RDB_SSH_PRIVATE_KEY_PATH",
		"RDB_DEBUG",
	}

	originalValues := make(map[string]string)

	for _, envVar := range envVars {
		originalValues[envVar] = os.Getenv(envVar)
		os.Unsetenv(envVar)
	}

	return originalValues
}

func restoreConfigEnvVars(originalValues map[string]string) {
	for envVar, value := range originalValues {
		if value != "" {
			os.Setenv(envVar, value)
		} else {
			os.Unsetenv(envVar)
		}
	}
}
