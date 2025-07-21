package generator

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/formatter"
	"rdb-cli/pkg/interactive"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"
	"rdb-cli/pkg/validation"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v2"
)

// HelpOptions configures help text generation
type HelpOptions struct {
	Verbose  bool // Show all fields without truncation
	Fields   bool // Show only fields list without examples
	Examples bool // Show comprehensive examples
}

// CommandGenerator generates CLI commands from form definitions
type CommandGenerator struct {
	Module    *rdb.Module
	APIClient *api.Client
}

// NewCommandGenerator creates a new command generator
func NewCommandGenerator(module *rdb.Module, apiClient *api.Client) *CommandGenerator {
	return &CommandGenerator{
		Module:    module,
		APIClient: apiClient,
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

// generateResourceHelpText generates detailed help text for a resource command
func (g *CommandGenerator) generateResourceHelpText(formDef *parser.FormDefinition, opts HelpOptions, commandPath string) string {
	helpText := fmt.Sprintf("Commands for managing %s resources\n\n", formDef.Form.Title)

	// Add available subcommands section
	helpText += "Available Commands:\n"
	helpText += "  list                       List all resources\n"
	helpText += "  get <id>                   Get a specific resource by ID\n"
	helpText += "  create                     Create a new resource\n"
	helpText += "  update <id>                Update an existing resource\n"
	helpText += "  delete <id>                Delete a resource\n"
	helpText += "  fields                     Show all available fields\n"
	
	// Add actions if they exist
	if formDef.Actions != nil {
		if actionMap, ok := formDef.Actions.(map[string]interface{}); ok {
			for actionName := range actionMap {
				if actionName != "" {
					helpText += fmt.Sprintf("  %s <id>                   Execute %s action\n", actionName, actionName)
				}
			}
		}
	}
	helpText += "\n"

	// Add common fields section
	if len(formDef.EditFields) > 0 {
		helpText += "Common Fields:\n"

		// Show required fields first
		requiredFields := []string{}
		optionalFields := []string{}

		// Sort field codes alphabetically for consistent ordering
		fieldCodes := make([]string, 0, len(formDef.EditFields))
		for code := range formDef.EditFields {
			fieldCodes = append(fieldCodes, code)
		}
		sort.Strings(fieldCodes)

		for _, code := range fieldCodes {
			field := formDef.EditFields[code]
			fieldFlag := fmt.Sprintf("  --%s", field.Code)
			
			// Add type information
			var typeInfo string
			if field.Type == "text" || field.Type == "textarea" {
				typeInfo = " string"
			} else if field.Type == "number" {
				typeInfo = " int"
			} else if field.Type == "checkbox" {
				// Boolean flags don't need a value
				typeInfo = ""
			} else {
				typeInfo = " string"
			}
			
			// Format with proper spacing: flag + type, then spaces, then title
			fieldWithType := fieldFlag + typeInfo
			spacingNeeded := max(1, 30-len(fieldWithType)) // Ensure at least 1 space
			fieldInfo := fieldWithType + strings.Repeat(" ", spacingNeeded) + field.Title

			if field.Validation == "required" || strings.Contains(field.Validation, "required") {
				fieldInfo += " (required)"
				requiredFields = append(requiredFields, fieldInfo)
			} else {
				optionalFields = append(optionalFields, fieldInfo)
			}
		}

		// Sort required and optional fields alphabetically within their groups
		sort.Strings(requiredFields)
		sort.Strings(optionalFields)

		// Show required fields first
		for _, field := range requiredFields {
			helpText += field + "\n"
		}

		// Show all optional fields by default
		for _, field := range optionalFields {
			helpText += field + "\n"
		}

		helpText += "\n"
	}

	// Add documentation reference (skip if fields-only mode)
	if !opts.Fields {
		helpText += "For comprehensive documentation and examples:\n"
		helpText += "  rdb docs generate --resource " + strings.Split(commandPath, " ")[len(strings.Split(commandPath, " "))-1] + "\n"

		// Add comprehensive examples if specifically requested
		if opts.Examples {
			helpText += g.generateComprehensiveExamples(formDef, commandPath)
		}
	}

	return helpText
}

// generateSmartCreateExamples creates intelligent create examples based on field types and validation
func (g *CommandGenerator) generateSmartCreateExamples(formDef *parser.FormDefinition, commandPath string) string {
	resourceName := commandPath
	examples := ""

	// Generate basic create example with required fields
	if len(formDef.EditFields) > 0 {
		createExample := fmt.Sprintf("  rdb %s create", resourceName)
		exampleValues := g.generateExampleValues(formDef)

		requiredCount := 0
		for _, field := range formDef.EditFields {
			if field.Validation == "required" || strings.Contains(field.Validation, "required") {
				if requiredCount < 3 { // Show max 3 required fields in example
					if field.Type == "checkbox" {
						createExample += fmt.Sprintf(" --%s", field.Code)
					} else {
						value := exampleValues[field.Code]
						createExample += fmt.Sprintf(" --%s %s", field.Code, value)
					}
					requiredCount++
				}
			}
		}

		if requiredCount > 0 {
			createExample += "   # Create new resource\n"
			examples += createExample
		}

		// Add a comprehensive example with multiple field types
		if len(formDef.EditFields) >= 3 {
			comprehensiveExample := fmt.Sprintf("  rdb %s create", resourceName)
			fieldCount := 0
			for code, field := range formDef.EditFields {
				if fieldCount >= 4 { // Limit to 4 fields for readability
					break
				}
				if field.Type == "checkbox" {
					comprehensiveExample += fmt.Sprintf(" --%s", code)
				} else {
					value := exampleValues[code]
					comprehensiveExample += fmt.Sprintf(" --%s %s", code, value)
				}
				fieldCount++
			}
			comprehensiveExample += "   # Full example\n"
			examples += comprehensiveExample
		}
	}

	return examples
}

// generateUpdateExamples creates update command examples
func (g *CommandGenerator) generateUpdateExamples(formDef *parser.FormDefinition, commandPath string) string {
	resourceName := commandPath
	examples := ""

	if len(formDef.EditFields) > 0 {
		exampleValues := g.generateExampleValues(formDef)

		// Single field update example
		for code, field := range formDef.EditFields {
			if field.Type == "checkbox" {
				examples += fmt.Sprintf("  rdb %s update 123 --%s       # Toggle %s\n", resourceName, code, field.Title)
			} else {
				value := exampleValues[code]
				examples += fmt.Sprintf("  rdb %s update 123 --%s %s   # Update %s\n", resourceName, code, value, field.Title)
			}
			break // Just show one example
		}

		// Multiple field update example
		if len(formDef.EditFields) >= 2 {
			updateExample := fmt.Sprintf("  rdb %s update 123", resourceName)
			fieldCount := 0
			for code, field := range formDef.EditFields {
				if fieldCount >= 2 { // Show 2 fields
					break
				}
				if field.Type == "checkbox" {
					updateExample += fmt.Sprintf(" --%s", code)
				} else {
					value := exampleValues[code]
					updateExample += fmt.Sprintf(" --%s %s", code, value)
				}
				fieldCount++
			}
			updateExample += "   # Update multiple fields\n"
			examples += updateExample
		}
	}

	return examples
}

// generateFilterExamples creates list command filter examples
func (g *CommandGenerator) generateFilterExamples(formDef *parser.FormDefinition, commandPath string) string {
	resourceName := commandPath
	examples := ""

	if len(formDef.FilterFields) > 0 {
		examples += fmt.Sprintf("  rdb %s list --page 2 --limit 20      # Pagination\n", resourceName)

		// Show filter examples based on field types
		for code, field := range formDef.FilterFields {
			switch field.Type {
			case "text", "email":
				examples += fmt.Sprintf("  rdb %s list --%s \"search term\"      # Filter by %s\n", resourceName, code, field.Title)
			case "checkbox":
				examples += fmt.Sprintf("  rdb %s list --%s                    # Filter by %s\n", resourceName, code, field.Title)
			case "select":
				examples += fmt.Sprintf("  rdb %s list --%s active              # Filter by %s\n", resourceName, code, field.Title)
			}
			break // Just show one filter example
		}
	}

	return examples
}

// generateActionExamples creates action command examples
func (g *CommandGenerator) generateActionExamples(formDef *parser.FormDefinition, actions map[string]parser.Action, commandPath string) string {
	resourceName := commandPath
	examples := ""

	for actionCode, action := range actions {
		// Skip form-type actions as they're not implemented as commands
		if action.Type == "form" {
			continue
		}

		switch action.Type {
		case "confirm_api":
			examples += fmt.Sprintf("  rdb %s %s 123                      # %s (requires confirmation)\n", resourceName, actionCode, action.Title)
		case "api":
			examples += fmt.Sprintf("  rdb %s %s 123                      # %s\n", resourceName, actionCode, action.Title)
		default:
			examples += fmt.Sprintf("  rdb %s %s 123                      # %s\n", resourceName, actionCode, action.Title)
		}

		// Limit to 2 action examples to avoid overwhelming output
		if len(examples) > 150 {
			break
		}
	}

	return examples
}

// generateExampleValues creates realistic example values based on field types and names
func (g *CommandGenerator) generateExampleValues(formDef *parser.FormDefinition) map[string]string {
	values := make(map[string]string)

	for code, field := range formDef.EditFields {
		switch field.Type {
		case "text", "textarea":
			values[code] = g.generateTextExample(code, field)
		case "email":
			values[code] = "user@example.com"
		case "url":
			values[code] = "https://example.com"
		case "number":
			values[code] = g.generateNumberExample(code, field)
		case "select", "dependentselect":
			values[code] = g.generateSelectExample(code, field)
		default:
			values[code] = "\"example value\""
		}
	}

	return values
}

// generateTextExample creates contextual text examples based on field names
func (g *CommandGenerator) generateTextExample(code string, field parser.Field) string {
	switch {
	case strings.Contains(code, "hostname"):
		return "\"server-01\""
	case strings.Contains(code, "username"):
		return "\"username\""
	case strings.Contains(code, "password"):
		return "\"secure123\""
	case strings.Contains(code, "description"):
		return "\"Brief description\""
	case strings.Contains(code, "title"):
		return "\"Sample Title\""
	case strings.Contains(code, "ip"):
		return "\"192.168.1.100\""
	case strings.Contains(code, "name"): // Keep this after more specific patterns
		return "\"John Doe\""
	case strings.Contains(code, "user"):
		return "\"username\""
	default:
		return "\"example\""
	}
}

// generateNumberExample creates contextual number examples
func (g *CommandGenerator) generateNumberExample(code string, field parser.Field) string {
	switch {
	case strings.Contains(code, "port"):
		return "8080"
	case strings.Contains(code, "storage"):
		return "100"
	case strings.Contains(code, "disk"):
		return "100"
	case strings.Contains(code, "ram") || strings.Contains(code, "memory"):
		return "8192"
	case strings.Contains(code, "cpu"):
		return "4"
	case strings.Contains(code, "count") || strings.Contains(code, "limit"):
		return "10"
	case strings.Contains(code, "price") || strings.Contains(code, "cost"):
		return "99.99"
	case strings.Contains(code, "age"): // Keep after storage to avoid conflict
		return "25"
	default:
		return "100"
	}
}

// generateSelectExample creates select field examples
func (g *CommandGenerator) generateSelectExample(code string, field parser.Field) string {
	switch {
	case strings.Contains(code, "status"):
		return "active"
	case strings.Contains(code, "role"):
		return "admin"
	case strings.Contains(code, "type"):
		return "standard"
	case strings.Contains(code, "category"):
		return "general"
	case strings.Contains(code, "product_id"):
		return "1"
	case strings.Contains(code, "ssh_key_id"):
		return "1"
	case strings.Contains(code, "vm_image_id"):
		return "1"
	case strings.Contains(code, "dc_id"):
		return "1"
	case strings.Contains(code, "net0_id"):
		return "1"
	case strings.Contains(code, "vm_group_id"):
		return "1"
	case strings.Contains(code, "cloud_provider_id"):
		return "1"
	case strings.Contains(code, "queue_slot_id"):
		return "1"
	case strings.Contains(code, "_id"):
		return "1"
	default:
		return "1"
	}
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

	// Generate commands for each resource
	for _, formName := range sortedForms {
		formDef := formDefinitions[formName]
		resourceName := g.Module.GetResourceNameFromForm(formName)

		// Skip if command already exists
		if addedCommands[resourceName] {
			continue
		}

		// Create the command path for help text (e.g., "common user" or "host vm")
		commandPath := fmt.Sprintf("%s %s", parentCmd.Use, resourceName)

		// Create resource command group
		resourceCmd := &cobra.Command{
			Use:   resourceName,
			Short: fmt.Sprintf("Manage %s resources", formDef.Form.Title),
			Long:  g.generateResourceHelpText(formDef, HelpOptions{}, commandPath),
		}

		// Add help enhancement flags to resource command
		resourceCmd.Flags().Bool("verbose", false, "Show all fields without truncation")
		resourceCmd.Flags().Bool("fields", false, "Show only field list without examples")
		resourceCmd.Flags().Bool("examples", false, "Show comprehensive usage examples")

		// Override help command to use enhanced help generation for parent command only
		resourceCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
			g.generateEnhancedHelp(cmd, formDef, commandPath)
		})

		// Add subcommands
		g.addListCommand(resourceCmd, formName, formDef)
		g.addViewCommand(resourceCmd, formName, formDef)
		g.addCreateCommand(resourceCmd, formName, formDef)
		g.addUpdateCommand(resourceCmd, formName, formDef)
		g.addDeleteCommand(resourceCmd, formName, formDef)
		g.addFieldsCommand(resourceCmd, formName, formDef)
		g.addActionCommands(resourceCmd, formName, formDef)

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

		// For flat commands, the command path is just the resource name
		commandPath := resourceName

		// Create resource command group
		resourceCmd := &cobra.Command{
			Use:   resourceName,
			Short: fmt.Sprintf("Manage %s resources", formDef.Form.Title),
			Long:  g.generateResourceHelpText(formDef, HelpOptions{}, commandPath),
		}

		// Add help enhancement flags to resource command
		resourceCmd.Flags().Bool("verbose", false, "Show all fields without truncation")
		resourceCmd.Flags().Bool("fields", false, "Show only field list without examples")
		resourceCmd.Flags().Bool("examples", false, "Show comprehensive usage examples")

		// Override help command to use enhanced help generation for parent command only
		resourceCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
			g.generateEnhancedHelp(cmd, formDef, commandPath)
		})

		// Add subcommands
		g.addListCommand(resourceCmd, formName, formDef)
		g.addViewCommand(resourceCmd, formName, formDef)
		g.addCreateCommand(resourceCmd, formName, formDef)
		g.addUpdateCommand(resourceCmd, formName, formDef)
		g.addDeleteCommand(resourceCmd, formName, formDef)
		g.addFieldsCommand(resourceCmd, formName, formDef)
		g.addActionCommands(resourceCmd, formName, formDef)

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

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// addListCommand adds a list command for a resource
func (g *CommandGenerator) addListCommand(parentCmd *cobra.Command, formName string, formDef *parser.FormDefinition) {
	listCmd := &cobra.Command{
		Use:   "list",
		Short: fmt.Sprintf("List %s", formDef.Form.Title),
		RunE: func(cmd *cobra.Command, args []string) error {
			output, _ := cmd.Flags().GetString("output")
			format, err := formatter.ValidateFormat(output)
			if err != nil {
				return err
			}

			// Get query parameters from flags
			params := make(map[string]string)

			// Add pagination parameters
			if page, _ := cmd.Flags().GetInt("page"); page > 0 {
				params["page"] = fmt.Sprintf("%d", page)
			}
			if limit, _ := cmd.Flags().GetInt("limit"); limit > 0 {
				params["limit"] = fmt.Sprintf("%d", limit)
			}

			// Add filter parameters from flags
			for code, field := range formDef.FilterFields {
				switch field.Type {
				case "text":
					if value, _ := cmd.Flags().GetString(code); value != "" {
						params[code] = value
					}
				case "checkbox":
					if value, _ := cmd.Flags().GetBool(code); value {
						params[code] = "1"
					}
				case "select", "dependentselect":
					if value, _ := cmd.Flags().GetString(code); value != "" {
						params[code] = value
					}
				}
			}

			// Make API call
			endpoint := g.Module.GetAPIEndpoint(formName)
			resp, err := g.APIClient.List(endpoint, params)
			if err != nil {
				return fmt.Errorf("failed to list %s: %w", formDef.Form.Title, err)
			}

			// Format and display output
			return formatter.FormatList(resp, formDef, format)
		},
	}

	// Add common flags
	listCmd.Flags().Int("page", 1, "Page number")
	listCmd.Flags().Int("limit", 10, "Number of items per page")

	// Add filter flags based on form definition
	for code, field := range formDef.FilterFields {
		switch field.Type {
		case "text":
			listCmd.Flags().String(code, "", field.Title)
		case "checkbox":
			listCmd.Flags().Bool(code, false, field.Title)
		case "select", "dependentselect":
			listCmd.Flags().String(code, "", field.Title)
		}
	}

	parentCmd.AddCommand(listCmd)
}

