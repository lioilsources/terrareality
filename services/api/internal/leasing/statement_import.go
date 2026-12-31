package leasing

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/terrareality/terrareality/services/api/internal/audit"
	"github.com/terrareality/terrareality/services/api/internal/auth"
	"github.com/terrareality/terrareality/services/api/internal/db"
	"github.com/terrareality/terrareality/services/api/internal/org"
	"github.com/terrareality/terrareality/services/api/internal/platform/apperr"
)

// ProviderFile is the provider of an account fed by statement files only.
const ProviderFile = "file"

// StatementPreviewRows is how many transactions of a file the result lists.
const StatementPreviewRows = 200

var errConnectionNotFound = apperr.NotFound("connection_not_found", "bank connection not found")

// AddBankAccount adds the landlord's account by its IBAN, for statement
// files (no open banking). The same IBAN again returns the same account.
func (s *Service) AddBankAccount(ctx context.Context, p *auth.Principal, orgID uuid.UUID, iban string) (db.BankConnection, error) {
	iban = NormalizeIBAN(iban)
	if !ValidIBAN(iban) {
		return db.BankConnection{}, invalid("invalid_iban", "enter a valid IBAN of the landlord's account")
	}
	var conn db.BankConnection
	err := s.asUser(ctx, p, func(q *db.Queries, _ pgx.Tx) error {
		_, err := org.Access(ctx, q, p.UserID, orgID, org.PermLeases)
		return err
	})
	if err != nil {
		return conn, err
	}
	// Written in the system context like the other connection updates (the
	// landlord's access was checked above).
	err = s.system(ctx, func(q *db.Queries, _ pgx.Tx) error {
		var err error
		if conn, err = q.CreateFileBankAccount(ctx, db.CreateFileBankAccountParams{OrgID: orgID, CreatedBy: &p.UserID, Iban: iban}); err != nil {
			return err
		}
		return audit.Record(ctx, q, audit.Event{OrgID: &orgID, Entity: "bank_connection", EntityID: &conn.ID,
			Action: "bank.account_add", ActorID: &p.UserID, Diff: map[string]any{"provider": ProviderFile}})
	})
	return conn, err
}

// StatementOptions say how a statement file is imported.
type StatementOptions struct {
	Mapping     *StatementMapping // nil or empty: the account's saved mapping, else guessed from the header
	SaveMapping bool              // save the mapping used with the account (always saved when it has none)
	DryRun      bool              // import in a transaction that is rolled back
	Filename    string            // kept in the audit log
}

// StatementRowResult is what the import did with one transaction of the file.
type StatementRowResult struct {
	Line   int
	Tx     Transaction
	Status string // new | duplicate
	Match  string // a new transaction: what the matching did; a duplicate: the stored status
	Note   string
}

// StatementResult is the outcome (or, with DryRun, the preview) of an import.
type StatementResult struct {
	DryRun     bool
	Stored     bool // the transactions were written
	Encoding   string
	Columns    []string
	Mapping    StatementMapping
	Total      int // transactions in the file
	New        int
	Duplicates int
	Matched    int
	Suggested  int
	Unmatched  int
	Ignored    int
	Errors     []StatementError
	Rows       []StatementRowResult // the first StatementPreviewRows
	Truncated  bool
}

// SavedStatementMapping is the mapping stored with an account (nil: none).
func SavedStatementMapping(conn db.BankConnection) *StatementMapping {
	if len(conn.ImportMapping) == 0 {
		return nil
	}
	var m StatementMapping
	if err := json.Unmarshal(conn.ImportMapping, &m); err != nil || m.Empty() {
		return nil
	}
	return &m
}

// ImportStatement imports a statement file of the organization's account
// for a landlord. See importStatement.
func (s *Service) ImportStatement(ctx context.Context, p *auth.Principal, orgID, connID uuid.UUID, content []byte, o StatementOptions) (StatementResult, error) {
	var conn db.BankConnection
	err := s.asUser(ctx, p, func(q *db.Queries, _ pgx.Tx) error {
		if _, err := org.Access(ctx, q, p.UserID, orgID, org.PermLeases); err != nil {
			return err
		}
		var err error
		conn, err = q.GetBankConnection(ctx, connID)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && conn.OrgID != orgID) {
			return errConnectionNotFound
		}
		return err
	})
	if err != nil {
		return StatementResult{}, err
	}
	return s.importStatement(ctx, conn, content, o, &p.UserID, "api")
}

// ImportStatementBatch is the operator's import (terractl bank import): the
// account is a connection id or the IBAN of one of the organization's linked
// accounts. An unknown IBAN becomes a file account, inside the import's
// transaction (so a dry run leaves nothing behind).
func (s *Service) ImportStatementBatch(ctx context.Context, orgID uuid.UUID, account string, content []byte, o StatementOptions) (StatementResult, db.BankConnection, error) {
	q := db.New(s.Pool)
	var conn db.BankConnection
	if id, err := uuid.Parse(strings.TrimSpace(account)); err == nil {
		conn, err = q.GetBankConnection(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && conn.OrgID != orgID) {
			return StatementResult{}, conn, errConnectionNotFound
		}
		if err != nil {
			return StatementResult{}, conn, err
		}
		res, err := s.importStatement(ctx, conn, content, o, nil, "terractl")
		return res, conn, err
	}
	iban := NormalizeIBAN(account)
	if !ValidIBAN(iban) {
		return StatementResult{}, conn, invalid("invalid_iban", "the account is neither a connection id nor a valid IBAN")
	}
	conns, err := q.OrgBankConnectionsByIBAN(ctx, db.OrgBankConnectionsByIBANParams{OrgID: orgID, Iban: iban})
	if err != nil {
		return StatementResult{}, conn, err
	}
	if len(conns) > 0 {
		res, err := s.importStatement(ctx, conns[0], content, o, nil, "terractl")
		return res, conns[0], err
	}
	var res StatementResult
	err = s.system(ctx, func(q *db.Queries, tx pgx.Tx) error {
		var err error
		if conn, err = q.CreateFileBankAccount(ctx, db.CreateFileBankAccountParams{OrgID: orgID, Iban: iban}); err != nil {
			return err
		}
		if err := audit.Record(ctx, q, audit.Event{OrgID: &orgID, Entity: "bank_connection", EntityID: &conn.ID,
			Action: "bank.account_add", Diff: map[string]any{"provider": ProviderFile, "source": "terractl"}}); err != nil {
			return err
		}
		res, err = s.importStatementTx(ctx, q, tx, conn, content, o, nil, "terractl")
		if err == nil && !res.Stored {
			return errDryRun // a dry run or a file with errors: no account either
		}
		return err
	})
	if errors.Is(err, errDryRun) {
		err = nil
	}
	return res, conn, err
}

