package leasing

import (
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
)

const testIBAN = "CZ6508000000192000145399"

// An export in the shape of a Czech bank's CSV: lines about the account
// first, a semicolon-separated quoted table, decimal commas, Czech dates.
const fioLike = "\uFEFF\"accountId\";\"2000145399\"\n\"bankId\";\"2010\"\n\"currency\";\"CZK\"\n\n" +
	"\"ID pohybu\";\"Datum\";\"Objem\";\"Měna\";\"Protiúčet\";\"Název protiúčtu\";\"Kód banky\";\"KS\";\"VS\";\"SS\";\"Zpráva pro příjemce\";\"Typ\"\n" +
	"\"26000000001\";\"02.12.2026\";\"15250,00\";\"CZK\";\"1234567890\";\"Dana Vzorek\";\"0100\";\"0308\";\"0000004401\";\"1\";\"nájem prosinec\";\"Bezhotovostní příjem\"\n" +
	"\"26000000002\";\"03.12.2026\";\"-2 500,50\";\"CZK\";\"19-2000145399\";\"ČEZ Prodej\";\"0800\";\"\";\"77\";\"\";\"záloha elektřina\";\"Bezhotovostní platba\"\n" +
	"\"26000000003\";\"5.12.2026\";\"7 600\";\"CZK\";\"\";\"\";\"\";\"\";\"\";\"\";\"VS:4402 SS:2 nájem\";\"Vklad\"\n" +
	"\n"

func TestParseStatementKnownExport(t *testing.T) {
	ps := ParseStatement([]byte(fioLike), testIBAN, nil)
	if len(ps.Errors) != 0 {
		t.Fatalf("errors: %+v", ps.Errors)
	}
	if ps.Encoding != "utf-8" || ps.Delimiter != ";" || ps.HeaderLine != 5 || len(ps.Columns) != 12 {
		t.Fatalf("file: %q %q header line %d, %d columns", ps.Encoding, ps.Delimiter, ps.HeaderLine, len(ps.Columns))
	}
	want := StatementMapping{Date: "Datum", Amount: "Objem", Currency: "Měna", VariableSymbol: "VS", SpecificSymbol: "SS",
		ConstantSymbol: "KS", CounterpartyAccount: "Protiúčet", CounterpartyBank: "Kód banky", CounterpartyName: "Název protiúčtu",
		Message: "Zpráva pro příjemce", TransactionID: "ID pohybu"}
	if ps.Mapping != want {
		t.Fatalf("guessed mapping %+v", ps.Mapping)
	}
	if len(ps.Rows) != 3 {
		t.Fatalf("%d rows", len(ps.Rows))
	}
	a := ps.Rows[0]
	if a.Line != 6 || a.Tx != (Transaction{ExternalID: "26000000001", BookedOn: ymd("2026-12-02"), Amount: 1_525_000, Currency: "CZK",
		VariableSymbol: "4401", SpecificSymbol: "1", ConstantSymbol: "308", CounterpartyName: "Dana Vzorek",
		CounterpartyAccount: "1234567890/0100", Remittance: "nájem prosinec"}) {
		t.Fatalf("first row %+v", a)
	}
	if b := ps.Rows[1].Tx; b.Amount != -250_050 || b.CounterpartyAccount != "19-2000145399/0800" || b.CounterpartyName != "ČEZ Prodej" {
		t.Fatalf("outgoing row %+v", b)
	}
	// Symbols only in the message are found as with the bank API.
	if c := ps.Rows[2]; c.Line != 8 || c.Tx.Amount != 760_000 || c.Tx.VariableSymbol != "4402" || c.Tx.SpecificSymbol != "2" ||
		!c.Tx.BookedOn.Equal(ymd("2026-12-05")) {
		t.Fatalf("deposit row %+v", c)
	}
}