// addViewCommand adds a view command for a resource
func (g *CommandGenerator) addViewCommand(parentCmd *cobra.Command, formName string, formDef *parser.FormDefinition) {
	viewCmd := &cobra.Command{
		Use:   "view <id>",
		Short: fmt.Sprintf("View %s details", formDef.Item.Title),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			output, _ := cmd.Flags().GetString("output")
			format, err := formatter.ValidateFormat(output)
			if err != nil {
				return err
			}

			id := args[0]
			endpoint := g.Module.GetAPIEndpoint(formName)

			resp, err := g.APIClient.Get(endpoint, id)
			if err != nil {
				return fmt.Errorf("failed to get %s: %w", formDef.Item.Title, err)
			}

			return formatter.FormatSingle(resp, formDef, format)
		},
	}

	parentCmd.AddCommand(viewCmd)
}

// addCreateCommand adds a create command for a resource
func (g *CommandGenerator) addCreateCommand(parentCmd *cobra.Command, formName string, formDef *parser.FormDefinition) {
	createCmd := &cobra.Command{
		Use:   "create",
		Short: fmt.Sprintf("Create a new %s", formDef.Item.Title),
		RunE: func(cmd *cobra.Command, args []string) error {
			var data map[string]interface{}
			var err error

			// Check if interactive mode is enabled
			isInteractive, _ := cmd.Flags().GetBool("interactive")

			if isInteractive {
				// Use interactive prompting
				prompter := interactive.NewPrompter()
				data, err = prompter.PromptForFields(formDef)
				if err != nil {
					return fmt.Errorf("interactive prompting failed: %w", err)
				}
			} else {
				// Use traditional flag-based approach
				data = make(map[string]interface{})

				// Collect data from flags
				for code, field := range formDef.EditFields {
					switch field.Type {
					case "text", "textarea", "email", "url", "number":
						if value, _ := cmd.Flags().GetString(code); value != "" {
							data[code] = value
						}
					case "checkbox":
						if value, _ := cmd.Flags().GetBool(code); value {
							data[code] = true
						}
					case "select", "dependentselect":
						if value, _ := cmd.Flags().GetString(code); value != "" {
							data[code] = value
						}
					}
				}

			}

			// Validate data using form definition
			validator := validation.NewValidator(formDef)
			result := validator.ValidateCreateData(data)

			if !result.Valid {
				return fmt.Errorf("validation failed:\n%s", result.Error())
			}

			endpoint := g.Module.GetAPIEndpoint(formName)
			resp, err := g.APIClient.Create(endpoint, data)
			if err != nil {
				return fmt.Errorf("failed to create %s: %w", formDef.Item.Title, err)
			}

			// Use the message from the API response if available, otherwise use default message
			if resp != nil && resp.Message != "" {
				fmt.Printf("%s\n", resp.Message)
			} else {
				fmt.Printf("Successfully created %s\n", formDef.Item.Title)
			}
			if resp.Data != nil {
				output, _ := cmd.Flags().GetString("output")
				format, err := formatter.ValidateFormat(output)
				if err != nil {
					return err
				}
				return formatter.FormatSingle(resp, formDef, format)
			}

			return nil
		},
	}

	// Set enhanced help function for create command
	createCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		g.generateEnhancedCreateHelp(cmd, formDef)
	})

	// Add interactive flag
	createCmd.Flags().Bool("interactive", false, "Use interactive prompting for field values")

	// Add flags based on edit fields
	for code, field := range formDef.EditFields {
		switch field.Type {
		case "text", "textarea", "email", "url", "number":
			createCmd.Flags().String(code, "", field.Title)
		case "checkbox":
			createCmd.Flags().Bool(code, false, field.Title)
		case "select", "dependentselect":
			createCmd.Flags().String(code, "", field.Title)
		}

		// Only mark as required if not using interactive mode
		// Check if --interactive flag is present in os.Args
		isInteractiveMode := false
		for _, arg := range os.Args {
			if arg == "--interactive" {
				isInteractiveMode = true
				break
			}
		}

		// Mark required fields only if not using interactive mode
		if field.Validation == "required" && !isInteractiveMode {
			createCmd.MarkFlagRequired(code)
		}
	}


	parentCmd.AddCommand(createCmd)
}

