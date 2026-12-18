package engine

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"go.laravel.com/db"

	"app/odoo"
	"app/odoo/compute"
	"app/odoo/domain"
	"app/odoo/registry"
	"app/odoo/security"
)

var safeIdentRe = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// Engine executes generic metadata-driven Odoo dataset CRUD, ReadGroup, and workflow calls
// directly over Laravel for Go's database/sql layer (db.From(ctx)) with RBAC ACL & ir.rule enforcement.
type Engine struct {
	registry *registry.Registry
	guard    *security.Guard
}

func New(reg *registry.Registry, guard *security.Guard) *Engine {
	return &Engine{
		registry: reg,
		guard:    guard,
	}
}

func (e *Engine) SearchRead(ctx context.Context, env *odoo.Env, modelName string, params odoo.SearchReadParams) (*odoo.SearchReadResult, error) {
	spec, err := e.requireModel(modelName)
	if err != nil {
		return nil, err
	}
	if err := e.guard.CheckAccess(env, modelName, odoo.OpRead); err != nil {
		return nil, err
	}

	allowed := allowedStoredFields(spec)
	secDomain := e.guard.ComputeRecordRuleDomain(env, modelName, odoo.OpRead, spec.MultiCompany)
	finalDomain := domain.And(params.Domain, secDomain)

	whereSQL, args, err := domain.ToPostgresSQL(finalDomain, allowed, 1)
	if err != nil {
		return nil, fmt.Errorf("invalid domain: %w", err)
	}
	whereClause := buildSoftDeleteWhere(whereSQL)
	conn := db.From(ctx)

	var total int64
	countSQL := fmt.Sprintf(`SELECT COUNT(*) FROM "%s" %s`, spec.TableName, whereClause)
	if err := conn.QueryRowContext(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, err
	}

	plan := e.registry.GetComputePlan(modelName)
	virtualFields, extraCols := plan.VirtualFieldsForRequest(params.Fields)
	reqFields := params.Fields
	if len(reqFields) > 0 && len(extraCols) > 0 {
		reqFields = append(append([]string(nil), reqFields...), extraCols...)
	}

	cols := selectColumns(spec, reqFields)
	orderClause := buildOrderClause(params.Order, spec.Order, allowed)

	limit := params.Limit
	if limit <= 0 || limit > 200 {
		limit = 80
	}
	offset := params.Offset
	if offset < 0 {
		offset = 0
	}

	limitIdx := len(args) + 1
	offsetIdx := len(args) + 2
	querySQL := fmt.Sprintf(
		`SELECT %s FROM "%s" %s %s LIMIT $%d OFFSET $%d`,
		strings.Join(cols, ", "),
		spec.TableName,
		whereClause,
		orderClause,
		limitIdx,
		offsetIdx,
	)
	queryArgs := append(append([]any(nil), args...), limit, offset)

	rows, err := conn.QueryContext(ctx, querySQL, queryArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records, err := scanMapRows(rows, spec.FieldMap())
	if err != nil {
		return nil, err
	}

	if len(virtualFields) > 0 && len(records) > 0 {
		if err := e.evalComputedFields(ctx, env, spec, virtualFields, records); err != nil {
			return nil, fmt.Errorf("compute virtual fields on %s: %w", modelName, err)
		}
	}

	return &odoo.SearchReadResult{
		Records: records,
		Total:   total,
		Offset:  offset,
		Limit:   limit,
	}, nil
}

func (e *Engine) Read(ctx context.Context, env *odoo.Env, modelName string, ids []int64, fields []string) ([]map[string]any, error) {
	if len(ids) == 0 {
		return []map[string]any{}, nil
	}
	idList := make([]any, 0, len(ids))
	for _, id := range ids {
		idList = append(idList, id)
	}
	res, err := e.SearchRead(ctx, env, modelName, odoo.SearchReadParams{
		Domain: []any{[]any{"id", "in", idList}},
		Fields: fields,
		Limit:  len(ids),
	})
	if err != nil {
		return nil, err
	}
	return res.Records, nil
}

func (e *Engine) Create(ctx context.Context, env *odoo.Env, modelName string, vals map[string]any) (int64, error) {
	spec, err := e.requireModel(modelName)
	if err != nil {
		return 0, err
	}
	if err := e.guard.CheckAccess(env, modelName, odoo.OpCreate); err != nil {
		return 0, err
	}

	payload := make(map[string]any, len(vals)+4)
	for k, v := range vals {
		payload[k] = v
	}

	for _, f := range spec.Fields {
		if !f.Store || f.Name == "id" {
			continue
		}
		if _, exists := payload[f.Name]; !exists && f.Default != nil {
			payload[f.Name] = f.Default
		}
	}

	if spec.MultiCompany && env != nil && env.CompanyID > 0 {
		if _, exists := payload["company_id"]; !exists {
			payload["company_id"] = env.CompanyID
		}
	}
	if spec.AuditTrack && env != nil && env.UID > 0 {
		payload["create_uid"] = env.UID
		payload["write_uid"] = env.UID
	}

	if spec.Hooks != nil && spec.Hooks.BeforeCreate != nil {
		if err := spec.Hooks.BeforeCreate(ctx, env, payload); err != nil {
			return 0, err
		}
	}

	// Evaluate stored computed fields in topological DAG order (e.g. price_subtotal -> price_tax -> price_total).
	if plan := e.registry.GetComputePlan(modelName); plan != nil && plan.HasAnyStored {
		var intraStored []odoo.FieldSpec
		for _, cf := range plan.StoredOrder {
			if !hasOnlyCrossDeps(spec.Name, cf) {
				intraStored = append(intraStored, cf)
			}
		}
		if len(intraStored) > 0 {
			if err := e.evalComputedFields(ctx, env, spec, intraStored, []map[string]any{payload}); err != nil {
				return 0, fmt.Errorf("compute stored fields on create %s: %w", modelName, err)
			}
		}
	}

	// Validate required fields AFTER defaults, BeforeCreate hydration, and stored compute fields.
	for _, f := range spec.Fields {
		if !f.Store || f.Name == "id" || !f.Required {
			continue
		}
		v, exists := payload[f.Name]
		if !exists || v == nil || v == "" {
			return 0, fmt.Errorf("required field %q (%s) is missing", f.Name, f.Label)
		}
	}

	allowed := allowedStoredFields(spec)
	fieldMap := spec.FieldMap()
	var cols []string
	var placeholders []string
	var args []any
	argIdx := 1

	for k, v := range payload {
		if k == "id" || k == "created_at" || k == "updated_at" || k == "deleted_at" {
			continue
		}
		if !allowed[k] && !domain.BuiltinColumns[k] {
			continue
		}
		cols = append(cols, fmt.Sprintf(`"%s"`, k))
		if f, ok := fieldMap[k]; ok && f.Type == odoo.FieldJSON {
			b, _ := json.Marshal(v)
			placeholders = append(placeholders, fmt.Sprintf("$%d::jsonb", argIdx))
			args = append(args, string(b))
		} else {
			placeholders = append(placeholders, fmt.Sprintf("$%d", argIdx))
			args = append(args, v)
		}
		argIdx++
	}
	cols = append(cols, `"created_at"`, `"updated_at"`)
	placeholders = append(placeholders, "NOW()", "NOW()")

	insertSQL := fmt.Sprintf(
		`INSERT INTO "%s" (%s) VALUES (%s) RETURNING id`,
		spec.TableName,
		strings.Join(cols, ", "),
		strings.Join(placeholders, ", "),
	)

	var newID int64
	if err := db.From(ctx).QueryRowContext(ctx, insertSQL, args...).Scan(&newID); err != nil {
		return 0, err
	}

	if spec.Hooks != nil && spec.Hooks.AfterCreate != nil {
		if err := spec.Hooks.AfterCreate(ctx, env, newID, payload); err != nil {
			return newID, err
		}
	}

	if err := e.triggerCrossModelRecompute(ctx, env, modelName, []int64{newID}, payload, nil); err != nil {
		return newID, err
	}
	return newID, nil
}

func (e *Engine) Write(ctx context.Context, env *odoo.Env, modelName string, ids []int64, vals map[string]any) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	spec, err := e.requireModel(modelName)
	if err != nil {
		return 0, err
	}
	if err := e.guard.CheckAccess(env, modelName, odoo.OpWrite); err != nil {
		return 0, err
	}

	payload := make(map[string]any, len(vals)+1)
	for k, v := range vals {
		payload[k] = v
	}
	if spec.AuditTrack && env != nil && env.UID > 0 {
		payload["write_uid"] = env.UID
	}

	if spec.Hooks != nil && spec.Hooks.BeforeWrite != nil {
		if err := spec.Hooks.BeforeWrite(ctx, env, ids, payload); err != nil {
			return 0, err
		}
	}

	plan := e.registry.GetComputePlan(modelName)
	triggeredStored, neededCols := plan.TriggeredForChanges(payload)
	multiRowRecompute := false
	if len(triggeredStored) > 0 {
		if len(ids) == 1 {
			if curRow, err := e.fetchRowColsByID(ctx, spec, ids[0], neededCols); err == nil && curRow != nil {
				for k, v := range payload {
					curRow[k] = v
				}
				if err := e.evalComputedFields(ctx, env, spec, triggeredStored, []map[string]any{curRow}); err != nil {
					return 0, fmt.Errorf("compute stored fields on write %s: %w", modelName, err)
				}
				for _, cf := range triggeredStored {
					if val, ok := curRow[cf.Name]; ok {
						payload[cf.Name] = val
					}
				}
			}
		} else {
			multiRowRecompute = true
		}
	}

	allowed := allowedStoredFields(spec)
	fieldMap := spec.FieldMap()
	var sets []string
	var setArgs []any
	argIdx := 1

	for k, v := range payload {
		if k == "id" || k == "created_at" || k == "updated_at" || k == "deleted_at" {
			continue
		}
		if !allowed[k] && !domain.BuiltinColumns[k] {
			continue
		}
		if f, ok := fieldMap[k]; ok && f.Type == odoo.FieldJSON {
			b, _ := json.Marshal(v)
			sets = append(sets, fmt.Sprintf(`"%s" = $%d::jsonb`, k, argIdx))
			setArgs = append(setArgs, string(b))
		} else {
			sets = append(sets, fmt.Sprintf(`"%s" = $%d`, k, argIdx))
			setArgs = append(setArgs, v)
		}
		argIdx++
	}
	if len(sets) == 0 {
		return 0, nil
	}
	sets = append(sets, `"updated_at" = NOW()`)

	idSlice := make([]any, 0, len(ids))
	for _, id := range ids {
		idSlice = append(idSlice, id)
	}
	secDomain := e.guard.ComputeRecordRuleDomain(env, modelName, odoo.OpWrite, spec.MultiCompany)
	finalDomain := domain.And([]any{[]any{"id", "in", idSlice}}, secDomain)
	whereSQL, whereArgs, err := domain.ToPostgresSQL(finalDomain, allowed, argIdx)
	if err != nil {
		return 0, err
	}

	updateSQL := fmt.Sprintf(
		`UPDATE "%s" SET %s %s`,
		spec.TableName,
		strings.Join(sets, ", "),
		buildSoftDeleteWhere(whereSQL),
	)
	allArgs := append(setArgs, whereArgs...)

	res, err := db.From(ctx).ExecContext(ctx, updateSQL, allArgs...)
	if err != nil {
		return 0, err
	}
	affected, _ := res.RowsAffected()

	if multiRowRecompute && len(triggeredStored) > 0 {
		if err := e.recomputeStoredBatch(ctx, env, spec, ids, triggeredStored, neededCols); err != nil {
			return affected, err
		}
	}

	if spec.Hooks != nil && spec.Hooks.AfterWrite != nil {
		if err := spec.Hooks.AfterWrite(ctx, env, ids, payload); err != nil {
			return affected, err
		}
	}

	if err := e.triggerCrossModelRecompute(ctx, env, modelName, ids, payload, nil); err != nil {
		return affected, err
	}
	return affected, nil
}

