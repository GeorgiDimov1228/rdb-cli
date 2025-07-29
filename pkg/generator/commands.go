package generator

import (
	"fmt"
	"strings"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/generator/help"
	"rdb-cli/pkg/generator/subcommands"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"

	"github.com/spf13/cobra"
)

// CommandGenerator generates CLI commands from form definitions
type CommandGenerator struct {
	Module            *rdb.Module
	APIClient         *api.Client
	HelpGenerator     *help.Generator
	ListGenerator     *subcommands.ListGenerator
	CreateGenerator   *subcommands.CreateGenerator
	ViewGenerator     *subcommands.ViewGenerator
	UpdateGenerator   *subcommands.UpdateGenerator
	DeleteGenerator   *subcommands.DeleteGenerator
	FieldsGenerator   *subcommands.FieldsGenerator
	ActionsGenerator  *subcommands.ActionsGenerator
}

// NewCommandGenerator creates a new command generator
func NewCommandGenerator(module *rdb.Module, apiClient *api.Client) *CommandGenerator {
	baseGen := subcommands.NewBaseGenerator(module, apiClient)
	
	return &CommandGenerator{
		Module:           module,
		APIClient:        apiClient,
		HelpGenerator:    help.NewGenerator(),
		ListGenerator:    subcommands.NewListGenerator(baseGen),
		CreateGenerator:  subcommands.NewCreateGenerator(baseGen),
		ViewGenerator:    subcommands.NewViewGenerator(baseGen),
		UpdateGenerator:  subcommands.NewUpdateGenerator(baseGen),
		DeleteGenerator:  subcommands.NewDeleteGenerator(baseGen),
		FieldsGenerator:  subcommands.NewFieldsGenerator(baseGen),
		ActionsGenerator: subcommands.NewActionsGenerator(baseGen),
	}
}

// GenerateCommands generates all resource commands with proper hierarchy (common vs host)
func (g *CommandGenerator) GenerateCommands(rootCmd *cobra.Command) error {
	// Load form definitions
	if err := g.Module.LoadFormDefinitions(); err != nil {
		return fmt.Errorf("failed to load form definitions: %w", err)
	}

	// Validate that we have at least one resource
	resourceNames := g.Module.GetResourceNames()
	if len(resourceNames) == 0 {
		return fmt.Errorf("no resources found - check that form definitions exist in the forms directory")
	}

	// Create common resources command group
	commonCmd := &cobra.Command{
		Use:   "common",
		Short: "Manage common resources (users, organizations, etc.)",
		Long:  "Commands for managing common platform resources like users, organizations, roles, and system settings.",
	}

	// Create host resources command group
	hostCmd := &cobra.Command{
		Use:   "host",
		Short: "Manage host resources (VMs, databases, networks, etc.)",
		Long:  "Commands for managing host infrastructure resources like virtual machines, databases, load balancers, and networks.",
	}

	// Generate commands for common resources
	if err := g.generateResourceCommands(commonCmd, g.Module.CommonFormDefinitions, rdb.ResourceTypeCommon); err != nil {
		return fmt.Errorf("failed to generate common resource commands: %w", err)
	}

	// Generate commands for host resources
	if err := g.generateResourceCommands(hostCmd, g.Module.HostFormDefinitions, rdb.ResourceTypeHost); err != nil {
		return fmt.Errorf("failed to generate host resource commands: %w", err)
	}

	// Add the command groups to root if they have subcommands
	if len(commonCmd.Commands()) > 0 {
		rootCmd.AddCommand(commonCmd)
	}
	if len(hostCmd.Commands()) > 0 {
		rootCmd.AddCommand(hostCmd)
	}

	// For backward compatibility, also generate flat commands (prioritize main forms)
	if err := g.generateFlatCommands(rootCmd); err != nil {
		return fmt.Errorf("failed to generate flat commands: %w", err)
	}

	return nil
}