// addUpdateCommand adds an update command for a resource
func (g *CommandGenerator) addUpdateCommand(parentCmd *cobra.Command, formName string, formDef *parser.FormDefinition) {
	updateCmd := &cobra.Command{
		Use:   "update <id>",
		Short: fmt.Sprintf("Update %s", formDef.Item.Title),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := args[0]
			data := make(map[string]interface{})

			// Collect data from flags
			for code, field := range formDef.EditFields {
				switch field.Type {
				case "text", "textarea", "email", "url", "number":
					if value, _ := cmd.Flags().GetString(code); value != "" {
						data[code] = value
					}
				case "checkbox":
					if cmd.Flags().Changed(code) {
						value, _ := cmd.Flags().GetBool(code)
						data[code] = value
					}
				case "select", "dependentselect":
					if value, _ := cmd.Flags().GetString(code); value != "" {
						data[code] = value
					}
				}
			}

			if len(data) == 0 {
				return fmt.Errorf("no fields to update")
			}

			// Validate data using form definition
			validator := validation.NewValidator(formDef)
			result := validator.ValidateUpdateData(data)

			if !result.Valid {
				return fmt.Errorf("validation failed:\n%s", result.Error())
			}

			endpoint := g.Module.GetAPIEndpoint(formName)
			resp, err := g.APIClient.Update(endpoint, id, data)
			if err != nil {
				return fmt.Errorf("failed to update %s: %w", formDef.Item.Title, err)
			}

			// Use the message from the API response if available, otherwise use default message
			if resp != nil && resp.Message != "" {
				fmt.Printf("%s\n", resp.Message)
			} else {
				fmt.Printf("Successfully updated %s\n", formDef.Item.Title)
			}
			if resp.Data != nil {
				output, _ := cmd.Flags().GetString("output")
				format, err := formatter.ValidateFormat(output)
				if err != nil {
					return err
				}
				return formatter.FormatSingle(resp, formDef, format)
			}

			return nil
		},
	}

	// Set enhanced help function for update command
	updateCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		g.generateEnhancedUpdateHelp(cmd, formDef)
	})

	// Add flags based on edit fields
	for code, field := range formDef.EditFields {
		switch field.Type {
		case "text", "textarea", "email", "url", "number":
			updateCmd.Flags().String(code, "", field.Title)
		case "checkbox":
			updateCmd.Flags().Bool(code, false, field.Title)
		case "select", "dependentselect":
			updateCmd.Flags().String(code, "", field.Title)
		}
	}

	parentCmd.AddCommand(updateCmd)
}

