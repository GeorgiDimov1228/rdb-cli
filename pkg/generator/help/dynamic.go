package help

import (
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

// GenerateDynamicAvailableCommands generates the "Available Commands" section
// by introspecting the actual subcommands that were added to the parent command
func GenerateDynamicAvailableCommands(cmd *cobra.Command) string {
	subcommands := cmd.Commands()
	if len(subcommands) == 0 {
		return ""
	}

	helpText := "Available Commands:\n"

	// Sort commands alphabetically for consistent output
	sort.Slice(subcommands, func(i, j int) bool {
		return subcommands[i].Use < subcommands[j].Use
	})

	// Find the maximum command name length for alignment
	maxNameLength := 0
	for _, subcmd := range subcommands {
		// Get the command name (before any spaces/args)
		commandName := strings.Split(subcmd.Use, " ")[0]
		if len(commandName) > maxNameLength {
			maxNameLength = len(commandName)
		}
	}

	// Add each actual subcommand
	for _, subcmd := range subcommands {
		// Skip hidden commands
		if subcmd.Hidden {
			continue
		}

		// Get the command name (before any spaces/args)
		commandName := strings.Split(subcmd.Use, " ")[0]
		
		// Format with proper spacing
		padding := strings.Repeat(" ", maxNameLength-len(commandName)+2)
		helpText += fmt.Sprintf("  %s%s%s\n", commandName, padding, subcmd.Short)
	}

	return helpText + "\n"
}

// GenerateEnhancedDynamicHelp generates help text by introspecting actual commands
func (g *Generator) GenerateEnhancedDynamicHelp(cmd *cobra.Command, commandPath string) {
	// Generate header with cleaner title
	resourceName := strings.Replace(cmd.Short, "Manage ", "", 1)
	resourceName = strings.Replace(resourceName, " resources", "", 1)
	helpText := fmt.Sprintf("%s\n\n", resourceName)

	// Generate dynamic available commands from actual subcommands
	helpText += GenerateDynamicAvailableCommands(cmd)

	// Add usage information
	helpText += "Usage:\n"
	helpText += fmt.Sprintf("  %s [command]\n\n", cmd.CommandPath())

	// Add flags if any
	if cmd.HasFlags() {
		helpText += "Flags:\n"
		helpText += cmd.LocalFlags().FlagUsages()
		helpText += "\n"
	}

	// Add enhanced help discovery hints
	helpText += "Enhanced Help Options:\n"
	helpText += "  --examples    Show comprehensive usage examples\n"
	helpText += "  --verbose     Show all fields without truncation\n"
	helpText += "  --fields      Show only field list without examples\n\n"
	
	// Add footer
	helpText += fmt.Sprintf("Use \"%s [command] --help\" for more information about a command.\n", cmd.CommandPath())

	fmt.Print(helpText)
}