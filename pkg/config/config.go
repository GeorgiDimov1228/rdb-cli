package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	API        APIConfig        `json:"api" yaml:"api"`
	Output     OutputConfig     `json:"output" yaml:"output"`
	SSH        SSHConfig        `json:"ssh" yaml:"ssh"`
	Debug      DebugConfig      `json:"debug" yaml:"debug"`
	MenuFilter MenuFilterConfig `json:"menu_filter"`
}

// APIConfig represents API configuration
type APIConfig struct {
	BaseURL     string `json:"base_url" yaml:"base_url"`
	BearerToken string `json:"bearer_token" yaml:"bearer_token"`
}

// OutputConfig represents output configuration
type OutputConfig struct {
	Format string `json:"format" yaml:"format"`
}

// SSHConfig represents SSH key configuration
type SSHConfig struct {
	PublicKeyPath  string `json:"public_key_path" yaml:"public_key_path"`
	PrivateKeyPath string `json:"private_key_path" yaml:"private_key_path"`
}

// DebugConfig represents debug configuration
type DebugConfig struct {
	Enabled bool `json:"enabled" yaml:"enabled"`
}

// MenuFilterConfig represents menu filtering configuration
type MenuFilterConfig struct {
	Enabled bool `json:"enabled"`
}

var (
	instance *Config
	once     sync.Once
)

// LoadConfig returns the singleton config instance, loading it only once
func LoadConfig() *Config {
	once.Do(func() {
		instance = loadConfigInternal()
	})
	return instance
}

// RefreshConfig forces a reload of the configuration (useful for tests or config changes)
func RefreshConfig() *Config {
	once = sync.Once{} // Reset the once
	return LoadConfig()
}

// GetConfig returns the current config instance without forcing a reload
func GetConfig() *Config {
	if instance == nil {
		return LoadConfig()
	}
	return instance
}

// loadConfigInternal performs the actual config loading logic
func loadConfigInternal() *Config {
	config := &Config{}

	// Try to load config from multiple locations (in order of priority)
	configPaths := []string{
		"config.yaml", // Current directory
		os.ExpandEnv("$HOME/.rdb-cli/config.yaml"), // User home directory
	}

	for _, configPath := range configPaths {
		if data, err := os.ReadFile(configPath); err == nil {
			if err := yaml.Unmarshal(data, config); err != nil {
				fmt.Printf("Warning: failed to parse %s: %v\n", configPath, err)
			}
			break // Use the first config file found
		}
	}

	// Set defaults if config is empty
	if config.API.BaseURL == "" {
		config.API.BaseURL = "https://box.radibase.com/api"
	}
	if config.Output.Format == "" {
		config.Output.Format = "table"
	}

	// Set menu filter default to true (secure by default)
	config.MenuFilter.Enabled = true

	// Override with environment variables if present
	if baseURL := os.Getenv("RDB_API_BASE_URL"); baseURL != "" {
		config.API.BaseURL = baseURL
	}

	if bearerToken := os.Getenv("RDB_API_BEARER_TOKEN"); bearerToken != "" {
		config.API.BearerToken = bearerToken
	}

	if format := os.Getenv("RDB_OUTPUT_FORMAT"); format != "" {
		config.Output.Format = format
	}

	if publicKeyPath := os.Getenv("RDB_SSH_PUBLIC_KEY_PATH"); publicKeyPath != "" {
		config.SSH.PublicKeyPath = publicKeyPath
	}

	if privateKeyPath := os.Getenv("RDB_SSH_PRIVATE_KEY_PATH"); privateKeyPath != "" {
		config.SSH.PrivateKeyPath = privateKeyPath
	}

	// Check debug environment variable
	if debugEnabled := os.Getenv("RDB_DEBUG"); debugEnabled == "true" || debugEnabled == "1" {
		config.Debug.Enabled = true
	}

	// Check menu filter environment variable
	if menuFilterEnabled := os.Getenv("RDB_MENU_FILTER_ENABLED"); menuFilterEnabled != "" {
		switch menuFilterEnabled {
		case "false", "0":
			config.MenuFilter.Enabled = false
		case "true", "1":
			config.MenuFilter.Enabled = true
		}
	}

	return config
}

