package leasing

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/encoding/charmap"
)

// SynthShare is an open share of a month's rent a synthetic statement pays.
type SynthShare struct {
	Lease    string // groups the shares of one lease (all its tenants pay the same way)
	Symbol   string // the variable symbol the tenants pay with
	Position int    // the tenant's position: the specific symbol
	Name     string
	Amount   int64 // minor units
}

// SynthStatementOptions shape a synthetic statement.
type SynthStatementOptions struct {
	Account  string    // the landlord's account in the lines before the header
	Day      time.Time // the last booking day; payments are spread over the three days before
	Encoding string    // "" or "utf-8"; "windows-1250" as Czech bank exports
	NoIDs    bool      // leave the transaction id column out (duplicates then go by the fingerprint)
}

// SynthScenarios is how the leases of a synthetic statement pay, by the
// index of the lease modulo ten: the cases a real statement shows.
var SynthScenarios = []string{"exact", "exact", "exact", "exact", "no-ss", "wrong-vs", "partial", "no-vs", "unpaid", "excess"}

// SynthStatementColumns is the header of the synthetic statement (the shape
// of a Czech bank's CSV export, which GuessStatementMapping recognizes).
var SynthStatementColumns = []string{"ID pohybu", "Datum", "Objem", "Měna", "Protiúčet", "Název protiúčtu", "Kód banky",
	"KS", "VS", "SS", "Zpráva pro příjemce", "Typ"}

// SynthStatement builds the rows of a statement paying the shares: by the
// index of their lease, with the right symbols and amount (4 of 10), without
// the specific symbol, with a wrong or no variable symbol, with a part of
// the amount or more than it, or not at all; and two payments of the
// landlord leaving the account. It returns the rows and how many
// transactions each scenario got. The same input gives the same statement.
func SynthStatement(shares []SynthShare, o SynthStatementOptions) ([][]string, map[string]int) {
	amount := func(minor int64) string {
		sign := ""
		if minor < 0 {
			sign, minor = "-", -minor
		}
		return fmt.Sprintf("%s%d,%02d", sign, minor/100, minor%100)
	}
	var rows [][]string
	sent := map[string]int{}
	index := map[string]int{}
	add := func(day time.Time, minor int64, account, name, bank, vs, ss, message, kind string) {
		id := ""
		if !o.NoIDs {
			id = fmt.Sprintf("9%09d", len(rows)+1)
		}
		rows = append(rows, []string{id, day.Format("02.01.2006"), amount(minor), "CZK", account, name, bank, "0308", vs, ss, message, kind})
	}
	for i, s := range shares {
		k, seen := index[s.Lease]
		if !seen {
			k = len(index)
			index[s.Lease] = k
		}
		sc := SynthScenarios[k%len(SynthScenarios)]
		day := o.Day.AddDate(0, 0, -(k % 3))
		vs, ss, minor := s.Symbol, strconv.Itoa(s.Position), s.Amount
		switch sc {
		case "no-ss":
			ss = ""
		case "wrong-vs":
			vs, ss = "9999999999", ""
		case "partial":
			minor = s.Amount/2 + 1 // an odd haléř: no share has this amount
		case "no-vs":
			vs, ss = "", ""
		case "excess":
			minor = s.Amount + 10_001
		case "unpaid":
			continue
		}
		sent[sc]++
		add(day, minor, fmt.Sprintf("%010d", 1000000000+i), s.Name, []string{"0100", "0300", "0800", "2010"}[i%4], vs, ss,
			"SYNT "+sc, "Bezhotovostní příjem")
	}
	add(o.Day, -250_000, "19-2000145399", "Synt Energie a.s.", "0800", "77001", "", "SYNT outgoing", "Bezhotovostní platba")
	add(o.Day.AddDate(0, 0, -1), -99_000, "", "", "", "", "", "SYNT outgoing", "Poplatek")
	sent["outgoing"] = 2
	return rows, sent
}

// WriteSynthStatement writes the statement the way a bank exports it: lines
// about the account, an empty line, the quoted header and rows separated by
// semicolons.
func WriteSynthStatement(w io.Writer, shares []SynthShare, o SynthStatementOptions) (map[string]int, error) {
	rows, sent := SynthStatement(shares, o)
	var b strings.Builder
	fmt.Fprintf(&b, "\"accountId\";\"%s\"\n\"currency\";\"CZK\"\n\"note\";\"synthetic statement, not a real account\"\n\n", o.Account)
	cw := csv.NewWriter(&b)
	cw.Comma = ';'
	header := SynthStatementColumns
	if o.NoIDs {
		header = header[1:]
	}
	if err := cw.Write(header); err != nil {
		return nil, err
	}
	for _, r := range rows {
		if o.NoIDs {
			r = r[1:]
		}
		if err := cw.Write(r); err != nil {
			return nil, err
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return nil, err
	}
	out := b.String()
	switch o.Encoding {
	case "", "utf-8":
	case "windows-1250":
		enc, err := charmap.Windows1250.NewEncoder().String(out)
		if err != nil {
			return nil, err
		}
		out = enc
	default:
		return nil, fmt.Errorf("encoding %q is not utf-8 or windows-1250", o.Encoding)
	}
	_, err := io.WriteString(w, out)
	return sent, err
}
