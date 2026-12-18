package leasing

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/unicode"
)

// Bank statement files (M10). A landlord without an open-banking connection
// (or with history older than the bank's API returns) uploads the CSV export
// of their account. The file is turned into the same Transaction values a
// BankProvider returns and goes through the same storing and matching.

// Limits of one statement file.
const (
	MaxStatementBytes = 5 << 20
	MaxStatementRows  = 20000
)

// StatementMapping names the columns of a statement export by their header
// text. Date and Amount are required; a missing Currency means CZK.
type StatementMapping struct {
	Date                string `json:"date,omitempty"`
	Amount              string `json:"amount,omitempty"`
	Currency            string `json:"currency,omitempty"`
	VariableSymbol      string `json:"variable_symbol,omitempty"`
	SpecificSymbol      string `json:"specific_symbol,omitempty"`
	ConstantSymbol      string `json:"constant_symbol,omitempty"`
	CounterpartyAccount string `json:"counterparty_account,omitempty"`
	CounterpartyBank    string `json:"counterparty_bank_code,omitempty"`
	CounterpartyName    string `json:"counterparty_name,omitempty"`
	Message             string `json:"message,omitempty"`
	TransactionID       string `json:"transaction_id,omitempty"`
}

// statementField is one mappable column: where it lives in the mapping and
// the headers Czech banks use for it (normalized, most specific first).
type statementField struct {
	key   string
	get   func(*StatementMapping) *string
	names []string
}

var statementFields = []statementField{
	{"date", func(m *StatementMapping) *string { return &m.Date }, []string{"datum zauctovani", "datum zuctovani",
		"datum uctovani", "zauctovano", "datum provedeni", "datum pohybu", "datum", "datum splatnosti", "booking date", "date"}},
	{"amount", func(m *StatementMapping) *string { return &m.Amount }, []string{"objem", "castka v mene uctu", "castka",
		"castka pohybu", "zauctovana castka", "amount"}},
	{"currency", func(m *StatementMapping) *string { return &m.Currency }, []string{"mena", "mena uctu", "currency"}},
	{"variable_symbol", func(m *StatementMapping) *string { return &m.VariableSymbol }, []string{"vs", "variabilni symbol",
		"variable symbol"}},
	{"specific_symbol", func(m *StatementMapping) *string { return &m.SpecificSymbol }, []string{"ss", "specificky symbol",
		"specific symbol"}},
	{"constant_symbol", func(m *StatementMapping) *string { return &m.ConstantSymbol }, []string{"ks", "konstantni symbol",
		"constant symbol"}},
	{"counterparty_account", func(m *StatementMapping) *string { return &m.CounterpartyAccount }, []string{"protiucet",
		"cislo protiuctu", "ucet protistrany", "cislo uctu protistrany", "protiucet a kod banky", "counterparty account"}},
	{"counterparty_bank_code", func(m *StatementMapping) *string { return &m.CounterpartyBank }, []string{"kod banky",
		"kod banky protiuctu", "banka protiuctu", "kod banky protistrany", "bank code"}},
	{"counterparty_name", func(m *StatementMapping) *string { return &m.CounterpartyName }, []string{"nazev protiuctu",
		"nazev protistrany", "nazev uctu protistrany", "jmeno protistrany", "majitel protiuctu", "counterparty name"}},
	{"message", func(m *StatementMapping) *string { return &m.Message }, []string{"zprava pro prijemce", "zprava prijemci",
		"zprava", "informace k platbe", "popis", "poznamka", "message"}},
	{"transaction_id", func(m *StatementMapping) *string { return &m.TransactionID }, []string{"id pohybu", "id transakce",
		"identifikace transakce", "cislo transakce", "kod transakce", "reference banky", "transaction id"}},
}

// StatementFieldKeys lists the mappable fields in the order of the contract.
func StatementFieldKeys() []string {
	out := make([]string, 0, len(statementFields))
	for _, f := range statementFields {
		out = append(out, f.key)
	}
	return out
}

