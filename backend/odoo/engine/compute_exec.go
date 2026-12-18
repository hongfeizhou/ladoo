package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"go.laravel.com/db"

	"app/odoo"
	"app/odoo/compute"
)

func hasOnlyCrossDeps(modelName string, f odoo.FieldSpec) bool {
	if len(f.Depends) == 0 {
		return false
	}
	for _, d := range f.Depends {
		if _, ok := compute.ParseCrossDep(modelName, f.Name, d); !ok {
			return false
		}
	}
	return true
}

// evalComputedFields evaluates a topologically ordered list of computed fields across a batch of records.
// Fields sharing the same Go Compute callback name are invoked ONCE per batch to prevent redundant SQL.
func (e *Engine) evalComputedFields(
	ctx context.Context,
	env *odoo.Env,
	spec *odoo.ModelSpec,
	fields []odoo.FieldSpec,
	records []map[string]any,
) error {
	if len(fields) == 0 || len(records) == 0 {
		return nil
	}

	calledFuncs := make(map[string]bool)
	for _, f := range fields {
		if expr := strings.TrimSpace(f.ComputeExpr); expr != "" {
			for _, rec := range records {
				val, err := compute.EvalExpr(expr, rec)
				if err != nil {
					return fmt.Errorf("field %s.%s compute_expr: %w", spec.Name, f.Name, err)
				}
				if f.Type == odoo.FieldInteger {
					rec[f.Name] = int64(val)
				} else {
					rec[f.Name] = val
				}
			}
			continue
		}

		fnName := strings.TrimSpace(f.Compute)
		if fnName == "" || calledFuncs[fnName] {
			continue
		}
		if spec.Hooks == nil || spec.Hooks.Computes == nil {
			continue
		}
		fn, ok := spec.Hooks.Computes[fnName]
		if !ok || fn == nil {
			continue
		}
		if err := fn(ctx, env, records); err != nil {
			return fmt.Errorf("field %s.%s compute(%s): %w", spec.Name, f.Name, fnName, err)
		}
		calledFuncs[fnName] = true
	}
	return nil
}