func TestParseStatementWindows1250(t *testing.T) {
	text := "Datum zaúčtování;Částka;Měna;Variabilní symbol;Název protistrany;Zpráva\r\n" +
		"2026-12-02;15250,00;CZK;4401;Jiří Žluťoučký;nájem – prosinec\r\n"
	raw, err := charmap.Windows1250.NewEncoder().String(text)
	if err != nil {
		t.Fatal(err)
	}
	ps := ParseStatement([]byte(raw), testIBAN, nil)
	if len(ps.Errors) != 0 || len(ps.Rows) != 1 {
		t.Fatalf("%+v", ps)
	}
	if ps.Encoding != "windows-1250" || ps.Mapping.Date != "Datum zaúčtování" || ps.Mapping.Amount != "Částka" ||
		ps.Rows[0].Tx.CounterpartyName != "Jiří Žluťoučký" || ps.Rows[0].Tx.Remittance != "nájem – prosinec" {
		t.Fatalf("decoded %+v", ps)
	}
	// No id column: the fingerprint, stable across encodings of the same line.
	utf := ParseStatement([]byte(text), testIBAN, nil)
	if id := ps.Rows[0].Tx.ExternalID; !strings.HasPrefix(id, "fp:") || id != utf.Rows[0].Tx.ExternalID {
		t.Fatalf("fingerprints %q and %q", id, utf.Rows[0].Tx.ExternalID)
	}
	other := ParseStatement([]byte(text), "CZ0000000000000000000000", nil)
	if other.Rows[0].Tx.ExternalID == utf.Rows[0].Tx.ExternalID {
		t.Fatal("the fingerprint ignores the account")
	}
}

func TestParseStatementCustomMapping(t *testing.T) {
	file := "Booked,Credit,Ref,Payer,Note\n" +
		"12/03/2026,\"1,234.50\",4401,Dana,rent\n" +
		"12/03/2026,\"1,234.50\",4401,Dana,rent\n" +
		"13/03/2026,900,,Petr,\n" +
		",,,,total 3\n"
	// Unknown headers: the file is described so the columns can be mapped.
	ps := ParseStatement([]byte(file), testIBAN, nil)
	if len(ps.Errors) != 1 || ps.Errors[0].Code != "mapping_required" || len(ps.Rows) != 0 ||
		strings.Join(ps.Columns, "|") != "Booked|Credit|Ref|Payer|Note" {
		t.Fatalf("unmapped: %+v", ps)
	}
	m := StatementMapping{Date: "booked", Amount: "Credit", VariableSymbol: "Ref", CounterpartyName: "Payer", Message: "Note"}
	ps = ParseStatement([]byte(file), testIBAN, &m)
	if len(ps.Errors) != 0 || len(ps.Rows) != 3 || ps.Delimiter != "," {
		t.Fatalf("mapped: %+v", ps)
	}
	first, twin := ps.Rows[0].Tx, ps.Rows[1].Tx
	if first.Amount != 123_450 || !first.BookedOn.Equal(ymd("2026-03-12")) || first.Currency != "CZK" {
		t.Fatalf("row %+v", first)
	}
	// Two identical payments on one statement are both kept, and the file
	// read again gives the same ids.
	if twin.ExternalID != first.ExternalID+"#2" {
		t.Fatalf("twin ids %q %q", first.ExternalID, twin.ExternalID)
	}
	again := ParseStatement([]byte(file), testIBAN, &m)
	for i := range ps.Rows {
		if ps.Rows[i].Tx.ExternalID != again.Rows[i].Tx.ExternalID {
			t.Fatal("ids differ between two readings of one file")
		}
	}
	// A mapping that names a column the file does not have.
	bad := StatementMapping{Date: "Booked", Amount: "Amount"}
	if ps := ParseStatement([]byte(file), testIBAN, &bad); len(ps.Errors) != 1 || ps.Errors[0].Code != "mapping_mismatch" {
		t.Fatalf("mismatch: %+v", ps.Errors)
	}
	if ps := ParseStatement([]byte(file), testIBAN, &StatementMapping{Date: "Booked"}); len(ps.Errors) != 1 || ps.Errors[0].Code != "mapping_required" {
		t.Fatalf("no amount column: %+v", ps.Errors)
	}
}

