package integration

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/terrareality/terrareality/services/api/internal/leasing"
)

// Rehearsal of the pilot "one property manager with existing leases"
// (docs/runbooks/pilot-portfolio.md): a synthetic portfolio of 60 leases is
// checked in a dry run and imported, the first month is scheduled, the
// tenants pay through the mock bank in every way a real statement shows
// (right symbols, no specific symbol, wrong or missing variable symbol,
// partial and excess amounts, nothing at all), the landlord confirms the
// suggestions, the unpaid are reminded and the rent roll is exported.
//
// What the matching does with each kind of payment is asserted here, so a
// change of the rules shows up; the share of automatically matched payments
// is logged (go test -v) for the rehearsal report.
func TestPilotRehearsal(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	ownerTok, orgID := e.ownerOrg("pilot-manager")
	ownerID, ownerEmail := e.userID(ownerTok), e.emailOf(ownerTok)
	orgPath := "/v1/orgs/" + orgID.String()

	loc, err := time.LoadLocation("Europe/Prague")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	// Tracked from the first day of this month: its rent is the first payment.
	cutover := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
	const leases = 60
	var file bytes.Buffer
	if err := leasing.WriteSynthPortfolio(&file, leasing.SynthOptions{Count: leases, Seed: 1, Today: today, Cutover: &cutover}); err != nil {
		t.Fatal(err)
	}
	parsed, problems := leasing.ParseImportCSV(bytes.NewReader(file.Bytes()), 3, today)
	if len(problems) != 0 || len(parsed) != leases {
		t.Fatalf("synthetic portfolio: %d leases, problems %v", len(parsed), problems)
	}
	count := func(query string, args ...any) int {
		t.Helper()
		var n int
		if err := e.pool.QueryRow(ctx, query, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// Dry run: everything is checked against the database, nothing is written.
	if res, err := e.leases.ImportBatch(ctx, orgID, &ownerID, parsed, true); err != nil || len(res) != leases {
		t.Fatalf("dry run: %d leases, %v", len(res), err)
	}
	if n := count(`SELECT count(*) FROM leases WHERE org_id = $1`, orgID); n != 0 {
		t.Fatalf("the dry run wrote %d leases", n)
	}
	if len(e.leaseJob.started) != 0 {
		t.Fatalf("the dry run started %d lifecycles", len(e.leaseJob.started))
	}
	res, err := e.leases.ImportBatch(ctx, orgID, &ownerID, parsed, false)
	if err != nil || len(res) != leases {
		t.Fatalf("import: %d leases, %v", len(res), err)
	}
	if len(e.leaseJob.started) != leases {
		t.Fatalf("%d lifecycles started for %d leases", len(e.leaseJob.started), leases)
	}
	// The same file again is refused as a whole: the variable symbols are taken.
	if _, err := e.leases.ImportBatch(ctx, orgID, &ownerID, parsed, false); err == nil || !strings.Contains(err.Error(), "variable symbol") {
		t.Fatalf("second import of the same file: %v", err)
	}
	if n := count(`SELECT count(*) FROM leases WHERE org_id = $1 AND origin = 'imported' AND state = 'active'`, orgID); n != leases {
		t.Fatalf("%d active imported leases", n)
	}

	// The schedule: nothing before the cutover, every posting balances, and
	// every tenant has a share of this month's rent.
	if n := count(`SELECT count(*) FROM payment_obligations WHERE org_id = $1 AND due_on < $2`, orgID, cutover); n != 0 {
		t.Fatalf("%d obligations before the cutover", n)
	}
	if n := count(`SELECT count(*) FROM (SELECT posting_id FROM ledger_entries WHERE org_id = $1 GROUP BY posting_id
		HAVING sum(amount) <> 0) x`, orgID); n != 0 {
		t.Fatalf("%d unbalanced postings", n)
	}
	type rentShare struct {
		lease    uuid.UUID
		split    uuid.UUID
		symbol   string
		position int
		amount   int64
		due      time.Time
		tenants  int
	}
	rows, err := e.pool.Query(ctx, `SELECT l.id, s.id, coalesce(l.variable_symbol, l.code::text), p.position, s.amount, o.due_on,
		  (SELECT count(*) FROM lease_parties x WHERE x.lease_id = l.id AND x.role <> 'landlord')
		FROM obligation_splits s
		JOIN payment_obligations o ON o.id = s.obligation_id
		JOIN leases l ON l.id = s.lease_id
		JOIN lease_parties p ON p.id = s.party_id
		WHERE l.org_id = $1 AND o.kind = 'rent' AND o.period = $2
		ORDER BY l.code, p.position`, orgID, cutover.Format("2006-01"))
	if err != nil {
		t.Fatal(err)
	}
	var shares []rentShare
	byLease := map[uuid.UUID]int{}
	var order []uuid.UUID
	for rows.Next() {
		var s rentShare
		if err := rows.Scan(&s.lease, &s.split, &s.symbol, &s.position, &s.amount, &s.due, &s.tenants); err != nil {
			t.Fatal(err)
		}
		if _, seen := byLease[s.lease]; !seen {
			byLease[s.lease] = len(order)
			order = append(order, s.lease)
		}
		shares = append(shares, s)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(order) != leases || len(shares) <= leases {
		t.Fatalf("this month's rent: %d shares of %d leases", len(shares), len(order))
	}

	// The payments of the month, one scenario per lease (all its tenants pay
	// the same way).
	scenarios := []string{"exact", "exact", "exact", "exact", "no-ss", "wrong-vs", "partial", "no-vs", "unpaid", "excess"}
	account := e.mockAccount(ownerTok, orgID)
	sent := map[string]int{}
	scenarioOf := map[uuid.UUID]string{}
	var unpaid rentShare
	for _, s := range shares {
		sc := scenarios[byLease[s.lease]%len(scenarios)]
		scenarioOf[s.lease] = sc
		tx := leasing.Transaction{ExternalID: "synt-" + s.split.String(), BookedOn: today, Amount: s.amount, Currency: "CZK",
			VariableSymbol: s.symbol, SpecificSymbol: strconv.Itoa(s.position), CounterpartyName: "Synt Platce",
			Remittance: "SYNT " + sc}
		switch sc {
		case "no-ss":
			tx.SpecificSymbol = ""
		case "wrong-vs":
			tx.VariableSymbol, tx.SpecificSymbol = "9999999999", "" // no lease pays with it
		case "partial":
			tx.Amount = s.amount/2 + 1 // an odd haléř: no share has this amount
		case "no-vs":
			tx.VariableSymbol, tx.SpecificSymbol = "", ""
		case "excess":
			tx.Amount = s.amount + 10_001
		case "unpaid":
			unpaid = s
			continue
		}
		sent[sc]++
		e.bank.Add(account, tx)
	}
	// The landlord's own payment leaving the account.
	e.bank.Add(account, leasing.Transaction{ExternalID: "synt-outgoing", BookedOn: today, Amount: -250_000, Currency: "CZK",
		Remittance: "SYNT outgoing"})
	total := 1
	for _, n := range sent {
		total += n
	}
	var sync struct{ New, Matched, Suggested int }
	e.must(200, "POST", orgPath+"/bank/sync", ownerTok, nil, &sync)
	if sync.New != total {
		t.Fatalf("sync stored %d of %d transactions: %+v", sync.New, total, sync)
	}
	// Overlapping syncs add nothing.
	var again struct{ New, Matched, Suggested int }
	e.must(200, "POST", orgPath+"/bank/sync", ownerTok, nil, &again)
	if again.New != 0 || again.Matched != 0 {
		t.Fatalf("second sync: %+v", again)
	}

	status := map[string]map[string]int{}
	srows, err := e.pool.Query(ctx, `SELECT remittance, match_status, count(*) FROM bank_transactions WHERE org_id = $1
		GROUP BY 1, 2`, orgID)
	if err != nil {
		t.Fatal(err)
	}
	for srows.Next() {
		var remit, st string
		var n int
		if err := srows.Scan(&remit, &st, &n); err != nil {
			t.Fatal(err)
		}
		sc := strings.TrimPrefix(remit, "SYNT ")
		if status[sc] == nil {
			status[sc] = map[string]int{}
		}
		status[sc][st] = n
	}
	if err := srows.Err(); err != nil {
		t.Fatal(err)
	}
	// Right symbols and amount: matched without the landlord.
	if got := status["exact"]; got["matched"] != sent["exact"] {
		t.Fatalf("exact payments: %v of %d", got, sent["exact"])
	}
	// A part or more than the share: never booked without the landlord.
	for _, sc := range []string{"partial", "excess"} {
		if got := status[sc]; got["suggested"] != sent[sc] {
			t.Fatalf("%s payments: %v of %d", sc, got, sent[sc])
		}
	}
	// A wrong or missing variable symbol is never matched by itself; by the
	// amount and date it is at most a suggestion.
	for _, sc := range []string{"wrong-vs", "no-vs"} {
		if got := status[sc]; got["matched"] != 0 || got["suggested"]+got["unmatched"] != sent[sc] {
			t.Fatalf("%s payments: %v of %d", sc, got, sent[sc])
		}
	}
	// Without the specific symbol a single tenant is matched; joint tenants
	// owing the same amount are a suggestion.
	if got := status["no-ss"]; got["matched"] == 0 || got["matched"]+got["suggested"] != sent["no-ss"] {
		t.Fatalf("payments without a specific symbol: %v of %d", got, sent["no-ss"])
	}
	if n := count(`SELECT count(*) FROM bank_transactions t JOIN obligation_splits s ON s.id = t.split_id
		JOIN leases l ON l.id = s.lease_id
		WHERE t.org_id = $1 AND t.remittance = 'SYNT no-ss' AND t.match_status <> 'matched'
		  AND (SELECT count(*) FROM lease_parties x WHERE x.lease_id = l.id AND x.role <> 'landlord') = 1`, orgID); n != 0 {
		t.Fatalf("%d single tenants without a specific symbol were not matched", n)
	}
	if got := status["outgoing"]; got["ignored"] != 1 {
		t.Fatalf("outgoing payment: %v", got)
	}
	if sync.Matched != status["exact"]["matched"]+status["no-ss"]["matched"] {
		t.Fatalf("sync %+v, statuses %v", sync, status)
	}
	incoming := total - 1
	t.Logf("pilot rehearsal: %d leases, %d incoming payments, %d matched automatically (%.0f %%), %d suggested, %d unmatched",
		leases, incoming, sync.Matched, 100*float64(sync.Matched)/float64(incoming), sync.Suggested, incoming-sync.Matched-sync.Suggested)
	for _, sc := range []string{"exact", "no-ss", "wrong-vs", "no-vs", "partial", "excess"} {
		t.Logf("pilot rehearsal: %-8s sent %2d: %v", sc, sent[sc], status[sc])
	}

	// The landlord confirms the suggestions: a partial payment leaves the
	// rest of the share open, an excess payment settles the share (the
	// surplus is not carried over: docs/runbooks/pilot-portfolio.md).
	type suggestion struct {
		id, split   uuid.UUID
		amount      int64
		share, paid int64
	}
	// The suggested share is the tenant's oldest open one (an opening balance
	// or an unpaid deposit comes before the rent): take a suggestion where
	// the payment is really less (more) than the suggested share.
	confirm := func(sc, cmp string) suggestion {
		t.Helper()
		var s suggestion
		if err := e.pool.QueryRow(ctx, `SELECT t.id, t.split_id, t.amount, s.amount FROM bank_transactions t
			JOIN obligation_splits s ON s.id = t.split_id
			WHERE t.org_id = $1 AND t.remittance = $2 AND t.match_status = 'suggested' AND t.amount `+cmp+` s.amount
			ORDER BY t.id LIMIT 1`, orgID, "SYNT "+sc).Scan(&s.id, &s.split, &s.amount, &s.share); err != nil {
			t.Fatalf("%s suggestion: %v", sc, err)
		}
		e.must(204, "POST", orgPath+"/bank/transactions/"+s.id.String()+"/match", ownerTok, map[string]any{"share_id": s.split}, nil)
		if err := e.pool.QueryRow(ctx, `SELECT paid_amount FROM obligation_splits WHERE id = $1`, s.split).Scan(&s.paid); err != nil {
			t.Fatal(err)
		}
		return s
	}
	if s := confirm("partial", "<"); s.paid != s.amount || s.paid >= s.share {
		t.Fatalf("confirmed partial payment: %+v", s)
	}
	if s := confirm("excess", ">"); s.paid != s.share || s.amount <= s.share {
		t.Fatalf("confirmed excess payment: %+v", s)
	}

	// Reminders of the lease that did not pay: its tenants have no account
	// and were not invited, so only the landlord hears about the escalation.
	if scenarioOf[unpaid.lease] != "unpaid" {
		t.Fatal("no unpaid lease in the rehearsal")
	}
	act := &leasing.Activities{S: e.leases}
	for _, stage := range []string{"overdue", "escalation"} {
		// Every tenant's share of the rent is unpaid (and whatever else fell due that day).
		if n, err := act.Remind(ctx, unpaid.lease, unpaid.due, stage); err != nil || n < unpaid.tenants {
			t.Fatalf("%s reminder: %d unpaid, %d tenants, %v", stage, n, unpaid.tenants, err)
		}
	}
	if n := count(`SELECT count(*) FROM lease_events WHERE lease_id = $1 AND kind = 'payment_escalated'`, unpaid.lease); n != 1 {
		t.Fatalf("%d escalation events", n)
	}
	if _, ok := e.outbox.Last(ownerEmail, "payment_escalation_landlord"); !ok {
		t.Fatal("the landlord was not told about the escalation")
	}
	for _, l := range parsed {
		for _, p := range l.Input.Parties {
			for _, key := range []string{"payment_overdue", "payment_escalation"} {
				if ms := e.outbox.All(p.Email, key); p.Email != "" && len(ms) != 0 {
					t.Fatalf("tenant %s without an accepted invitation got %s", p.Email, key)
				}
			}
		}
	}

	// Rent roll: every lease is listed; the lease that paid nothing owes what
	// fell due by today. The exports open.
	var rr rentRollDTO
	e.must(200, "GET", orgPath+"/portfolio/rent-roll", ownerTok, nil, &rr)
	if rr.Totals.Leases != leases {
		t.Fatalf("rent roll lists %d leases", rr.Totals.Leases)
	}
	var due int64
	if err := e.pool.QueryRow(ctx, `SELECT coalesce(sum(s.amount), 0)::bigint FROM obligation_splits s
		JOIN payment_obligations o ON o.id = s.obligation_id
		WHERE s.lease_id = $1 AND o.due_on <= $2`, unpaid.lease, today).Scan(&due); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range rr.Rows {
		if r.LeaseID != nil && *r.LeaseID == unpaid.lease {
			found = true
			if r.Debt == nil || *r.Debt != due {
				t.Fatalf("rent roll debt of the unpaid lease %v, due by today %d", r.Debt, due)
			}
		}
	}
	if !found {
		t.Fatal("the unpaid lease is missing in the rent roll")
	}
	var roll []byte
	if code := e.callRaw("GET", orgPath+"/portfolio/rent-roll?format=csv", ownerTok, &roll); code != 200 {
		t.Fatalf("rent roll csv: %d", code)
	}
	recs, err := csv.NewReader(bytes.NewReader(roll)).ReadAll()
	if err != nil || len(recs) != leases+1 {
		t.Fatalf("rent roll csv: %d records, %v", len(recs), err)
	}
	var xlsx []byte
	if code := e.callRaw("GET", orgPath+"/portfolio/rent-roll?format=xlsx", ownerTok, &xlsx); code != 200 || !strings.HasPrefix(string(xlsx), "PK") {
		t.Fatalf("rent roll xlsx: %d", code)
	}
	var ledger []byte
	if code := e.callRaw("GET", "/v1/leases/"+unpaid.lease.String()+"/ledger?format=csv", ownerTok, &ledger); code != 200 ||
		!strings.HasPrefix(string(ledger), "booked_on,") {
		t.Fatalf("ledger csv: %d %s", code, fmt.Sprintf("%.60s", ledger))
	}
}
