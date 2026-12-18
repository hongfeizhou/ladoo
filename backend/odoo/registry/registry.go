package registry

import (
	"fmt"
	"log/slog"
	"sort"
	"sync"

	"app/odoo"
	"app/odoo/compute"
)

type Registry struct {
	mu            sync.RWMutex
	models        map[string]*odoo.ModelSpec
	viewsByID     map[string]odoo.ViewSpec
	viewsByMod    map[string][]odoo.ViewSpec
	actions       map[string]odoo.ActionSpec
	menus         map[string]odoo.MenuSpec
	accessRules   map[string][]odoo.AccessRuleSpec
	recordRules   map[string][]odoo.RecordRuleSpec
	computePlans  map[string]*compute.Plan
	crossTriggers map[string][]compute.CrossDep
	translator    func(lang, text string) string
}

func (r *Registry) SetTranslator(fn func(lang, text string) string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.translator = fn
}

func (r *Registry) trLocked(env *odoo.Env, s string) string {
	if r.translator == nil || env == nil || env.Lang == "" || env.Lang == "en_US" || s == "" {
		return s
	}
	return r.translator(env.Lang, s)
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
	r.computePlans = make(map[string]*compute.Plan)
	r.crossTriggers = make(map[string][]compute.CrossDep)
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
				if len(spec.Hooks.Computes) > 0 {
					if existing.Hooks.Computes == nil {
						existing.Hooks.Computes = make(map[string]odoo.ComputeFunc)
					}
					for k, fn := range spec.Hooks.Computes {
						existing.Hooks.Computes[k] = fn
					}
				}
			}
		}
		r.rebuildComputePlanLocked(existing)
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
	r.rebuildComputePlanLocked(&copied)
}

func (r *Registry) rebuildComputePlanLocked(spec *odoo.ModelSpec) {
	plan, err := compute.BuildPlan(spec)
	if err != nil {
		slog.Error("failed to build compute DAG plan", "model", spec.Name, "err", err)
		return
	}
	r.computePlans[spec.Name] = plan

	// Rebuild reverse cross-model trigger index across all plans.
	cross := make(map[string][]compute.CrossDep)
	for _, p := range r.computePlans {
		for _, cd := range p.CrossDeps {
			cross[cd.ChildModel] = append(cross[cd.ChildModel], cd)
		}
	}
	r.crossTriggers = cross
}

func (r *Registry) GetComputePlan(model string) *compute.Plan {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.computePlans[model]
}

func (r *Registry) GetCrossTriggers(childModel string) []compute.CrossDep {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]compute.CrossDep(nil), r.crossTriggers[childModel]...)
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
	return r.GetActionForEnv(nil, xmlID)
}

func (r *Registry) GetActionForEnv(env *odoo.Env, xmlID string) (odoo.ActionSpec, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.actions[xmlID]
	if !ok {
		return a, false
	}
	a.Name = r.trLocked(env, a.Name)
	a.Help = r.trLocked(env, a.Help)
	return a, true
}

func (r *Registry) ListActions() []odoo.ActionSpec {
	return r.ListActionsForEnv(nil)
}

func (r *Registry) ListActionsForEnv(env *odoo.Env) []odoo.ActionSpec {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]odoo.ActionSpec, 0, len(r.actions))
	for _, a := range r.actions {
		a.Name = r.trLocked(env, a.Name)
		a.Help = r.trLocked(env, a.Help)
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
		copied := f
		copied.Label = r.trLocked(env, f.Label)
		copied.Help = r.trLocked(env, f.Help)
		if len(f.Selection) > 0 {
			sels := make([]odoo.SelectionOption, len(f.Selection))
			for i, opt := range f.Selection {
				opt.Label = r.trLocked(env, opt.Label)
				sels[i] = opt
			}
			copied.Selection = sels
		}
		visibleFields[copied.Name] = copied
		orderedFields = append(orderedFields, copied)
	}

	workflow := make([]odoo.StateAction, len(model.Workflow))
	for i, wf := range model.Workflow {
		wf.Label = r.trLocked(env, wf.Label)
		workflow[i] = wf
	}

	viewsByType := make(map[odoo.ViewType]odoo.ViewSpec)
	for _, v := range r.viewsByMod[modelName] {
		if _, exists := viewsByType[v.Type]; !exists {
			cv := v
			cv.Arch = r.translateViewArchLocked(env, v.Arch)
			viewsByType[v.Type] = cv
		}
	}

	return map[string]any{
		"model":         model.Name,
		"description":   r.trLocked(env, model.Description),
		"rec_name":      model.RecName,
		"order":         model.Order,
		"multi_company": model.MultiCompany,
		"state_field":   model.StateField,
		"workflow":      workflow,
		"fields":        visibleFields,
		"field_list":    orderedFields,
		"views":         viewsByType,
	}, nil
}

func (r *Registry) translateViewArchLocked(env *odoo.Env, arch map[string]any) map[string]any {
	if len(arch) == 0 {
		return arch
	}
	out := make(map[string]any, len(arch))
	for k, v := range arch {
		switch k {
		case "groups", "tabs":
			out[k] = r.translateTitledMapSliceLocked(env, v, "title")
		case "filters":
			out[k] = r.translateTitledMapSliceLocked(env, v, "label")
		case "one2many":
			if m, ok := v.(map[string]any); ok {
				cp := make(map[string]any, len(m))
				for mk, mv := range m {
					cp[mk] = mv
				}
				if t, ok := cp["title"].(string); ok {
					cp["title"] = r.trLocked(env, t)
				}
				out[k] = cp
			} else {
				out[k] = v
			}
		default:
			out[k] = v
		}
	}
	return out
}

func (r *Registry) translateTitledMapSliceLocked(env *odoo.Env, raw any, key string) any {
	switch s := raw.(type) {
	case []map[string]any:
		out := make([]map[string]any, len(s))
		for i, item := range s {
			cp := make(map[string]any, len(item))
			for mk, mv := range item {
				cp[mk] = mv
			}
			if txt, ok := cp[key].(string); ok {
				cp[key] = r.trLocked(env, txt)
			}
			out[i] = cp
		}
		return out
	case []any:
		out := make([]any, len(s))
		for i, elem := range s {
			if item, ok := elem.(map[string]any); ok {
				cp := make(map[string]any, len(item))
				for mk, mv := range item {
					cp[mk] = mv
				}
				if txt, ok := cp[key].(string); ok {
					cp[key] = r.trLocked(env, txt)
				}
				out[i] = cp
			} else {
				out[i] = elem
			}
		}
		return out
	default:
		return raw
	}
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
			Name:         r.trLocked(env, m.Name),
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