func (e *Engine) fetchRowColsByID(ctx context.Context, spec *odoo.ModelSpec, id int64, cols []string) (map[string]any, error) {
	allowed := allowedStoredFields(spec)
	sel := []string{`"id"`}
	seen := map[string]bool{"id": true}
	for _, c := range cols {
		if !seen[c] && allowed[c] {
			sel = append(sel, fmt.Sprintf(`"%s"`, c))
			seen[c] = true
		}
	}
	q := fmt.Sprintf(`SELECT %s FROM "%s" WHERE "id" = $1 AND "deleted_at" IS NULL`, strings.Join(sel, ", "), spec.TableName)
	rows, err := db.From(ctx).QueryContext(ctx, q, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	recs, err := scanMapRows(rows, spec.FieldMap())
	if err != nil || len(recs) == 0 {
		return nil, err
	}
	return recs[0], nil
}

func (e *Engine) recomputeStoredBatch(
	ctx context.Context,
	env *odoo.Env,
	spec *odoo.ModelSpec,
	ids []int64,
	fields []odoo.FieldSpec,
	neededCols []string,
) error {
	if len(ids) == 0 || len(fields) == 0 {
		return nil
	}
	allowed := allowedStoredFields(spec)
	sel := []string{`"id"`}
	seen := map[string]bool{"id": true}
	for _, c := range neededCols {
		if !seen[c] && allowed[c] {
			sel = append(sel, fmt.Sprintf(`"%s"`, c))
			seen[c] = true
		}
	}
	for _, cf := range fields {
		if !seen[cf.Name] && allowed[cf.Name] {
			sel = append(sel, fmt.Sprintf(`"%s"`, cf.Name))
			seen[cf.Name] = true
		}
	}

	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}
	q := fmt.Sprintf(
		`SELECT %s FROM "%s" WHERE "id" IN (%s) AND "deleted_at" IS NULL`,
		strings.Join(sel, ", "),
		spec.TableName,
		strings.Join(placeholders, ", "),
	)
	rows, err := db.From(ctx).QueryContext(ctx, q, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	recs, err := scanMapRows(rows, spec.FieldMap())
	if err != nil || len(recs) == 0 {
		return err
	}
	if err := e.evalComputedFields(ctx, env, spec, fields, recs); err != nil {
		return err
	}

	fieldMap := spec.FieldMap()
	conn := db.From(ctx)
	for _, rec := range recs {
		rid := toInt64Val(rec["id"])
		if rid <= 0 {
			continue
		}
		var sets []string
		var uargs []any
		idx := 1
		for _, cf := range fields {
			if !cf.Store || !allowed[cf.Name] {
				continue
			}
			val := rec[cf.Name]
			if fieldMap[cf.Name].Type == odoo.FieldJSON {
				b, _ := json.Marshal(val)
				sets = append(sets, fmt.Sprintf(`"%s" = $%d::jsonb`, cf.Name, idx))
				uargs = append(uargs, string(b))
			} else {
				sets = append(sets, fmt.Sprintf(`"%s" = $%d`, cf.Name, idx))
				uargs = append(uargs, val)
			}
			idx++
		}
		if len(sets) == 0 {
			continue
		}
		sets = append(sets, `"updated_at" = NOW()`)
		uargs = append(uargs, rid)
		upd := fmt.Sprintf(`UPDATE "%s" SET %s WHERE "id" = $%d`, spec.TableName, strings.Join(sets, ", "), idx)
		if _, err := conn.ExecContext(ctx, upd, uargs...); err != nil {
			return err
		}
	}
	return nil
}

type crossParentTarget struct {
	parentModel string
	parentIDs   map[int64]bool
	fields      map[string]bool
}

func (e *Engine) captureCrossParentIDs(
	ctx context.Context,
	childSpec *odoo.ModelSpec,
	childModel string,
	childIDs []int64,
) map[string]*crossParentTarget {
	triggers := e.registry.GetCrossTriggers(childModel)
	if len(triggers) == 0 || len(childIDs) == 0 {
		return nil
	}

	// Group inverse FK columns to query in one pass.
	invCols := make(map[string]bool)
	for _, tr := range triggers {
		if safeIdentRe.MatchString(tr.InverseField) {
			invCols[tr.InverseField] = true
		}
	}
	if len(invCols) == 0 {
		return nil
	}

	sel := make([]string, 0, len(invCols))
	for col := range invCols {
		sel = append(sel, fmt.Sprintf(`"%s"`, col))
	}
	placeholders := make([]string, len(childIDs))
	args := make([]any, len(childIDs))
	for i, id := range childIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}
	q := fmt.Sprintf(
		`SELECT %s FROM "%s" WHERE "id" IN (%s) AND "deleted_at" IS NULL`,
		strings.Join(sel, ", "),
		childSpec.TableName,
		strings.Join(placeholders, ", "),
	)
	rows, err := db.From(ctx).QueryContext(ctx, q, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	recs, err := scanMapRows(rows, nil)
	if err != nil || len(recs) == 0 {
		return nil
	}

	targets := make(map[string]*crossParentTarget)
	for _, tr := range triggers {
		for _, rec := range recs {
			pid := toInt64Val(rec[tr.InverseField])
			if pid <= 0 {
				continue
			}
			tgt, ok := targets[tr.ParentModel]
			if !ok {
				tgt = &crossParentTarget{
					parentModel: tr.ParentModel,
					parentIDs:   make(map[int64]bool),
					fields:      make(map[string]bool),
				}
				targets[tr.ParentModel] = tgt
			}
			tgt.parentIDs[pid] = true
			tgt.fields[tr.ParentField] = true
		}
	}
	return targets
}

// triggerCrossModelRecompute automatically recomputes stored computed fields on parent models
// that declared a cross-model Depends like "sale.order.line:order_id.price_total".
func (e *Engine) triggerCrossModelRecompute(
	ctx context.Context,
	env *odoo.Env,
	childModel string,
	childIDs []int64,
	changedVals map[string]any,
	preCaptured map[string]*crossParentTarget,
) error {
	triggers := e.registry.GetCrossTriggers(childModel)
	if len(triggers) == 0 {
		return nil
	}

	targets := preCaptured
	if targets == nil {
		// Filter triggers to those whose ChildField (or InverseField) was touched (or all on Create).
		var active []compute.CrossDep
		for _, tr := range triggers {
			if changedVals == nil {
				active = append(active, tr)
				continue
			}
			if _, ok := changedVals[tr.ChildField]; ok {
				active = append(active, tr)
				continue
			}
			if _, ok := changedVals[tr.InverseField]; ok {
				active = append(active, tr)
			}
		}
		if len(active) == 0 {
			return nil
		}
		childSpec, err := e.requireModel(childModel)
		if err != nil {
			return nil
		}
		targets = e.captureCrossParentIDs(ctx, childSpec, childModel, childIDs)
	}

	for _, tgt := range targets {
		if len(tgt.parentIDs) == 0 {
			continue
		}
		parentSpec, ok := e.registry.GetModel(tgt.parentModel)
		if !ok {
			continue
		}
		parentPlan := e.registry.GetComputePlan(tgt.parentModel)
		if parentPlan == nil || !parentPlan.HasAnyStored {
			continue
		}
		var parentFields []odoo.FieldSpec
		for _, cf := range parentPlan.StoredOrder {
			if tgt.fields[cf.Name] {
				parentFields = append(parentFields, cf)
			}
		}
		if len(parentFields) == 0 {
			continue
		}
		pids := make([]int64, 0, len(tgt.parentIDs))
		for id := range tgt.parentIDs {
			pids = append(pids, id)
		}
		if err := e.recomputeStoredBatch(ctx, env, parentSpec, pids, parentFields, nil); err != nil {
			return err
		}
	}
	return nil
}

func toInt64Val(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case int32:
		return int64(n)
	case float64:
		return int64(n)
	default:
		return 0
	}
}