func (e *Engine) Unlink(ctx context.Context, env *odoo.Env, modelName string, ids []int64) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	spec, err := e.requireModel(modelName)
	if err != nil {
		return 0, err
	}
	if err := e.guard.CheckAccess(env, modelName, odoo.OpUnlink); err != nil {
		return 0, err
	}

	// Capture affected parent IDs for cross-model stored computed fields BEFORE soft-deleting.
	preParents := e.captureCrossParentIDs(ctx, spec, modelName, ids)

	if spec.Hooks != nil && spec.Hooks.BeforeUnlink != nil {
		if err := spec.Hooks.BeforeUnlink(ctx, env, ids); err != nil {
			return 0, err
		}
	}

	allowed := allowedStoredFields(spec)
	idSlice := make([]any, 0, len(ids))
	for _, id := range ids {
		idSlice = append(idSlice, id)
	}
	secDomain := e.guard.ComputeRecordRuleDomain(env, modelName, odoo.OpUnlink, spec.MultiCompany)
	finalDomain := domain.And([]any{[]any{"id", "in", idSlice}}, secDomain)
	whereSQL, whereArgs, err := domain.ToPostgresSQL(finalDomain, allowed, 1)
	if err != nil {
		return 0, err
	}

	deleteSQL := fmt.Sprintf(
		`UPDATE "%s" SET "deleted_at" = NOW(), "updated_at" = NOW() %s`,
		spec.TableName,
		buildSoftDeleteWhere(whereSQL),
	)
	res, err := db.From(ctx).ExecContext(ctx, deleteSQL, whereArgs...)
	if err != nil {
		return 0, err
	}
	affected, _ := res.RowsAffected()
	if len(preParents) > 0 {
		if err := e.triggerCrossModelRecompute(ctx, env, modelName, ids, nil, preParents); err != nil {
			return affected, err
		}
	}
	return affected, nil
}