// addDeleteCommand adds a delete command for a resource
func (g *CommandGenerator) addDeleteCommand(parentCmd *cobra.Command, formName string, formDef *parser.FormDefinition) {
	deleteCmd := &cobra.Command{
		Use:   "delete <id>",
		Short: fmt.Sprintf("Delete %s", formDef.Item.Title),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := args[0]

			// Ask for confirmation unless --force is used
			if force, _ := cmd.Flags().GetBool("force"); !force {
				fmt.Printf("Are you sure you want to delete %s %s? (y/N): ", formDef.Item.Title, id)
				var response string
				fmt.Scanln(&response)
				if strings.ToLower(response) != "y" && strings.ToLower(response) != "yes" {
					fmt.Println("Deletion cancelled")
					return nil
				}
			}

			endpoint := g.Module.GetAPIEndpoint(formName)
			response, err := g.APIClient.Delete(endpoint, id)
			if err != nil {
				return fmt.Errorf("failed to delete %s: %w", formDef.Item.Title, err)
			}

			// Check if API returned an error in the response
			if response != nil && response.Error != "" {
				return fmt.Errorf("API error: %s", response.Error)
			}

			// Use the message from the API response if available, otherwise use default message
			if response != nil && response.Message != "" {
				fmt.Printf("%s\n", response.Message)
			} else {
				fmt.Printf("Successfully deleted %s %s\n", formDef.Item.Title, id)
			}
			return nil
		},
	}

	deleteCmd.Flags().Bool("force", false, "Force deletion without confirmation")
	parentCmd.AddCommand(deleteCmd)
}