// generateResourceCommands generates commands for a specific resource type
func (g *CommandGenerator) generateResourceCommands(parentCmd *cobra.Command, formDefinitions map[string]*parser.FormDefinition, resourceType string) error {
	// Track commands that have already been added to avoid duplicates
	addedCommands := make(map[string]bool)

	// Process forms in priority order: main forms first, then user/client forms
	formNames := make([]string, 0, len(formDefinitions))
	for formName := range formDefinitions {
		formNames = append(formNames, formName)
	}

	// Sort to prioritize main forms over user/client forms
	sortedForms := g.sortFormsByPriority(formNames)

	// Get accessible resources from menu filter (if enabled)
	var accessibleResources map[string]bool
	if g.Module.MenuFilter != nil && g.Module.APIClient.Config != nil && g.Module.APIClient.Config.MenuFilter.Enabled {
		accessible, err := g.Module.MenuFilter.GetAccessibleResources()
		if err != nil {
			// If menu filter fails, log warning and show all resources (fallback)
			if g.Module.APIClient.Config.Debug.Enabled {
				fmt.Printf("Debug: Menu filter error details: %v\n", err)
			}
			fmt.Printf("Warning: Unable to load user permissions, displaying all available resources. Use --all to suppress this warning.\n")
			accessibleResources = nil
		} else {
			accessibleResources = accessible
		}
	}

	// Generate commands for each resource
	for _, formName := range sortedForms {
		formDef := formDefinitions[formName]
		resourceName := g.Module.GetResourceNameFromForm(formName)

		// Skip if command already exists
		if addedCommands[resourceName] {
			continue
		}

		// Skip if resource is not accessible to the user (menu filter)
		if accessibleResources != nil && !accessibleResources[resourceName] {
			continue
		}

		// Create the command path for help text (e.g., "common user" or "host vm")
		commandPath := fmt.Sprintf("%s %s", parentCmd.Use, resourceName)

		// Create resource command group
		resourceCmd := &cobra.Command{
			Use:   resourceName,
			Short: fmt.Sprintf("Manage %s resources", formDef.Form.Title),
			Long:  g.HelpGenerator.GenerateResourceHelpText(formDef, help.HelpOptions{}, commandPath),
		}

		// Add help enhancement flags to resource command
		resourceCmd.Flags().Bool("verbose", false, "Show all fields without truncation")
		resourceCmd.Flags().Bool("fields", false, "Show only field list without examples")

		// MOVED: Help function setup moved to AFTER subcommands are added

		// Add subcommands using the new generators
		g.ListGenerator.AddSubcommand(resourceCmd, formName, formDef)
		g.ViewGenerator.AddSubcommand(resourceCmd, formName, formDef)
		g.CreateGenerator.AddSubcommand(resourceCmd, formName, formDef)
		g.UpdateGenerator.AddSubcommand(resourceCmd, formName, formDef)
		g.DeleteGenerator.AddSubcommand(resourceCmd, formName, formDef)
		g.FieldsGenerator.AddSubcommand(resourceCmd, formName, formDef)
		g.ActionsGenerator.AddSubcommand(resourceCmd, formName, formDef)

		// NOW set up dynamic help that introspects the actual subcommands that were just added
		// Store the original help function before we override it
		originalHelpFunc := resourceCmd.HelpFunc()
		
		resourceCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
			// Check if this is the resource command itself or a subcommand
			if cmd.Use == resourceName {
				// This is the resource command - use enhanced help
				verbose, _ := cmd.Flags().GetBool("verbose")
				fields, _ := cmd.Flags().GetBool("fields")
				
				// Use dynamic help that introspects actual subcommands
				if verbose || fields {
					g.HelpGenerator.GenerateEnhancedHelp(formDef, commandPath, verbose, fields)
				} else {
					// Use truly dynamic help based on actual subcommands
					g.HelpGenerator.GenerateEnhancedDynamicHelp(cmd, commandPath)
				}
			} else {
				// This is a subcommand - use default Cobra help
				originalHelpFunc(cmd, args)
			}
		})

		parentCmd.AddCommand(resourceCmd)
		addedCommands[resourceName] = true
	}

	return nil
}

// generateFlatCommands generates backward-compatible flat commands
func (g *CommandGenerator) generateFlatCommands(rootCmd *cobra.Command) error {
	// Track commands that have already been added to avoid duplicates
	addedCommands := make(map[string]bool)

	// Process forms in priority order: main forms first, then user/client forms
	formNames := make([]string, 0, len(g.Module.FormDefinitions))
	for formName := range g.Module.FormDefinitions {
		formNames = append(formNames, formName)
	}

	// Sort to prioritize main forms over user/client forms
	sortedForms := g.sortFormsByPriority(formNames)

	// Get accessible resources from menu filter (if enabled)
	var accessibleResources map[string]bool
	if g.Module.MenuFilter != nil && g.Module.APIClient.Config != nil && g.Module.APIClient.Config.MenuFilter.Enabled {
		accessible, err := g.Module.MenuFilter.GetAccessibleResources()
		if err != nil {
			// If menu filter fails, log warning and show all resources (fallback)
			if g.Module.APIClient.Config.Debug.Enabled {
				fmt.Printf("Debug: Menu filter error details: %v\n", err)
			}
			fmt.Printf("Warning: Unable to load user permissions, displaying all available resources. Use --all to suppress this warning.\n")
			accessibleResources = nil
		} else {
			accessibleResources = accessible
		}
	}

	// Generate flat commands for each resource (prioritize main forms)
	for _, formName := range sortedForms {
		formDef, err := g.Module.GetFormDefinition(formName)
		if err != nil {
			return fmt.Errorf("failed to get form definition for %s: %w", formName, err)
		}
		resourceName := g.Module.GetResourceNameFromForm(formName)

		// Skip if command already exists or if it's a user form (to avoid cluttering)
		// Allow client forms but skip user forms
		if addedCommands[resourceName] || strings.HasPrefix(formName, "user_") {
			continue
		}

		// Skip if resource is not accessible to the user (menu filter)
		if accessibleResources != nil && !accessibleResources[resourceName] {
			continue
		}

		// For flat commands, the command path is just the resource name
		commandPath := resourceName

		// Create resource command group
		resourceCmd := &cobra.Command{
			Use:   resourceName,
			Short: fmt.Sprintf("Manage %s resources", formDef.Form.Title),
			Long:  g.HelpGenerator.GenerateResourceHelpText(formDef, help.HelpOptions{}, commandPath),
		}

		// Add help enhancement flags to resource command
		resourceCmd.Flags().Bool("verbose", false, "Show all fields without truncation")
		resourceCmd.Flags().Bool("fields", false, "Show only field list without examples")

		// MOVED: Help function setup moved to AFTER subcommands are added

		// Add subcommands using the new generators
		g.ListGenerator.AddSubcommand(resourceCmd, formName, formDef)
		g.ViewGenerator.AddSubcommand(resourceCmd, formName, formDef)
		g.CreateGenerator.AddSubcommand(resourceCmd, formName, formDef)
		g.UpdateGenerator.AddSubcommand(resourceCmd, formName, formDef)
		g.DeleteGenerator.AddSubcommand(resourceCmd, formName, formDef)
		g.FieldsGenerator.AddSubcommand(resourceCmd, formName, formDef)
		g.ActionsGenerator.AddSubcommand(resourceCmd, formName, formDef)

		// NOW set up dynamic help that introspects the actual subcommands that were just added
		// Store the original help function before we override it
		originalHelpFunc := resourceCmd.HelpFunc()
		
		resourceCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
			// Check if this is the resource command itself or a subcommand
			if cmd.Use == resourceName {
				// This is the resource command - use enhanced help
				verbose, _ := cmd.Flags().GetBool("verbose")
				fields, _ := cmd.Flags().GetBool("fields")
				
				// Use dynamic help that introspects actual subcommands
				if verbose || fields {
					g.HelpGenerator.GenerateEnhancedHelp(formDef, commandPath, verbose, fields)
				} else {
					// Use truly dynamic help based on actual subcommands
					g.HelpGenerator.GenerateEnhancedDynamicHelp(cmd, commandPath)
				}
			} else {
				// This is a subcommand - use default Cobra help
				originalHelpFunc(cmd, args)
			}
		})

		rootCmd.AddCommand(resourceCmd)
		addedCommands[resourceName] = true
	}

	return nil
}