// Set assigns a field by its key (terractl --map date=Datum); false: unknown key.
func (m *StatementMapping) Set(key, column string) bool {
	for _, f := range statementFields {
		if f.key == key {
			*f.get(m) = column
			return true
		}
	}
	return false
}

// Empty reports whether no column is named.
func (m StatementMapping) Empty() bool { return m == StatementMapping{} }

var headerFold = strings.NewReplacer("á", "a", "č", "c", "ď", "d", "é", "e", "ě", "e", "í", "i", "ň", "n", "ó", "o",
	"ř", "r", "š", "s", "ť", "t", "ú", "u", "ů", "u", "ý", "y", "ž", "z", "ö", "o", "ü", "u", "ä", "a")

// normHeader folds a header for comparison: lower case, no diacritics,
// anything but letters and digits is one space.
func normHeader(h string) string {
	h = headerFold.Replace(strings.ToLower(strings.TrimSpace(h)))
	var b strings.Builder
	space := false
	for _, r := range h {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			space = false
			b.WriteRune(r)
			continue
		}
		space = true
	}
	return b.String()
}

// GuessStatementMapping finds the columns of a known bank export by their
// headers. Fields whose header is not recognized stay empty.
func GuessStatementMapping(columns []string) StatementMapping {
	norm := make([]string, len(columns))
	for i, c := range columns {
		norm[i] = normHeader(c)
	}
	var m StatementMapping
	for _, f := range statementFields {
	names:
		for _, name := range f.names {
			for i, n := range norm {
				if n == name {
					*f.get(&m) = strings.TrimSpace(columns[i])
					break names
				}
			}
		}
	}
	return m
}

// StatementRow is one transaction of a statement file.
type StatementRow struct {
	Line int // line of the file (1 = the first line)
	Tx   Transaction
}

// StatementError is a problem with the file (Line 0) or one of its lines.
type StatementError struct {
	Line    int
	Code    string
	Message string
}

// ParsedStatement is a decoded statement file.
type ParsedStatement struct {
	Encoding   string // utf-8 | windows-1250 | utf-16
	Delimiter  string
	HeaderLine int
	Columns    []string         // the header row
	Mapping    StatementMapping // the mapping used: the given one, else guessed from the header
	Rows       []StatementRow
	Errors     []StatementError
}

// decodeStatement turns the file into UTF-8 text: UTF-8 (with or without a
// byte order mark), UTF-16 with a mark, otherwise Windows-1250, the code
// page of Czech bank exports.
func decodeStatement(b []byte) (string, string, error) {
	switch {
	case bytes.HasPrefix(b, []byte{0xEF, 0xBB, 0xBF}):
		b = b[3:]
	case bytes.HasPrefix(b, []byte{0xFF, 0xFE}), bytes.HasPrefix(b, []byte{0xFE, 0xFF}):
		out, err := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewDecoder().Bytes(b)
		return string(out), "utf-16", err
	}
	if utf8.Valid(b) {
		return string(b), "utf-8", nil
	}
	out, err := charmap.Windows1250.NewDecoder().Bytes(b)
	return string(out), "windows-1250", err
}

// statementTable reads the text with a delimiter; rows keep their line.
type statementLine struct {
	line   int
	fields []string
}

func statementTable(text string, delim rune) []statementLine {
	r := csv.NewReader(strings.NewReader(text))
	r.Comma = delim
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	r.TrimLeadingSpace = true
	var out []statementLine
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			return out
		}
		line, _ := r.FieldPos(0)
		if err != nil {
			// A broken quote: keep the line so the caller reports it.
			var pe *csv.ParseError
			if errors.As(err, &pe) {
				line = pe.StartLine
			}
			out = append(out, statementLine{line: line})
			return out
		}
		out = append(out, statementLine{line: line, fields: rec})
		if len(out) > MaxStatementRows+100 {
			return out
		}
	}
}