func (e *Engine) ReadGroup(ctx context.Context, env *odoo.Env, modelName string, userDomain []any, groupBy string, sumField string) (*odoo.ReadGroupResult, error) {
	spec, err := e.requireModel(modelName)
	if err != nil {
		return nil, err
	}
	if err := e.guard.CheckAccess(env, modelName, odoo.OpRead); err != nil {
		return nil, err
	}

	allowed := allowedStoredFields(spec)
	if !allowed[groupBy] && !domain.BuiltinColumns[groupBy] {
		return nil, fmt.Errorf("invalid group_by field %q on model %q", groupBy, modelName)
	}

	secDomain := e.guard.ComputeRecordRuleDomain(env, modelName, odoo.OpRead, spec.MultiCompany)
	finalDomain := domain.And(userDomain, secDomain)
	whereSQL, args, err := domain.ToPostgresSQL(finalDomain, allowed, 1)
	if err != nil {
		return nil, err
	}

	aggSelect := fmt.Sprintf(`"%s" AS group_value, COUNT(*) AS count`, groupBy)
	if sumField != "" && allowed[sumField] {
		aggSelect += fmt.Sprintf(`, COALESCE(SUM("%s"), 0) AS sum_value`, sumField)
	}

	querySQL := fmt.Sprintf(
		`SELECT %s FROM "%s" %s GROUP BY "%s" ORDER BY "%s" ASC`,
		aggSelect,
		spec.TableName,
		buildSoftDeleteWhere(whereSQL),
		groupBy,
		groupBy,
	)

	rows, err := db.From(ctx).QueryContext(ctx, querySQL, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups, err := scanMapRows(rows, nil)
	if err != nil {
		return nil, err
	}
	return &odoo.ReadGroupResult{
		GroupBy: groupBy,
		Groups:  groups,
	}, nil
}

func (e *Engine) CallMethod(ctx context.Context, env *odoo.Env, modelName string, method string, ids []int64, kwargs map[string]any) (any, error) {
	spec, err := e.requireModel(modelName)
	if err != nil {
		return nil, err
	}

	if spec.Hooks != nil && spec.Hooks.Actions != nil {
		if fn, ok := spec.Hooks.Actions[method]; ok {
			return fn(ctx, env, ids, kwargs)
		}
	}

	if spec.StateField != "" {
		for _, wf := range spec.Workflow {
			if wf.Name != method {
				continue
			}
			if len(wf.Groups) > 0 && !env.IsSuperuser {
				ok := false
				for _, g := range wf.Groups {
					if env.HasGroup(g) {
						ok = true
						break
					}
				}
				if !ok {
					return nil, fmt.Errorf("access denied for workflow action %q", method)
				}
			}

			rows, err := e.Read(ctx, env, modelName, ids, []string{"id", spec.StateField})
			if err != nil {
				return nil, err
			}
			if len(rows) == 0 {
				return nil, fmt.Errorf("no accessible records found for workflow action %q", method)
			}
			for _, row := range rows {
				curr := fmt.Sprintf("%v", row[spec.StateField])
				if len(wf.FromStates) > 0 && !containsString(wf.FromStates, curr) {
					return nil, fmt.Errorf("record %v in state %q cannot execute %q", row["id"], curr, method)
				}
			}
			affected, err := e.Write(ctx, env, modelName, ids, map[string]any{
				spec.StateField: wf.ToState,
			})
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"action":   method,
				"to_state": wf.ToState,
				"affected": affected,
			}, nil
		}
	}

	return nil, fmt.Errorf("method %q not found on model %q", method, modelName)
}

