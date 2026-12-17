package security

import (
	"fmt"

	"app/odoo"
	"app/odoo/domain"
)

type Guard struct {
	aclProvider  func(model string) []odoo.AccessRuleSpec
	ruleProvider func(model string) []odoo.RecordRuleSpec
}

func NewGuard(
	aclProvider func(model string) []odoo.AccessRuleSpec,
	ruleProvider func(model string) []odoo.RecordRuleSpec,
) *Guard {
	return &Guard{
		aclProvider:  aclProvider,
		ruleProvider: ruleProvider,
	}
}

func (g *Guard) CheckAccess(env *odoo.Env, model string, op odoo.Operation) error {
	if env == nil {
		return fmt.Errorf("access denied: missing security environment")
	}
	if env.IsSuperuser {
		return nil
	}
	rules := g.aclProvider(model)
	if len(rules) == 0 {
		return fmt.Errorf("access denied: no ir.model.access rule grants %s on %s", op, model)
	}
	for _, rule := range rules {
		if rule.GroupXMLID != "" && !env.HasGroup(rule.GroupXMLID) {
			continue
		}
		if hasPerm(rule, op) {
			return nil
		}
	}
	return fmt.Errorf("access denied: user %q lacks %s permission on model %q", env.UserLogin, op, model)
}

func (g *Guard) ComputeRecordRuleDomain(env *odoo.Env, model string, op odoo.Operation, multiCompany bool) []any {
	if env == nil {
		return []any{[]any{"id", "=", 0}}
	}

	var companyDomain []any
	if multiCompany && len(env.AllowedCompanyIDs) > 0 {
		allowed := make([]any, 0, len(env.AllowedCompanyIDs))
		for _, id := range env.AllowedCompanyIDs {
			allowed = append(allowed, id)
		}
		companyDomain = []any{
			"|",
			[]any{"company_id", "=", nil},
			[]any{"company_id", "in", allowed},
		}
	}

	if env.IsSuperuser {
		return companyDomain
	}

	rules := g.ruleProvider(model)
	var globalDomains [][]any
	var groupDomains [][]any

	for _, r := range rules {
		if !ruleAppliesOp(r, op) {
			continue
		}
		resolved := domain.ResolveEnvVars(r.DomainForce, env)
		if len(resolved) == 0 {
			continue
		}
		if r.Global || r.GroupXMLID == "" {
			globalDomains = append(globalDomains, resolved)
		} else if env.HasGroup(r.GroupXMLID) {
			groupDomains = append(groupDomains, resolved)
		}
	}

	var combined [][]any
	if len(companyDomain) > 0 {
		combined = append(combined, companyDomain)
	}
	for _, gd := range globalDomains {
		combined = append(combined, gd)
	}
	if len(groupDomains) > 0 {
		combined = append(combined, domain.Or(groupDomains...))
	}
	return domain.And(combined...)
}

func hasPerm(r odoo.AccessRuleSpec, op odoo.Operation) bool {
	switch op {
	case odoo.OpRead:
		return r.PermRead
	case odoo.OpWrite:
		return r.PermWrite
	case odoo.OpCreate:
		return r.PermCreate
	case odoo.OpUnlink:
		return r.PermUnlink
	default:
		return false
	}
}

func ruleAppliesOp(r odoo.RecordRuleSpec, op odoo.Operation) bool {
	switch op {
	case odoo.OpRead:
		return r.PermRead
	case odoo.OpWrite:
		return r.PermWrite
	case odoo.OpCreate:
		return r.PermCreate
	case odoo.OpUnlink:
		return r.PermUnlink
	default:
		return false
	}
}