// headerIndex finds the header row: the first of the leading rows that has
// the date and the amount column (exports of some banks start with lines
// about the account). It returns the row index and the column positions.
func headerIndex(rows []statementLine, m StatementMapping, guess bool) (int, StatementMapping, map[string]int) {
	for i, row := range rows {
		if i >= 40 {
			break
		}
		use := m
		if guess {
			use = GuessStatementMapping(row.fields)
		}
		if use.Date == "" || use.Amount == "" {
			continue
		}
		pos := map[string]int{}
		for j, f := range row.fields {
			if _, dup := pos[normHeader(f)]; !dup {
				pos[normHeader(f)] = j
			}
		}
		cols := map[string]int{}
		ok := true
		for _, f := range statementFields {
			name := *f.get(&use)
			if name == "" {
				continue
			}
			j, found := pos[normHeader(name)]
			if !found {
				ok = false
				break
			}
			cols[f.key] = j
		}
		if ok {
			return i, use, cols
		}
	}
	return -1, m, nil
}

// ParseStatement decodes a statement export of the account (its IBAN goes
// into the fingerprint of transactions without an id). With a nil mapping
// the columns are guessed from the header. Rows without a date and an
// amount (empty lines, totals) are skipped; any other row that cannot be
// read is an error with its line, and the caller stores nothing.
func ParseStatement(content []byte, account string, mapping *StatementMapping) ParsedStatement {
	var ps ParsedStatement
	fail := func(line int, code, msg string) ParsedStatement {
		ps.Errors = append(ps.Errors, StatementError{Line: line, Code: code, Message: msg})
		return ps
	}
	if len(content) == 0 {
		return fail(0, "statement_empty", "the file is empty")
	}
	if len(content) > MaxStatementBytes {
		return fail(0, "statement_too_large", fmt.Sprintf("the file is larger than %d MB", MaxStatementBytes>>20))
	}
	text, enc, err := decodeStatement(content)
	if err != nil {
		return fail(0, "statement_encoding", "the file is neither UTF-8 nor Windows-1250 text")
	}
	ps.Encoding = enc
	guess := mapping == nil || mapping.Empty()
	var given StatementMapping
	if !guess {
		given = *mapping
		if given.Date == "" || given.Amount == "" {
			return fail(0, "mapping_required", "the mapping must name the date and the amount column")
		}
	}
	var rows []statementLine
	head := -1
	var cols map[string]int
	var widest []statementLine
	for _, d := range []rune{';', ',', '\t'} {
		t := statementTable(text, d)
		if widest == nil || tableWidth(t) > tableWidth(widest) {
			widest = t
			ps.Delimiter = string(d)
		}
		if i, used, c := headerIndex(t, given, guess); i >= 0 {
			rows, head, cols, ps.Mapping, ps.Delimiter = t, i, c, used, string(d)
			break
		}
	}
	if head < 0 {
		// Show the caller what the file has so the columns can be mapped.
		for _, row := range widest {
			if len(row.fields) > 1 {
				ps.Columns, ps.HeaderLine = trimAll(row.fields), row.line
				break
			}
		}
		if guess {
			return fail(0, "mapping_required", "the columns of the file were not recognized; say which column is the date and which the amount")
		}
		return fail(0, "mapping_mismatch", "the file has no header row with the mapped columns")
	}
	ps.Columns, ps.HeaderLine = trimAll(rows[head].fields), rows[head].line
	seen := map[string]int{}
	for _, row := range rows[head+1:] {
		if row.fields == nil {
			ps.Errors = append(ps.Errors, StatementError{Line: row.line, Code: "row_unreadable", Message: "the line cannot be read (unbalanced quotes)"})
			break
		}
		cell := func(key string) string {
			j, ok := cols[key]
			if !ok || j >= len(row.fields) {
				return ""
			}
			return strings.TrimSpace(row.fields[j])
		}
		rawDate, rawAmount := cell("date"), cell("amount")
		if rawDate == "" && rawAmount == "" {
			continue // an empty line or a footer
		}
		if len(ps.Rows) >= MaxStatementRows {
			return fail(row.line, "statement_too_long", fmt.Sprintf("the file has more than %d transactions; split it", MaxStatementRows))
		}
		day, err := parseStatementDate(rawDate)
		if err != nil {
			ps.Errors = append(ps.Errors, StatementError{Line: row.line, Code: "invalid_date", Message: fmt.Sprintf("date %q: %v", rawDate, err)})
			continue
		}
		amount, err := parseStatementAmount(rawAmount)
		if err != nil {
			ps.Errors = append(ps.Errors, StatementError{Line: row.line, Code: "invalid_amount", Message: fmt.Sprintf("amount %q: %v", rawAmount, err)})
			continue
		}
		currency := strings.ToUpper(cell("currency"))
		if currency == "" {
			currency = "CZK"
		}
		if len(currency) != 3 {
			ps.Errors = append(ps.Errors, StatementError{Line: row.line, Code: "invalid_currency", Message: fmt.Sprintf("currency %q is not a three-letter code", currency)})
			continue
		}
		t := Transaction{BookedOn: day, Amount: amount, Currency: currency,
			VariableSymbol: symbolDigits(cell("variable_symbol")), SpecificSymbol: symbolDigits(cell("specific_symbol")),
			ConstantSymbol: symbolDigits(cell("constant_symbol")), CounterpartyName: clip(cell("counterparty_name"), 200),
			CounterpartyAccount: clip(cell("counterparty_account"), 60), Remittance: clip(cell("message"), 500)}
		if bank := cell("counterparty_bank_code"); bank != "" && t.CounterpartyAccount != "" && !strings.Contains(t.CounterpartyAccount, "/") {
			t.CounterpartyAccount += "/" + bank
		}
		// Symbols written into the message only ("VS:123 SS:2").
		if vs, ss := SymbolsFrom(t.Remittance); t.VariableSymbol == "" {
			t.VariableSymbol = vs
			if t.SpecificSymbol == "" {
				t.SpecificSymbol = ss
			}
		}
		if id := cell("transaction_id"); id != "" {
			t.ExternalID = clip(id, 120)
		} else {
			t.ExternalID = StatementFingerprint(account, t)
		}
		// The same payment twice on one statement (two transfers of one
		// amount on one day) keeps both: the second gets a suffix, and the
		// same file read again produces the same ids.
		seen[t.ExternalID]++
		if n := seen[t.ExternalID]; n > 1 {
			if cell("transaction_id") != "" {
				ps.Errors = append(ps.Errors, StatementError{Line: row.line, Code: "duplicate_id", Message: fmt.Sprintf("transaction id %q is on the statement twice", t.ExternalID)})
				continue
			}
			t.ExternalID += "#" + strconv.Itoa(n)
		}
		ps.Rows = append(ps.Rows, StatementRow{Line: row.line, Tx: t})
	}
	if len(ps.Rows) == 0 && len(ps.Errors) == 0 {
		return fail(0, "statement_empty", "the file has no transactions")
	}
	return ps
}

