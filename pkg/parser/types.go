package parser

// FormDefinition represents the complete JSON form definition
type FormDefinition struct {
	Form         FormInfo              `json:"form"`
	Item         ItemInfo              `json:"item"`
	Templates    TemplateInfo          `json:"templates"`
	URLs         URLInfo               `json:"urls"`
	Model        ModelInfo             `json:"model"`
	FilterFields map[string]Field      `json:"filter_fields"`
	ListFields   map[string]Field      `json:"list_fields"`
	EditFields   map[string]Field      `json:"edit_fields"`
	ViewFields   map[string]Field      `json:"view_fields"`
	Actions      interface{}           `json:"actions"` // Can be map[string]Action or []Action
	QuickFields  map[string]QuickField `json:"quick_fields"`
	FormPage     int                   `json:"form_page"`
	FormLimit    int                   `json:"form_limit"`
	Order        string                `json:"order"`
	Poll         int                   `json:"poll,omitempty"`
}

// FormInfo contains basic form information
type FormInfo struct {
	Code    string `json:"code"`
	Title   string `json:"title"`
	TitleBg string `json:"title_bg"`
}

// ItemInfo contains item information
type ItemInfo struct {
	Code    string `json:"code"`
	Title   string `json:"title"`
	TitleBg string `json:"title_bg"`
}

// TemplateInfo contains template information
type TemplateInfo struct {
	Form       string `json:"form"`
	Item       string `json:"item"`
	ItemEdit   string `json:"item_edit"`
	ItemUpdate string `json:"item_update,omitempty"`
	ItemView   string `json:"item_view"`
}

// URLInfo contains URL information
type URLInfo struct {
	Base string `json:"base"`
}

// ModelInfo contains model information
type ModelInfo struct {
	ModelName    string   `json:"model_name"`
	UserModel    string   `json:"user_model"`
	ForeignKey   string   `json:"foreign_key"`
	Service      string   `json:"service"`
	UUID         int      `json:"uuid"`
	SourceDomain int      `json:"source_domain"`
	ExportID     string   `json:"export_id"`
	ExportFields []string `json:"export_fields"`
}

// Field represents a form field
type Field struct {
	Code                  string                 `json:"code"`
	Title                 string                 `json:"title"`
	TitleBg               string                 `json:"title_bg"`
	Type                  string                 `json:"type"`
	Validation            string                 `json:"validation,omitempty"`
	InitFunction          string                 `json:"init_function,omitempty"`
	InitHelper            string                 `json:"init_helper,omitempty"`
	DependentCode         string                 `json:"dependent_code,omitempty"`
	DependentFunction     string                 `json:"dependent_function,omitempty"`
	DependentHelper       string                 `json:"dependent_helper,omitempty"`
	DependentCode2        string                 `json:"dependent_code2,omitempty"`
	DependentFunction2    string                 `json:"dependent_function2,omitempty"`
	DependentHelper2      string                 `json:"dependent_helper2,omitempty"`
	DependentCode2Alt     string                 `json:"dependent_code_2,omitempty"`
	DependentFunction2Alt string                 `json:"dependent_function_2,omitempty"`
	DependentHelper2Alt   string                 `json:"dependent_helper_2,omitempty"`
	DefaultCode           string                 `json:"default_code,omitempty"`
	DefaultValue          interface{}            `json:"default_value,omitempty"`
	EditType              string                 `json:"edit_type,omitempty"`
	EditCode              string                 `json:"edit_code,omitempty"`
	MasterCode            string                 `json:"master_code,omitempty"`
	Glyphicon             string                 `json:"glyphicon,omitempty"`
	Class                 string                 `json:"class,omitempty"`
	Group                 string                 `json:"group,omitempty"`
	Value                 interface{}            `json:"value,omitempty"`
	Map                   map[string]interface{} `json:"map,omitempty"`
	Model                 string                 `json:"model,omitempty"`
	Permission            string                 `json:"permission,omitempty"`
	Relation              string                 `json:"relation,omitempty"`
	RelationCode          string                 `json:"relation_code,omitempty"`
	DependentCode3        string                 `json:"dependent_code_3,omitempty"`
	DependentFunction3    string                 `json:"dependent_function_3,omitempty"`
	DependentHelper3      string                 `json:"dependent_helper_3,omitempty"`
	DependentDefaultCode  string                 `json:"dependent_default_code,omitempty"`
	CreateOnly            int                    `json:"create_only,omitempty"`
}

// Action represents an action definition
type Action struct {
	Code          string           `json:"code"`
	Title         string           `json:"title"`
	TitleBg       string           `json:"title_bg"`
	Type          string           `json:"type"`
	FormCode      string           `json:"form_code,omitempty"`
	FilterFields  []FilterField    `json:"filter_fields,omitempty"`
	APIFunction   string           `json:"api_function,omitempty"`
	ConfirmString string           `json:"confirm_string,omitempty"`
	ActionFields  map[string]Field `json:"action_fields,omitempty"`
}

// FilterField represents a filter field in an action
type FilterField struct {
	Code       string `json:"code"`
	SourceCode string `json:"source_code"`
	Type       string `json:"type"`
}

// QuickField represents a quick field definition
type QuickField struct {
	Code           string      `json:"code"`
	DefaultValue   interface{} `json:"default_value"`
	Required       bool        `json:"required"`
	DefaultCode    string      `json:"default_code,omitempty"`
	DefaultTitle   string      `json:"default_title,omitempty"`
	DefaultTitleBg string      `json:"default_title_bg,omitempty"`
}
