package integration

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/text/encoding/charmap"

	"github.com/terrareality/terrareality/services/api/internal/leasing"
)

type statementResult struct {
	DryRun     bool     `json:"dry_run"`
	Stored     bool     `json:"stored"`
	Encoding   string   `json:"encoding"`
	Columns    []string `json:"columns"`
	Mapping    map[string]string
	Total      int `json:"total"`
	New        int `json:"new"`
	Duplicates int `json:"duplicates"`
	Matched    int `json:"matched"`
	Suggested  int `json:"suggested"`
	Unmatched  int `json:"unmatched"`
	Ignored    int `json:"ignored"`
	Errors     []struct {
		Line    int    `json:"line"`
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
	Rows []struct {
		Line        int    `json:"line"`
		Amount      int64  `json:"amount"`
		Status      string `json:"status"`
		MatchStatus string `json:"match_status"`
		MatchNote   string `json:"match_note"`
		Name        string `json:"counterparty_name"`
		Account     string `json:"counterparty_account"`
	} `json:"rows"`
	Truncated bool `json:"rows_truncated"`
}

// M10 acceptance: a landlord without open banking adds the account by its
// IBAN and uploads the bank's CSV export (Windows-1250, semicolons, decimal
// commas). The preview stores nothing; the import stores and matches the
// transactions by the rules of a bank sync; the same file again adds
// nothing, an overlapping file adds only what is new, a file with a broken
// line is refused as a whole with the line number, and a file without
// transaction ids is deduplicated by the fingerprint. Another organization
// cannot import into the account.
func TestBankStatementImport(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	ownerTok, orgID := e.ownerOrg("statement-owner")
	ownerID := e.userID(ownerTok)
	otherTok, otherOrg := e.ownerOrg("statement-other")
	orgPath := "/v1/orgs/" + orgID.String()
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

	// Two paper leases: Dana alone (17 500 a month), Eva and Ben jointly (10 000 each).
	lease := func(vs string, rent, services int64, template string, parties ...map[string]any) uuid.UUID {
		t.Helper()
		var d importedDetail
		e.must(201, "POST", orgPath+"/leases/import", ownerTok, map[string]any{"template": template, "starts_on": "2024-02-01",
			"rent_amount": rent, "services_amount": services, "deposit_amount": rent, "deposit_held": true, "due_day": 15,
			"payee_iban": "CZ65 0800 0000 1920 0014 5399", "payee_name": "Zkušební správa", "property_address": "Vzorová " + vs + ", Kolín",
			"variable_symbol": vs, "cutover_on": cutover.Format("2006-01-02"), "parties": parties}, &d)
		return d.Lease.ID
	}
	dana := lease("5501", 1_500_000, 250_000, "byt_doba_neurcita", map[string]any{"name": "Dana Vzorek", "role": "tenant"})
	lease("5502", 2_000_000, 0, "spolecny_najem", map[string]any{"name": "Eva Malá", "role": "co_tenant"},
		map[string]any{"name": "Ben Velký", "role": "co_tenant"})

	// The account by its IBAN: linked at once, the same IBAN gives the same account.
	type account struct {
		ID            uuid.UUID         `json:"id"`
		Provider      string            `json:"provider"`
		Status        string            `json:"status"`
		Iban          string            `json:"iban"`
		LastSyncedAt  *time.Time        `json:"last_synced_at"`
		ImportMapping map[string]string `json:"import_mapping"`
	}
	var acc, again account
	e.must(201, "POST", orgPath+"/bank/accounts", ownerTok, map[string]any{"iban": "cz65 0800 0000 1920 0014 5399"}, &acc)
	if acc.Provider != "file" || acc.Status != "linked" || acc.Iban != "CZ65 0800 0000 1920 0014 5399" || acc.ImportMapping != nil {
		t.Fatalf("account %+v", acc)
	}
	e.must(201, "POST", orgPath+"/bank/accounts", ownerTok, map[string]any{"iban": "CZ6508000000192000145399"}, &again)
	if again.ID != acc.ID {
		t.Fatal("the same IBAN created a second account")
	}
	var p problem
	if code := e.call("POST", orgPath+"/bank/accounts", ownerTok, map[string]any{"iban": "CZ00 0800 0000 1920 0014 5399"}, &p); code != 422 || p.Code != "invalid_iban" {
		t.Fatalf("invalid IBAN: %d %+v", code, p)
	}
	statements := orgPath + "/bank/connections/" + acc.ID.String() + "/statements"
	day := today.Format("02.01.2006")
	const header = "Datum zaúčtování;Částka;Měna;VS;SS;KS;Protiúčet;Kód banky;Název protiúčtu;Zpráva pro příjemce;ID transakce\r\n"
	file := func(lines ...string) string {
		t.Helper()
		raw, err := charmap.Windows1250.NewEncoder().String("Výpis z účtu;19-2000145399/0800\r\n\r\n" + header + strings.Join(lines, "\r\n") + "\r\n")
		if err != nil {
			t.Fatal(err)
		}
		return base64.StdEncoding.EncodeToString([]byte(raw))
	}
	rows := []string{
		day + ";17 500,00;CZK;0000005501;1;0308;1234567890;0100;Dana Vzorek;nájem;T-1", // matched
		day + ";10000,00;CZK;5502;;;2222222222;0300;Eva Malá;nájem;T-2",                // two tenants owe it: suggested
		day + ";10000,00;CZK;5502;2;;3333333333;0300;Ben Velký;nájem;T-3",              // matched
		day + ";5000,00;CZK;5501;1;;1234567890;0100;Dana Vzorek;doplatek;T-4",          // another amount: suggested
		day + ";-1 200,50;CZK;;;;19-123;0800;ČEZ Prodej;záloha;T-5",                    // outgoing: ignored
		day + ";999,00;CZK;;;;;;Neznámý plátce;dar;T-6",                                // unmatched
	}
	want := func(name string, got statementResult, total, added, dup, matched, suggested, unmatched, ignored int, stored bool) {
		t.Helper()
		if len(got.Errors) != 0 || got.Total != total || got.New != added || got.Duplicates != dup || got.Matched != matched ||
			got.Suggested != suggested || got.Unmatched != unmatched || got.Ignored != ignored || got.Stored != stored {
			t.Fatalf("%s: %+v", name, got)
		}
	}
	stored := func() int { return count(`SELECT count(*) FROM bank_transactions WHERE org_id = $1`, orgID) }

	// The preview: everything the import would do, nothing written.
	var preview statementResult
	e.must(200, "POST", statements, ownerTok, map[string]any{"content": file(rows...), "filename": "vypis.csv", "dry_run": true}, &preview)
	want("preview", preview, 6, 6, 0, 2, 2, 1, 1, false)
	if !preview.DryRun || preview.Encoding != "windows-1250" || len(preview.Columns) != 11 || len(preview.Rows) != 6 ||
		preview.Mapping["date"] != "Datum zaúčtování" || preview.Mapping["transaction_id"] != "ID transakce" {
		t.Fatalf("preview %+v", preview)
	}
	if r := preview.Rows[0]; r.Line != 4 || r.Amount != 1_750_000 || r.Status != "new" || r.MatchStatus != "matched" ||
		r.Name != "Dana Vzorek" || r.Account != "1234567890/0100" {
		t.Fatalf("first row %+v", r)
	}
	if r := preview.Rows[1]; r.MatchStatus != "suggested" || !strings.Contains(r.MatchNote, "several tenants") {
		t.Fatalf("second row %+v", r)
	}
	if stored() != 0 || count(`SELECT count(*) FROM obligation_splits WHERE org_id = $1 AND paid_amount > 0`, orgID) != 0 ||
		count(`SELECT count(*) FROM audit_events WHERE org_id = $1 AND action = 'bank.statement_import'`, orgID) != 0 {
		t.Fatal("the preview wrote something")
	}

	// The import.
	var res statementResult
	e.must(200, "POST", statements, ownerTok, map[string]any{"content": file(rows...), "filename": "vypis.csv"}, &res)
	want("import", res, 6, 6, 0, 2, 2, 1, 1, true)
	if stored() != 6 {
		t.Fatalf("%d transactions stored", stored())
	}
	if n := count(`SELECT count(*) FROM bank_transactions WHERE org_id = $1 AND external_id = 'T-1' AND match_status = 'matched'
		AND variable_symbol = '5501' AND specific_symbol = '1' AND constant_symbol = '308' AND counterparty_account = '1234567890/0100'`, orgID); n != 1 {
		t.Fatal("the matched transaction is not stored as read")
	}
	// The payment is booked like one from the bank: the share, the ledger, the event.
	if n := count(`SELECT count(*) FROM obligation_splits s JOIN payment_obligations o ON o.id = s.obligation_id
		WHERE s.lease_id = $1 AND o.period = $2 AND s.paid_amount = 1750000`, dana, cutover.Format("2006-01")); n != 1 {
		t.Fatal("Dana's rent is not paid")
	}
	if n := count(`SELECT count(*) FROM ledger_entries WHERE lease_id = $1 AND account = 'cash' AND amount = 1750000`, dana); n != 1 {
		t.Fatal("no cash posting of the payment")
	}
	if n := count(`SELECT count(*) FROM lease_events WHERE lease_id = $1 AND kind = 'payment_recorded' AND payload->'data'->>'source' = 'bank'`, dana); n != 1 {
		t.Fatal("no payment event")
	}
	if n := count(`SELECT count(*) FROM audit_events WHERE org_id = $1 AND action = 'bank.statement_import' AND actor_id = $2
		AND diff->>'filename' = 'vypis.csv' AND diff->>'new' = '6' AND diff->>'matched' = '2'`, orgID, ownerID); n != 1 {
		t.Fatalf("%d audit records of the import", n)
	}
	// The mapping is saved with the account and the bank page shows it.
	var overview struct {
		Connections  []account `json:"connections"`
		Transactions []struct {
			MatchStatus    string `json:"match_status"`
			ConstantSymbol string `json:"constant_symbol"`
		} `json:"transactions"`
	}
	e.must(200, "GET", orgPath+"/bank", ownerTok, nil, &overview)
	if len(overview.Connections) != 1 || overview.Connections[0].LastSyncedAt == nil ||
		overview.Connections[0].ImportMapping["amount"] != "Částka" || len(overview.Transactions) != 6 {
		t.Fatalf("overview %+v", overview)
	}

	// The same file again adds nothing.
	var twice statementResult
	e.must(200, "POST", statements, ownerTok, map[string]any{"content": file(rows...)}, &twice)
	want("the same file", twice, 6, 0, 6, 0, 0, 0, 0, true)
	if stored() != 6 || twice.Rows[0].Status != "duplicate" || twice.Rows[0].MatchStatus != "matched" {
		t.Fatalf("the same file: %d stored, %+v", stored(), twice.Rows[0])
	}
	if n := count(`SELECT count(*) FROM obligation_splits WHERE org_id = $1 AND paid_amount > 0`, orgID); n != 2 {
		t.Fatalf("%d shares paid after the second import", n)
	}

	// An overlapping statement adds only the new transaction (Eva with her specific symbol).
	var overlap statementResult
	e.must(200, "POST", statements, ownerTok, map[string]any{"content": file(rows[4], rows[5],
		day+";10000,00;CZK;5502;1;;2222222222;0300;Eva Malá;nájem;T-7")}, &overlap)
	want("overlap", overlap, 3, 1, 2, 1, 0, 0, 0, true)

	// A broken line: reported with its number, nothing of the file stored.
	var bad statementResult
	e.must(200, "POST", statements, ownerTok, map[string]any{"content": file(
		day+";100,00;CZK;;;;;;Nový plátce;;T-8",
		day+";sto korun;CZK;;;;;;Nový plátce;;T-9",
		"31.02.2026;100,00;CZK;;;;;;Nový plátce;;T-10")}, &bad)
	if bad.Stored || len(bad.Errors) != 2 || bad.Errors[0].Line != 5 || bad.Errors[0].Code != "invalid_amount" ||
		bad.Errors[1].Line != 6 || bad.Errors[1].Code != "invalid_date" || bad.New != 0 {
		t.Fatalf("broken file: %+v", bad)
	}
	if stored() != 7 {
		t.Fatalf("a broken file stored transactions: %d", stored())
	}

	// A file of another shape (no id column, other headers): the saved
	// mapping does not fit, the columns are recognized again, and two equal
	// payments of one day are both kept. Read again, nothing is added.
	plain := base64.StdEncoding.EncodeToString([]byte("Datum;Objem;VS;SS;Zpráva\n" +
		today.Format("2006-01-02") + ";17500;5501;1;nájem dopředu\n" +
		today.Format("2006-01-02") + ";17500;5501;1;nájem dopředu\n"))
	var twins statementResult
	e.must(200, "POST", statements, ownerTok, map[string]any{"content": plain}, &twins)
	want("twins", twins, 2, 2, 0, 2, 0, 0, 0, true)
	if twins.Encoding != "utf-8" || twins.Mapping["date"] != "Datum" || twins.Mapping["transaction_id"] != "" {
		t.Fatalf("twins %+v", twins)
	}
	e.must(200, "POST", statements, ownerTok, map[string]any{"content": plain}, &twins)
	want("twins again", twins, 2, 0, 2, 0, 0, 0, 0, true)
	if stored() != 9 {
		t.Fatalf("%d transactions after the twins", stored())
	}
	// The saved mapping of the first export is kept (not replaced without save_mapping).
	e.must(200, "GET", orgPath+"/bank", ownerTok, nil, &overview)
	if overview.Connections[0].ImportMapping["date"] != "Datum zaúčtování" {
		t.Fatalf("saved mapping %+v", overview.Connections[0].ImportMapping)
	}

	// An explicit mapping for unknown headers, saved on request.
	custom := base64.StdEncoding.EncodeToString([]byte("When,Credit,Ref\n" + today.Format("2006-01-02") + ",\"1,500.00\",123456\n"))
	var mapped statementResult
	e.must(200, "POST", statements, ownerTok, map[string]any{"content": custom, "dry_run": true}, &mapped)
	if len(mapped.Errors) != 1 || mapped.Errors[0].Code != "mapping_mismatch" && mapped.Errors[0].Code != "mapping_required" ||
		strings.Join(mapped.Columns, "|") != "When|Credit|Ref" {
		t.Fatalf("unknown headers: %+v", mapped)
	}
	e.must(200, "POST", statements, ownerTok, map[string]any{"content": custom, "save_mapping": true,
		"mapping": map[string]any{"date": "When", "amount": "Credit", "variable_symbol": "Ref"}}, &mapped)
	want("custom mapping", mapped, 1, 1, 0, 0, 0, 1, 0, true)
	e.must(200, "GET", orgPath+"/bank", ownerTok, nil, &overview)
	if m := overview.Connections[0].ImportMapping; m["date"] != "When" || m["amount"] != "Credit" {
		t.Fatalf("mapping not saved: %+v", m)
	}

	// Another organization cannot import into the account; a sync leaves a
	// file account alone.
	if code := e.call("POST", statements, otherTok, map[string]any{"content": plain}, &p); code != 404 && code != 403 {
		t.Fatalf("another organization's token: %d %+v", code, p)
	}
	if code := e.call("POST", "/v1/orgs/"+otherOrg.String()+"/bank/connections/"+acc.ID.String()+"/statements", otherTok,
		map[string]any{"content": plain}, &p); code != 404 || p.Code != "connection_not_found" {
		t.Fatalf("another organization's path: %d %+v", code, p)
	}
	var sync struct{ New, Matched, Suggested int }
	e.must(200, "POST", orgPath+"/bank/sync", ownerTok, nil, &sync)
	if sync.New != 0 || stored() != 10 {
		t.Fatalf("sync of a file account: %+v, %d stored", sync, stored())
	}

	// The operator's path (terractl bank import): by IBAN; a dry run for an
	// unknown IBAN leaves no account behind, the import creates it.
	dry, _, err := e.leases.ImportStatementBatch(ctx, orgID, "CZ65 0800 0000 1920 0014 5399", []byte("Datum;Objem\n"+today.Format("2006-01-02")+";1\n"),
		leasing.StatementOptions{DryRun: true})
	if err != nil || dry.New != 1 || dry.Stored || stored() != 10 {
		t.Fatalf("operator dry run: %+v, %v", dry, err)
	}
	const second = "CZ4701000000001234567890"
	if _, _, err := e.leases.ImportStatementBatch(ctx, orgID, second, []byte("Datum;Objem\n"+today.Format("2006-01-02")+";1\n"),
		leasing.StatementOptions{DryRun: true}); err != nil {
		t.Fatal(err)
	}
	if n := count(`SELECT count(*) FROM bank_connections WHERE org_id = $1`, orgID); n != 1 {
		t.Fatalf("a dry run created an account: %d", n)
	}
	op, conn, err := e.leases.ImportStatementBatch(ctx, orgID, second, []byte("Datum;Objem\n"+today.Format("2006-01-02")+";1\n"),
		leasing.StatementOptions{Filename: "second.csv"})
	if err != nil || !op.Stored || op.New != 1 || conn.Provider != "file" || conn.Iban != second {
		t.Fatalf("operator import: %+v %+v %v", op, conn, err)
	}
	if n := count(`SELECT count(*) FROM audit_events WHERE org_id = $1 AND action = 'bank.statement_import' AND actor_id IS NULL
		AND diff->>'source' = 'terractl'`, orgID); n != 1 {
		t.Fatalf("%d audit records of the operator import", n)
	}
	if _, _, err := e.leases.ImportStatementBatch(ctx, orgID, "not-an-iban", []byte("x"), leasing.StatementOptions{}); err == nil {
		t.Fatal("an invalid account was accepted")
	}
}

// The synthetic statement (terractl bank synth) read back through the
// import gives the outcome the pilot rehearsal asserts for the mock bank:
// the file path and the bank path match the same way.
func TestSynthStatementThroughImport(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	ownerTok, orgID := e.ownerOrg("synth-statement")
	ownerID := e.userID(ownerTok)
	now := time.Now().In(time.FixedZone("CET", 3600))
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	cutover := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
	var portfolio strings.Builder
	if err := leasing.WriteSynthPortfolio(&portfolio, leasing.SynthOptions{Count: 30, Seed: 2, Today: today, Cutover: &cutover}); err != nil {
		t.Fatal(err)
	}
	parsed, problems := leasing.ParseImportCSV(strings.NewReader(portfolio.String()), 3, today)
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	if _, err := e.leases.ImportBatch(ctx, orgID, &ownerID, parsed, false); err != nil {
		t.Fatal(err)
	}
	rows, err := e.pool.Query(ctx, `SELECT l.id::text, coalesce(l.variable_symbol, l.code::text), p.position, p.name, s.amount
		FROM obligation_splits s JOIN payment_obligations o ON o.id = s.obligation_id JOIN leases l ON l.id = s.lease_id
		JOIN lease_parties p ON p.id = s.party_id
		WHERE l.org_id = $1 AND o.kind = 'rent' AND o.period = $2 ORDER BY l.code, p.position`, orgID, cutover.Format("2006-01"))
	if err != nil {
		t.Fatal(err)
	}
	var shares []leasing.SynthShare
	for rows.Next() {
		var s leasing.SynthShare
		if err := rows.Scan(&s.Lease, &s.Symbol, &s.Position, &s.Name, &s.Amount); err != nil {
			t.Fatal(err)
		}
		shares = append(shares, s)
	}
	if err := rows.Err(); err != nil || len(shares) < 30 {
		t.Fatalf("%d shares, %v", len(shares), err)
	}
	for _, enc := range []string{"windows-1250", "utf-8"} {
		var file strings.Builder
		sent, err := leasing.WriteSynthStatement(&file, shares, leasing.SynthStatementOptions{Account: leasing.SynthIBAN, Day: today, Encoding: enc})
		if err != nil {
			t.Fatal(err)
		}
		total := 0
		for _, n := range sent {
			total += n
		}
		res, _, err := e.leases.ImportStatementBatch(ctx, orgID, leasing.SynthIBAN, []byte(file.String()), leasing.StatementOptions{Filename: "synth.csv"})
		if err != nil || len(res.Errors) != 0 || res.Total != total || res.Encoding != enc {
			t.Fatalf("%s: %+v, %v", enc, res, err)
		}
		if enc == "utf-8" { // the same statement in another encoding: all duplicates
			if res.New != 0 || res.Duplicates != total {
				t.Fatalf("second reading: %+v", res)
			}
			continue
		}
		// Right symbols and amount are matched; a part or an excess is a
		// suggestion; a wrong or missing symbol is never matched by itself.
		if res.New != total || res.Ignored != sent["outgoing"] || res.Matched < sent["exact"] ||
			res.Matched > sent["exact"]+sent["no-ss"] || res.Suggested < sent["partial"]+sent["excess"] ||
			res.Matched+res.Suggested+res.Unmatched+res.Ignored != total {
			t.Fatalf("synthetic statement: sent %v, result %+v", sent, res)
		}
		t.Logf("synthetic statement: %d transactions, %d matched, %d suggested, %d unmatched, %d outgoing (sent %v)",
			total, res.Matched, res.Suggested, res.Unmatched, res.Ignored, sent)
	}
}