func tableWidth(t []statementLine) int {
	w := 0
	for i, row := range t {
		if i >= 40 {
			break
		}
		w = max(w, len(row.fields))
	}
	return w
}

func trimAll(in []string) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = strings.TrimSpace(s)
	}
	return out
}

func clip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

// symbolDigits keeps a payment symbol as the bank sends it over the API:
// digits only, no leading zeros ("0000001203" -> "1203"); other text is
// dropped (a symbol is never matched by letters).
func symbolDigits(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return ""
		}
	}
	s = strings.TrimLeft(s, "0")
	if len(s) > 10 {
		return ""
	}
	return s
}

var statementDateLayouts = []string{"2006-01-02", "2.1.2006", "2. 1. 2006", "2/1/2006", "2006/01/02", "20060102"}

// parseStatementDate reads the day of a booking: ISO, Czech (2.12.2026) or
// day/month/year, with or without a time after it.
func parseStatementDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, errors.New("missing")
	}
	candidates := []string{s}
	if i := strings.IndexAny(s, "T"); i > 0 {
		candidates = append(candidates, s[:i])
	}
	if i := strings.LastIndex(s, " "); i > 0 { // "2.12.2026 10:15" or "2. 12. 2026 10:15"
		candidates = append(candidates, strings.TrimSpace(s[:i]))
	}
	for _, c := range candidates {
		for _, layout := range statementDateLayouts {
			if t, err := time.Parse(layout, c); err == nil {
				if t.Year() < 2000 || t.Year() > 2100 {
					return time.Time{}, errors.New("the year is out of range")
				}
				return t, nil
			}
		}
	}
	return time.Time{}, errors.New("expected YYYY-MM-DD or D.M.YYYY")
}

