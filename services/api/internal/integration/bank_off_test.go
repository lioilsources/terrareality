package integration

import (
	"context"
	"encoding/base64"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/text/encoding/charmap"
)

// The pilot runs without an open-banking provider (BANK_PROVIDER=off, the
// lease service without a bank): the overview says so, linking is refused
// with its own code and creates nothing, a connection linked under an
// earlier provider is neither finished nor synced, and an account added by
// its IBAN still takes a statement file whose payments are matched.
func TestBankProviderOff(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	ownerTok, orgID := e.ownerOrg("bank-off")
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
	type overview struct {
		LinkingEnabled *bool `json:"linking_enabled"`
		Connections    []struct {
			ID       uuid.UUID `json:"id"`
			Provider string    `json:"provider"`
		} `json:"connections"`
	}
	linking := func() overview {
		t.Helper()
		var o overview
		e.must(200, "GET", orgPath+"/bank", ownerTok, nil, &o)
		if o.LinkingEnabled == nil {
			t.Fatal("linking_enabled is not sent")
		}
		return o
	}

	// With a provider (the mock) the overview offers linking and it works.
	if o := linking(); !*o.LinkingEnabled {
		t.Fatal("linking_enabled is false with a provider")
	}
	var link struct {
		Connection struct {
			ID     uuid.UUID `json:"id"`
			Status string    `json:"status"`
		} `json:"connection"`
	}
	e.must(201, "POST", orgPath+"/bank/connections", ownerTok, map[string]any{"redirect_uri": "http://web.test/banka"}, &link)
	if link.Connection.Status != "linked" {
		t.Fatalf("mock connection %+v", link)
	}

	// Switched off.
	e.leases.Bank = nil
	if o := linking(); *o.LinkingEnabled || len(o.Connections) != 1 {
		t.Fatalf("overview with the provider off: %+v", o)
	}
	var p problem
	if code := e.call("POST", orgPath+"/bank/connections", ownerTok, map[string]any{"redirect_uri": "http://web.test/banka"}, &p); code != 409 || p.Code != "bank_linking_disabled" {
		t.Fatalf("linking with the provider off: %d %+v", code, p)
	}
	if n := count(`SELECT count(*) FROM bank_connections WHERE org_id = $1`, orgID); n != 1 {
		t.Fatalf("the refused link left a connection: %d rows", n)
	}
	p = problem{}
	if code := e.call("POST", orgPath+"/bank/connections/"+link.Connection.ID.String()+"/finish", ownerTok, nil, &p); code != 409 || p.Code != "bank_linking_disabled" {
		t.Fatalf("finishing with the provider off: %d %+v", code, p)
	}

	// The earlier connection is skipped by the sync on request and by the
	// periodic job (bank_sync), and is not marked as synced.
	var synced struct {
		New       int `json:"new"`
		Matched   int `json:"matched"`
		Suggested int `json:"suggested"`
	}
	e.must(200, "POST", orgPath+"/bank/sync", ownerTok, nil, &synced)
	if synced.New != 0 || synced.Matched != 0 || synced.Suggested != 0 {
		t.Fatalf("sync with the provider off: %+v", synced)
	}
	if err := e.leases.SyncAll(ctx); err != nil {
		t.Fatalf("periodic sync with the provider off: %v", err)
	}
	if n := count(`SELECT count(*) FROM bank_connections WHERE id = $1 AND last_synced_at IS NULL`, link.Connection.ID); n != 1 {
		t.Fatal("the skipped connection was marked as synced")
	}

	// Statement files keep working: a paper lease, the account by its IBAN,
	// one payment with the lease's symbol.
	var d importedDetail
	e.must(201, "POST", orgPath+"/leases/import", ownerTok, map[string]any{"template": "byt_doba_neurcita", "starts_on": "2024-02-01",
		"rent_amount": 1_500_000, "services_amount": 250_000, "deposit_amount": 1_500_000, "deposit_held": true, "due_day": 15,
		"payee_iban": "CZ65 0800 0000 1920 0014 5399", "payee_name": "Zkušební správa", "property_address": "Vzorová 5601, Kolín",
		"variable_symbol": "5601", "cutover_on": cutover.Format("2006-01-02"),
		"parties": []map[string]any{{"name": "Dana Vzorek", "role": "tenant"}}}, &d)
	var acc struct {
		ID       uuid.UUID `json:"id"`
		Provider string    `json:"provider"`
		Status   string    `json:"status"`
	}
	e.must(201, "POST", orgPath+"/bank/accounts", ownerTok, map[string]any{"iban": "CZ65 0800 0000 1920 0014 5399"}, &acc)
	if acc.Provider != "file" || acc.Status != "linked" {
		t.Fatalf("account %+v", acc)
	}
	raw, err := charmap.Windows1250.NewEncoder().String("Výpis z účtu;19-2000145399/0800\r\n\r\n" +
		"Datum zaúčtování;Částka;Měna;VS;SS;KS;Protiúčet;Kód banky;Název protiúčtu;Zpráva pro příjemce;ID transakce\r\n" +
		today.Format("02.01.2006") + ";17 500,00;CZK;0000005601;1;0308;1234567890;0100;Dana Vzorek;nájem;OFF-1\r\n")
	if err != nil {
		t.Fatal(err)
	}
	var res statementResult
	e.must(200, "POST", orgPath+"/bank/connections/"+acc.ID.String()+"/statements", ownerTok,
		map[string]any{"content": base64.StdEncoding.EncodeToString([]byte(raw)), "filename": "vypis.csv"}, &res)
	if len(res.Errors) != 0 || !res.Stored || res.Total != 1 || res.New != 1 || res.Matched != 1 {
		t.Fatalf("statement with the provider off: %+v", res)
	}
	if n := count(`SELECT count(*) FROM bank_transactions WHERE connection_id = $1 AND match_status = 'matched'`, acc.ID); n != 1 {
		t.Fatalf("matched transactions of the file account: %d", n)
	}
	// The file account's sync on request stays a no-op.
	e.must(200, "POST", orgPath+"/bank/sync", ownerTok, nil, &synced)
	if synced.New != 0 {
		t.Fatalf("sync after the statement: %+v", synced)
	}
}

// GET /v1/me tells clients whether SMS phone verification is switched on,
// so they hide the phone form on an instance without an SMS gateway.
func TestMeReportsPhoneVerification(t *testing.T) {
	e := newEnv(t)
	em := uniqueEmail("phone-flag")
	tok := e.register(em)
	e.verifyEmail(em)
	enabled := func() bool {
		t.Helper()
		var me struct {
			PhoneVerificationEnabled *bool `json:"phone_verification_enabled"`
		}
		e.must(200, "GET", "/v1/me", tok, nil, &me)
		if me.PhoneVerificationEnabled == nil {
			t.Fatal("phone_verification_enabled is not sent")
		}
		return *me.PhoneVerificationEnabled
	}
	if !enabled() {
		t.Fatal("phone verification reported off while it is on")
	}
	e.acct.Cfg.DisablePhoneVerification = true
	if enabled() {
		t.Fatal("phone verification reported on while it is off")
	}
}
