package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/terrareality/terrareality/services/api/internal/db"
	"github.com/terrareality/terrareality/services/api/internal/leasing"
	platformdb "github.com/terrareality/terrareality/services/api/internal/platform/db"
)

const bankUsage = "usage: terractl bank import --org <org-id-or-name> --account <iban-or-connection-id> --csv <file>" +
	" [--map field=Column,...] [--save-mapping] [--dry-run]" +
	" | bank synth --org <org-id-or-name> [--month YYYY-MM] [--day YYYY-MM-DD] [--encoding utf-8|windows-1250] [--no-ids] [--out file]"

// bankCmd implements the bank subcommands.
//
//	terractl bank import --org <org> --account <iban-or-connection-id> --csv <file> [--map ...] [--save-mapping] [--dry-run]
//
// imports a statement file (the CSV export of the landlord's account) the
// way the landlord does on the bank page: the same parsing, storing and
// matching, all or nothing, duplicates skipped; --dry-run rolls it back.
// An IBAN the organization has no account for becomes a file account.
//
//	terractl bank synth --org <org> [--month YYYY-MM] [--out file]
//
// writes a synthetic statement paying the organization's open rent of a
// month in every way a real statement shows (for rehearsing an onboarding;
// it reads the database and writes only the file).
func bankCmd(ctx context.Context, pool *pgxpool.Pool, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(bankUsage)
	}
	switch args[0] {
	case "import":
		return bankImportCmd(ctx, pool, args[1:], out)
	case "synth":
		return bankSynthCmd(ctx, pool, args[1:], time.Now(), out)
	}
	return errors.New(bankUsage)
}

func bankImportCmd(ctx context.Context, pool *pgxpool.Pool, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("bank import", flag.ContinueOnError)
	orgRef := fs.String("org", "", "organization id or exact name")
	account := fs.String("account", "", "IBAN of the account or the id of a bank connection")
	csvPath := fs.String("csv", "", "statement file (CSV export of the account)")
	mapFlag := fs.String("map", "", "columns by header, e.g. date=Datum,amount=Objem ("+strings.Join(leasing.StatementFieldKeys(), ", ")+")")
	saveMapping := fs.Bool("save-mapping", false, "save the mapping used with the account")
	dryRun := fs.Bool("dry-run", false, "import in a transaction that is rolled back")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *orgRef == "" || *account == "" || *csvPath == "" {
		return errors.New(bankUsage)
	}
	mapping, err := parseStatementMap(*mapFlag)
	if err != nil {
		return err
	}
	content, err := os.ReadFile(*csvPath)
	if err != nil {
		return err
	}
	if err := platformdb.Migrate(ctx, pool); err != nil {
		return err
	}
	svc := &leasing.Service{Pool: pool, Log: slog.Default()}
	return importStatement(ctx, svc, *orgRef, *account, content, leasing.StatementOptions{Mapping: mapping,
		SaveMapping: *saveMapping, DryRun: *dryRun, Filename: *csvPath}, out)
}

// parseStatementMap reads "field=Column,field=Column" (nil for "").
func parseStatementMap(s string) (*leasing.StatementMapping, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	var m leasing.StatementMapping
	for _, pair := range strings.Split(s, ",") {
		key, column, ok := strings.Cut(pair, "=")
		if !ok || strings.TrimSpace(column) == "" || !m.Set(strings.TrimSpace(key), strings.TrimSpace(column)) {
			return nil, fmt.Errorf("--map %q: expected field=Column with a field of %s", pair, strings.Join(leasing.StatementFieldKeys(), ", "))
		}
	}
	return &m, nil
}