func (e *Engine) CreateDynamicModel(ctx context.Context, env *odoo.Env, spec *odoo.ModelSpec) error {
	if env == nil || (!env.IsSuperuser && !env.HasGroup("base.group_system")) {
		return fmt.Errorf("access denied: only System Administrators can create dynamic models")
	}
	if !strings.HasPrefix(spec.Name, "x_") {
		spec.Name = "x_" + spec.Name
	}
	table := strings.ReplaceAll(spec.Name, ".", "_")
	if !safeIdentRe.MatchString(table) {
		return fmt.Errorf("invalid dynamic table name %q", table)
	}
	spec.TableName = table

	var colDefs []string
	colDefs = append(colDefs, `"id" BIGSERIAL PRIMARY KEY`)
	if spec.MultiCompany {
		colDefs = append(colDefs, `"company_id" BIGINT`)
	}
	for _, f := range spec.Fields {
		if !safeIdentRe.MatchString(f.Name) || f.Name == "id" || f.Name == "company_id" {
			continue
		}
		colDefs = append(colDefs, fmt.Sprintf(`"%s" %s`, f.Name, pgColumnType(f.Type)))
	}
	colDefs = append(colDefs,
		`"create_uid" BIGINT`,
		`"write_uid" BIGINT`,
		`"created_at" TIMESTAMPTZ NOT NULL DEFAULT NOW()`,
		`"updated_at" TIMESTAMPTZ NOT NULL DEFAULT NOW()`,
		`"deleted_at" TIMESTAMPTZ`,
	)

	ddl := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS "%s" (%s)`, table, strings.Join(colDefs, ", "))
	if _, err := db.From(ctx).ExecContext(ctx, ddl); err != nil {
		return err
	}

	e.registry.RegisterModel(spec)
	return nil
}

func scanMapRows(rows *sql.Rows, fieldMap map[string]odoo.FieldSpec) ([]map[string]any, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	records := make([]map[string]any, 0)
	for rows.Next() {
		rawVals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range rawVals {
			ptrs[i] = &rawVals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		rec := make(map[string]any, len(cols))
		for i, col := range cols {
			val := rawVals[i]
			if b, ok := val.([]byte); ok {
				if fieldMap != nil && fieldMap[col].Type == odoo.FieldJSON {
					var parsed any
					if json.Unmarshal(b, &parsed) == nil {
						rec[col] = parsed
						continue
					}
				}
				rec[col] = string(b)
			} else {
				rec[col] = val
			}
		}
		records = append(records, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return records, nil
}

func pgColumnType(t odoo.FieldType) string {
	switch t {
	case odoo.FieldInteger, odoo.FieldMany2One:
		return "BIGINT"
	case odoo.FieldFloat, odoo.FieldMonetary:
		return "DOUBLE PRECISION DEFAULT 0"
	case odoo.FieldBoolean:
		return "BOOLEAN DEFAULT FALSE"
	case odoo.FieldDate:
		return "DATE"
	case odoo.FieldDateTime:
		return "TIMESTAMPTZ"
	case odoo.FieldText:
		return "TEXT"
	case odoo.FieldJSON:
		return "JSONB DEFAULT '{}'::jsonb"
	default:
		return "VARCHAR(255)"
	}
}

func (e *Engine) requireModel(name string) (*odoo.ModelSpec, error) {
	spec, ok := e.registry.GetModel(name)
	if !ok {
		return nil, fmt.Errorf("model %q is not registered", name)
	}
	if !safeIdentRe.MatchString(spec.TableName) {
		return nil, fmt.Errorf("unsafe table name %q", spec.TableName)
	}
	return spec, nil
}

func allowedStoredFields(spec *odoo.ModelSpec) map[string]bool {
	m := map[string]bool{"id": true, "created_at": true, "updated_at": true}
	if spec.MultiCompany {
		m["company_id"] = true
	}
	if spec.AuditTrack {
		m["create_uid"] = true
		m["write_uid"] = true
	}
	for _, f := range spec.Fields {
		if f.Store && safeIdentRe.MatchString(f.Name) {
			m[f.Name] = true
		}
	}
	return m
}

func selectColumns(spec *odoo.ModelSpec, requested []string) []string {
	allowed := allowedStoredFields(spec)
	if len(requested) == 0 {
		cols := []string{`"id"`}
		seen := map[string]bool{"id": true}
		for _, f := range spec.Fields {
			if f.Store && !seen[f.Name] && safeIdentRe.MatchString(f.Name) {
				cols = append(cols, fmt.Sprintf(`"%s"`, f.Name))
				seen[f.Name] = true
			}
		}
		if spec.MultiCompany && !seen["company_id"] {
			cols = append(cols, `"company_id"`)
		}
		cols = append(cols, `"created_at"`, `"updated_at"`)
		return cols
	}
	cols := []string{`"id"`}
	seen := map[string]bool{"id": true}
	for _, col := range requested {
		if !seen[col] && allowed[col] {
			cols = append(cols, fmt.Sprintf(`"%s"`, col))
			seen[col] = true
		}
	}
	return cols
}

func buildOrderClause(requested, fallback string, allowed map[string]bool) string {
	raw := strings.TrimSpace(requested)
	if raw == "" {
		raw = strings.TrimSpace(fallback)
	}
	if raw == "" {
		return `ORDER BY "id" DESC`
	}
	parts := strings.Split(raw, ",")
	var clauses []string
	for _, p := range parts {
		tokens := strings.Fields(strings.TrimSpace(p))
		if len(tokens) == 0 {
			continue
		}
		col := tokens[0]
		if !allowed[col] && !domain.BuiltinColumns[col] {
			continue
		}
		dir := "ASC"
		if len(tokens) > 1 && strings.EqualFold(tokens[1], "desc") {
			dir = "DESC"
		}
		clauses = append(clauses, fmt.Sprintf(`"%s" %s`, col, dir))
	}
	if len(clauses) == 0 {
		return `ORDER BY "id" DESC`
	}
	return "ORDER BY " + strings.Join(clauses, ", ")
}

func buildSoftDeleteWhere(whereSQL string) string {
	if strings.TrimSpace(whereSQL) == "" {
		return `WHERE "deleted_at" IS NULL`
	}
	return fmt.Sprintf(`WHERE "deleted_at" IS NULL AND (%s)`, whereSQL)
}

func containsString(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}
