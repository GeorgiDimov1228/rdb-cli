package subcommands

import (
	"github.com/spf13/cobra"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"
)

// Generator defines the interface for subcommand generators
type Generator interface {
	AddSubcommand(parentCmd *cobra.Command, formName string, formDef *parser.FormDefinition)
}

// BaseGenerator contains common functionality for all subcommand generators
type BaseGenerator struct {
	Module    *rdb.Module
	APIClient *api.Client
}

// NewBaseGenerator creates a new base generator
func NewBaseGenerator(module *rdb.Module, apiClient *api.Client) *BaseGenerator {
	return &BaseGenerator{
		Module:    module,
		APIClient: apiClient,
	}
}