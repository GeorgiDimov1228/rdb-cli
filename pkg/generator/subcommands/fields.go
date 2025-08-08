package subcommands

import (
	"fmt"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/generator/fields"
	"rdb-cli/pkg/parser"
)

// FieldsGenerator handles fields command generation
type FieldsGenerator struct {
	*BaseGenerator
	DisplayEngine *fields.DisplayEngine
}

// NewFieldsGenerator creates a new fields command generator
func NewFieldsGenerator(baseGen *BaseGenerator) *FieldsGenerator {
	return &FieldsGenerator{
		BaseGenerator: baseGen,
		DisplayEngine: fields.NewDisplayEngine(),
	}
}

// AddSubcommand adds a fields command for a resource
func (g *FieldsGenerator) AddSubcommand(parentCmd *cobra.Command, formName string, formDef *parser.FormDefinition) {
	fieldsCmd := &cobra.Command{
		Use:   "fields",
		Short: fmt.Sprintf("Show all %s fields", formDef.Form.Title),
		Long:  fmt.Sprintf("Display comprehensive information about all available fields for %s resources", formDef.Form.Title),
		RunE: func(cmd *cobra.Command, args []string) error {
			required, _ := cmd.Flags().GetBool("required")
			format, _ := cmd.Flags().GetString("format")

			return g.DisplayEngine.DisplayFields(formDef, required, format)
		},
	}

	// Add flags
	fieldsCmd.Flags().Bool("required", false, "Show only required fields")
	fieldsCmd.Flags().String("format", "table", "Output format (table, json, yaml)")

	parentCmd.AddCommand(fieldsCmd)
}