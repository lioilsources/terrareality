package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// The lease risk score behind its switch (feature flag portfolio.risk, off
// for the pilot): switched off, nothing is computed, nothing is stored and
// nothing is returned, also for a lease that was scored before; the rest of
// the portfolio (rent roll, dashboard, exports) works. Switched on again the
// scorer catches up.
func TestRiskSwitchedOff(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	ownerTok, orgID := e.ownerOrg("risk-off")
	orgPath := "/v1/orgs/" + orgID.String()
	now := time.Now()
	cutover := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	imported := func(vs, tenant string) uuid.UUID {
		t.Helper()
		var d importedDetail
		e.must(201, "POST", orgPath+"/leases/import", ownerTok, map[string]any{"template": "byt_doba_neurcita",
			"starts_on": "2023-05-01", "rent_amount": 1_500_000, "due_day": 15, "payee_iban": "CZ65 0800 0000 1920 0014 5399",
			"payee_name": "Zkušební správa", "property_address": "Vzorová 4, Kolín", "variable_symbol": vs, "cutover_on": cutover,
			"parties": []map[string]any{{"name": tenant, "role": "tenant", "opening_balance": 4_000_000}}}, &d)
		return d.Lease.ID
	}
	stored := func(table string, lease uuid.UUID) int {
		t.Helper()
		var n int
		if err := e.pool.QueryRow(ctx, "SELECT count(*) FROM "+table+" WHERE lease_id = $1", lease).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	type folio struct {
		RiskEnabled  *bool `json:"risk_enabled"`
		WeightedRisk *int  `json:"weighted_risk"`
		Band         *string
		Leases       int `json:"leases"`
		Cities       []struct {
			WeightedRisk *int    `json:"weighted_risk"`
			Band         *string `json:"band"`
		} `json:"cities"`
		Attention []struct {
			Kind  string `json:"kind"`
			Score *int   `json:"score"`
		} `json:"attention"`
		Trend []struct {
			WeightedRisk *int `json:"weighted_risk"`
		} `json:"trend"`
	}
	type roll struct {
		rentRollDTO
		RiskEnabled *bool `json:"risk_enabled"`
	}
	type weights struct {
		Enabled *bool          `json:"enabled"`
		Weights map[string]int `json:"weights"`
	}

	// Switched on: the first lease is scored and shown.
	first := imported("6601", "Dana Vzorek")
	if _, err := e.risk.RecomputeStale(ctx); err != nil {
		t.Fatal(err)
	}
	if stored("lease_risk", first) != 1 || stored("lease_risk_history", first) != 1 {
		t.Fatal("the lease was not scored while the switch was on")
	}
	var d folio
	e.must(200, "GET", orgPath+"/portfolio", ownerTok, nil, &d)
	if d.RiskEnabled == nil || !*d.RiskEnabled || d.WeightedRisk == nil {
		t.Fatalf("dashboard with the switch on: %+v", d)
	}
	var w weights
	e.must(200, "GET", orgPath+"/portfolio/risk-weights", ownerTok, nil, &w)
	if w.Enabled == nil || !*w.Enabled {
		t.Fatalf("weights with the switch on: %+v", w)
	}

	// Switched off.
	e.riskOff = true
	second := imported("6602", "Emil Vzorek")
	if n, err := e.risk.RecomputeStale(ctx); err != nil || n != 0 {
		t.Fatalf("the scorer worked while switched off: %d %v", n, err)
	}
	if res, err := e.risk.Recompute(ctx, second); err != nil || len(res.Factors) != 0 {
		t.Fatalf("a lease was scored while switched off: %+v %v", res, err)
	}
	if err := e.risk.RecomputeOrg(ctx, orgID); err != nil {
		t.Fatal(err)
	}
	if stored("lease_risk", second) != 0 || stored("lease_risk_history", second) != 0 {
		t.Fatal("a score was stored while switched off")
	}
	// Nothing is shown, not even the score stored before.
	d = folio{}
	e.must(200, "GET", orgPath+"/portfolio", ownerTok, nil, &d)
	if d.RiskEnabled == nil || *d.RiskEnabled || d.WeightedRisk != nil || d.Band != nil || d.Leases != 2 {
		t.Fatalf("dashboard with the switch off: %+v", d)
	}
	for _, c := range d.Cities {
		if c.WeightedRisk != nil || c.Band != nil {
			t.Fatalf("city risk with the switch off: %+v", c)
		}
	}
	for _, a := range d.Attention {
		if a.Kind == "high_risk" || a.Score != nil {
			t.Fatalf("risk in the attention list with the switch off: %+v", a)
		}
	}
	for _, p := range d.Trend {
		if p.WeightedRisk != nil {
			t.Fatalf("risk trend with the switch off: %+v", d.Trend)
		}
	}
	var rr roll
	e.must(200, "GET", orgPath+"/portfolio/rent-roll", ownerTok, nil, &rr)
	if rr.RiskEnabled == nil || *rr.RiskEnabled || rr.Totals.Leases != 2 {
		t.Fatalf("rent roll with the switch off: %+v", rr)
	}
	for _, r := range rr.Rows {
		if r.RiskScore != nil || r.RiskBand != nil {
			t.Fatalf("rent roll row with a risk: %+v", r)
		}
	}
	var csv []byte
	if code := e.callRaw("GET", orgPath+"/portfolio/rent-roll?format=csv", ownerTok, &csv); code != 200 {
		t.Fatalf("rent roll csv: %d", code)
	}
	// The columns stay (a stable format), their cells are empty.
	header, _, _ := strings.Cut(string(csv), "\n")
	if !strings.Contains(header, "risk_score") || !strings.Contains(string(csv), "Dana Vzorek") ||
		strings.Contains(string(csv), "low") || strings.Contains(string(csv), "medium") || strings.Contains(string(csv), "high") {
		t.Fatalf("rent roll csv with the switch off:\n%s", csv)
	}
	var p problem
	if code := e.call("GET", "/v1/leases/"+first.String()+"/risk", ownerTok, nil, &p); code != 404 || p.Code != "risk_disabled" {
		t.Fatalf("lease risk with the switch off: %d %+v", code, p)
	}
	w = weights{}
	e.must(200, "GET", orgPath+"/portfolio/risk-weights", ownerTok, nil, &w)
	if w.Enabled == nil || *w.Enabled {
		t.Fatalf("weights with the switch off: %+v", w)
	}
	if code := e.call("PUT", orgPath+"/portfolio/risk-weights", ownerTok, map[string]any{"weights": w.Weights}, &p); code != 409 ||
		p.Code != "risk_disabled" {
		t.Fatalf("weights changed with the switch off: %d %+v", code, p)
	}

	// Switched on again: the scorer catches up with the lease it skipped.
	e.riskOff = false
	if n, err := e.risk.RecomputeStale(ctx); err != nil || n < 1 {
		t.Fatalf("catching up: %d %v", n, err)
	}
	if stored("lease_risk", second) != 1 {
		t.Fatal("the skipped lease was not scored after the switch")
	}
	e.must(200, "GET", "/v1/leases/"+second.String()+"/risk", ownerTok, nil, nil)
}
