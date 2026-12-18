package odoo

import "context"

type Operation string

const (
	OpRead   Operation = "read"
	OpWrite  Operation = "write"
	OpCreate Operation = "create"
	OpUnlink Operation = "unlink"
)

type Env struct {
	Ctx               context.Context
	UID               int64
	UserLogin         string
	UserName          string
	IsSuperuser       bool
	CompanyID         int64
	AllowedCompanyIDs []int64
	GroupIDs          []int64
	GroupXMLIDs       []string
	Lang              string
}

func (e *Env) HasGroup(xmlID string) bool {
	if e == nil {
		return false
	}
	if e.IsSuperuser {
		return true
	}
	for _, g := range e.GroupXMLIDs {
		if g == xmlID {
			return true
		}
	}
	return false
}

type FieldType string

const (
	FieldChar      FieldType = "char"
	FieldText      FieldType = "text"
	FieldInteger   FieldType = "integer"
	FieldFloat     FieldType = "float"
	FieldMonetary  FieldType = "monetary"
	FieldBoolean   FieldType = "boolean"
	FieldDate      FieldType = "date"
	FieldDateTime  FieldType = "datetime"
	FieldSelection FieldType = "selection"
	FieldMany2One  FieldType = "many2one"
	FieldOne2Many  FieldType = "one2many"
	FieldMany2Many FieldType = "many2many"
	FieldJSON      FieldType = "json"
)

type SelectionOption struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Color string `json:"color,omitempty"`
}

type FieldSpec struct {
	Name        string            `json:"name"`
	Label       string            `json:"label"`
	Type        FieldType         `json:"type"`
	Required    bool              `json:"required,omitempty"`
	Readonly    bool              `json:"readonly,omitempty"`
	Store       bool              `json:"store"`
	Default     any               `json:"default,omitempty"`
	Help        string            `json:"help,omitempty"`
	Relation    string            `json:"relation,omitempty"`
	Selection   []SelectionOption `json:"selection,omitempty"`
	Widget      string            `json:"widget,omitempty"`
	Groups      []string          `json:"groups,omitempty"`
	Sortable    bool              `json:"sortable,omitempty"`
	Searchable  bool              `json:"searchable,omitempty"`
	Depends     []string          `json:"depends,omitempty"`
	Compute     string            `json:"compute,omitempty"`
	ComputeExpr string            `json:"compute_expr,omitempty"`
}

type StateAction struct {
	Name       string   `json:"name"`
	Label      string   `json:"label"`
	FromStates []string `json:"from_states"`
	ToState    string   `json:"to_state"`
	Style      string   `json:"style,omitempty"`
	Groups     []string `json:"groups,omitempty"`
}

type ActionFunc func(ctx context.Context, env *Env, ids []int64, kwargs map[string]any) (any, error)

// ComputeFunc computes one or more fields across a batch of records (eliminating N+1 queries).
type ComputeFunc func(ctx context.Context, env *Env, records []map[string]any) error

type ModelHooks struct {
	BeforeCreate func(ctx context.Context, env *Env, vals map[string]any) error
	AfterCreate  func(ctx context.Context, env *Env, id int64, vals map[string]any) error
	BeforeWrite  func(ctx context.Context, env *Env, ids []int64, vals map[string]any) error
	AfterWrite   func(ctx context.Context, env *Env, ids []int64, vals map[string]any) error
	BeforeUnlink func(ctx context.Context, env *Env, ids []int64) error
	Actions      map[string]ActionFunc
	Computes     map[string]ComputeFunc
}

type ModelSpec struct {
	Name         string        `json:"name"`
	TableName    string        `json:"table_name"`
	Description  string        `json:"description"`
	Module       string        `json:"module"`
	RecName      string        `json:"rec_name"`
	Order        string        `json:"order"`
	MultiCompany bool          `json:"multi_company"`
	AuditTrack   bool          `json:"audit_track"`
	StateField   string        `json:"state_field,omitempty"`
	Fields       []FieldSpec   `json:"fields"`
	Workflow     []StateAction `json:"workflow,omitempty"`
	Hooks        *ModelHooks   `json:"-"`
}

func (m *ModelSpec) FieldMap() map[string]FieldSpec {
	res := make(map[string]FieldSpec, len(m.Fields))
	for _, f := range m.Fields {
		res[f.Name] = f
	}
	return res
}

type ViewType string

