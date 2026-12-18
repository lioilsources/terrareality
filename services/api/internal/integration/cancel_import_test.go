package integration

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/terrareality/terrareality/services/api/internal/leasing"
)

// A lease imported with a mistake (the cutover, the variable symbol and the
// terms cannot be edited afterwards) is cancelled and imported again: the
// landlord gives a reason, the lease is cancelled with its open obligations,
// the ledger is mirrored to zero, a payment suggestion returns to unmatched,
// the event log and the audit log keep the reason, and the same variable
// symbol works for the new import. No open obligation is left on the
// cancelled lease. A lease with a recorded payment cannot be cancelled.
func TestCancelImportedLease(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	ownerTok, orgID := e.ownerOrg("cancel-owner")
	ownerID := e.userID(ownerTok)
	otherTok, _ := e.ownerOrg("cancel-other")
	orgPath := "/v1/orgs/" + orgID.String()
	lpath := orgPath + "/leases"
	now := time.Now().In(time.FixedZone("CET", 3600))
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	cutover := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	count := func(query string, args ...any) int {
		t.Helper()
		var n int
		if err := e.pool.QueryRow(ctx, query, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	type detail struct {
		importedDetail
		ImportCancellable *bool `json:"import_cancellable"`
	}

	// The wrong import: the rent should have been 15 000, not 51 000.
	body := map[string]any{"template": "byt_doba_neurcita", "starts_on": "2023-05-01", "rent_amount": 5_100_000,
		"services_amount": 250_000, "deposit_amount": 3_000_000, "deposit_held": true, "due_day": 15,
		"payee_iban": "CZ65 0800 0000 1920 0014 5399", "payee_name": "Zkušební správa",
		"property_address": "Vzorová 4, Kolín", "unit_label": "byt 3", "variable_symbol": "4401",
		"cutover_on": cutover.Format("2006-01-02"),
		"parties":    []map[string]any{{"name": "Dana Vzorek", "role": "tenant", "opening_balance": 120_000}}}
	var wrong detail
	e.must(201, "POST", lpath+"/import", ownerTok, body, &wrong)
	id := wrong.Lease.ID
	if wrong.ImportCancellable == nil || !*wrong.ImportCancellable {
		t.Fatalf("a fresh import is not cancellable: %+v", wrong)
	}
	account := e.mockAccount(ownerTok, orgID)
	// The tenant paid the real rent: with the wrong amount it is a suggestion.
	e.bank.Add(account, leasing.Transaction{ExternalID: "cancel-1", BookedOn: today, Amount: 1_750_000, Currency: "CZK",
		VariableSymbol: "4401", CounterpartyName: "Dana Vzorek"})
	var sync struct{ New, Matched, Suggested int }
	e.must(200, "POST", orgPath+"/bank/sync", ownerTok, nil, &sync)
	if sync.New != 1 || sync.Suggested != 1 {
		t.Fatalf("sync %+v", sync)
	}

	// Only the landlord's organization may cancel, and only with a reason.
	cancel := lpath + "/" + id.String() + "/cancel-import"
	var p problem
	if code := e.call("POST", cancel, otherTok, map[string]any{"reason": "x"}, &p); code != 404 {
		t.Fatalf("another organization cancels: %d %+v", code, p)
	}
	if code := e.call("POST", cancel, ownerTok, map[string]any{"reason": "  "}, &p); code != 422 || p.Code != "cancel_reason_required" {
		t.Fatalf("no reason: %d %+v", code, p)
	}
	// The contract limits the reason (request validation, before the service).
	if code := e.call("POST", cancel, ownerTok, map[string]any{"reason": strings.Repeat("ž", leasing.MaxCancelReason+1)}, &p); code != 400 || p.Code != "validation_failed" {
		t.Fatalf("long reason: %d %+v", code, p)
	}
	if n := count(`SELECT count(*) FROM leases WHERE id = $1 AND state = 'active'`, id); n != 1 {
		t.Fatal("a refused cancellation changed the lease")
	}

	var cancelled detail
	e.must(200, "POST", cancel, ownerTok, map[string]any{"reason": "nájemné 51 000 místo 15 000"}, &cancelled)
	if cancelled.Lease.State != "cancelled" || cancelled.ImportCancellable != nil || cancelled.TotalDebt != 0 {
		t.Fatalf("cancelled %+v", cancelled)
	}
	if n := count(`SELECT count(*) FROM payment_obligations WHERE lease_id = $1 AND status <> 'cancelled'`, id); n != 0 {
		t.Fatalf("%d obligations of the cancelled lease are not cancelled", n)
	}
	if n := count(`SELECT count(*) FROM payment_obligations WHERE lease_id = $1`, id); n == 0 {
		t.Fatal("the cancelled lease lost its obligations (they are kept, cancelled)")
	}
	// The ledger is append-only: nothing was deleted and every account of
	// the lease is back at zero on every booking day.
	if n := count(`SELECT count(*) FROM (SELECT account, party_id, booked_on FROM ledger_entries WHERE lease_id = $1
		GROUP BY 1, 2, 3 HAVING sum(amount) <> 0) x`, id); n != 0 {
		t.Fatalf("%d ledger balances of the cancelled lease are not zero", n)
	}
	if n := count(`SELECT count(*) FROM (SELECT posting_id FROM ledger_entries WHERE lease_id = $1
		GROUP BY 1 HAVING sum(amount) <> 0) x`, id); n != 0 {
		t.Fatalf("%d unbalanced postings", n)
	}
	if n := count(`SELECT count(*) FROM ledger_entries WHERE lease_id = $1 AND memo LIKE 'cancelled: %'`, id); n == 0 {
		t.Fatal("no mirror postings")
	}
	if n := count(`SELECT count(*) FROM bank_transactions WHERE org_id = $1 AND match_status = 'unmatched' AND split_id IS NULL`, orgID); n != 1 {
		t.Fatal("the suggested payment was not released")
	}
	var log struct {
		Events []struct {
			Kind    string         `json:"kind"`
			Payload map[string]any `json:"payload"`
		} `json:"events"`
		Valid bool `json:"valid"`
	}
	e.must(200, "GET", "/v1/leases/"+id.String()+"/events", ownerTok, nil, &log)
	if last := log.Events[len(log.Events)-1]; !log.Valid || last.Kind != "import_cancelled" ||
		last.Payload["data"].(map[string]any)["reason"] != "nájemné 51 000 místo 15 000" {
		t.Fatalf("event log %+v", log)
	}
	if n := count(`SELECT count(*) FROM audit_events WHERE entity = 'lease' AND entity_id = $1 AND action = 'lease.cancel_import'
		AND actor_id = $2 AND diff->>'reason' = 'nájemné 51 000 místo 15 000'`, id, ownerID); n != 1 {
		t.Fatalf("%d audit records of the cancellation", n)
	}
	if code := e.call("POST", cancel, ownerTok, map[string]any{"reason": "znovu"}, &p); code != 409 || p.Code != "lease_not_active" {
		t.Fatalf("second cancellation: %d %+v", code, p)
	}
	var rr rentRollDTO
	e.must(200, "GET", orgPath+"/portfolio/rent-roll", ownerTok, nil, &rr)
	if rr.Totals.Leases != 0 {
		t.Fatalf("the cancelled lease is in the rent roll: %+v", rr.Totals)
	}

	// The new import with the same variable symbol and the right rent.
	var right detail
	e.must(201, "POST", lpath+"/import", ownerTok, clone(body, "rent_amount", 1_500_000), &right)
	if right.Lease.ID == id || right.Lease.VariableSymbol == nil || *right.Lease.VariableSymbol != "4401" {
		t.Fatalf("new import %+v", right)
	}
	// No orphans: every open obligation of the organization belongs to the
	// running lease.
	if n := count(`SELECT count(*) FROM payment_obligations o JOIN leases l ON l.id = o.lease_id
		WHERE l.org_id = $1 AND o.status = 'open' AND l.id <> $2`, orgID, right.Lease.ID); n != 0 {
		t.Fatalf("%d open obligations outside the new lease", n)
	}
	// The payment that was released is matched by hand to the new lease; a
	// lease with a payment cannot be cancelled any more.
	var shares []share
	e.must(200, "GET", "/v1/leases/"+right.Lease.ID.String()+"/obligations", ownerTok, nil, &shares)
	var rent share
	for _, s := range shares {
		if s.Kind == "rent" && s.Period == cutover.Format("2006-01") {
			rent = s
		}
	}
	if rent.Amount != 1_500_000+250_000 { // the monthly item is the rent with the services
		t.Fatalf("rent of the new lease: %+v", shares)
	}
	var txID uuid.UUID
	if err := e.pool.QueryRow(ctx, `SELECT id FROM bank_transactions WHERE org_id = $1`, orgID).Scan(&txID); err != nil {
		t.Fatal(err)
	}
	e.must(204, "POST", orgPath+"/bank/transactions/"+txID.String()+"/match", ownerTok, map[string]any{"share_id": rent.ID}, nil)
	var paid detail
	e.must(200, "GET", "/v1/leases/"+right.Lease.ID.String(), ownerTok, nil, &paid)
	if paid.ImportCancellable != nil {
		t.Fatal("a lease with a payment is offered for cancellation")
	}
	if code := e.call("POST", lpath+"/"+right.Lease.ID.String()+"/cancel-import", ownerTok, map[string]any{"reason": "x"}, &p); code != 409 || p.Code != "lease_has_payments" {
		t.Fatalf("cancelling a paid lease: %d %+v", code, p)
	}

	// A lease drafted on the platform is not an import.
	var draft detail
	e.must(201, "POST", lpath, ownerTok, map[string]any{"template": "byt_doba_neurcita", "starts_on": today.AddDate(0, 1, 0).Format("2006-01-02"),
		"rent_amount": 1_000_000, "deposit_amount": 1_000_000, "due_day": 5, "payee_iban": "CZ65 0800 0000 1920 0014 5399",
		"payee_name": "Zkušební správa", "property_address": "Vzorová 5, Kolín",
		"parties": []map[string]any{{"name": "Petr Vzorek", "email": uniqueEmail("petr"), "role": "tenant"}}}, &draft)
	if code := e.call("POST", lpath+"/"+draft.Lease.ID.String()+"/cancel-import", ownerTok, map[string]any{"reason": "x"}, &p); code != 409 || p.Code != "lease_not_imported" {
		t.Fatalf("cancelling a drafted lease: %d %+v", code, p)
	}
}

// The operator's path (terractl leases cancel-import): a whole wrongly
// imported file is cancelled in one transaction and imported again.
func TestCancelImportBatch(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	ownerTok, orgID := e.ownerOrg("cancel-batch")
	ownerID := e.userID(ownerTok)
	_, otherOrg := e.ownerOrg("cancel-batch-other")
	now := time.Now().In(time.FixedZone("CET", 3600))
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	var file bytes.Buffer
	if err := leasing.WriteSynthPortfolio(&file, leasing.SynthOptions{Count: 12, Seed: 3, Today: today}); err != nil {
		t.Fatal(err)
	}
	parsed, problems := leasing.ParseImportCSV(bytes.NewReader(file.Bytes()), 3, today)
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	first, err := e.leases.ImportBatch(ctx, orgID, &ownerID, parsed, false)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]uuid.UUID, 0, len(first))
	for _, r := range first {
		ids = append(ids, r.ID)
	}
	open := func() (n int) {
		t.Helper()
		if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM payment_obligations WHERE org_id = $1 AND status = 'open'`, orgID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := open()

	// Another organization's operator call finds nothing; a dry run writes nothing.
	if _, err := e.leases.CancelImportBatch(ctx, otherOrg, ids, "wrong file", false); err == nil {
		t.Fatal("leases of another organization were cancelled")
	}
	if res, err := e.leases.CancelImportBatch(ctx, orgID, ids, "wrong file", true); err != nil || len(res) != len(ids) {
		t.Fatalf("dry run: %d, %v", len(res), err)
	}
	if open() != before {
		t.Fatal("the dry run cancelled obligations")
	}
	// One lease with a payment stops the whole batch.
	var split uuid.UUID
	if err := e.pool.QueryRow(ctx, `SELECT s.id FROM obligation_splits s WHERE s.lease_id = $1 ORDER BY s.id LIMIT 1`, ids[3]).Scan(&split); err != nil {
		t.Fatal(err)
	}
	e.must(204, "POST", "/v1/orgs/"+orgID.String()+"/obligation-shares/"+split.String()+"/paid", ownerTok, map[string]any{}, nil)
	if _, err := e.leases.CancelImportBatch(ctx, orgID, ids, "wrong file", false); err == nil || !strings.Contains(err.Error(), "payments were recorded") {
		t.Fatalf("a batch with a paid lease: %v", err)
	}
	if open() == 0 {
		t.Fatal("a refused batch cancelled obligations")
	}
	rest := append(append([]uuid.UUID{}, ids[:3]...), ids[4:]...)
	if res, err := e.leases.CancelImportBatch(ctx, orgID, rest, "wrong file", false); err != nil || len(res) != len(rest) {
		t.Fatalf("batch: %d, %v", len(res), err)
	}
	var running, noActor int
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM leases WHERE org_id = $1 AND state <> 'cancelled'`, orgID).Scan(&running); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE org_id = $1 AND action = 'lease.cancel_import'
		AND actor_id IS NULL AND diff->>'source' = 'terractl'`, orgID).Scan(&noActor); err != nil {
		t.Fatal(err)
	}
	if running != 1 || noActor != len(rest) {
		t.Fatalf("%d leases still run, %d audit records", running, noActor)
	}
	// The same file without the lease that was paid is imported again.
	again := append(append([]leasing.ParsedLease{}, parsed[:3]...), parsed[4:]...)
	if res, err := e.leases.ImportBatch(ctx, orgID, &ownerID, again, false); err != nil || len(res) != len(rest) {
		t.Fatalf("second import: %d, %v", len(res), err)
	}
	var orphans int
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM payment_obligations o JOIN leases l ON l.id = o.lease_id
		WHERE l.org_id = $1 AND l.state = 'cancelled' AND o.status = 'open'`, orgID).Scan(&orphans); err != nil {
		t.Fatal(err)
	}
	if orphans != 0 {
		t.Fatalf("%d open obligations on cancelled leases", orphans)
	}
}
