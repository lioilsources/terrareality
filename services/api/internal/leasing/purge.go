package leasing

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/terrareality/terrareality/services/api/internal/audit"
	"github.com/terrareality/terrareality/services/api/internal/db"
)

// PurgeResult is what PurgeSynthetic removed, or would remove in a dry run.
type PurgeResult struct {
	Leases       []db.Lease
	Accounts     []db.BankConnection
	Transactions int64 // of Accounts
}

// ErrNothingSynthetic says the organization holds no rehearsal data.
var ErrNothingSynthetic = errors.New("nothing synthetic to delete")

// PurgeSynthetic deletes the rehearsal data of an organization for good
// (terractl leases purge-synth): every lease with the marks of terractl
// leases synth (imported, paid to SynthIBAN under SynthPayee), in any state
// and with its payments, and the statement accounts of SynthIBAN with their
// transactions. cancel-import cannot do that: it keeps the cancelled leases
// and refuses a lease with a recorded payment.
//
// It is the only place that deletes leases, so it refuses rather than
// guesses: nothing is deleted when one of the leases has a tenant with an
// account, an invitation or an address outside SynthEmailDomain, or an
// uploaded document, or when a transaction of the accounts is matched to
// another lease. One system transaction, all or nothing; a dry run rolls it
// back. The audit log keeps one record of the organization. The lifecycle
// workflows of the deleted leases end on their next step (StateGone).
func (s *Service) PurgeSynthetic(ctx context.Context, orgID uuid.UUID, dryRun bool) (PurgeResult, error) {
	var res PurgeResult
	err := s.system(ctx, func(q *db.Queries, _ pgx.Tx) error {
		var err error
		if res.Leases, err = q.SyntheticLeasesForPurge(ctx, db.SyntheticLeasesForPurgeParams{OrgID: orgID,
			PayeeIban: SynthIBAN, PayeeName: SynthPayee}); err != nil {
			return err
		}
		if res.Accounts, err = q.StatementAccountsByIBAN(ctx, db.StatementAccountsByIBANParams{OrgID: orgID, Iban: SynthIBAN}); err != nil {
			return err
		}
		if len(res.Leases) == 0 && len(res.Accounts) == 0 {
			return ErrNothingSynthetic
		}
		leases := make([]uuid.UUID, len(res.Leases))
		byID := make(map[uuid.UUID]db.Lease, len(res.Leases))
		for i, l := range res.Leases {
			leases[i] = l.ID
			byID[l.ID] = l
		}
		accounts := make([]uuid.UUID, len(res.Accounts))
		for i, a := range res.Accounts {
			accounts[i] = a.ID
		}
		real, err := q.LeasesBeyondRehearsal(ctx, db.LeasesBeyondRehearsalParams{Ids: leases, Domain: SynthEmailDomain})
		if err != nil {
			return err
		}
		if len(real) > 0 {
			var list []string
			for _, id := range real {
				l := byID[id]
				list = append(list, fmt.Sprintf("%d (%s %s)", l.Code, l.PropertyAddress, l.UnitLabel))
			}
			return fmt.Errorf("%d leases are more than rehearsal data (a tenant with an account, an invitation or an address outside %s, or an uploaded document): %s",
				len(real), SynthEmailDomain, strings.Join(list, ", "))
		}
		elsewhere, err := q.CountAccountMatchesElsewhere(ctx, db.CountAccountMatchesElsewhereParams{Connections: accounts, Leases: leases})
		if err != nil {
			return err
		}
		if elsewhere > 0 {
			return fmt.Errorf("%d transactions of the statement account %s are matched to other leases", elsewhere, SynthIBAN)
		}
		if res.Transactions, err = q.CountAccountTransactions(ctx, accounts); err != nil {
			return err
		}
		// The accounts first: their transactions point at shares of the leases.
		if _, err := q.DeleteBankConnections(ctx, accounts); err != nil {
			return err
		}
		n, err := q.DeleteLeases(ctx, leases)
		if err != nil {
			return err
		}
		if n != int64(len(leases)) {
			return fmt.Errorf("%d of %d leases deleted", n, len(leases))
		}
		if err := audit.Record(ctx, q, audit.Event{OrgID: &orgID, Entity: "organization", EntityID: &orgID,
			Action: "lease.purge_synthetic", Diff: map[string]any{"source": "terractl", "leases": len(res.Leases),
				"statement_accounts": len(res.Accounts), "transactions": res.Transactions}}); err != nil {
			return err
		}
		if dryRun {
			return errDryRun
		}
		return nil
	})
	if errors.Is(err, errDryRun) {
		err = nil
	}
	if err != nil {
		return PurgeResult{}, err
	}
	return res, nil
}