const (
	ViewList   ViewType = "list"
	ViewForm   ViewType = "form"
	ViewKanban ViewType = "kanban"
	ViewSearch ViewType = "search"
)

type ViewSpec struct {
	XMLID     string         `json:"xml_id"`
	Name      string         `json:"name"`
	Model     string         `json:"model"`
	Type      ViewType       `json:"type"`
	Priority  int            `json:"priority"`
	InheritID string         `json:"inherit_id,omitempty"`
	Module    string         `json:"module,omitempty"`
	Arch      map[string]any `json:"arch"`
}

type MenuSpec struct {
	XMLID        string   `json:"xml_id"`
	Name         string   `json:"name"`
	ParentXMLID  string   `json:"parent_xml_id,omitempty"`
	ActionXMLID  string   `json:"action_xml_id,omitempty"`
	Sequence     int      `json:"sequence"`
	Icon         string   `json:"icon,omitempty"`
	WebIconColor string   `json:"web_icon_color,omitempty"`
	Module       string   `json:"module,omitempty"`
	Groups       []string `json:"groups,omitempty"`
}

type ActionSpec struct {
	XMLID     string         `json:"xml_id"`
	Name      string         `json:"name"`
	ResModel  string         `json:"res_model"`
	ViewModes []ViewType     `json:"view_modes"`
	ClientTag string         `json:"client_tag,omitempty"`
	Domain    []any          `json:"domain,omitempty"`
	Context   map[string]any `json:"context,omitempty"`
	Help      string         `json:"help,omitempty"`
	Module    string         `json:"module,omitempty"`
}

type AccessRuleSpec struct {
	XMLID      string `json:"xml_id"`
	Name       string `json:"name"`
	Model      string `json:"model"`
	GroupXMLID string `json:"group_xml_id"`
	PermRead   bool   `json:"perm_read"`
	PermWrite  bool   `json:"perm_write"`
	PermCreate bool   `json:"perm_create"`
	PermUnlink bool   `json:"perm_unlink"`
	Module     string `json:"module,omitempty"`
}

type RecordRuleSpec struct {
	XMLID       string `json:"xml_id"`
	Name        string `json:"name"`
	Model       string `json:"model"`
	GroupXMLID  string `json:"group_xml_id,omitempty"`
	Global      bool   `json:"global"`
	DomainForce []any  `json:"domain_force"`
	PermRead    bool   `json:"perm_read"`
	PermWrite   bool   `json:"perm_write"`
	PermCreate  bool   `json:"perm_create"`
	PermUnlink  bool   `json:"perm_unlink"`
	Module      string `json:"module,omitempty"`
}

type Manifest struct {
	Name        string   `json:"name"`
	Title       string   `json:"title"`
	Version     string   `json:"version"`
	Category    string   `json:"category"`
	Source      string   `json:"source"` // official | community
	Tags        []string `json:"tags"`
	Summary     string   `json:"summary"`
	Description string   `json:"description"`
	Author      string   `json:"author"`
	Depends     []string `json:"depends"`
	AutoInstall bool     `json:"auto_install"`
	Application bool     `json:"application"`
	Icon        string   `json:"icon"`
	Color       string   `json:"color"`
}

type Addon interface {
	Manifest() Manifest
	Models() []*ModelSpec
	Views() []ViewSpec
	Menus() []MenuSpec
	Actions() []ActionSpec
	AccessRules() []AccessRuleSpec
	RecordRules() []RecordRuleSpec
	SeedData(ctx context.Context, env *Env) error
}

type MenuNode struct {
	XMLID        string      `json:"xml_id"`
	Name         string      `json:"name"`
	ActionXMLID  string      `json:"action_xml_id,omitempty"`
	Sequence     int         `json:"sequence"`
	Icon         string      `json:"icon,omitempty"`
	WebIconColor string      `json:"web_icon_color,omitempty"`
	Children     []*MenuNode `json:"children,omitempty"`
}

type SearchReadParams struct {
	Domain []any    `json:"domain"`
	Fields []string `json:"fields"`
	Offset int      `json:"offset"`
	Limit  int      `json:"limit"`
	Order  string   `json:"order"`
}

type SearchReadResult struct {
	Records []map[string]any `json:"records"`
	Total   int64            `json:"total"`
	Offset  int              `json:"offset"`
	Limit   int              `json:"limit"`
}

type ReadGroupResult struct {
	GroupBy string           `json:"group_by"`
	Groups  []map[string]any `json:"groups"`
}
