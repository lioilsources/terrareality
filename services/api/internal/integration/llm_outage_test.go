package integration

import (
	"bytes"
	"context"
	"encoding/csv"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/terrareality/terrareality/services/api/internal/ai"
	"github.com/terrareality/terrareality/services/api/internal/leasing"
)

// countedTransport counts the requests the model's client tries to send.
type countedTransport struct {
	n    atomic.Int32
	next http.RoundTripper
}

func (c *countedTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	c.n.Add(1)
	return c.next.RoundTrip(r)
}

// The Spark is off: LLM_BASE_URL points at an address nobody listens on. What
// the pilot "one property manager with existing leases" does every day runs
// without the model and never calls it: the import of the leases, their
// schedule, the bank statement with its matching, the reminders, the rent
// roll and its export. The one thing on that path the model does write, the
// portfolio summary, falls back to the rules instead of failing.
func TestLLMOutage(t *testing.T) {
	ctx := context.Background()
	// A port that was just closed refuses connections.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	dead := "http://" + ln.Addr().String() + "/v1"
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	wire := &countedTransport{next: http.DefaultTransport}
	llm := ai.NewClient(dead, "key", "model") // as app.LLM builds it from LLM_BASE_URL
	llm.HTTP = &http.Client{Timeout: 5 * time.Second, Transport: wire}
	if _, err := llm.SummarizePortfolio(ctx, ai.PortfolioFacts{}); err == nil {
		t.Fatal("the dead endpoint answered")
	}
	if wire.n.Load() != 1 {
		t.Fatalf("%d requests for one call", wire.n.Load())
	}

	e := newEnvModel(t, llm)
	ownerTok, orgID := e.ownerOrg("outage-manager")
	ownerID, ownerEmail := e.userID(ownerTok), e.emailOf(ownerTok)
	orgPath := "/v1/orgs/" + orgID.String()
	loc, err := time.LoadLocation("Europe/Prague")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	cutover := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)

	// Import: dry run, then for real.
	leases := 2 * len(leasing.SynthScenarios) // every way of paying twice
	var file bytes.Buffer
	if err := leasing.WriteSynthPortfolio(&file, leasing.SynthOptions{Count: leases, Seed: 11, Today: today, Cutover: &cutover}); err != nil {
		t.Fatal(err)
	}
	parsed, problems := leasing.ParseImportCSV(bytes.NewReader(file.Bytes()), 3, today)
	if len(problems) != 0 || len(parsed) != leases {
		t.Fatalf("synthetic portfolio: %d leases, problems %v", len(parsed), problems)
	}
	if res, err := e.leases.ImportBatch(ctx, orgID, &ownerID, parsed, true); err != nil || len(res) != leases {
		t.Fatalf("dry run: %d leases, %v", len(res), err)
	}
	if res, err := e.leases.ImportBatch(ctx, orgID, &ownerID, parsed, false); err != nil || len(res) != leases {
		t.Fatalf("import: %d leases, %v", len(res), err)
	}

	// The schedule: every tenant has a share of this month's rent.
	rows, err := e.pool.Query(ctx, `SELECT l.id::text, coalesce(l.variable_symbol, l.code::text), p.position, p.name, s.amount
		FROM obligation_splits s JOIN payment_obligations o ON o.id = s.obligation_id JOIN leases l ON l.id = s.lease_id
		JOIN lease_parties p ON p.id = s.party_id
		WHERE l.org_id = $1 AND o.kind = 'rent' AND o.period = $2 ORDER BY l.code, p.position`, orgID, cutover.Format("2006-01"))
	if err != nil {
		t.Fatal(err)
	}
	var shares []leasing.SynthShare
	scheduled := map[string]bool{}
	for rows.Next() {
		var s leasing.SynthShare
		if err := rows.Scan(&s.Lease, &s.Symbol, &s.Position, &s.Name, &s.Amount); err != nil {
			t.Fatal(err)
		}
		shares = append(shares, s)
		scheduled[s.Lease] = true
	}
	if err := rows.Err(); err != nil || len(scheduled) != leases {
		t.Fatalf("rent of this month is scheduled for %d of %d leases, %v", len(scheduled), leases, err)
	}

	// The bank statement from a file and its matching.
	var statement strings.Builder
	sent, err := leasing.WriteSynthStatement(&statement, shares, leasing.SynthStatementOptions{Account: leasing.SynthIBAN, Day: today})
	if err != nil {
		t.Fatal(err)
	}
	res, _, err := e.leases.ImportStatementBatch(ctx, orgID, leasing.SynthIBAN, []byte(statement.String()), leasing.StatementOptions{Filename: "outage.csv"})
	if err != nil || len(res.Errors) != 0 {
		t.Fatalf("statement: %+v, %v", res, err)
	}
	if res.Matched < sent["exact"] || res.Suggested < sent["partial"]+sent["excess"] {
		t.Fatalf("matching: sent %v, result %+v", sent, res)
	}

	// Reminders of a lease that paid nothing; the escalation reaches the landlord.
	var unpaid uuid.UUID
	var due time.Time
	if err := e.pool.QueryRow(ctx, `SELECT s.lease_id, o.due_on FROM obligation_splits s
		JOIN payment_obligations o ON o.id = s.obligation_id
		WHERE o.org_id = $1 AND o.kind = 'rent' AND o.period = $2 AND s.paid_amount = 0
		  AND NOT EXISTS (SELECT 1 FROM bank_transactions t WHERE t.split_id = s.id)
		ORDER BY s.lease_id LIMIT 1`, orgID, cutover.Format("2006-01")).Scan(&unpaid, &due); err != nil {
		t.Fatalf("no unpaid share after the statement: %v", err)
	}
	act := &leasing.Activities{S: e.leases}
	for _, stage := range []string{"overdue", "escalation"} {
		if n, err := act.Remind(ctx, unpaid, due, stage); err != nil || n == 0 {
			t.Fatalf("%s reminder: %d shares, %v", stage, n, err)
		}
	}
	if _, ok := e.outbox.Last(ownerEmail, "payment_escalation_landlord"); !ok {
		t.Fatal("the landlord was not told about the escalation")
	}

	// The overview, the rent roll and its exports.
	e.must(200, "GET", orgPath+"/portfolio", ownerTok, nil, nil)
	var rr rentRollDTO
	e.must(200, "GET", orgPath+"/portfolio/rent-roll", ownerTok, nil, &rr)
	if rr.Totals.Leases != leases {
		t.Fatalf("rent roll lists %d leases", rr.Totals.Leases)
	}
	var roll []byte
	if code := e.callRaw("GET", orgPath+"/portfolio/rent-roll?format=csv", ownerTok, &roll); code != 200 {
		t.Fatalf("rent roll csv: %d", code)
	}
	if recs, err := csv.NewReader(bytes.NewReader(roll)).ReadAll(); err != nil || len(recs) != leases+1 {
		t.Fatalf("rent roll csv: %d records, %v", len(recs), err)
	}
	var xlsx []byte
	if code := e.callRaw("GET", orgPath+"/portfolio/rent-roll?format=xlsx", ownerTok, &xlsx); code != 200 || !strings.HasPrefix(string(xlsx), "PK") {
		t.Fatalf("rent roll xlsx: %d", code)
	}

	// None of it asked the model for anything.
	if n := wire.n.Load(); n != 1 {
		t.Fatalf("the pilot path called the model %d times", n-1)
	}

	// The summary of the portfolio is the model's: with the model away the
	// owner gets the rules-based one (a suggestion either way, ADR 0003).
	var sum struct {
		Summary string `json:"summary"`
		Model   string `json:"model"`
	}
	e.must(201, "POST", orgPath+"/portfolio/summary", ownerTok, nil, &sum)
	rules, _ := ai.Mock{}.SummarizePortfolio(ctx, ai.PortfolioFacts{})
	if sum.Model != rules.Model || sum.Summary == "" {
		t.Fatalf("summary during the outage: %+v", sum)
	}
	if n := wire.n.Load(); n != 2 {
		t.Fatalf("the summary tried the model %d times", n-1)
	}
}
