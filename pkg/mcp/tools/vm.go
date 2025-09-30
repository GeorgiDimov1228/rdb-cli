package tools

import (
	"fmt"

	"rdb-cli/pkg/mcp/executor"
	"rdb-cli/pkg/mcp/resources"
)

// VMOperations provides shortcuts for common VM operations
func VMOperations(loader *resources.Loader, exec *executor.Executor, arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	action, _ := args["action"].(string)

	// Map VM operations to resource operations
	switch action {
	case "list":
		return ResourceOperation(loader, exec, map[string]interface{}{
			"resource":  "client_vms",
			"operation": "list",
			"filters":   args["filters"],
		})
	case "create":
		return ResourceOperation(loader, exec, map[string]interface{}{
			"resource":  "client_vms",
			"operation": "create",
			"data":      args,
		})
	case "start", "stop", "restart":
		// These would be custom actions
		id, _ := args["id"].(string)
		if id == "" {
			return "", fmt.Errorf("VM ID required for %s action", action)
		}
		formDef, err := loader.LoadForm("client_vms")
		if err != nil {
			return "", err
		}
		return exec.Action(formDef, id, action, nil)
	case "delete":
		id, _ := args["id"].(string)
		return ResourceOperation(loader, exec, map[string]interface{}{
			"resource":  "client_vms",
			"operation": "delete",
			"id":        id,
		})
	default:
		return "", fmt.Errorf("unknown VM action: %s", action)
	}
}