// importStatement resolves the organization, imports the file and prints
// what happened. Problems with the file are printed with their lines and
// make the command fail.
func importStatement(ctx context.Context, svc *leasing.Service, orgRef, account string, content []byte, o leasing.StatementOptions, out io.Writer) error {
	org, err := resolveOrg(ctx, db.New(svc.Pool), orgRef)
	if err != nil {
		return err
	}
	res, conn, err := svc.ImportStatementBatch(ctx, org.ID, account, content, o)
	if err != nil {
		return err
	}
	if len(res.Errors) > 0 {
		for _, e := range res.Errors {
			if e.Line > 0 {
				fmt.Fprintf(out, "line %d: %s (%s)\n", e.Line, e.Message, e.Code)
			} else {
				fmt.Fprintf(out, "%s (%s)\n", e.Message, e.Code)
			}
		}
		if len(res.Columns) > 0 {
			fmt.Fprintf(out, "columns of the file: %s\n", strings.Join(res.Columns, " | "))
		}
		return fmt.Errorf("%d problems, nothing stored", len(res.Errors))
	}
	auto := 0.0
	if incoming := res.New - res.Ignored; incoming > 0 {
		auto = 100 * float64(res.Matched) / float64(incoming)
	}
	fmt.Fprintf(out, "account %s (%s) of %q, file in %s\n", leasing.FormatIBAN(conn.Iban), conn.Provider, org.Name, res.Encoding)
	fmt.Fprintf(out, "transactions %d: new %d, duplicates %d\n", res.Total, res.New, res.Duplicates)
	fmt.Fprintf(out, "new: matched %d, suggested %d, unmatched %d, outgoing %d; matched automatically %.0f %% of incoming\n",
		res.Matched, res.Suggested, res.Unmatched, res.Ignored, auto)
	if o.DryRun {
		fmt.Fprintln(out, "dry run: nothing was stored")
	}
	return nil
}

func bankSynthCmd(ctx context.Context, pool *pgxpool.Pool, args []string, now time.Time, out io.Writer) error {
	fs := flag.NewFlagSet("bank synth", flag.ContinueOnError)
	orgRef := fs.String("org", "", "organization id or exact name")
	month := fs.String("month", "", "the month whose rent is paid, YYYY-MM (default: this month)")
	dayFlag := fs.String("day", "", "the last booking day, YYYY-MM-DD (default: today)")
	account := fs.String("account", leasing.SynthIBAN, "the account written into the file")
	encoding := fs.String("encoding", "utf-8", "utf-8 or windows-1250")
	noIDs := fs.Bool("no-ids", false, "leave the transaction id column out")
	outPath := fs.String("out", "", "write to this file instead of the standard output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *orgRef == "" {
		return errors.New(bankUsage)
	}
	day := pragueDay(now)
	if *dayFlag != "" {
		var err error
		if day, err = time.Parse("2006-01-02", *dayFlag); err != nil {
			return fmt.Errorf("--day %q: expected YYYY-MM-DD", *dayFlag)
		}
	}
	period := day.Format("2006-01")
	if *month != "" {
		if _, err := time.Parse("2006-01", *month); err != nil {
			return fmt.Errorf("--month %q: expected YYYY-MM", *month)
		}
		period = *month
	}
	q := db.New(pool)
	org, err := resolveOrg(ctx, q, *orgRef)
	if err != nil {
		return err
	}
	rows, err := q.OrgRentSharesOfPeriod(ctx, db.OrgRentSharesOfPeriodParams{OrgID: org.ID, Period: period})
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return fmt.Errorf("%q has no open rent for %s", org.Name, period)
	}
	shares := make([]leasing.SynthShare, 0, len(rows))
	for _, r := range rows {
		shares = append(shares, leasing.SynthShare{Lease: r.LeaseID.String(), Symbol: r.Symbol, Position: int(r.Position),
			Name: r.Name, Amount: r.OpenAmount})
	}
	w := out
	if *outPath != "" {
		f, err := os.Create(*outPath)
		if err != nil {
			return err
		}
		defer f.Close()
		w = f
	}
	sent, err := leasing.WriteSynthStatement(w, shares, leasing.SynthStatementOptions{Account: *account, Day: day,
		Encoding: *encoding, NoIDs: *noIDs})
	if err != nil {
		return err
	}
	if *outPath != "" {
		total := 0
		for _, n := range sent {
			total += n
		}
		fmt.Fprintf(out, "%s: %d transactions for the rent of %s (%d open shares): %v\n", *outPath, total, period, len(shares), sent)
	}
	return nil
}
