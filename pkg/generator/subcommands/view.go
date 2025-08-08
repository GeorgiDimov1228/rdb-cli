package subcommands

import (
	"fmt"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/formatter"
	"rdb-cli/pkg/parser"
)

// ViewGenerator handles view command generation
type ViewGenerator struct {
	*BaseGenerator
}

// NewViewGenerator creates a new view command generator
func NewViewGenerator(baseGen *BaseGenerator) *ViewGenerator {
	return &ViewGenerator{
		BaseGenerator: baseGen,
	}
}

// AddSubcommand adds a view command for a resource
func (g *ViewGenerator) AddSubcommand(parentCmd *cobra.Command, formName string, formDef *parser.FormDefinition) {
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