// addFieldsCommand adds a fields command for a resource
func (g *CommandGenerator) addFieldsCommand(parentCmd *cobra.Command, formName string, formDef *parser.FormDefinition) {
	fieldsCmd := &cobra.Command{
		Use:   "fields",
		Short: fmt.Sprintf("Show all %s fields", formDef.Form.Title),
		Long:  fmt.Sprintf("Display comprehensive information about all available fields for %s resources", formDef.Form.Title),
		RunE: func(cmd *cobra.Command, args []string) error {
			required, _ := cmd.Flags().GetBool("required")
			format, _ := cmd.Flags().GetString("format")

			return g.displayFields(formDef, required, format)
		},
	}

	// Add flags
	fieldsCmd.Flags().Bool("required", false, "Show only required fields")
	fieldsCmd.Flags().String("format", "table", "Output format (table, json, yaml)")

	parentCmd.AddCommand(fieldsCmd)
}

// displayFields displays comprehensive field information
func (g *CommandGenerator) displayFields(formDef *parser.FormDefinition, requiredOnly bool, format string) error {
	// Collect field information
	fieldInfos := g.collectFieldInfos(formDef, requiredOnly)

	switch format {
	case "json":
		return g.displayFieldsJSON(fieldInfos)
	case "yaml":
		return g.displayFieldsYAML(fieldInfos)
	default:
		return g.displayFieldsTable(fieldInfos, formDef.Form.Title)
	}
}

// FieldInfo represents comprehensive field information
type FieldInfo struct {
	Code        string `json:"code"`
	Type        string `json:"type"`
	Title       string `json:"title"`
	Required    bool   `json:"required"`
	Validation  string `json:"validation,omitempty"`
	Description string `json:"description,omitempty"`
}

