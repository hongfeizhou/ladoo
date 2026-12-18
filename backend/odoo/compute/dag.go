package compute

import (
	"fmt"
	"sort"
	"strings"

	"app/odoo"
)

// CrossDep represents a cross-model dependency declared on a parent model's stored computed field.
// Syntax in FieldSpec.Depends: "<child_model>:<inverse_fk>.<child_field>"
// Example on sale.order: "sale.order.line:order_id.price_total"
type CrossDep struct {
	ParentModel  string
	ParentField  string
	ChildModel   string
	InverseField string
	ChildField   string
}

// Plan is a statically compiled dependency graph for a single ModelSpec,
// built once at Registry.RegisterModel time (zero per-request reflection).
type Plan struct {
	Model         string
	StoredOrder   []odoo.FieldSpec            // topologically sorted stored computed fields
	NonStored     []odoo.FieldSpec            // non-stored computed fields evaluated on read
	StoredDeps    map[string][]string         // computed field -> all intra-model stored deps needed
	DepTriggers   map[string][]odoo.FieldSpec // changed field -> topologically sorted stored computed fields to recompute
	CrossDeps     []CrossDep                  // cross-model deps declared by this model
	HasAnyStored  bool
	HasAnyVirtual bool
}

// IsComputed returns true if the field defines either a Go Compute callback or declarative ComputeExpr.
func IsComputed(f odoo.FieldSpec) bool {
	return strings.TrimSpace(f.Compute) != "" || strings.TrimSpace(f.ComputeExpr) != ""
}

// ParseCrossDep parses "<child_model>:<inverse_fk>.<child_field>".
func ParseCrossDep(parentModel, parentField, raw string) (CrossDep, bool) {
	colon := strings.IndexByte(raw, ':')
	if colon <= 0 {
		return CrossDep{}, false
	}
	childModel := strings.TrimSpace(raw[:colon])
	rest := strings.TrimSpace(raw[colon+1:])
	dot := strings.IndexByte(rest, '.')
	if dot <= 0 || dot >= len(rest)-1 {
		return CrossDep{}, false
	}
	return CrossDep{
		ParentModel:  parentModel,
		ParentField:  parentField,
		ChildModel:   childModel,
		InverseField: strings.TrimSpace(rest[:dot]),
		ChildField:   strings.TrimSpace(rest[dot+1:]),
	}, true
}

