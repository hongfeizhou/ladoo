package module

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/odoo"
)

var safeSQLIdentRe = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// DeclarativeBundle mirrors the JSON structure of a zero-code addon's manifest.json.
type DeclarativeBundle struct {
	Manifest     odoo.Manifest                  `json:"manifest"`
	Models       []*odoo.ModelSpec              `json:"models,omitempty"`
	Views        []odoo.ViewSpec                `json:"views,omitempty"`
	Actions      []odoo.ActionSpec              `json:"actions,omitempty"`
	Menus        []odoo.MenuSpec                `json:"menus,omitempty"`
	AccessRules  []odoo.AccessRuleSpec          `json:"access_rules,omitempty"`
	RecordRules  []odoo.RecordRuleSpec          `json:"record_rules,omitempty"`
	SeedRecords  map[string][]map[string]any    `json:"seed_records,omitempty"`
	Translations map[string]map[string]string   `json:"translations,omitempty"`
}

// DeclarativeAddon adapts a disk-loaded manifest.json into an odoo.Addon plugin.
type DeclarativeAddon struct {
	bundle DeclarativeBundle
	dir    string
}

func (a *DeclarativeAddon) Manifest() odoo.Manifest           { return a.bundle.Manifest }
func (a *DeclarativeAddon) Models() []*odoo.ModelSpec         { return a.bundle.Models }
func (a *DeclarativeAddon) Views() []odoo.ViewSpec            { return a.bundle.Views }
func (a *DeclarativeAddon) Menus() []odoo.MenuSpec            { return a.bundle.Menus }
func (a *DeclarativeAddon) Actions() []odoo.ActionSpec        { return a.bundle.Actions }
func (a *DeclarativeAddon) AccessRules() []odoo.AccessRuleSpec { return a.bundle.AccessRules }
func (a *DeclarativeAddon) RecordRules() []odoo.RecordRuleSpec         { return a.bundle.RecordRules }
func (a *DeclarativeAddon) InlineTranslations() map[string]map[string]string { return a.bundle.Translations }