// collectFieldInfos collects detailed field information
func (g *CommandGenerator) collectFieldInfos(formDef *parser.FormDefinition, requiredOnly bool) []FieldInfo {
	var fieldInfos []FieldInfo

	// Sort field codes alphabetically
	fieldCodes := make([]string, 0, len(formDef.EditFields))
	for code := range formDef.EditFields {
		fieldCodes = append(fieldCodes, code)
	}
	sort.Strings(fieldCodes)

	for _, code := range fieldCodes {
		field := formDef.EditFields[code]

		// Check if field is required
		isRequired := field.Validation == "required" || strings.Contains(field.Validation, "required")

		// Skip non-required fields if requiredOnly is true
		if requiredOnly && !isRequired {
			continue
		}

		fieldInfo := FieldInfo{
			Code:       code,
			Type:       field.Type,
			Title:      field.Title,
			Required:   isRequired,
			Validation: field.Validation,
		}

		fieldInfos = append(fieldInfos, fieldInfo)
	}

	return fieldInfos
}

// displayFieldsTable displays fields in a formatted table
func (g *CommandGenerator) displayFieldsTable(fieldInfos []FieldInfo, resourceTitle string) error {
	fmt.Printf("All Available Fields for %s\n", resourceTitle)
	fmt.Printf("=================================\n\n")

	// Separate required and optional fields
	requiredFields := []FieldInfo{}
	optionalFields := []FieldInfo{}

	for _, field := range fieldInfos {
		if field.Required {
			requiredFields = append(requiredFields, field)
		} else {
			optionalFields = append(optionalFields, field)
		}
	}

	// Display required fields
	if len(requiredFields) > 0 {
		fmt.Printf("Required Fields (%d):\n", len(requiredFields))
		fmt.Printf("%-20s %-15s %-30s %s\n", "FIELD", "TYPE", "TITLE", "VALIDATION")
		fmt.Printf("%-20s %-15s %-30s %s\n", "-----", "----", "-----", "----------")
		for _, field := range requiredFields {
			fmt.Printf("%-20s %-15s %-30s %s\n", "--"+field.Code, field.Type, field.Title, field.Validation)
		}
		fmt.Printf("\n")
	}

	// Display optional fields
	if len(optionalFields) > 0 {
		fmt.Printf("Optional Fields (%d):\n", len(optionalFields))
		fmt.Printf("%-20s %-15s %-30s %s\n", "FIELD", "TYPE", "TITLE", "VALIDATION")
		fmt.Printf("%-20s %-15s %-30s %s\n", "-----", "----", "-----", "----------")
		for _, field := range optionalFields {
			validation := field.Validation
			if validation == "" {
				validation = "none"
			}
			fmt.Printf("%-20s %-15s %-30s %s\n", "--"+field.Code, field.Type, field.Title, validation)
		}
		fmt.Printf("\n")
	}

	fmt.Printf("Total Fields: %d (%d required, %d optional)\n", len(fieldInfos), len(requiredFields), len(optionalFields))
	return nil
}

// displayFieldsJSON displays fields in JSON format
func (g *CommandGenerator) displayFieldsJSON(fieldInfos []FieldInfo) error {
	output := map[string]interface{}{
		"fields": fieldInfos,
		"total":  len(fieldInfos),
	}

	jsonData, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	fmt.Println(string(jsonData))
	return nil
}

// displayFieldsYAML displays fields in YAML format
func (g *CommandGenerator) displayFieldsYAML(fieldInfos []FieldInfo) error {
	output := map[string]interface{}{
		"fields": fieldInfos,
		"total":  len(fieldInfos),
	}

	yamlData, err := yaml.Marshal(output)
	if err != nil {
		return fmt.Errorf("failed to marshal YAML: %w", err)
	}

	fmt.Printf("%s", yamlData)
	return nil
}

// addActionCommands adds action commands for a resource
func (g *CommandGenerator) addActionCommands(parentCmd *cobra.Command, formName string, formDef *parser.FormDefinition) {
	for actionCode, action := range formDef.GetActions() {
		// Skip form-type actions for now
		if action.Type == "form" {
			continue
		}

		actionCmd := &cobra.Command{
			Use:   fmt.Sprintf("%s <id>", actionCode),
			Short: action.Title,
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				id := args[0]

				// Handle confirmation for confirm_api type actions
				if action.Type == "confirm_api" && action.ConfirmString != "" {
					fmt.Printf("Type '%s' to confirm %s for %s %s: ",
						action.ConfirmString, action.Title, formDef.Item.Title, id)
					var response string
					fmt.Scanln(&response)
					if response != action.ConfirmString {
						fmt.Println("Action cancelled")
						return nil
					}
				}

				endpoint := g.Module.GetAPIEndpoint(formName)
				data := make(map[string]interface{})

				// Check if action has specific API function
				if action.APIFunction != "" {
					// Use specific API function endpoint (like UI does)
					specificEndpoint := fmt.Sprintf("%s/%s/%s", endpoint, id, action.APIFunction)
					_, err := g.APIClient.PostRequest(specificEndpoint, data)
					if err != nil {
						return fmt.Errorf("failed to %s %s: %w", action.Title, formDef.Item.Title, err)
					}
				} else {
					// Fall back to generic actions endpoint
					_, err := g.APIClient.Action(endpoint, id, actionCode, data)
					if err != nil {
						return fmt.Errorf("failed to %s %s: %w", action.Title, formDef.Item.Title, err)
					}
				}

				fmt.Printf("Successfully executed %s for %s %s\n", action.Title, formDef.Item.Title, id)
				return nil
			},
		}

		parentCmd.AddCommand(actionCmd)
	}
}