// parseStatementAmount reads an amount in major units into minor units:
// decimal comma or point, spaces (also non-breaking) or the other mark as
// thousands separators, a sign in front or behind, at most two decimals.
func parseStatementAmount(s string) (int64, error) {
	s = strings.NewReplacer(" ", "", "\u00a0", "", "\u202f", "", "'", "", "\u2212", "-").Replace(strings.TrimSpace(s))
	if s == "" {
		return 0, errors.New("missing")
	}
	neg := false
	switch {
	case strings.HasPrefix(s, "-"):
		neg, s = true, s[1:]
	case strings.HasPrefix(s, "+"):
		s = s[1:]
	case strings.HasSuffix(s, "-"):
		neg, s = true, s[:len(s)-1]
	}
	comma, point := strings.LastIndex(s, ","), strings.LastIndex(s, ".")
	whole, frac := s, ""
	switch {
	case comma >= 0 && point >= 0: // the later one is the decimal mark
		d := max(comma, point)
		whole, frac = s[:d], s[d+1:]
		whole = strings.NewReplacer(",", "", ".", "").Replace(whole)
	case comma >= 0:
		if strings.Count(s, ",") > 1 {
			return 0, errors.New("more than one decimal comma")
		}
		whole, frac = s[:comma], s[comma+1:]
	case point >= 0:
		if strings.Count(s, ".") > 1 {
			return 0, errors.New("more than one decimal point")
		}
		whole, frac = s[:point], s[point+1:]
	}
	if whole == "" {
		whole = "0"
	}
	if len(frac) > 2 {
		return 0, errors.New("more than two decimals")
	}
	for len(frac) < 2 {
		frac += "0"
	}
	for _, r := range whole + frac {
		if r < '0' || r > '9' {
			return 0, errors.New("not a number")
		}
	}
	if len(whole) > 12 {
		return 0, errors.New("too large")
	}
	v, err := strconv.ParseInt(whole+frac, 10, 64)
	if err != nil {
		return 0, errors.New("not a number")
	}
	if neg {
		v = -v
	}
	return v, nil
}

// StatementFingerprint identifies a transaction that has no id of its own:
// the account, the day, the amount with its currency, the variable symbol,
// the counterparty account and the message. The same line in another export
// of the same account gives the same value.
func StatementFingerprint(account string, t Transaction) string {
	h := sha256.Sum256([]byte(strings.Join([]string{strings.ToUpper(strings.ReplaceAll(account, " ", "")),
		t.BookedOn.Format("2006-01-02"), strconv.FormatInt(t.Amount, 10), t.Currency, t.VariableSymbol,
		strings.ReplaceAll(t.CounterpartyAccount, " ", ""), strings.Join(strings.Fields(t.Remittance), " ")}, "\x1f")))
	return "fp:" + hex.EncodeToString(h[:16])
}
