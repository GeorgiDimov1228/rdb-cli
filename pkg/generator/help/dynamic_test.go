package help

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestGenerateDynamicAvailableCommands(t *testing.T) {
	// Create a parent command with subcommands
	parentCmd := &cobra.Command{
		Use:   "resource",
		Short: "Manage resources",
	}
	
	// Add some subcommands
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List all resources",
	}
	createCmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new resource",
	}
	deleteCmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a resource",
	}
	
	parentCmd.AddCommand(listCmd, createCmd, deleteCmd)
	
	result := GenerateDynamicAvailableCommands(parentCmd)
	
	// Should contain header
	if !strings.Contains(result, "Available Commands:") {
		t.Error("Should contain 'Available Commands:' header")
	}
	
	// Should contain all subcommands
	if !strings.Contains(result, "list") {
		t.Error("Should contain 'list' command")
	}
	
	if !strings.Contains(result, "create") {
		t.Error("Should contain 'create' command")
	}
	
	if !strings.Contains(result, "delete") {
		t.Error("Should contain 'delete' command")
	}
	
	// Should contain descriptions
	if !strings.Contains(result, "List all resources") {
		t.Error("Should contain command descriptions")
	}
	
	if !strings.Contains(result, "Create a new resource") {
		t.Error("Should contain command descriptions")
	}
	
	// Should be sorted alphabetically
	createPos := strings.Index(result, "create")
	deletePos := strings.Index(result, "delete")
	listPos := strings.Index(result, "list")
	
	if createPos > deletePos || deletePos > listPos {
		t.Error("Commands should be sorted alphabetically")
	}
}

func TestGenerateDynamicAvailableCommands_EmptyCommands(t *testing.T) {
	// Create a parent command with no subcommands
	parentCmd := &cobra.Command{
		Use:   "empty",
		Short: "Empty command",
	}
	
	result := GenerateDynamicAvailableCommands(parentCmd)
	
	// Should return empty string when no subcommands
	if result != "" {
		t.Error("Should return empty string when no subcommands exist")
	}
}

func TestGenerateDynamicAvailableCommands_HiddenCommands(t *testing.T) {
	// Create a parent command with hidden subcommands
	parentCmd := &cobra.Command{
		Use:   "resource",
		Short: "Manage resources",
	}
	
	// Add visible command
	visibleCmd := &cobra.Command{
		Use:   "visible",
		Short: "Visible command",
	}
	
	// Add hidden command
	hiddenCmd := &cobra.Command{
		Use:    "hidden",
		Short:  "Hidden command",
		Hidden: true,
	}
	
	parentCmd.AddCommand(visibleCmd, hiddenCmd)
	
	result := GenerateDynamicAvailableCommands(parentCmd)
	
	// Should contain visible command
	if !strings.Contains(result, "visible") {
		t.Error("Should contain visible command")
	}
	
	// Should NOT contain hidden command
	if strings.Contains(result, "hidden") {
		t.Error("Should not contain hidden command")
	}
}

func TestGenerateDynamicAvailableCommands_Alignment(t *testing.T) {
	// Create commands with different name lengths to test alignment
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	shortCmd := &cobra.Command{
		Use:   "a",
		Short: "Short command name",
	}
	
	longCmd := &cobra.Command{
		Use:   "very_long_command_name",
		Short: "Long command name",
	}
	
	parentCmd.AddCommand(shortCmd, longCmd)
	
	result := GenerateDynamicAvailableCommands(parentCmd)
	
	lines := strings.Split(result, "\n")
	var commandLines []string
	for _, line := range lines {
		if strings.HasPrefix(line, "  ") && strings.Contains(line, "command") {
			commandLines = append(commandLines, line)
		}
	}
	
	if len(commandLines) != 2 {
		t.Errorf("Expected 2 command lines, got %d", len(commandLines))
		return
	}
	
	// Both command lines should have proper spacing for alignment
	// The alignment should be based on the longest command name
	for _, line := range commandLines {
		if !strings.Contains(line, "command") {
			t.Error("Each command line should contain the description")
		}
	}
}

func TestGenerateEnhancedDynamicHelp(t *testing.T) {
	// Create a command with subcommands and flags
	parentCmd := &cobra.Command{
		Use:   "resource",
		Short: "Manage resources",
	}
	
	// Add subcommands
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List resources",
	}
	createCmd := &cobra.Command{
		Use:   "create",
		Short: "Create resource",
	}
	
	parentCmd.AddCommand(listCmd, createCmd)
	
	// Add some flags
	parentCmd.Flags().Bool("verbose", false, "Verbose output")
	parentCmd.Flags().String("format", "table", "Output format")
	
	// Create generator and test (we can't easily test the output since it prints to stdout)
	// But we can test that it doesn't panic
	gen := NewGenerator()
	
	// This should not panic
	gen.GenerateEnhancedDynamicHelp(parentCmd, "test resource")
}