// importStatement reads a statement file and puts its transactions through
// ingest, the path of transactions read from the bank: the same storing,
// the same matching. All or nothing: a line that cannot be read stops the
// import before anything is written, and the transactions of the file are
// stored and matched in one database transaction, which a dry run rolls
// back (so its result is what the import would do).
func (s *Service) importStatement(ctx context.Context, conn db.BankConnection, content []byte, o StatementOptions, actor *uuid.UUID, source string) (StatementResult, error) {
	var res StatementResult
	err := s.system(ctx, func(q *db.Queries, tx pgx.Tx) error {
		var err error
		res, err = s.importStatementTx(ctx, q, tx, conn, content, o, actor, source)
		if err == nil && !res.Stored {
			return errDryRun
		}
		return err
	})
	if errors.Is(err, errDryRun) {
		err = nil
	}
	return res, err
}

// importStatementTx is importStatement inside the caller's transaction.
// Stored is false when the caller has to roll back (a dry run or errors).
func (s *Service) importStatementTx(ctx context.Context, q *db.Queries, tx pgx.Tx, conn db.BankConnection, content []byte, o StatementOptions, actor *uuid.UUID, source string) (StatementResult, error) {
	res := StatementResult{DryRun: o.DryRun, Columns: []string{}, Errors: []StatementError{}, Rows: []StatementRowResult{}}
	if conn.Status != "linked" {
		return res, apperr.Conflict("bank_not_linked", "the account is not linked")
	}
	mapping, saved := o.Mapping, false
	if mapping == nil || mapping.Empty() {
		if mapping = SavedStatementMapping(conn); mapping != nil {
			saved = true
		}
	}
	ps := ParseStatement(content, conn.Iban, mapping)
	if saved && len(ps.Errors) == 1 && ps.Errors[0].Code == "mapping_mismatch" {
		// The saved mapping is of another export format: recognize this one.
		ps = ParseStatement(content, conn.Iban, nil)
	}
	res.Encoding, res.Mapping, res.Total = ps.Encoding, ps.Mapping, len(ps.Rows)
	if ps.Columns != nil {
		res.Columns = ps.Columns
	}
	if len(ps.Errors) > 0 {
		res.Errors = ps.Errors
		return res, nil
	}
	for _, row := range ps.Rows {
		stored, status, err := s.ingest(ctx, q, tx, conn, row.Tx)
		if err != nil {
			return res, err
		}
		rr := StatementRowResult{Line: row.Line, Tx: row.Tx, Status: "new", Match: status}
		listed := len(res.Rows) < StatementPreviewRows
		if status == statusSeen {
			res.Duplicates++
			rr.Status, rr.Match = "duplicate", ""
			if listed {
				old, err := q.BankTransactionByExternalID(ctx, db.BankTransactionByExternalIDParams{ConnectionID: conn.ID, ExternalID: row.Tx.ExternalID})
				if err != nil {
					return res, err
				}
				rr.Match, rr.Note = old.MatchStatus, old.MatchNote
			}
		} else {
			res.New++
			switch status {
			case "matched":
				res.Matched++
			case "suggested":
				res.Suggested++
			case "ignored":
				res.Ignored++
			default:
				res.Unmatched++
			}
			if listed {
				now, err := q.GetBankTransaction(ctx, stored.ID)
				if err != nil {
					return res, err
				}
				rr.Note = now.MatchNote
			}
		}
		if listed {
			res.Rows = append(res.Rows, rr)
		} else {
			res.Truncated = true
		}
	}
	if o.DryRun {
		return res, nil
	}
	if o.SaveMapping || SavedStatementMapping(conn) == nil {
		raw, err := json.Marshal(res.Mapping)
		if err != nil {
			return res, err
		}
		if err := q.SetBankImportMapping(ctx, db.SetBankImportMappingParams{ID: conn.ID, ImportMapping: raw}); err != nil {
			return res, err
		}
	}
	if err := q.TouchBankConnection(ctx, conn.ID); err != nil {
		return res, err
	}
	sum := sha256.Sum256(content)
	if err := audit.Record(ctx, q, audit.Event{OrgID: &conn.OrgID, Entity: "bank_connection", EntityID: &conn.ID,
		Action: "bank.statement_import", ActorID: actor, Diff: map[string]any{"source": source, "filename": clip(o.Filename, 200),
			"sha256": hex.EncodeToString(sum[:]), "transactions": res.Total, "new": res.New, "duplicates": res.Duplicates,
			"matched": res.Matched, "suggested": res.Suggested, "unmatched": res.Unmatched, "ignored": res.Ignored}}); err != nil {
		return res, err
	}
	res.Stored = true
	return res, nil
}
