package subcommands

import (
	"fmt"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/formatter"
	"rdb-cli/pkg/parser"
)

// ListGenerator handles list command generation
type ListGenerator struct {
	*BaseGenerator
}

// NewListGenerator creates a new list command generator
func NewListGenerator(baseGen *BaseGenerator) *ListGenerator {
	return &ListGenerator{
		BaseGenerator: baseGen,
	}
}

// AddSubcommand adds a list command for a resource
func (g *ListGenerator) AddSubcommand(parentCmd *cobra.Command, formName string, formDef *parser.FormDefinition) {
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