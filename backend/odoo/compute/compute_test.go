package compute

import (
	"testing"

	"app/odoo"
)

func TestEvalExpr(t *testing.T) {
	rec := map[string]any{
		"product_uom_qty": 3.0,
		"price_unit":      1000.0,
		"discount":        10.0,
		"tax_rate":        13.0,
	}
	sub, err := EvalExpr("round2(product_uom_qty * price_unit * (1 - discount / 100))", rec)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if sub != 2700 {
		t.Fatalf("expected 2700, got %v", sub)
	}

	// Division by zero safety
	zeroDiv, err := EvalExpr("round2(price_unit / 0)", rec)
	if err != nil || zeroDiv != 0 {
		t.Fatalf("expected safe 0 on div-by-zero, got val=%v err=%v", zeroDiv, err)
	}
}

func TestBuildPlanTopologicalOrderAndTriggers(t *testing.T) {
	spec := &odoo.ModelSpec{
		Name: "sale.order.line",
		Fields: []odoo.FieldSpec{
			{Name: "product_uom_qty", Type: odoo.FieldFloat, Store: true},
			{Name: "price_unit", Type: odoo.FieldMonetary, Store: true},
			{Name: "discount", Type: odoo.FieldFloat, Store: true},
			{Name: "tax_rate", Type: odoo.FieldFloat, Store: true},
			// Intentionally declared out of dependency order to prove topological sort:
			{Name: "price_total", Type: odoo.FieldMonetary, Store: true, Depends: []string{"price_subtotal", "price_tax"}, ComputeExpr: "round2(price_subtotal + price_tax)"},
			{Name: "price_tax", Type: odoo.FieldMonetary, Store: true, Depends: []string{"price_subtotal", "tax_rate"}, ComputeExpr: "round2(price_subtotal * tax_rate / 100)"},
			{Name: "price_subtotal", Type: odoo.FieldMonetary, Store: true, Depends: []string{"product_uom_qty", "price_unit", "discount"}, ComputeExpr: "round2(product_uom_qty * price_unit * (1 - discount / 100))"},
		},
	}

	plan, err := BuildPlan(spec)
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}
	if len(plan.StoredOrder) != 3 {
		t.Fatalf("expected 3 stored computed fields, got %d", len(plan.StoredOrder))
	}
	if plan.StoredOrder[0].Name != "price_subtotal" || plan.StoredOrder[1].Name != "price_tax" || plan.StoredOrder[2].Name != "price_total" {
		t.Fatalf("wrong topo order: %v, %v, %v", plan.StoredOrder[0].Name, plan.StoredOrder[1].Name, plan.StoredOrder[2].Name)
	}

	// Changing price_unit must transitively trigger all 3 in order.
	trig, _ := plan.TriggeredForChanges(map[string]any{"price_unit": 500.0})
	if len(trig) != 3 || trig[0].Name != "price_subtotal" || trig[2].Name != "price_total" {
		t.Fatalf("expected transitive trigger of all 3 fields, got %+v", trig)
	}

	// Changing tax_rate should only trigger price_tax and price_total.
	trigTax, _ := plan.TriggeredForChanges(map[string]any{"tax_rate": 6.0})
	if len(trigTax) != 2 || trigTax[0].Name != "price_tax" || trigTax[1].Name != "price_total" {
		t.Fatalf("expected [price_tax, price_total], got %+v", trigTax)
	}
}

func TestBuildPlanDetectsCycle(t *testing.T) {
	spec := &odoo.ModelSpec{
		Name: "x.cycle",
		Fields: []odoo.FieldSpec{
			{Name: "a", Type: odoo.FieldFloat, Store: true, Depends: []string{"b"}, ComputeExpr: "b + 1"},
			{Name: "b", Type: odoo.FieldFloat, Store: true, Depends: []string{"a"}, ComputeExpr: "a + 1"},
		},
	}
	if _, err := BuildPlan(spec); err == nil {
		t.Fatalf("expected cycle error, got nil")
	}
}
