package main

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	neturl "net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/terrareality/terrareality/services/api/internal/db"
	"github.com/terrareality/terrareality/services/api/internal/leasing"
	platformdb "github.com/terrareality/terrareality/services/api/internal/platform/db"
)

// TestPilotRehearsalCLI is the rehearsal of an onboarding the way the
// operator runs it on QA (docs/runbooks/pilot-portfolio.md), against a
// database (TEST_DATABASE_URL): a synthetic portfolio is written, checked
// and imported; a synthetic statement of the month is written, previewed and
// imported, and read again adds nothing; a broken statement is refused with
// the line; the leases nobody paid are cancelled as a wrong import; in the
// end the rehearsal data is purged and the leases of another account stay.
//
// The commands run as a login role in terra_service, the way terractl runs
// in the api container of a deployed stack (DATABASE_URL there is the
// runtime role, not the schema owner): the setup is the owner's.
func TestPilotRehearsalCLI(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := platformdb.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := platformdb.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	q := db.New(pool)
	now := time.Now()
	name := fmt.Sprintf("Zkušební správa %d", now.UnixNano())
	u, err := q.CreateUser(ctx, db.CreateUserParams{Email: fmt.Sprintf("spravce-%d@example.cz", now.UnixNano()),
		DisplayName: "Karel Správce", Locale: "cs"})
	if err != nil {
		t.Fatal(err)
	}
	o, err := q.CreateOrganization(ctx, db.CreateOrganizationParams{Kind: "company", Name: name, JurisdictionCode: "CZ"})
	if err != nil {
		t.Fatal(err)
	}
	if err := q.AddMembership(ctx, db.AddMembershipParams{OrgID: o.ID, UserID: u.ID, Role: "owner"}); err != nil {
		t.Fatal(err)
	}
	operator := operatorPool(ctx, t, pool, url)
	// Every command starts with this check; the runtime role must pass it without DDL.
	if err := platformdb.Migrate(ctx, operator); err != nil {
		t.Fatalf("schema check as the runtime role: %v", err)
	}
	svc := &leasing.Service{Pool: operator, Log: slog.Default()}
	count := func(query string) int {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, query, o.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	const leases = 20
	dir := t.TempDir()
	portfolio, statement := filepath.Join(dir, "leases.csv"), filepath.Join(dir, "statement.csv")
	today := pragueDay(now)
	cutover := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
	var out bytes.Buffer

	// leases synth -> leases import --dry-run -> leases import
	if err := synthLeases([]string{"--count", fmt.Sprint(leases), "--seed", "5", "--cutover", cutover.Format("2006-01-02"),
		"--out", portfolio}, now, &out); err != nil {
		t.Fatal(err)
	}
	for _, dry := range []bool{true, false} {
		f, err := os.Open(portfolio)
		if err != nil {
			t.Fatal(err)
		}
		err = importLeases(ctx, svc, name, f, dry, now, &out)
		f.Close()
		if err != nil {
			t.Fatalf("leases import (dry run %v): %v\n%s", dry, err, out.String())
		}
		if n := count("SELECT count(*) FROM leases WHERE org_id = $1"); (dry && n != 0) || (!dry && n != leases) {
			t.Fatalf("leases import (dry run %v): %d leases", dry, n)
		}
	}

	// bank synth -> bank import --dry-run -> bank import -> the same file again
	out.Reset()
	if err := bankSynthCmd(ctx, operator, []string{"--org", name, "--encoding", "windows-1250", "--out", statement}, now, &out); err != nil {
		t.Fatalf("bank synth: %v", err)
	}
	if !strings.Contains(out.String(), "transactions for the rent of "+today.Format("2006-01")) {
		t.Fatalf("bank synth output: %s", out.String())
	}
	content, err := os.ReadFile(statement)
	if err != nil {
		t.Fatal(err)
	}
	transactions := "SELECT count(*) FROM bank_transactions WHERE org_id = $1"
	out.Reset()
	if err := importStatement(ctx, svc, name, leasing.SynthIBAN, content, leasing.StatementOptions{DryRun: true, Filename: statement}, &out); err != nil {
		t.Fatalf("bank import --dry-run: %v\n%s", err, out.String())
	}
	if !strings.Contains(out.String(), "dry run: nothing was stored") || !strings.Contains(out.String(), "windows-1250") ||
		count(transactions) != 0 || count("SELECT count(*) FROM bank_connections WHERE org_id = $1") != 0 {
		t.Fatalf("bank import --dry-run wrote something:\n%s", out.String())
	}
	out.Reset()
	if err := importStatement(ctx, svc, name, leasing.SynthIBAN, content, leasing.StatementOptions{Filename: statement}, &out); err != nil {
		t.Fatalf("bank import: %v\n%s", err, out.String())
	}
	stored := count(transactions)
	if stored == 0 || !strings.Contains(out.String(), fmt.Sprintf("transactions %d: new %d, duplicates 0", stored, stored)) ||
		!strings.Contains(out.String(), "matched automatically") || strings.Contains(out.String(), "dry run") {
		t.Fatalf("bank import: %d stored\n%s", stored, out.String())
	}
	t.Logf("pilot rehearsal (CLI): %s", strings.TrimSpace(out.String()))
	paid := count("SELECT count(DISTINCT lease_id) FROM obligation_splits WHERE org_id = $1 AND paid_amount > 0")
	if paid == 0 {
		t.Fatal("no lease was paid by the statement")
	}
	out.Reset()
	if err := importStatement(ctx, svc, o.ID.String(), leasing.SynthIBAN, content, leasing.StatementOptions{}, &out); err != nil ||
		!strings.Contains(out.String(), fmt.Sprintf("new 0, duplicates %d", stored)) || count(transactions) != stored {
		t.Fatalf("the same statement again: %v\n%s", err, out.String())
	}

	// A broken line: printed with its number, nothing stored.
	out.Reset()
	if err := importStatement(ctx, svc, name, leasing.SynthIBAN, []byte("Datum;Objem\n1.12.2026;100\n2.12.2026;sto\n"),
		leasing.StatementOptions{}, &out); err == nil || !strings.Contains(out.String(), "line 3:") || count(transactions) != stored {
		t.Fatalf("broken statement: %v\n%s", err, out.String())
	}
	if m, err := parseStatementMap("date=Datum, amount = Objem"); err != nil || m.Date != "Datum" || m.Amount != "Objem" {
		t.Fatalf("--map: %+v %v", m, err)
	}
	if _, err := parseStatementMap("iban=X"); err == nil {
		t.Fatal("--map accepted an unknown field")
	}
	if m, err := parseStatementMap(""); m != nil || err != nil {
		t.Fatalf("empty --map: %+v %v", m, err)
	}

	// leases cancel-import --all: the leases without a payment, dry run first.
	out.Reset()
	if err := cancelImports(ctx, svc, name, nil, "rehearsal: wrong cutover", true, &out); err != nil ||
		!strings.Contains(out.String(), fmt.Sprintf("dry run: %d leases", leases-paid)) ||
		count("SELECT count(*) FROM leases WHERE org_id = $1 AND state = 'cancelled'") != 0 {
		t.Fatalf("cancel-import --dry-run: %v\n%s", err, out.String())
	}
	if err := cancelImports(ctx, svc, name, nil, "rehearsal: wrong cutover", false, &out); err != nil {
		t.Fatalf("cancel-import: %v\n%s", err, out.String())
	}
	if n := count("SELECT count(*) FROM leases WHERE org_id = $1 AND state = 'cancelled'"); n != leases-paid {
		t.Fatalf("%d leases cancelled, %d had no payment", n, leases-paid)
	}
	if n := count(`SELECT count(*) FROM payment_obligations o JOIN leases l ON l.id = o.lease_id
		WHERE l.org_id = $1 AND l.state = 'cancelled' AND o.status = 'open'`); n != 0 {
		t.Fatalf("%d open obligations on cancelled leases", n)
	}
	// A lease by its variable symbol; one with a payment is refused.
	var symbol string
	if err := pool.QueryRow(ctx, `SELECT coalesce(l.variable_symbol, l.code::text) FROM leases l WHERE l.org_id = $1 AND l.state <> 'cancelled'
		ORDER BY l.code LIMIT 1`, o.ID).Scan(&symbol); err != nil {
		t.Fatal(err)
	}
	if err := cancelImports(ctx, svc, name, []string{symbol}, "x", false, &out); err == nil || !strings.Contains(err.Error(), "payments were recorded") {
		t.Fatalf("cancelling a paid lease: %v", err)
	}
	if err := cancelImports(ctx, svc, name, []string{"no-such-lease"}, "x", false, &out); err == nil {
		t.Fatal("an unknown lease reference was accepted")
	}

	// leases purge-synth ends the rehearsal: the generator's leases go for
	// good, cancelled and paid ones alike, with the statement account. Two
	// leases paid to another account stand for a real portfolio and stay.
	other := filepath.Join(dir, "other.csv")
	if err := synthLeases([]string{"--count", "2", "--seed", "9", "--cutover", cutover.Format("2006-01-02"),
		"--payee-iban", "CZ4701000000001234567890", "--payee-name", "Jiná správa s.r.o.", "--first-vs", "8800000001",
		"--out", other}, now, &out); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(other)
	if err != nil {
		t.Fatal(err)
	}
	err = importLeases(ctx, svc, name, f, false, now, &out)
	f.Close()
	if err != nil {
		t.Fatalf("import of the leases that stay: %v\n%s", err, out.String())
	}
	const (
		allLeases = "SELECT count(*) FROM leases WHERE org_id = $1"
		kept      = `SELECT (SELECT count(*) FROM lease_parties p JOIN leases l ON l.id = p.lease_id WHERE l.org_id = $1 AND l.payee_iban <> '` + leasing.SynthIBAN + `')
			+ 100 * (SELECT count(*) FROM payment_obligations b JOIN leases l ON l.id = b.lease_id WHERE l.org_id = $1 AND l.payee_iban <> '` + leasing.SynthIBAN + `')
			+ 10000 * (SELECT count(*) FROM lease_events e JOIN leases l ON l.id = e.lease_id WHERE l.org_id = $1 AND l.payee_iban <> '` + leasing.SynthIBAN + `')
			+ 1000000 * (SELECT count(*) FROM ledger_entries e JOIN leases l ON l.id = e.lease_id WHERE l.org_id = $1 AND l.payee_iban <> '` + leasing.SynthIBAN + `')`
		everything = `SELECT (SELECT count(*) FROM lease_parties WHERE org_id = $1) + 100 * (SELECT count(*) FROM payment_obligations WHERE org_id = $1)
			+ 10000 * (SELECT count(*) FROM lease_events WHERE org_id = $1) + 1000000 * (SELECT count(*) FROM ledger_entries WHERE org_id = $1)`
		purges = "SELECT count(*) FROM audit_events WHERE org_id = $1 AND action = 'lease.purge_synthetic'"
	)
	keptBefore := count(kept)
	if keptBefore%100 == 0 || keptBefore < 100 {
		t.Fatalf("the leases that stay have no parties or no obligations (%d)", keptBefore)
	}
	unchanged := func(step string) {
		t.Helper()
		if count(allLeases) != leases+2 || count(transactions) != stored || count(kept) != keptBefore || count(purges) != 0 {
			t.Fatalf("%s changed something: %d leases, %d transactions, %d purge records", step, count(allLeases), count(transactions), count(purges))
		}
	}
	// A tenant with a real address makes a lease more than rehearsal data: nothing is deleted.
	var party uuid.UUID
	var email *string
	if err := pool.QueryRow(ctx, `SELECT p.id, p.email::text FROM lease_parties p JOIN leases l ON l.id = p.lease_id
		WHERE l.org_id = $1 AND l.payee_iban = $2 AND p.role <> 'landlord' ORDER BY l.code, p.position LIMIT 1`, o.ID, leasing.SynthIBAN).
		Scan(&party, &email); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "UPDATE lease_parties SET email = 'najemnik@example.org' WHERE id = $1", party); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := purgeSynth(ctx, svc, name, false, &out); err == nil || !strings.Contains(err.Error(), "more than rehearsal data") {
		t.Fatalf("purge-synth with a real tenant address: %v\n%s", err, out.String())
	}
	unchanged("a refused purge (real address)")
	if _, err := pool.Exec(ctx, "UPDATE lease_parties SET email = $2 WHERE id = $1", party, email); err != nil {
		t.Fatal(err)
	}
	// A payment of the statement account matched to a lease that stays: nothing is deleted.
	var tx uuid.UUID
	if err := pool.QueryRow(ctx, "SELECT id FROM bank_transactions WHERE org_id = $1 AND split_id IS NULL ORDER BY id LIMIT 1", o.ID).Scan(&tx); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE bank_transactions SET split_id = (SELECT s.id FROM obligation_splits s JOIN leases l ON l.id = s.lease_id
		WHERE l.org_id = $2 AND l.payee_iban <> $3 ORDER BY s.id LIMIT 1) WHERE id = $1`, tx, o.ID, leasing.SynthIBAN); err != nil {
		t.Fatal(err)
	}
	if err := purgeSynth(ctx, svc, name, false, &out); err == nil || !strings.Contains(err.Error(), "matched to other leases") {
		t.Fatalf("purge-synth with a payment matched elsewhere: %v\n%s", err, out.String())
	}
	unchanged("a refused purge (payment matched elsewhere)")
	if _, err := pool.Exec(ctx, "UPDATE bank_transactions SET split_id = NULL WHERE id = $1", tx); err != nil {
		t.Fatal(err)
	}
	// Dry run, then for good; the second time there is nothing left.
	out.Reset()
	if err := purgeSynth(ctx, svc, name, true, &out); err != nil ||
		!strings.Contains(out.String(), fmt.Sprintf("dry run: %d synthetic leases", leases)) ||
		!strings.Contains(out.String(), fmt.Sprintf("1 statement accounts and %d transactions", stored)) {
		t.Fatalf("purge-synth --dry-run: %v\n%s", err, out.String())
	}
	unchanged("purge-synth --dry-run")
	out.Reset()
	if err := purgeSynth(ctx, svc, o.ID.String(), false, &out); err != nil || !strings.Contains(out.String(), "deleted for good") {
		t.Fatalf("purge-synth: %v\n%s", err, out.String())
	}
	t.Logf("pilot rehearsal (CLI): %s", strings.TrimSpace(out.String()))
	if count(allLeases) != 2 || count(transactions) != 0 || count("SELECT count(*) FROM bank_connections WHERE org_id = $1") != 0 {
		t.Fatalf("after purge-synth: %d leases, %d transactions", count(allLeases), count(transactions))
	}
	// Parties, obligations, events and ledger entries: those of the two leases are untouched and
	// the organization has no other left.
	if count(kept) != keptBefore || count(everything) != keptBefore {
		t.Fatalf("the leases that stay: %d before, %d after, %d rows of the organization in all", keptBefore, count(kept), count(everything))
	}
	if count(purges) != 1 {
		t.Fatalf("%d audit records of the purge", count(purges))
	}
	if err := purgeSynth(ctx, svc, name, false, &out); err == nil || !strings.Contains(err.Error(), "has no lease of terractl leases synth") {
		t.Fatalf("purge-synth on an organization without rehearsal data: %v", err)
	}
}

// operatorPool connects as a fresh login role that is only a member of
// terra_service, like the api and worker of a deployed stack.
func operatorPool(ctx context.Context, t *testing.T, owner *pgxpool.Pool, ownerURL string) *pgxpool.Pool {
	t.Helper()
	role := fmt.Sprintf("terra_op_test_%d", time.Now().UnixNano())
	password := fmt.Sprintf("p%d", time.Now().UnixNano())
	if _, err := owner.Exec(ctx, "CREATE ROLE "+pgx.Identifier{role}.Sanitize()+
		" LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE IN ROLE terra_service PASSWORD '"+password+"'"); err != nil {
		t.Fatalf("create the runtime role: %v", err)
	}
	u, err := neturl.Parse(ownerURL)
	if err != nil {
		t.Fatal(err)
	}
	u.User = neturl.UserPassword(role, password)
	p, err := platformdb.Open(ctx, u.String())
	if err != nil {
		_, _ = owner.Exec(ctx, "DROP ROLE "+pgx.Identifier{role}.Sanitize())
		t.Fatalf("connect as the runtime role: %v", err)
	}
	// Registered after the owner pool's cleanup, so it runs before it.
	t.Cleanup(func() {
		p.Close()
		if _, err := owner.Exec(context.Background(), "DROP ROLE "+pgx.Identifier{role}.Sanitize()); err != nil {
			t.Errorf("drop role %s: %v", role, err)
		}
	})
	return p
}