// generateEnhancedHelp generates help text with enhanced flags support
func (g *CommandGenerator) generateEnhancedHelp(cmd *cobra.Command, formDef *parser.FormDefinition, commandPath string) {
	// Parse help flags
	verbose, _ := cmd.Flags().GetBool("verbose")
	fields, _ := cmd.Flags().GetBool("fields")
	examples, _ := cmd.Flags().GetBool("examples")

	opts := HelpOptions{
		Verbose:  verbose,
		Fields:   fields,
		Examples: examples,
	}

	// Generate help text with options
	helpText := g.generateResourceHelpText(formDef, opts, commandPath)

	// Print help text
	fmt.Fprint(os.Stdout, helpText)
}

// generateComprehensiveExamples generates detailed usage examples
func (g *CommandGenerator) generateComprehensiveExamples(formDef *parser.FormDefinition, commandPath string) string {
	resourceName := commandPath
	examples := "\nComprehensive Examples:\n"

	// Advanced create examples with multiple field combinations
	if len(formDef.EditFields) > 0 {
		examples += "\nCreate Examples:\n"
		exampleValues := g.generateExampleValues(formDef)

		// Show examples for different field types
		textFields := []string{}
		checkboxFields := []string{}
		selectFields := []string{}

		for code, field := range formDef.EditFields {
			switch field.Type {
			case "text", "textarea", "email", "url":
				textFields = append(textFields, code)
			case "checkbox":
				checkboxFields = append(checkboxFields, code)
			case "select", "dependentselect":
				selectFields = append(selectFields, code)
			}
		}

		// Text field examples
		if len(textFields) > 0 {
			examples += fmt.Sprintf("  rdb %s create", resourceName)
			for i, field := range textFields {
				if i >= 3 {
					break
				} // Limit to 3 fields
				value := exampleValues[field]
				examples += fmt.Sprintf(" --%s %s", field, value)
			}
			examples += "\n"
		}

		// Checkbox field examples
		if len(checkboxFields) > 0 {
			examples += fmt.Sprintf("  rdb %s create", resourceName)
			for i, field := range checkboxFields {
				if i >= 2 {
					break
				} // Limit to 2 fields
				examples += fmt.Sprintf(" --%s", field)
			}
			examples += "\n"
		}

		// Select field examples
		if len(selectFields) > 0 {
			examples += fmt.Sprintf("  rdb %s create", resourceName)
			for i, field := range selectFields {
				if i >= 2 {
					break
				} // Limit to 2 fields
				value := exampleValues[field]
				examples += fmt.Sprintf(" --%s %s", field, value)
			}
			examples += "\n"
		}
	}

	// Advanced filter examples
	if len(formDef.FilterFields) > 0 {
		examples += "\nAdvanced Filter Examples:\n"
		examples += fmt.Sprintf("  rdb %s list --page 1 --limit 50\n", resourceName)

		// Show multiple filter combinations
		filterCount := 0
		for code, field := range formDef.FilterFields {
			if filterCount >= 3 {
				break
			} // Limit examples

			switch field.Type {
			case "text":
				examples += fmt.Sprintf("  rdb %s list --%s \"partial match\" --page 1\n", resourceName, code)
			case "checkbox":
				examples += fmt.Sprintf("  rdb %s list --%s --limit 100\n", resourceName, code)
			case "select":
				examples += fmt.Sprintf("  rdb %s list --%s active --output json\n", resourceName, code)
			}
			filterCount++
		}
	}

	// Action examples with detailed explanations
	actions := formDef.GetActions()
	if len(actions) > 0 {
		examples += "\nAction Examples:\n"
		for actionCode, action := range actions {
			if action.Type == "form" {
				continue
			}

			switch action.Type {
			case "confirm_api":
				examples += fmt.Sprintf("  rdb %s %s 123  # %s (requires typing '%s' to confirm)\n",
					resourceName, actionCode, action.Title, action.ConfirmString)
			case "api":
				examples += fmt.Sprintf("  rdb %s %s 123  # %s (immediate action)\n",
					resourceName, actionCode, action.Title)
			default:
				examples += fmt.Sprintf("  rdb %s %s 123  # %s\n",
					resourceName, actionCode, action.Title)
			}
		}
	}

	return examples
}

