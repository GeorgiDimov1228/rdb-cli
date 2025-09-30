package tools

import (
	"encoding/json"
	"strings"

	"rdb-cli/pkg/mcp/resources"
)

// SearchResources searches resource metadata without loading full definitions
func SearchResources(metadata map[string]*resources.ResourceMetadata, arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	query, _ := args["query"].(string)
	module, _ := args["module"].(string)
	operation, _ := args["operation"].(string)

	var results []map[string]interface{}

	for name, meta := range metadata {
		// Apply filters
		if module != "" && module != "all" && meta.Module != module {
			continue
		}

		if query != "" && !strings.Contains(strings.ToLower(name), strings.ToLower(query)) &&
			!strings.Contains(strings.ToLower(meta.Title), strings.ToLower(query)) {
			continue
		}

		if operation != "" {
			hasOp := false
			for _, op := range meta.Operations {
				if op == operation {
					hasOp = true
					break
				}
			}
			if !hasOp {
				continue
			}
		}

		results = append(results, map[string]interface{}{
			"resource":    name,
			"title":       meta.Title,
			"module":      meta.Module,
			"operations":  meta.Operations,
			"fields":      meta.FieldCount,
			"has_actions": meta.HasActions,
		})
	}

	output, _ := json.MarshalIndent(results, "", "  ")
	return string(output), nil
}