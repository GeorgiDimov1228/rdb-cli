package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/docs/jsonschema"
	"rdb-cli/pkg/docs/openapi"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// openapiCmd represents the openapi command
var openapiCmd = &cobra.Command{
	Use:   "openapi",
	Short: "Generate OpenAPI specification from form definitions",
	Long: `Generate OpenAPI 3.0 specification from RDB form definitions.

This command converts the 400+ JSON form definitions into a standard OpenAPI
specification that can be used with Swagger UI, Postman, or to generate client SDKs.

Examples:
  rdb openapi generate                     # Generate OpenAPI spec (JSON)
  rdb openapi generate --format yaml       # Generate as YAML
  rdb openapi generate --output spec.json  # Save to file
  rdb openapi serve                        # Start Swagger UI server`,
}

// generateOpenAPICmd generates the OpenAPI specification
var generateOpenAPICmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate OpenAPI specification",
	Long:  `Generate OpenAPI 3.0 specification from all form definitions.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get flags
		outputFile, _ := cmd.Flags().GetString("output")
		format, _ := cmd.Flags().GetString("format")

		// Validate configuration
		if err := cfg.ValidateConfig(); err != nil {
			return fmt.Errorf("configuration error: %w", err)
		}

		// Create API client and RDB module
		apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
		rdbModule := rdb.NewModule(apiClient)

		// Load form definitions
		if err := rdbModule.LoadFormDefinitions(); err != nil {
			return fmt.Errorf("failed to load form definitions: %w", err)
		}

		// Create converter
		converter := openapi.NewConverter(cfg.API.BaseURL, "1.0.0")

		// Convert to OpenAPI
		spec, err := converter.ConvertToOpenAPI(rdbModule.FormDefinitions)
		if err != nil {
			return fmt.Errorf("failed to convert to OpenAPI: %w", err)
		}

		// Marshal to desired format
		var output []byte
		if format == "yaml" {
			output, err = yaml.Marshal(spec)
			if err != nil {
				return fmt.Errorf("failed to marshal to YAML: %w", err)
			}
		} else {
			output, err = json.MarshalIndent(spec, "", "  ")
			if err != nil {
				return fmt.Errorf("failed to marshal to JSON: %w", err)
			}
		}

		// Write output
		if outputFile != "" {
			if err := os.WriteFile(outputFile, output, 0644); err != nil {
				return fmt.Errorf("failed to write file: %w", err)
			}
			fmt.Printf("OpenAPI specification written to %s\n", outputFile)
		} else {
			fmt.Println(string(output))
		}

		return nil
	},
}

// serveOpenAPICmd serves the OpenAPI spec with Swagger UI
var serveOpenAPICmd = &cobra.Command{
	Use:   "serve",
	Short: "Serve OpenAPI spec with Swagger UI",
	Long: `Start a local server with Swagger UI to interactively explore the API.

The server will:
- Generate the OpenAPI specification
- Serve Swagger UI at http://localhost:8080
- Allow interactive API exploration
- Support "Try it out" functionality with your bearer token`,
	RunE: func(cmd *cobra.Command, args []string) error {
		port, _ := cmd.Flags().GetString("port")

		// Validate configuration
		if err := cfg.ValidateConfig(); err != nil {
			return fmt.Errorf("configuration error: %w", err)
		}

		// Create API client and RDB module
		apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
		rdbModule := rdb.NewModule(apiClient)

		// Load form definitions
		if err := rdbModule.LoadFormDefinitions(); err != nil {
			return fmt.Errorf("failed to load form definitions: %w", err)
		}

		// Create converter
		converter := openapi.NewConverter(cfg.API.BaseURL, "1.0.0")

		// Convert to OpenAPI
		spec, err := converter.ConvertToOpenAPI(rdbModule.FormDefinitions)
		if err != nil {
			return fmt.Errorf("failed to convert to OpenAPI: %w", err)
		}

		// Start Swagger UI server
		fmt.Printf("Starting Swagger UI server on http://localhost:%s\n", port)
		fmt.Println("Press Ctrl+C to stop")

		server := openapi.NewSwaggerServer(spec, port)
		return server.Start()
	},
}

// jsonSchemaCmd generates JSON Schema definitions
var jsonSchemaCmd = &cobra.Command{
	Use:   "jsonschema",
	Short: "Generate JSON Schema definitions",
	Long: `Generate JSON Schema definitions from form definitions.

