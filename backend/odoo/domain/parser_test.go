package domain

import (
	"reflect"
	"testing"

	"app/odoo"
)

func TestToPostgresSQL_ImplicitAndAndPolishOr(t *testing.T) {
	allowed := map[string]bool{
		"name":       true,
		"active":     true,
		"company_id": true,
	}

	dom := []any{
		[]any{"active", "=", true},
		"|",
		[]any{"company_id", "=", nil},
		[]any{"company_id", "in", []any{1, 2}},
	}

	sql, args, err := ToPostgresSQL(dom, allowed, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantSQL := `("active" = $1 AND ("company_id" IS NULL OR "company_id" IN ($2, $3)))`
	if sql != wantSQL {
		t.Fatalf("got SQL %q, want %q", sql, wantSQL)
	}
	wantArgs := []any{true, 1, 2}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("got args %v, want %v", args, wantArgs)
	}
}

func TestToPostgresSQL_BlocksUnknownField(t *testing.T) {
	allowed := map[string]bool{"name": true}
	if _, _, err := ToPostgresSQL([]any{[]any{"name; DROP TABLE res_users--", "=", "x"}}, allowed, 1); err == nil {
		t.Fatal("expected SQL injection field error, got nil")
	}
}

func TestResolveEnvVars(t *testing.T) {
	env := &odoo.Env{
		UID:               7,
		CompanyID:         2,
		AllowedCompanyIDs: []int64{1, 2},
	}
	raw := []any{
		"|",
		[]any{"user_id", "=", "$user.id"},
		[]any{"company_id", "in", "$company.allowed_ids"},
	}
	resolved := ResolveEnvVars(raw, env)
	if resolved[1].([]any)[2] != int64(7) {
		t.Fatalf("expected user_id=7, got %v", resolved[1].([]any)[2])
	}
	if !reflect.DeepEqual(resolved[2].([]any)[2], []any{int64(1), int64(2)}) {
		t.Fatalf("expected allowed_ids=[1,2], got %v", resolved[2].([]any)[2])
	}
}
