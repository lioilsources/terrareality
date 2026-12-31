package leasing

import (
	"encoding/csv"
	"fmt"
	"io"
	"math/rand"
	"strconv"
	"time"
)

// A synthetic portfolio for rehearsing the onboarding of a property manager
// with existing leases (terractl leases synth): an existing-leases CSV in
// the format of ParseImportCSV with invented people and houses. Nothing in
// it is real: tenant names carry a running number, e-mail addresses use the
// reserved example.test domain (RFC 2606, undeliverable) and the streets do
// not exist. The mix covers what the import and the bank matching have to
// cope with: single tenants and joint tenancies with equal and unequal
// shares, fixed and indefinite terms, rooms, own variable symbols and the
// lease code, held and unpaid deposits, debts at the cutover and several
// due days. The same options always give the same file.

// SynthOptions describe a synthetic portfolio.
type SynthOptions struct {
	Count       int        // leases (rows: one per tenant)
	Seed        int64      // random amounts and start dates
	Today       time.Time  // the Prague calendar day the terms are relative to
	PayeeIBAN   string     // the landlord's account ("" = SynthIBAN)
	PayeeName   string     // the account holder ("" = SynthPayee)
	Cutover     *time.Time // cutover_on of every lease (nil: the import default)
	FirstSymbol int64      // first own variable symbol (0 = SynthFirstSymbol)
}

// Defaults of a synthetic portfolio. The IBAN is the documentation account
// the mock bank links to.
const (
	SynthIBAN        = "CZ6508000000192000145399"
	SynthPayee       = "Zkušební správa nemovitostí s.r.o."
	SynthFirstSymbol = 7700000001
	// SynthEmailDomain is reserved for testing (RFC 2606): mail to it is never delivered.
	SynthEmailDomain = "example.test"
)

var (
	synthHouses = []string{"Zkušební 1, Praha 4", "Vzorová 12, Praha 9", "Testovací 7, Brno", "Cvičná 3, Ostrava",
		"Ukázková 25, Plzeň", "Modelová 9, Kladno", "Pokusná 14, Praha 10", "Smyšlená 2, Beroun"}
	synthLayouts = []string{"1+kk", "1+1", "2+kk", "2+1", "3+kk", "3+1"}
	synthGiven   = []string{"Adam", "Barbora", "Cyril", "Dana", "Emil", "Filip", "Gabriela", "Hana", "Ivan", "Jitka",
		"Karel", "Lenka", "Marek", "Nela", "Oldřich", "Petra", "Radek", "Simona", "Tomáš", "Vendula"}
	synthFamily  = []string{"Vzorek", "Zkouška", "Ukázka", "Příklad", "Pokus", "Model", "Cvičenec", "Testovič"}
	synthDueDays = []int{15, 15, 15, 5, 10, 20, 25, 1}
)

// SynthPortfolio returns the records of a synthetic existing-leases CSV,
// the header (ImportColumns) first.
func SynthPortfolio(o SynthOptions) [][]string {
	if o.PayeeIBAN == "" {
		o.PayeeIBAN = SynthIBAN
	}
	if o.PayeeName == "" {
		o.PayeeName = SynthPayee
	}
	if o.FirstSymbol <= 0 {
		o.FirstSymbol = SynthFirstSymbol
	}
	today := day(o.Today)
	month := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
	rng := rand.New(rand.NewSource(o.Seed))
	czk := func(minor int64) string {
		if minor%100 == 0 {
			return strconv.FormatInt(minor/100, 10)
		}
		return fmt.Sprintf("%d,%02d", minor/100, minor%100)
	}
	out := [][]string{append([]string(nil), ImportColumns...)}
	tenant := 0
	for i := 0; i < o.Count; i++ {
		ref := fmt.Sprintf("synt-%03d", i+1)
		rent := int64(9000+500*rng.Intn(47)) * 100
		services := int64(1500+100*rng.Intn(41)) * 100
		starts := month.AddDate(0, -(6 + rng.Intn(70)), 0)
		tenants, template, ends := 1, "", ""
		var shares []string
		switch i % 10 {
		case 5: // fixed term, ending 8 to 20 months from now
			ends = month.AddDate(0, 9+rng.Intn(13), -1).Format("2006-01-02")
		case 6:
			template = "pokoj"
		case 7:
			tenants, template, shares = 2, "spolecny_najem", []string{"60", "40"}
			if i%20 == 7 {
				shares = []string{"50", "50"}
			}
		case 8:
			tenants, shares = 2, []string{"50", "50"} // joint tenants on a plain lease: role co_tenant
		case 9:
			tenants, template = 3, "spolecny_najem" // equal shares: 33.34 / 33.33 / 33.33
		}
		deposit, held := int64(0), ""
		if i%4 != 0 {
			deposit, held = rent*int64(1+i%2), "ano"
			if i%5 == 2 {
				held = "ne" // the deposit is still to be paid: an obligation at the cutover
			}
		}
		symbol := ""
		if i%7 != 3 { // the rest pays with the lease code
			symbol = strconv.FormatInt(o.FirstSymbol+int64(i), 10)
		}
		notice := ""
		if i%6 == 1 {
			notice = "3"
		}
		cutover := ""
		if o.Cutover != nil {
			cutover = day(*o.Cutover).Format("2006-01-02")
		}
		house := synthHouses[i%len(synthHouses)]
		unit := fmt.Sprintf("byt %d, %s", i/len(synthHouses)+1, synthLayouts[rng.Intn(len(synthLayouts))])
		for p := 0; p < tenants; p++ {
			tenant++
			rec := make([]string, len(ImportColumns))
			rec[0] = ref
			if p == 0 {
				copy(rec[1:], []string{house, "", unit, template, starts.Format("2006-01-02"), ends, czk(rent), czk(services),
					czk(deposit), held, strconv.Itoa(synthDueDays[i%len(synthDueDays)]), notice, o.PayeeIBAN, o.PayeeName,
					symbol, cutover})
			}
			rec[17] = fmt.Sprintf("%s %s %03d", synthGiven[tenant%len(synthGiven)], synthFamily[(tenant/3)%len(synthFamily)], tenant)
			if tenant%2 == 0 {
				rec[18] = fmt.Sprintf("najemnik-%03d@%s", tenant, SynthEmailDomain)
			}
			if p < len(shares) {
				rec[19] = shares[p]
			}
			switch {
			case p == 0 && i%9 == 4: // one month behind at the cutover
				rec[20] = czk(rent + services)
			case p == 0 && i%13 == 6:
				rec[20] = "1234,50"
			}
			out = append(out, rec)
		}
	}
	return out
}

// WriteSynthPortfolio writes the synthetic portfolio as a CSV with a note
// in the first comment line (ParseImportCSV skips lines starting with #).
func WriteSynthPortfolio(w io.Writer, o SynthOptions) error {
	recs := SynthPortfolio(o)
	cw := csv.NewWriter(w)
	if err := cw.Write(recs[0]); err != nil {
		return err
	}
	note := make([]string, 1, len(recs[0]))
	note[0] = fmt.Sprintf("# synthetic portfolio: %d leases, seed %d, generated for %s; no real persons or addresses",
		o.Count, o.Seed, day(o.Today).Format("2006-01-02"))
	if err := cw.Write(note); err != nil {
		return err
	}
	if err := cw.WriteAll(recs[1:]); err != nil {
		return err
	}
	cw.Flush()
	return cw.Error()
}
