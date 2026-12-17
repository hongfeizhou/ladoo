package registry

import (
	"fmt"
	"sort"
	"sync"

	"app/odoo"
)

type Registry struct {
	mu          sync.RWMutex
	models      map[string]*odoo.ModelSpec
	viewsByID   map[string]odoo.ViewSpec
	viewsByMod  map[string][]odoo.ViewSpec
	actions     map[string]odoo.ActionSpec
	menus       map[string]odoo.MenuSpec
	accessRules map[string][]odoo.AccessRuleSpec
	recordRules map[string][]odoo.RecordRuleSpec
}

func New() *Registry {
	r := &Registry{}
	r.Reset()
	return r
}

func (r *Registry) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.models = make(map[string]*odoo.ModelSpec)
	r.viewsByID = make(map[string]odoo.ViewSpec)
	r.viewsByMod = make(map[string][]odoo.ViewSpec)
	r.actions = make(map[string]odoo.ActionSpec)
	r.menus = make(map[string]odoo.MenuSpec)
	r.accessRules = make(map[string][]odoo.AccessRuleSpec)
	r.recordRules = make(map[string][]odoo.RecordRuleSpec)
}

func (r *Registry) RegisterModel(spec *odoo.ModelSpec) {
	if spec == nil || spec.Name == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	if existing, ok := r.models[spec.Name]; ok {
		existingFields := existing.FieldMap()
		for _, f := range spec.Fields {
			if _, exists := existingFields[f.Name]; exists {
				for i := range existing.Fields {
					if existing.Fields[i].Name == f.Name {
						existing.Fields[i] = f
						break
					}
				}
			} else {
				existing.Fields = append(existing.Fields, f)
			}
		}
		if len(spec.Workflow) > 0 {
			existing.Workflow = append(existing.Workflow, spec.Workflow...)
		}
		if spec.Hooks != nil {
			if existing.Hooks == nil {
				existing.Hooks = spec.Hooks
			} else {
				if existing.Hooks.Actions == nil {
					existing.Hooks.Actions = make(map[string]odoo.ActionFunc)
				}
				for k, fn := range spec.Hooks.Actions {
					existing.Hooks.Actions[k] = fn
				}
			}
		}
		return
	}

	copied := *spec
	if copied.RecName == "" {
		copied.RecName = "name"
	}
	if copied.Order == "" {
		copied.Order = "id desc"
	}
	copied.Fields = append([]odoo.FieldSpec(nil), spec.Fields...)
	copied.Workflow = append([]odoo.StateAction(nil), spec.Workflow...)
	r.models[copied.Name] = &copied
}

func (r *Registry) RegisterView(view odoo.ViewSpec) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if view.Priority == 0 {
		view.Priority = 16
	}
	if view.InheritID != "" {
		if parent, ok := r.viewsByID[view.InheritID]; ok {
			parent.Arch = mergeViewArch(parent.Arch, view.Arch)
			r.viewsByID[parent.XMLID] = parent
			r.rebuildModelViewsLocked(parent.Model)
			return
		}
	}
	r.viewsByID[view.XMLID] = view
	r.rebuildModelViewsLocked(view.Model)
}

func (r *Registry) rebuildModelViewsLocked(model string) {
	var list []odoo.ViewSpec
	for _, v := range r.viewsByID {
		if v.Model == model {
			list = append(list, v)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Priority == list[j].Priority {
			return list[i].XMLID < list[j].XMLID
		}
		return list[i].Priority < list[j].Priority
	})
	r.viewsByMod[model] = list
}

func mergeViewArch(base, patch map[string]any) map[string]any {
	out := make(map[string]any, len(base))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range patch {
		if baseSlice, ok := toAnySlice(out[k]); ok {
			if patchSlice, ok2 := toAnySlice(v); ok2 {
				merged := make([]any, 0, len(baseSlice)+len(patchSlice))
				merged = append(merged, baseSlice...)
				merged = append(merged, patchSlice...)
				out[k] = merged
				continue
			}
		}
		out[k] = v
	}
	return out
}

func toAnySlice(v any) ([]any, bool) {
	switch s := v.(type) {
	case []any:
		return s, true
	case []string:
		out := make([]any, len(s))
		for i, item := range s {
			out[i] = item
		}
		return out, true
	default:
		return nil, false
	}
}

func (r *Registry) RegisterAction(act odoo.ActionSpec) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.actions[act.XMLID] = act
}

func (r *Registry) RegisterMenu(menu odoo.MenuSpec) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.menus[menu.XMLID] = menu
}

func (r *Registry) RegisterAccessRule(rule odoo.AccessRuleSpec) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.accessRules[rule.Model] = append(r.accessRules[rule.Model], rule)
}