func TestParseStatementBadRows(t *testing.T) {
	file := "Datum;Objem;VS\n" +
		"02.12.2026;15250,00;4401\n" +
		"32.12.2026;100;1\n" +
		"03.12.2026;sto korun;2\n" +
		"04.12.2026;1,234;3\n"
	ps := ParseStatement([]byte(file), testIBAN, nil)
	if len(ps.Rows) != 1 || len(ps.Errors) != 3 {
		t.Fatalf("%d rows, errors %+v", len(ps.Rows), ps.Errors)
	}
	for i, want := range []struct {
		line int
		code string
	}{{3, "invalid_date"}, {4, "invalid_amount"}, {5, "invalid_amount"}} {
		if e := ps.Errors[i]; e.Line != want.line || e.Code != want.code {
			t.Fatalf("error %d: %+v", i, e)
		}
	}
	for _, empty := range []string{"", "Datum;Objem\n", "Datum;Objem\n;\n"} {
		if ps := ParseStatement([]byte(empty), testIBAN, nil); len(ps.Errors) != 1 || ps.Errors[0].Code != "statement_empty" {
			t.Fatalf("%q: %+v", empty, ps.Errors)
		}
	}
	if ps := ParseStatement(make([]byte, MaxStatementBytes+1), testIBAN, nil); ps.Errors[0].Code != "statement_too_large" {
		t.Fatalf("large: %+v", ps.Errors)
	}
	dup := "ID pohybu;Datum;Objem\n7;02.12.2026;1\n7;02.12.2026;1\n"
	if ps := ParseStatement([]byte(dup), testIBAN, nil); len(ps.Errors) != 1 || ps.Errors[0].Code != "duplicate_id" || ps.Errors[0].Line != 3 {
		t.Fatalf("duplicate id: %+v", ps.Errors)
	}
}

func TestParseStatementAmount(t *testing.T) {
	for in, want := range map[string]int64{"1 234,50": 123_450, "-1.234,50": -123_450, "1,234.50": 123_450, "1234": 123_400,
		"12,5": 1_250, "+15000.00": 1_500_000, " 15\u00a0000,00 ": 1_500_000, "15000-": -1_500_000, "\u22127": -700, ",5": 50, "0": 0} {
		if got, err := parseStatementAmount(in); err != nil || got != want {
			t.Errorf("%q: %d, %v (want %d)", in, got, err, want)
		}
	}
	for _, in := range []string{"", "abc", "1,234", "1.2.3", "1,2,3", "12 Kč", "1e3", "99999999999999"} {
		if got, err := parseStatementAmount(in); err == nil {
			t.Errorf("%q: %d without an error", in, got)
		}
	}
}

func TestParseStatementDate(t *testing.T) {
	want := ymd("2026-12-02")
	for _, in := range []string{"2026-12-02", "2.12.2026", "02.12.2026", "2. 12. 2026", "02/12/2026", "2026/12/02", "20261202",
		"02.12.2026 10:15:00", "2026-12-02T10:15:00+01:00", "2. 12. 2026 10:15"} {
		if got, err := parseStatementDate(in); err != nil || !got.Equal(want) {
			t.Errorf("%q: %v, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "32.12.2026", "2.13.2026", "prosinec", "02.12.26", "02.12.1899"} {
		if got, err := parseStatementDate(in); err == nil {
			t.Errorf("%q: %v without an error", in, got)
		}
	}
}

func TestSymbolDigits(t *testing.T) {
	for in, want := range map[string]string{"0000004401": "4401", " 12 ": "12", "": "", "0": "", "12a": "", "12345678901": ""} {
		if got := symbolDigits(in); got != want {
			t.Errorf("%q: %q (want %q)", in, got, want)
		}
	}
}

func TestStatementMappingSet(t *testing.T) {
	var m StatementMapping
	for _, key := range StatementFieldKeys() {
		if !m.Set(key, "col-"+key) {
			t.Fatalf("unknown key %s", key)
		}
	}
	if m.Set("iban", "x") || m.Date != "col-date" || m.TransactionID != "col-transaction_id" || m.CounterpartyBank != "col-counterparty_bank_code" || m.Empty() {
		t.Fatalf("%+v", m)
	}
}
