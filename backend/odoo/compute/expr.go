package compute

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// EvalExpr evaluates a safe arithmetic expression over a record map.
// Supported syntax:
//   - Numeric literals (10, 0.13, 100)
//   - Field identifiers (product_uom_qty, price_unit, discount)
//   - Operators: +, -, *, /, unary -
//   - Parentheses: (...)
//   - Built-in functions: round2(x), round(x), abs(x), max(a, b), min(a, b)
// Division by zero safely returns 0 instead of NaN/Inf.
func EvalExpr(expr string, rec map[string]any) (float64, error) {
	p := &exprParser{src: expr, rec: rec}
	val, err := p.parseAddSub()
	if err != nil {
		return 0, err
	}
	p.skipWS()
	if p.pos < len(p.src) {
		return 0, fmt.Errorf("unexpected token %q at pos %d in expr %q", p.src[p.pos:], p.pos, expr)
	}
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return 0, nil
	}
	return val, nil
}

// ToFloat converts any JSON/DB numeric value to float64 safely.
func ToFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case int32:
		return float64(n)
	case uint64:
		return float64(n)
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(n), 64)
		return f
	default:
		return 0
	}
}

type exprParser struct {
	src string
	pos int
	rec map[string]any
}

func (p *exprParser) skipWS() {
	for p.pos < len(p.src) && unicode.IsSpace(rune(p.src[p.pos])) {
		p.pos++
	}
}

func (p *exprParser) parseAddSub() (float64, error) {
	left, err := p.parseMulDiv()
	if err != nil {
		return 0, err
	}
	for {
		p.skipWS()
		if p.pos >= len(p.src) {
			break
		}
		ch := p.src[p.pos]
		if ch != '+' && ch != '-' {
			break
		}
		p.pos++
		right, err := p.parseMulDiv()
		if err != nil {
			return 0, err
		}
		if ch == '+' {
			left += right
		} else {
			left -= right
		}
	}
	return left, nil
}

func (p *exprParser) parseMulDiv() (float64, error) {
	left, err := p.parseUnary()
	if err != nil {
		return 0, err
	}
	for {
		p.skipWS()
		if p.pos >= len(p.src) {
			break
		}
		ch := p.src[p.pos]
		if ch != '*' && ch != '/' {
			break
		}
		p.pos++
		right, err := p.parseUnary()
		if err != nil {
			return 0, err
		}
		if ch == '*' {
			left *= right
		} else {
			if right == 0 {
				left = 0
			} else {
				left /= right
			}
		}
	}
	return left, nil
}

func (p *exprParser) parseUnary() (float64, error) {
	p.skipWS()
	if p.pos < len(p.src) && p.src[p.pos] == '-' {
		p.pos++
		v, err := p.parseUnary()
		return -v, err
	}
	if p.pos < len(p.src) && p.src[p.pos] == '+' {
		p.pos++
		return p.parseUnary()
	}
	return p.parsePrimary()
}

func (p *exprParser) parsePrimary() (float64, error) {
	p.skipWS()
	if p.pos >= len(p.src) {
		return 0, fmt.Errorf("unexpected end of expression %q", p.src)
	}
	ch := p.src[p.pos]

	if ch == '(' {
		p.pos++
		v, err := p.parseAddSub()
		if err != nil {
			return 0, err
		}
		p.skipWS()
		if p.pos >= len(p.src) || p.src[p.pos] != ')' {
			return 0, fmt.Errorf("missing closing ')' in expression %q", p.src)
		}
		p.pos++
		return v, nil
	}

	if (ch >= '0' && ch <= '9') || ch == '.' {
		start := p.pos
		for p.pos < len(p.src) && ((p.src[p.pos] >= '0' && p.src[p.pos] <= '9') || p.src[p.pos] == '.') {
			p.pos++
		}
		return strconv.ParseFloat(p.src[start:p.pos], 64)
	}

	if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_' {
		start := p.pos
		for p.pos < len(p.src) && ((p.src[p.pos] >= 'a' && p.src[p.pos] <= 'z') || (p.src[p.pos] >= 'A' && p.src[p.pos] <= 'Z') || (p.src[p.pos] >= '0' && p.src[p.pos] <= '9') || p.src[p.pos] == '_') {
			p.pos++
		}
		ident := p.src[start:p.pos]
		p.skipWS()
		if p.pos < len(p.src) && p.src[p.pos] == '(' {
			return p.parseCall(ident)
		}
		return ToFloat(p.rec[ident]), nil
	}

	return 0, fmt.Errorf("unexpected char %q at pos %d in expression %q", ch, p.pos, p.src)
}

func (p *exprParser) parseCall(fn string) (float64, error) {
	p.pos++ // skip '('
	var args []float64
	for {
		p.skipWS()
		if p.pos < len(p.src) && p.src[p.pos] == ')' {
			p.pos++
			break
		}
		arg, err := p.parseAddSub()
		if err != nil {
			return 0, err
		}
		args = append(args, arg)
		p.skipWS()
		if p.pos < len(p.src) && p.src[p.pos] == ',' {
			p.pos++
			continue
		}
		if p.pos < len(p.src) && p.src[p.pos] == ')' {
			p.pos++
			break
		}
		return 0, fmt.Errorf("expected ',' or ')' in call %s()", fn)
	}

	switch strings.ToLower(fn) {
	case "round2":
		if len(args) != 1 {
			return 0, fmt.Errorf("round2 expects 1 argument")
		}
		return math.Round(args[0]*100) / 100, nil
	case "round":
		if len(args) != 1 {
			return 0, fmt.Errorf("round expects 1 argument")
		}
		return math.Round(args[0]), nil
	case "abs":
		if len(args) != 1 {
			return 0, fmt.Errorf("abs expects 1 argument")
		}
		return math.Abs(args[0]), nil
	case "max":
		if len(args) < 1 {
			return 0, fmt.Errorf("max expects at least 1 argument")
		}
		best := args[0]
		for _, a := range args[1:] {
			if a > best {
				best = a
			}
		}
		return best, nil
	case "min":
		if len(args) < 1 {
			return 0, fmt.Errorf("min expects at least 1 argument")
		}
		best := args[0]
		for _, a := range args[1:] {
			if a < best {
				best = a
			}
		}
		return best, nil
	default:
		return 0, fmt.Errorf("unsupported compute_expr function %q", fn)
	}
}