func (r *Registry) RegisterRecordRule(rule odoo.RecordRuleSpec) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.recordRules[rule.Model] = append(r.recordRules[rule.Model], rule)
}

func (r *Registry) GetModel(name string) (*odoo.ModelSpec, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, ok := r.models[name]
	return m, ok
}

func (r *Registry) ListModels() []*odoo.ModelSpec {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*odoo.ModelSpec, 0, len(r.models))
	for _, m := range r.models {
		list = append(list, m)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return list
}

func (r *Registry) GetAction(xmlID string) (odoo.ActionSpec, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.actions[xmlID]
	return a, ok
}

func (r *Registry) ListActions() []odoo.ActionSpec {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]odoo.ActionSpec, 0, len(r.actions))
	for _, a := range r.actions {
		list = append(list, a)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].XMLID < list[j].XMLID })
	return list
}

func (r *Registry) GetAccessRules(model string) []odoo.AccessRuleSpec {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]odoo.AccessRuleSpec(nil), r.accessRules[model]...)
}

func (r *Registry) GetRecordRules(model string) []odoo.RecordRuleSpec {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]odoo.RecordRuleSpec(nil), r.recordRules[model]...)
}

func (r *Registry) ListAllAccessRules() []odoo.AccessRuleSpec {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var list []odoo.AccessRuleSpec
	for _, rules := range r.accessRules {
		list = append(list, rules...)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].XMLID < list[j].XMLID })
	return list
}

func (r *Registry) ListAllRecordRules() []odoo.RecordRuleSpec {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var list []odoo.RecordRuleSpec
	for _, rules := range r.recordRules {
		list = append(list, rules...)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].XMLID < list[j].XMLID })
	return list
}

func (r *Registry) GetViews(env *odoo.Env, modelName string) (map[string]any, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	model, ok := r.models[modelName]
	if !ok {
		return nil, fmt.Errorf("model %q not found in registry", modelName)
	}

	visibleFields := make(map[string]odoo.FieldSpec, len(model.Fields))
	orderedFields := make([]odoo.FieldSpec, 0, len(model.Fields))
	for _, f := range model.Fields {
		if len(f.Groups) > 0 && env != nil && !env.IsSuperuser {
			allowed := false
			for _, g := range f.Groups {
				if env.HasGroup(g) {
					allowed = true
					break
				}
			}
			if !allowed {
				continue
			}
		}
		visibleFields[f.Name] = f
		orderedFields = append(orderedFields, f)
	}

	viewsByType := make(map[odoo.ViewType]odoo.ViewSpec)
	for _, v := range r.viewsByMod[modelName] {
		if _, exists := viewsByType[v.Type]; !exists {
			viewsByType[v.Type] = v
		}
	}

	return map[string]any{
		"model":         model.Name,
		"description":   model.Description,
		"rec_name":      model.RecName,
		"order":         model.Order,
		"multi_company": model.MultiCompany,
		"state_field":   model.StateField,
		"workflow":      model.Workflow,
		"fields":        visibleFields,
		"field_list":    orderedFields,
		"views":         viewsByType,
	}, nil
}

func (r *Registry) GetMenuTree(env *odoo.Env) []*odoo.MenuNode {
	r.mu.RLock()
	defer r.mu.RUnlock()

	nodes := make(map[string]*odoo.MenuNode, len(r.menus))
	for _, m := range r.menus {
		if len(m.Groups) > 0 && env != nil && !env.IsSuperuser {
			allowed := false
			for _, g := range m.Groups {
				if env.HasGroup(g) {
					allowed = true
					break
				}
			}
			if !allowed {
				continue
			}
		}
		nodes[m.XMLID] = &odoo.MenuNode{
			XMLID:        m.XMLID,
			Name:         m.Name,
			ActionXMLID:  m.ActionXMLID,
			Sequence:     m.Sequence,
			Icon:         m.Icon,
			WebIconColor: m.WebIconColor,
		}
	}

	var roots []*odoo.MenuNode
	for _, m := range r.menus {
		node, ok := nodes[m.XMLID]
		if !ok {
			continue
		}
		if m.ParentXMLID == "" {
			roots = append(roots, node)
		} else if parent, ok := nodes[m.ParentXMLID]; ok {
			parent.Children = append(parent.Children, node)
		} else {
			roots = append(roots, node)
		}
	}

	sortMenuNodes(roots)
	return roots
}

func sortMenuNodes(nodes []*odoo.MenuNode) {
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].Sequence == nodes[j].Sequence {
			return nodes[i].XMLID < nodes[j].XMLID
		}
		return nodes[i].Sequence < nodes[j].Sequence
	})
	for _, n := range nodes {
		if len(n.Children) > 0 {
			sortMenuNodes(n.Children)
		}
	}
}