// sortFormsByPriority sorts forms to prioritize main forms over user/client forms
func (g *CommandGenerator) sortFormsByPriority(formNames []string) []string {
	mainForms := []string{}
	userForms := []string{}
	clientForms := []string{}
	rawForms := []string{}
	otherForms := []string{}

	for _, formName := range formNames {
		if strings.HasPrefix(formName, "user_") {
			userForms = append(userForms, formName)
		} else if strings.HasPrefix(formName, "client_") {
			clientForms = append(clientForms, formName)
		} else if strings.HasPrefix(formName, "raw_") {
			rawForms = append(rawForms, formName)
		} else if strings.Contains(formName, "user") || strings.Contains(formName, "client") {
			otherForms = append(otherForms, formName)
		} else {
			mainForms = append(mainForms, formName)
		}
	}

	// Combine in priority order: main forms first, then others
	result := append(mainForms, rawForms...)
	result = append(result, userForms...)
	result = append(result, clientForms...)
	result = append(result, otherForms...)

	return result
}

// GenerateSingleResourceCommands generates commands for a single resource (used for lazy loading)
func (g *CommandGenerator) GenerateSingleResourceCommands(resourceCmd *cobra.Command, formName string, formDef *parser.FormDefinition) error {
	// Set the form definition in the module for this resource
	if g.Module.FormDefinitions == nil {
		g.Module.FormDefinitions = make(map[string]*parser.FormDefinition)
	}
	g.Module.FormDefinitions[formName] = formDef

	// Also set it in the appropriate resource type collection
	resourceName := g.Module.GetResourceNameFromForm(formName)
	if strings.Contains(formName, "common_") {
		if g.Module.CommonFormDefinitions == nil {
			g.Module.CommonFormDefinitions = make(map[string]*parser.FormDefinition)
		}
		g.Module.CommonFormDefinitions[formName] = formDef
	} else {
		if g.Module.HostFormDefinitions == nil {
			g.Module.HostFormDefinitions = make(map[string]*parser.FormDefinition)
		}
		g.Module.HostFormDefinitions[formName] = formDef
	}

	// Generate subcommands for this resource
	g.ListGenerator.AddSubcommand(resourceCmd, formName, formDef)
	g.ViewGenerator.AddSubcommand(resourceCmd, formName, formDef)
	g.CreateGenerator.AddSubcommand(resourceCmd, formName, formDef)
	g.UpdateGenerator.AddSubcommand(resourceCmd, formName, formDef)
	g.DeleteGenerator.AddSubcommand(resourceCmd, formName, formDef)
	g.FieldsGenerator.AddSubcommand(resourceCmd, formName, formDef)
	g.ActionsGenerator.AddSubcommand(resourceCmd, formName, formDef)

	// Update the command description now that we have the form definition
	resourceCmd.Short = fmt.Sprintf("Manage %s resources", formDef.Form.Title)
	resourceCmd.Long = g.HelpGenerator.GenerateResourceHelpText(formDef, help.HelpOptions{}, resourceName)

	return nil
}