// SeedData ensures PostgreSQL tables/columns exist for all models declared in manifest.json
// and optionally inserts initial seed_records if a newly created table is empty.
func (a *DeclarativeAddon) SeedData(ctx context.Context, env *odoo.Env) error {
	for _, spec := range a.bundle.Models {
		if spec == nil {
			continue
		}
		table := spec.TableName
		if table == "" {
			table = strings.ReplaceAll(spec.Name, ".", "_")
			spec.TableName = table
		}
		if !safeSQLIdentRe.MatchString(table) {
			return fmt.Errorf("declarative addon %q: unsafe table name %q", a.bundle.Manifest.Name, table)
		}

		exists, err := schema.HasTable(ctx, table)
		if err != nil {
			return err
		}
		if !exists {
			if err := createDeclarativeTable(ctx, spec); err != nil {
				return err
			}
		} else {
			if err := extendDeclarativeTable(ctx, spec); err != nil {
				return err
			}
		}

		// Seed initial records if declared and table is currently empty.
		if seedRows, ok := a.bundle.SeedRecords[spec.Name]; ok && len(seedRows) > 0 {
			count, _ := db.SelectOne[int64](ctx, fmt.Sprintf(`SELECT COUNT(*) FROM "%s"`, table))
			if count == 0 {
				if err := insertSeedRows(ctx, spec, seedRows); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// LoadDeclarativeDir scans a directory (e.g. ./extra_addons) for immediate child folders
// containing manifest.json and parses them into DeclarativeAddon plugins.
func LoadDeclarativeDir(rootDir string) ([]odoo.Addon, error) {
	entries, err := os.ReadDir(rootDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var loaded []odoo.Addon
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		manifestPath := filepath.Join(rootDir, entry.Name(), "manifest.json")
		raw, err := os.ReadFile(manifestPath)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("read %s: %w", manifestPath, err)
		}

		var bundle DeclarativeBundle
		if err := json.Unmarshal(raw, &bundle); err != nil {
			return nil, fmt.Errorf("parse %s: %w", manifestPath, err)
		}
		if bundle.Manifest.Name == "" {
			bundle.Manifest.Name = entry.Name()
		}
		if bundle.Manifest.Source == "" {
			bundle.Manifest.Source = "community"
		}
		for _, m := range bundle.Models {
			if m.TableName == "" {
				m.TableName = strings.ReplaceAll(m.Name, ".", "_")
			}
		}

		loaded = append(loaded, &DeclarativeAddon{
			bundle: bundle,
			dir:    filepath.Join(rootDir, entry.Name()),
		})
	}
	return loaded, nil
}

// ParseCSVConfig splits a comma-separated environment setting into trimmed non-empty items.
func ParseCSVConfig(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func createDeclarativeTable(ctx context.Context, spec *odoo.ModelSpec) error {
	var colDefs []string
	seen := map[string]bool{"id": true}
	colDefs = append(colDefs, `"id" BIGSERIAL PRIMARY KEY`)

	if spec.MultiCompany {
		colDefs = append(colDefs, `"company_id" BIGINT DEFAULT 1`)
		seen["company_id"] = true
	}

	for _, f := range spec.Fields {
		if !f.Store || seen[f.Name] || !safeSQLIdentRe.MatchString(f.Name) {
			continue
		}
		seen[f.Name] = true
		colDefs = append(colDefs, fmt.Sprintf(`"%s" %s`, f.Name, pgTypeForField(f.Type)))
	}

	for _, auditCol := range []struct{ name, ddl string }{
		{"active", `"active" BOOLEAN DEFAULT TRUE`},
		{"create_uid", `"create_uid" BIGINT`},
		{"write_uid", `"write_uid" BIGINT`},
		{"created_at", `"created_at" TIMESTAMPTZ NOT NULL DEFAULT NOW()`},
		{"updated_at", `"updated_at" TIMESTAMPTZ NOT NULL DEFAULT NOW()`},
		{"deleted_at", `"deleted_at" TIMESTAMPTZ`},
	} {
		if !seen[auditCol.name] {
			colDefs = append(colDefs, auditCol.ddl)
		}
	}

	ddl := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS "%s" (%s)`, spec.TableName, strings.Join(colDefs, ", "))
	_, err := db.From(ctx).ExecContext(ctx, ddl)
	return err
}

func extendDeclarativeTable(ctx context.Context, spec *odoo.ModelSpec) error {
	for _, f := range spec.Fields {
		if !f.Store || f.Name == "id" || !safeSQLIdentRe.MatchString(f.Name) {
			continue
		}
		hasCol, err := schema.HasColumn(ctx, spec.TableName, f.Name)
		if err != nil {
			return err
		}
		if hasCol {
			continue
		}
		ddl := fmt.Sprintf(`ALTER TABLE "%s" ADD COLUMN IF NOT EXISTS "%s" %s`, spec.TableName, f.Name, pgTypeForField(f.Type))
		if _, err := db.From(ctx).ExecContext(ctx, ddl); err != nil {
			return err
		}
	}
	return nil
}

func insertSeedRows(ctx context.Context, spec *odoo.ModelSpec, rows []map[string]any) error {
	fieldMap := spec.FieldMap()
	for _, row := range rows {
		var cols []string
		var placeholders []string
		var args []any
		idx := 1
		for k, v := range row {
			if !safeSQLIdentRe.MatchString(k) || k == "id" {
				continue
			}
			cols = append(cols, fmt.Sprintf(`"%s"`, k))
			if f, ok := fieldMap[k]; ok && f.Type == odoo.FieldJSON {
				b, _ := json.Marshal(v)
				placeholders = append(placeholders, fmt.Sprintf("$%d::jsonb", idx))
				args = append(args, string(b))
			} else {
				placeholders = append(placeholders, fmt.Sprintf("$%d", idx))
				args = append(args, v)
			}
			idx++
		}
		if len(cols) == 0 {
			continue
		}
		cols = append(cols, `"created_at"`, `"updated_at"`)
		placeholders = append(placeholders, "NOW()", "NOW()")
		sql := fmt.Sprintf(`INSERT INTO "%s" (%s) VALUES (%s)`, spec.TableName, strings.Join(cols, ", "), strings.Join(placeholders, ", "))
		if _, err := db.From(ctx).ExecContext(ctx, sql, args...); err != nil {
			return err
		}
	}
	return nil
}

func pgTypeForField(t odoo.FieldType) string {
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
