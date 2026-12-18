package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/terrareality/terrareality/services/api/internal/db"
	"github.com/terrareality/terrareality/services/api/internal/leasing"
	platformdb "github.com/terrareality/terrareality/services/api/internal/platform/db"
)

// cancelImportCmd implements
//
//	terractl leases cancel-import --org <org-id-or-name> (--lease <id-or-variable-symbol>[,...] | --all)
//	                              --reason <text> [--dry-run]
//
// The cutover date, the variable symbol and the terms of an imported lease
// cannot be edited: a wrong import is cancelled and imported again
// (docs/runbooks/pilot-portfolio.md). Only running imported leases without
// any recorded payment are cancelled, all in one transaction (all or
// nothing); a dry run rolls it back. --all takes every such lease of the
// organization. The event log and the audit record say "terractl".
func cancelImportCmd(ctx context.Context, pool *pgxpool.Pool, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("leases cancel-import", flag.ContinueOnError)
	orgRef := fs.String("org", "", "organization id or exact name")
	refs := fs.String("lease", "", "lease ids or variable symbols (the lease code when it has no own symbol), comma-separated")
	all := fs.Bool("all", false, "every running imported lease of the organization without payments")
	reason := fs.String("reason", "", "why the import is cancelled (kept in the event log)")
	dryRun := fs.Bool("dry-run", false, "check and cancel in a transaction that is rolled back")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *orgRef == "" || strings.TrimSpace(*reason) == "" || (*refs == "") == !*all {
		return errors.New(leasesUsage)
	}
	if err := platformdb.Migrate(ctx, pool); err != nil {
		return err
	}
	svc := &leasing.Service{Pool: pool, Log: slog.Default()}
	var list []string
	if *refs != "" {
		list = strings.Split(*refs, ",")
	}
	return cancelImports(ctx, svc, *orgRef, list, *reason, *dryRun, out)
}

// cancelImports resolves the leases (refs; none: every cancellable import of
// the organization) and cancels them, or rolls the cancellation back.
func cancelImports(ctx context.Context, svc *leasing.Service, orgRef string, refs []string, reason string, dryRun bool, out io.Writer) error {
	q := db.New(svc.Pool)
	o, err := resolveOrg(ctx, q, orgRef)
	if err != nil {
		return err
	}
	var ids []uuid.UUID
	if len(refs) == 0 {
		if ids, err = q.CancellableImportedLeaseIDs(ctx, o.ID); err != nil {
			return err
		}
		if len(ids) == 0 {
			return fmt.Errorf("%q has no running imported lease without payments", o.Name)
		}
	}
	seen := map[uuid.UUID]bool{}
	for _, ref := range refs {
		ref = strings.TrimSpace(ref)
		id, err := uuid.Parse(ref)
		if err != nil {
			vs := leasing.NormalizeVS(ref)
			if vs == "" {
				return fmt.Errorf("lease %q is neither an id nor a variable symbol", ref)
			}
			ls, err := q.OrgLeasesBySymbol(ctx, db.OrgLeasesBySymbolParams{OrgID: o.ID, Symbol: vs})
			if err != nil {
				return err
			}
			if len(ls) != 1 {
				return fmt.Errorf("%d leases of %q are paid with variable symbol %s", len(ls), o.Name, vs)
			}
			id = ls[0].ID
		}
		if seen[id] {
			return fmt.Errorf("lease %q is listed twice", ref)
		}
		seen[id] = true
		ids = append(ids, id)
	}
	res, err := svc.CancelImportBatch(ctx, o.ID, ids, reason, dryRun)
	if err != nil {
		return fmt.Errorf("nothing cancelled: %w", err)
	}
	verb := "cancelled"
	if dryRun {
		verb = "would cancel"
	}
	for _, l := range res {
		fmt.Fprintf(out, "%s lease %d: %s %s, VS %s, cutover %s -> %s\n", verb, l.Code, l.PropertyAddress, l.UnitLabel,
			leasing.VariableSymbol(l), l.CutoverOn.Time.Format("2006-01-02"), l.ID)
	}
	if dryRun {
		fmt.Fprintf(out, "dry run: %d leases of %q can be cancelled, nothing was written\n", len(res), o.Name)
	} else {
		fmt.Fprintf(out, "%d leases of %q cancelled; their variable symbols are free, import them again with terractl leases import\n",
			len(res), o.Name)
	}
	return nil
}