// generateEnhancedCreateHelp generates enhanced help for create commands
func (g *CommandGenerator) generateEnhancedCreateHelp(cmd *cobra.Command, formDef *parser.FormDefinition) {
	fmt.Printf("%s\n\n", cmd.Short)
	fmt.Printf("Usage:\n  %s\n\n", cmd.UseLine())

	// Show required fields first
	requiredFields := []parser.Field{}
	optionalFields := []parser.Field{}

	// Sort field codes alphabetically for consistent ordering
	fieldCodes := make([]string, 0, len(formDef.EditFields))
	for code := range formDef.EditFields {
		fieldCodes = append(fieldCodes, code)
	}
	sort.Strings(fieldCodes)

	for _, code := range fieldCodes {
		field := formDef.EditFields[code]
		field.Code = code // Ensure code is set for display

		// Check if field is required
		isRequired := field.Validation == "required" || strings.Contains(field.Validation, "required")

		if isRequired {
			requiredFields = append(requiredFields, field)
		} else {
			optionalFields = append(optionalFields, field)
		}
	}

	// Display required fields
	if len(requiredFields) > 0 {
		fmt.Printf("Required Fields:\n")
		for _, field := range requiredFields {
			flagType := ""
			switch field.Type {
			case "text", "textarea", "email", "url", "number":
				flagType = " string"
			case "checkbox":
				flagType = ""
			default:
				flagType = " string"
			}
			fmt.Printf("  --%s%s%s%s\n",
				field.Code,
				flagType,
				strings.Repeat(" ", max(0, 25-len(field.Code+flagType))),
				field.Title)
		}
		fmt.Printf("\n")
	}

	// Display optional fields (show all for create command)
	if len(optionalFields) > 0 {
		fmt.Printf("Optional Fields:\n")
		for _, field := range optionalFields {
			flagType := ""
			switch field.Type {
			case "text", "textarea", "email", "url", "number":
				flagType = " string"
			case "checkbox":
				flagType = ""
			default:
				flagType = " string"
			}
			fmt.Printf("  --%s%s%s%s\n",
				field.Code,
				flagType,
				strings.Repeat(" ", max(0, 25-len(field.Code+flagType))),
				field.Title)
		}
		fmt.Printf("\n")
	}

	// Show other flags
	fmt.Printf("Other Flags:\n")
	fmt.Printf("  -h, --help         help for %s\n", cmd.Name())
	fmt.Printf("      --interactive  Use interactive prompting for field values\n\n")

	// Show global flags
	fmt.Printf("Global Flags:\n")
	fmt.Printf("      --debug           Enable debug output\n")
	fmt.Printf("      --output string   Output format (table, json) (default \"table\")\n")
	fmt.Printf("      --verbose         Enable verbose output\n")
	fmt.Printf("\n")

	// Show basic usage examples
	fmt.Printf("Quick Examples:\n")
	fmt.Printf("  %s --interactive   # Use guided prompts for all fields\n", cmd.CommandPath())
	if len(requiredFields) > 0 {
		// Generate a generic example with actual required fields
		example := fmt.Sprintf("  %s", cmd.CommandPath())
		fieldCount := 0
		for _, field := range requiredFields {
			if fieldCount >= 3 { // Limit to 3 fields for readability
				break
			}
			if field.Type == "checkbox" {
				example += fmt.Sprintf(" --%s", field.Code)
			} else {
				// Use simple example values
				example += fmt.Sprintf(" --%s value%d", field.Code, fieldCount+1)
			}
			fieldCount++
		}
		if fieldCount > 0 {
			fmt.Printf("%s\n", example)
		}
	}
	fmt.Printf("\nFor comprehensive examples and documentation:\n")

	// Extract resource name from command path (e.g., "rdb api_token create" -> "api_token")
	commandParts := strings.Split(cmd.CommandPath(), " ")
	resourceName := "vm" // default fallback
	if len(commandParts) >= 2 {
		resourceName = commandParts[1]
	}

	fmt.Printf("  rdb docs generate --resource %s\n", resourceName)
}

// generateEnhancedUpdateHelp generates enhanced help for update commands
func (g *CommandGenerator) generateEnhancedUpdateHelp(cmd *cobra.Command, formDef *parser.FormDefinition) {
	fmt.Printf("%s\n\n", cmd.Short)
	fmt.Printf("Usage:\n  %s\n\n", cmd.UseLine())

	// Show all fields (no required distinction for update)
	fmt.Printf("Available Fields:\n")

	// Sort field codes alphabetically for consistent ordering
	fieldCodes := make([]string, 0, len(formDef.EditFields))
	for code := range formDef.EditFields {
		fieldCodes = append(fieldCodes, code)
	}
	sort.Strings(fieldCodes)

	for _, code := range fieldCodes {
		field := formDef.EditFields[code]

		flagType := ""
		switch field.Type {
		case "text", "textarea", "email", "url", "number":
			flagType = " string"
		case "checkbox":
			flagType = ""
		default:
			flagType = " string"
		}

		// Show if field is required for context
		requiredNote := ""
		if field.Validation == "required" || strings.Contains(field.Validation, "required") {
			requiredNote = " (required for create)"
		}

		fmt.Printf("  --%s%s%s%s%s\n",
			code,
			flagType,
			strings.Repeat(" ", max(0, 25-len(code+flagType))),
			field.Title,
			requiredNote)
	}
	fmt.Printf("\n")

	// Show other flags
	fmt.Printf("Other Flags:\n")
	fmt.Printf("  -h, --help         help for %s\n", cmd.Name())
	fmt.Printf("\n")

	// Show global flags
	fmt.Printf("Global Flags:\n")
	fmt.Printf("      --debug           Enable debug output\n")
	fmt.Printf("      --output string   Output format (table, json) (default \"table\")\n")
	fmt.Printf("      --verbose         Enable verbose output\n")
	fmt.Printf("\n")

	// Show basic usage examples
	fmt.Printf("Quick Examples:\n")
	fmt.Printf("  %s 123 --hostname new-server   # Update single field\n", cmd.CommandPath())
	fmt.Printf("  %s 123 --hostname new-server --cpu 8   # Update multiple fields\n", cmd.CommandPath())
	fmt.Printf("\nFor comprehensive examples and documentation:\n")

	// Extract resource name from command path (e.g., "rdb api_token update" -> "api_token")
	commandParts := strings.Split(cmd.CommandPath(), " ")
	resourceName := "vm" // default fallback
	if len(commandParts) >= 2 {
		resourceName = commandParts[1]
	}

	fmt.Printf("  rdb docs generate --resource %s\n", resourceName)
}