// EnsureRDBDirectory ensures the ~/.rdb-cli directory and subdirectories exist
func EnsureRDBDirectory() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get user home directory: %w", err)
	}

	// Create main .rdb-cli directory
	rdbDir := filepath.Join(homeDir, ".rdb-cli")
	if err := os.MkdirAll(rdbDir, 0755); err != nil {
		return fmt.Errorf("failed to create .rdb-cli directory: %w", err)
	}

	// Create subdirectories
	subdirs := []string{"state", "cache", "backups"}
	for _, subdir := range subdirs {
		subdirPath := filepath.Join(rdbDir, subdir)
		if err := os.MkdirAll(subdirPath, 0755); err != nil {
			return fmt.Errorf("failed to create %s directory: %w", subdir, err)
		}
	}

	return nil
}

// ValidateConfig validates the configuration
func (c *Config) ValidateConfig() error {
	// Ensure RDB directories exist
	if err := EnsureRDBDirectory(); err != nil {
		// Log warning but don't fail - directories will be created as needed
		fmt.Fprintf(os.Stderr, "Warning: %v\n", err)
	}

	if c.API.BaseURL == "" {
		return fmt.Errorf("API base URL is required")
	}

	if c.API.BearerToken == "" {
		return fmt.Errorf("API bearer token is required. Set RDB_API_BEARER_TOKEN environment variable or add it to config.yaml")
	}

	if c.Output.Format != "table" && c.Output.Format != "json" {
		return fmt.Errorf("invalid output format: %s (supported: table, json)", c.Output.Format)
	}

	return nil
}

// DebugPrintf prints debug messages if debug mode is enabled
func (c *Config) DebugPrintf(format string, args ...interface{}) {
	if c.Debug.Enabled {
		fmt.Printf("[DEBUG] "+format, args...)
	}
}

// GetPublicKey reads and returns the SSH public key
func (c *Config) GetPublicKey() (string, error) {
	expandedPath := expandPath(c.SSH.PublicKeyPath)
	pubKeyBytes, err := os.ReadFile(expandedPath)
	if err != nil {
		return "", fmt.Errorf("failed to read public key from %s: %v", expandedPath, err)
	}
	return string(pubKeyBytes), nil
}

// expandPath expands ~ to home directory
func expandPath(path string) string {
	if len(path) >= 2 && path[:2] == "~/" {
		homeDir, _ := os.UserHomeDir()
		return homeDir + path[1:]
	}
	return path
}

// detectSSHPublicKey finds the first available SSH public key
// func detectSSHPublicKey() string {
// 	homeDir, err := os.UserHomeDir()
// 	if err != nil {
// 		return "~/.ssh/id_rsa.pub"
// 	}

// 	// Try common SSH key types in order of preference (newer/more secure first)
// 	keyTypes := []string{
// 		"id_ed25519.pub",
// 		"id_ecdsa.pub",
// 		"id_rsa.pub",
// 		"id_dsa.pub",
// 	}

// 	sshDir := homeDir + "/.ssh"
// 	for _, keyType := range keyTypes {
// 		keyPath := sshDir + "/" + keyType
// 		if _, err := os.Stat(keyPath); err == nil {
// 			return "~/.ssh/" + keyType
// 		}
// 	}

// 	// Default to ed25519 if nothing found (most secure)
// 	return "~/.ssh/id_ed25519.pub"
// }

// // detectSSHPrivateKey finds the corresponding private key
// func detectSSHPrivateKey() string {
// 	homeDir, err := os.UserHomeDir()
// 	if err != nil {
// 		return "~/.ssh/id_rsa"
// 	}

// 	// Try common SSH key types in order of preference
// 	keyTypes := []string{
// 		"id_ed25519",
// 		"id_ecdsa",
// 		"id_rsa",
// 		"id_dsa",
// 	}

// 	sshDir := homeDir + "/.ssh"
// 	for _, keyType := range keyTypes {
// 		keyPath := sshDir + "/" + keyType
// 		if _, err := os.Stat(keyPath); err == nil {
// 			return "~/.ssh/" + keyType
// 		}
// 	}

// 	// Default to ed25519 if nothing found
// 	return "~/.ssh/id_ed25519"
// }
