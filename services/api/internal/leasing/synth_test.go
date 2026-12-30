package leasing

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// A synthetic portfolio is a valid existing-leases file with the mix the
// pilot rehearsal needs, and the same options give the same bytes.
func TestSynthPortfolio(t *testing.T) {
	today := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	o := SynthOptions{Count: 60, Seed: 1, Today: today}
	var a, b bytes.Buffer
	if err := WriteSynthPortfolio(&a, o); err != nil {
		t.Fatal(err)
	}
	if err := WriteSynthPortfolio(&b, o); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a.Bytes(), b.Bytes()) {
		t.Fatal("the same options gave different files")
	}
	leases, problems := ParseImportCSV(bytes.NewReader(a.Bytes()), 3, today)
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	if len(leases) != 60 {
		t.Fatalf("%d leases", len(leases))
	}
	var joint, fixed, rooms, ownSymbol, heldDeposit, unpaidDeposit, opening, withEmail, tenants int
	symbols := map[string]bool{}
	for _, l := range leases {
		in := l.Input
		tenants += len(in.Parties)
		if len(in.Parties) > 1 {
			joint++
		}
		if in.Lease.EndsOn != nil {
			fixed++
		}
		if in.Lease.Template == "pokoj" {
			rooms++
		}
		if in.VariableSymbol != "" {
			ownSymbol++
			if symbols[in.VariableSymbol] {
				t.Fatalf("variable symbol %s used twice", in.VariableSymbol)
			}
			symbols[in.VariableSymbol] = true
		}
		switch {
		case in.Lease.Deposit > 0 && in.DepositHeld:
			heldDeposit++
		case in.Lease.Deposit > 0:
			unpaidDeposit++
		}
		for _, p := range in.Parties {
			if p.OpeningBalance > 0 {
				opening++
			}
			if p.Email != "" {
				withEmail++
				if !strings.HasSuffix(p.Email, "@"+SynthEmailDomain) {
					t.Fatalf("e-mail %s is not on the reserved test domain", p.Email)
				}
			}
		}
		if in.Lease.PayeeIBAN != SynthIBAN || in.Lease.PayeeName != SynthPayee {
			t.Fatalf("payee %s %s", in.Lease.PayeeIBAN, in.Lease.PayeeName)
		}
	}
	for name, n := range map[string]int{"joint tenancies": joint, "fixed terms": fixed, "rooms": rooms,
		"own symbols": ownSymbol, "lease-code symbols": len(leases) - ownSymbol, "held deposits": heldDeposit,
		"unpaid deposits": unpaidDeposit, "opening balances": opening, "tenants with e-mail": withEmail,
		"tenants without e-mail": tenants - withEmail} {
		if n == 0 {
			t.Errorf("the portfolio has no %s", name)
		}
	}
	if tenants <= len(leases) {
		t.Fatalf("%d tenants for %d leases", tenants, len(leases))
	}

	// Another seed changes amounts, a fixed cutover is written to every lease.
	cut := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	var c bytes.Buffer
	if err := WriteSynthPortfolio(&c, SynthOptions{Count: 5, Seed: 2, Today: today, Cutover: &cut, PayeeName: "Jiná správa",
		FirstSymbol: 5001}); err != nil {
		t.Fatal(err)
	}
	leases, problems = ParseImportCSV(bytes.NewReader(c.Bytes()), 3, today)
	if len(problems) != 0 || len(leases) != 5 {
		t.Fatalf("second file: %d leases, problems %v", len(leases), problems)
	}
	for _, l := range leases {
		if !l.Input.CutoverOn.Equal(cut) || l.Input.Lease.PayeeName != "Jiná správa" {
			t.Fatalf("lease %s: cutover %v, payee %s", l.Ref, l.Input.CutoverOn, l.Input.Lease.PayeeName)
		}
	}
	if leases[0].Input.VariableSymbol != "5001" {
		t.Fatalf("first symbol %q", leases[0].Input.VariableSymbol)
	}
}
