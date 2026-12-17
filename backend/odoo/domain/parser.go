package domain

import (
	"fmt"
	"regexp"
	"strings"

	"app/odoo"
)

var safeColumnRe = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

var BuiltinColumns = map[string]bool{
	"id":         true,
	"company_id": true,
	"active":     true,
	"create_uid": true,
	"write_uid":  true,
	"created_at": true,
	"updated_at": true,
	"deleted_at": true,
}

func ResolveEnvVars(domain []any, env *odoo.Env) []any {
	if len(domain) == 0 || env == nil {
		return domain
	}
	out := make([]any, 0, len(domain))
	for _, token := range domain {
		switch t := token.(type) {
		case string:
			out = append(out, t)
		case []any:
			if len(t) == 3 {
				out = append(out, []any{t[0], t[1], resolveValue(t[2], env)})
			} else {
				out = append(out, t)
			}
		default:
			out = append(out, token)
		}
	}
	return out
}

func resolveValue(v any, env *odoo.Env) any {
	s, ok := v.(string)
	if !ok {
		return v
	}
	switch s {
	case "$user.id":
		return env.UID
	case "$company.id":
		return env.CompanyID
	case "$company.allowed_ids":
		ids := make([]any, 0, len(env.AllowedCompanyIDs))
		for _, id := range env.AllowedCompanyIDs {
			ids = append(ids, id)
		}
		if len(ids) == 0 && env.CompanyID > 0 {
			ids = append(ids, env.CompanyID)
		}
		return ids
	default:
		return v
	}
}

func And(domains ...[]any) []any {
	nonEmpty := make([][]any, 0, len(domains))
	for _, d := range domains {
		if len(d) > 0 {
			nonEmpty = append(nonEmpty, Normalize(d))
		}
	}
	if len(nonEmpty) == 0 {
		return nil
	}
	if len(nonEmpty) == 1 {
		return nonEmpty[0]
	}
	out := make([]any, 0)
	for i := 0; i < len(nonEmpty)-1; i++ {
		out = append(out, "&")
	}
	for _, d := range nonEmpty {
		out = append(out, d...)
	}
	return out
}

func Or(domains ...[]any) []any {
	nonEmpty := make([][]any, 0, len(domains))
	for _, d := range domains {
		if len(d) > 0 {
			nonEmpty = append(nonEmpty, Normalize(d))
		}
	}
	if len(nonEmpty) == 0 {
		return nil
	}
	if len(nonEmpty) == 1 {
		return nonEmpty[0]
	}
	out := make([]any, 0)
	for i := 0; i < len(nonEmpty)-1; i++ {
		out = append(out, "|")
	}
	for _, d := range nonEmpty {
		out = append(out, d...)
	}
	return out
}

func Normalize(domain []any) []any {
	if len(domain) == 0 {
		return nil
	}
	expected := 1
	for _, item := range domain {
		if op, ok := item.(string); ok {
			switch op {
			case "&", "|":
				expected++
			}
		} else {
			expected--
		}
	}
	if expected < 0 {
		prefix := make([]any, 0, -expected+len(domain))
		for i := 0; i < -expected; i++ {
			prefix = append(prefix, "&")
		}
		prefix = append(prefix, domain...)
		return prefix
	}
	return domain
}

// ToPostgresSQL compiles an Odoo Polish-notation domain into a parameterized PostgreSQL WHERE
// clause using $1, $2... placeholders starting at startIndex (usually 1).
func ToPostgresSQL(domain []any, allowedFields map[string]bool, startIndex int) (string, []any, error) {
	if len(domain) == 0 {
		return "", nil, nil
	}
	if startIndex < 1 {
		startIndex = 1
	}
	p := &parser{
		tokens:        Normalize(domain),
		allowedFields: allowedFields,
		argIdx:        startIndex,
	}
	sql, err := p.parseExpr()
	if err != nil {
		return "", nil, err
	}
	if p.pos < len(p.tokens) {
		return "", nil, fmt.Errorf("unexpected trailing domain token at index %d", p.pos)
	}
	return sql, p.args, nil
}

type parser struct {
	tokens        []any
	pos           int
	argIdx        int
	args          []any
	allowedFields map[string]bool
}

func (p *parser) nextPlaceholder(val any) string {
	ph := fmt.Sprintf("$%d", p.argIdx)
	p.argIdx++
	p.args = append(p.args, val)
	return ph
}

