package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/terrareality/terrareality/services/api/internal/db"
	"github.com/terrareality/terrareality/services/api/internal/leasing"
	platformdb "github.com/terrareality/terrareality/services/api/internal/platform/db"
)

// purgeSynthCmd implements
//
//	terractl leases purge-synth --org <org-id-or-name> [--dry-run]
//
// The end of a rehearsal (docs/runbooks/pilot-portfolio.md): the leases of
// terractl leases synth and the statement account of the generator's IBAN
// are deleted for good, payments included. Real leases are never touched;
// when a synthetic lease has become more than rehearsal data, nothing is
// deleted and the command says which lease (leasing.PurgeSynthetic). A dry
// run does the same in a transaction that is rolled back.
func purgeSynthCmd(ctx context.Context, pool *pgxpool.Pool, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("leases purge-synth", flag.ContinueOnError)
	orgRef := fs.String("org", "", "organization id or exact name")
	dryRun := fs.Bool("dry-run", false, "check and delete in a transaction that is rolled back")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *orgRef == "" || fs.NArg() != 0 {
		return errors.New(leasesUsage)
	}
	if err := platformdb.Migrate(ctx, pool); err != nil {
		return err
	}
	return purgeSynth(ctx, &leasing.Service{Pool: pool, Log: slog.Default()}, *orgRef, *dryRun, out)
}

// purgeSynth deletes the rehearsal data of the organization, or rolls the
// deletion back, and prints what it covered.
func purgeSynth(ctx context.Context, svc *leasing.Service, orgRef string, dryRun bool, out io.Writer) error {
	o, err := resolveOrg(ctx, db.New(svc.Pool), orgRef)
	if err != nil {
		return err
	}
	res, err := svc.PurgeSynthetic(ctx, o.ID, dryRun)
	if errors.Is(err, leasing.ErrNothingSynthetic) {
		return fmt.Errorf("%q (%s) has no lease of terractl leases synth and no statement account %s", o.Name, o.ID, leasing.SynthIBAN)
	}
	if err != nil {
		return fmt.Errorf("nothing deleted: %w", err)
	}
	states := map[string]int{}
	var order []string
	for _, l := range res.Leases {
		if states[l.State] == 0 {
			order = append(order, l.State)
		}
		states[l.State]++
	}
	detail := ""
	for i, s := range order {
		if i > 0 {
			detail += ", "
		}
		detail += fmt.Sprintf("%d %s", states[s], s)
	}
	if detail != "" {
		detail = " (" + detail + ")"
	}
	if dryRun {
		fmt.Fprintf(out, "dry run: %d synthetic leases%s, %d statement accounts and %d transactions of %q (%s) can be deleted, nothing was written\n",
			len(res.Leases), detail, len(res.Accounts), res.Transactions, o.Name, o.ID)
		return nil
	}
	fmt.Fprintf(out, "%d synthetic leases%s, %d statement accounts and %d transactions of %q (%s) deleted for good\n",
		len(res.Leases), detail, len(res.Accounts), res.Transactions, o.Name, o.ID)
	return nil
}