This generates standard JSON Schema (draft 2020-12) definitions that can be used for:
- Client-side validation
- Code generation
- API documentation
- IDE autocompletion

Examples:
  rdb openapi jsonschema                          # Output all schemas to stdout
  rdb openapi jsonschema --output-dir ./schemas   # Save to directory
  rdb openapi jsonschema --resource client_vm     # Generate for specific resource`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get flags
		outputDir, _ := cmd.Flags().GetString("output-dir")
		resourceName, _ := cmd.Flags().GetString("resource")
		format, _ := cmd.Flags().GetString("format")

		// Validate configuration
		if err := cfg.ValidateConfig(); err != nil {
			return fmt.Errorf("configuration error: %w", err)
		}

		// Create API client and RDB module
		apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
		rdbModule := rdb.NewModule(apiClient)

		// Load form definitions
		if err := rdbModule.LoadFormDefinitions(); err != nil {
			return fmt.Errorf("failed to load form definitions: %w", err)
		}

		// Filter forms if specific resource requested
		formDefs := rdbModule.FormDefinitions
		if resourceName != "" {
			if def, exists := formDefs[resourceName]; exists {
				formDefs = map[string]*parser.FormDefinition{
					resourceName: def,
				}
			} else {
				return fmt.Errorf("resource not found: %s", resourceName)
			}
		}

		// Create generator
		generator := jsonschema.NewGenerator(cfg.API.BaseURL)

		// Generate schemas
		schemas := generator.GenerateSchemas(formDefs)

		// Output schemas
		if outputDir != "" {
			// Create output directory
			if err := os.MkdirAll(outputDir, 0755); err != nil {
				return fmt.Errorf("failed to create output directory: %w", err)
			}

			// Write each schema to a separate file
			for name, schema := range schemas {
				filename := fmt.Sprintf("%s/%s.schema.json", outputDir, name)

				var data []byte
				var err error
				if format == "yaml" {
					data, err = yaml.Marshal(schema)
					filename = strings.Replace(filename, ".json", ".yaml", 1)
				} else {
					data, err = json.MarshalIndent(schema, "", "  ")
				}

				if err != nil {
					return fmt.Errorf("failed to marshal schema: %w", err)
				}

				if err := os.WriteFile(filename, data, 0644); err != nil {
					return fmt.Errorf("failed to write schema file: %w", err)
				}
			}

			fmt.Printf("Generated %d JSON Schema files in %s\n", len(schemas), outputDir)
		} else {
			// Output to stdout
			var output []byte
			var err error
			if format == "yaml" {
				output, err = yaml.Marshal(schemas)
			} else {
				output, err = json.MarshalIndent(schemas, "", "  ")
			}

			if err != nil {
				return fmt.Errorf("failed to marshal schemas: %w", err)
			}

			fmt.Println(string(output))
		}

		return nil
	},
}

func init() {
	// Add openapi command to root
	rootCmd.AddCommand(openapiCmd)

	// Add subcommands
	openapiCmd.AddCommand(generateOpenAPICmd)
	openapiCmd.AddCommand(serveOpenAPICmd)
	openapiCmd.AddCommand(jsonSchemaCmd)

	// Generate command flags
	generateOpenAPICmd.Flags().StringP("output", "o", "", "Output file (stdout if not specified)")
	generateOpenAPICmd.Flags().StringP("format", "f", "json", "Output format (json, yaml)")

	// Serve command flags
	serveOpenAPICmd.Flags().StringP("port", "p", "8080", "Port for Swagger UI server")

	// JSON Schema command flags
	jsonSchemaCmd.Flags().StringP("output-dir", "o", "", "Output directory for schema files")
	jsonSchemaCmd.Flags().StringP("resource", "r", "", "Generate schema for specific resource only")
	jsonSchemaCmd.Flags().StringP("format", "f", "json", "Output format (json, yaml)")
}