func (p *parser) parseExpr() (string, error) {
	if p.pos >= len(p.tokens) {
		return "", fmt.Errorf("unexpected end of domain expression")
	}
	tok := p.tokens[p.pos]
	p.pos++

	if op, ok := tok.(string); ok {
		switch op {
		case "&":
			left, err := p.parseExpr()
			if err != nil {
				return "", err
			}
			right, err := p.parseExpr()
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("(%s AND %s)", left, right), nil
		case "|":
			left, err := p.parseExpr()
			if err != nil {
				return "", err
			}
			right, err := p.parseExpr()
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("(%s OR %s)", left, right), nil
		case "!":
			inner, err := p.parseExpr()
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("(NOT (%s))", inner), nil
		default:
			return "", fmt.Errorf("unsupported domain operator %q", op)
		}
	}

	leaf, ok := tok.([]any)
	if !ok || len(leaf) != 3 {
		return "", fmt.Errorf("invalid domain leaf %v: expected [field, operator, value]", tok)
	}
	return p.compileLeaf(leaf)
}

func (p *parser) compileLeaf(leaf []any) (string, error) {
	field, ok := leaf[0].(string)
	if !ok || !safeColumnRe.MatchString(field) {
		return "", fmt.Errorf("invalid domain field %v", leaf[0])
	}
	if len(p.allowedFields) > 0 && !p.allowedFields[field] && !BuiltinColumns[field] {
		return "", fmt.Errorf("field %q is not allowed in domain filter", field)
	}
	op, ok := leaf[1].(string)
	if !ok {
		return "", fmt.Errorf("invalid domain operator %v", leaf[1])
	}
	op = strings.ToLower(strings.TrimSpace(op))
	val := leaf[2]
	col := fmt.Sprintf(`"%s"`, field)

	switch op {
	case "=", "==":
		if val == nil || (val == false && strings.HasSuffix(field, "_id")) {
			return fmt.Sprintf("%s IS NULL", col), nil
		}
		return fmt.Sprintf("%s = %s", col, p.nextPlaceholder(val)), nil
	case "!=", "<>":
		if val == nil || (val == false && strings.HasSuffix(field, "_id")) {
			return fmt.Sprintf("%s IS NOT NULL", col), nil
		}
		return fmt.Sprintf("%s != %s", col, p.nextPlaceholder(val)), nil
	case ">", ">=", "<", "<=":
		return fmt.Sprintf("%s %s %s", col, op, p.nextPlaceholder(val)), nil
	case "like":
		return fmt.Sprintf("CAST(%s AS TEXT) LIKE %s", col, p.nextPlaceholder(fmt.Sprintf("%%%v%%", val))), nil
	case "not like":
		return fmt.Sprintf("CAST(%s AS TEXT) NOT LIKE %s", col, p.nextPlaceholder(fmt.Sprintf("%%%v%%", val))), nil
	case "ilike":
		return fmt.Sprintf("CAST(%s AS TEXT) ILIKE %s", col, p.nextPlaceholder(fmt.Sprintf("%%%v%%", val))), nil
	case "not ilike":
		return fmt.Sprintf("CAST(%s AS TEXT) NOT ILIKE %s", col, p.nextPlaceholder(fmt.Sprintf("%%%v%%", val))), nil
	case "=ilike":
		return fmt.Sprintf("CAST(%s AS TEXT) ILIKE %s", col, p.nextPlaceholder(fmt.Sprintf("%v", val))), nil
	case "in", "not in":
		items := toSlice(val)
		if len(items) == 0 {
			if op == "in" {
				return "1 = 0", nil
			}
			return "1 = 1", nil
		}
		placeholders := make([]string, len(items))
		for i, item := range items {
			placeholders[i] = p.nextPlaceholder(item)
		}
		sqlOp := "IN"
		if op == "not in" {
			sqlOp = "NOT IN"
		}
		return fmt.Sprintf("%s %s (%s)", col, sqlOp, strings.Join(placeholders, ", ")), nil
	default:
		return "", fmt.Errorf("unsupported leaf operator %q", op)
	}
}

func toSlice(v any) []any {
	switch s := v.(type) {
	case []any:
		return s
	case []int64:
		out := make([]any, len(s))
		for i, item := range s {
			out[i] = item
		}
		return out
	case []int:
		out := make([]any, len(s))
		for i, item := range s {
			out[i] = item
		}
		return out
	case []string:
		out := make([]any, len(s))
		for i, item := range s {
			out[i] = item
		}
		return out
	default:
		if v == nil {
			return nil
		}
		return []any{v}
	}
}
