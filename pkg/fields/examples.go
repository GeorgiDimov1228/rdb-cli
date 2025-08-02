package fields

import (
	"strings"

	"rdb-cli/pkg/parser"
)

// GenerateExampleValue creates contextual example values for create command examples
func GenerateExampleValue(code string, field parser.Field) string {
	switch field.Type {
	case "text", "textarea":
		return GenerateTextExample(code, field)
	case "select", "dependentselect":
		return GenerateSelectExample(code, field)
	case "checkbox":
		return "" // Checkbox fields don't need values in CLI examples
	default:
		return "example-value"
	}
}


// GenerateTextExample creates contextual text examples based on field names
func GenerateTextExample(code string, field parser.Field) string {
	switch {
	case strings.Contains(code, "hostname"):
		return "server-01"
	default:
		return "example-value"
	}
}

// GenerateSelectExample creates select field examples - used for create command examples
func GenerateSelectExample(code string, field parser.Field) string {
	// client_vm specific ID examples (from actual working command)
	switch {
	case strings.Contains(code, "product_id"):
		return "302"
	case strings.Contains(code, "ssh_key_id"):
		return "3406"
	case strings.Contains(code, "vm_image_id"):
		return "1"
	case strings.Contains(code, "dc_id"):
		return "1"
	case strings.Contains(code, "cloud_provider_id"):
		return "121"
	case strings.Contains(code, "cloud_region_id"):
		return "631"
	case strings.Contains(code, "vpc_id"):
		return "2"
	case strings.Contains(code, "net0_id"):
		return "678"
	case strings.Contains(code, "net1_id"):
		return "679"
	case strings.Contains(code, "net2_id"):
		return "680"
	case strings.Contains(code, "vm_group_id"):
		return "45"
	case strings.Contains(code, "product_group_id"):
		return "32"
	case strings.Contains(code, "key_pair_id"):
		return "892"
	case strings.Contains(code, "queue_id"):
		return "15"
	case strings.Contains(code, "_id"):
		return "123"
	default:
		return "1"
	}
}