// BuildPlan compiles the static intra-model DAG and cross-model trigger descriptors for a ModelSpec.
func BuildPlan(spec *odoo.ModelSpec) (*Plan, error) {
	p := &Plan{
		Model:       spec.Name,
		StoredDeps:  make(map[string][]string),
		DepTriggers: make(map[string][]odoo.FieldSpec),
	}

	storedMap := make(map[string]odoo.FieldSpec)
	var storedNames []string

	for _, f := range spec.Fields {
		if !IsComputed(f) {
			continue
		}
		if f.Store {
			storedMap[f.Name] = f
			storedNames = append(storedNames, f.Name)
		} else {
			p.NonStored = append(p.NonStored, f)
		}
		for _, dep := range f.Depends {
			if cd, ok := ParseCrossDep(spec.Name, f.Name, dep); ok {
				p.CrossDeps = append(p.CrossDeps, cd)
			}
		}
	}

	if len(storedNames) > 0 {
		// Kahn topological sort among stored computed fields based on intra-model Depends.
		inDegree := make(map[string]int, len(storedNames))
		edges := make(map[string][]string, len(storedNames))
		for _, name := range storedNames {
			inDegree[name] = 0
		}
		for _, name := range storedNames {
			f := storedMap[name]
			var localDeps []string
			for _, dep := range f.Depends {
				if _, isCross := ParseCrossDep(spec.Name, name, dep); isCross {
					continue
				}
				localDeps = append(localDeps, dep)
				if _, isStoredComputed := storedMap[dep]; isStoredComputed && dep != name {
					edges[dep] = append(edges[dep], name)
					inDegree[name]++
				}
			}
			p.StoredDeps[name] = localDeps
		}

		var queue []string
		for _, name := range storedNames {
			if inDegree[name] == 0 {
				queue = append(queue, name)
			}
		}
		sort.Strings(queue)

		var order []odoo.FieldSpec
		for len(queue) > 0 {
			curr := queue[0]
			queue = queue[1:]
			order = append(order, storedMap[curr])
			nexts := edges[curr]
			sort.Strings(nexts)
			for _, nxt := range nexts {
				inDegree[nxt]--
				if inDegree[nxt] == 0 {
					queue = append(queue, nxt)
				}
			}
		}
		if len(order) != len(storedNames) {
			return nil, fmt.Errorf("model %q: cyclic computed field dependency detected", spec.Name)
		}
		p.StoredOrder = order

		// Build transitive trigger map: for each trigger field (direct or indirect),
		// record the ordered list of stored computed fields that must recompute.
		for idx, cf := range p.StoredOrder {
			// Gather all direct & transitive local triggers for cf.
			visited := make(map[string]bool)
			var walk func(fname string)
			walk = func(fname string) {
				for _, dep := range p.StoredDeps[fname] {
					if visited[dep] {
						continue
					}
					visited[dep] = true
					if _, isCF := storedMap[dep]; isCF {
						walk(dep)
					}
				}
			}
			walk(cf.Name)
			for trigger := range visited {
				p.DepTriggers[trigger] = append(p.DepTriggers[trigger], p.StoredOrder[idx])
			}
		}
	}

	p.HasAnyStored = len(p.StoredOrder) > 0
	p.HasAnyVirtual = len(p.NonStored) > 0
	return p, nil
}

// TriggeredForChanges returns the deduplicated, topologically sorted stored computed fields
// affected by the given modified field keys, plus the union of input columns needed to evaluate them.
func (p *Plan) TriggeredForChanges(changedKeys map[string]any) ([]odoo.FieldSpec, []string) {
	if p == nil || !p.HasAnyStored {
		return nil, nil
	}
	triggered := make(map[string]bool)
	for k := range changedKeys {
		for _, cf := range p.DepTriggers[k] {
			triggered[cf.Name] = true
		}
	}
	if len(triggered) == 0 {
		return nil, nil
	}

	var ordered []odoo.FieldSpec
	neededSet := make(map[string]bool)
	for _, cf := range p.StoredOrder {
		if !triggered[cf.Name] {
			continue
		}
		ordered = append(ordered, cf)
		for _, dep := range p.StoredDeps[cf.Name] {
			neededSet[dep] = true
		}
	}
	needed := make([]string, 0, len(neededSet))
	for col := range neededSet {
		needed = append(needed, col)
	}
	sort.Strings(needed)
	return ordered, needed
}

// VirtualFieldsForRequest returns the non-stored computed fields requested by a SearchRead/Read call,
// and any extra stored dependency columns that must be included in the SQL SELECT.
func (p *Plan) VirtualFieldsForRequest(requested []string) ([]odoo.FieldSpec, []string) {
	if p == nil || !p.HasAnyVirtual {
		return nil, nil
	}
	reqSet := make(map[string]bool, len(requested))
	for _, r := range requested {
		reqSet[r] = true
	}

	var active []odoo.FieldSpec
	extraColsSet := make(map[string]bool)
	for _, vf := range p.NonStored {
		if len(requested) > 0 && !reqSet[vf.Name] {
			continue
		}
		active = append(active, vf)
		for _, dep := range vf.Depends {
			if _, isCross := ParseCrossDep(p.Model, vf.Name, dep); !isCross {
				extraColsSet[dep] = true
			}
		}
	}
	extraCols := make([]string, 0, len(extraColsSet))
	for c := range extraColsSet {
		extraCols = append(extraCols, c)
	}
	sort.Strings(extraCols)
	return active, extraCols
}
