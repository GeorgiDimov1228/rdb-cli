package fields

import (
	"sort"

	"rdb-cli/pkg/parser"
)

// ActionInfo represents structured action information
type ActionInfo struct {
	Code          string
	Title         string
	Type          string
	RequiresConfirm bool
	ConfirmString   string
	IsImmediate     bool
	HasFields       bool
	FieldCount      int
}

// GetActionInfos returns structured information about all actions
func GetActionInfos(formDef *parser.FormDefinition) []ActionInfo {
	actions := formDef.GetActions()
	if len(actions) == 0 {
		return nil
	}
	
	var actionInfos []ActionInfo
	
	// Sort actions alphabetically
	actionCodes := make([]string, 0, len(actions))
	for actionCode := range actions {
		actionCodes = append(actionCodes, actionCode)
	}
	sort.Strings(actionCodes)
	
	for _, actionCode := range actionCodes {
		action := actions[actionCode]
		
		// Skip form-type actions in documentation
		if action.Type == "form" {
			continue
		}
		
		actionInfo := ActionInfo{
			Code:            actionCode,
			Title:           action.Title,
			Type:            action.Type,
			RequiresConfirm: action.Type == "confirm_api" && action.ConfirmString != "",
			ConfirmString:   action.ConfirmString,
			IsImmediate:     action.Type == "api",
			HasFields:       len(action.ActionFields) > 0,
			FieldCount:      len(action.ActionFields),
		}
		
		actionInfos = append(actionInfos, actionInfo)
	}
	
	return actionInfos
}

// GetActionConfirmationText returns appropriate confirmation text for an action
func GetActionConfirmationText(action ActionInfo) string {
	if action.RequiresConfirm {
		return "(requires typing '" + action.ConfirmString + "' to confirm)"
	}
	if action.IsImmediate {
		return "(immediate action)"
	}
	return ""
}