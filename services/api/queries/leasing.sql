-- M6: leases, signatures, schedule, ledger, bank matching.

-- name: CreateLease :one
INSERT INTO leases (org_id, listing_id, application_id, jurisdiction_code, currency, template, template_version,
  property_address, unit_label, starts_on, ends_on, rent_amount, services_amount, deposit_amount, due_day,
  notice_months, payee_iban, payee_name, clauses, terms, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
RETURNING *;

-- name: UpdateLeaseDraft :execrows
UPDATE leases SET template = $3, starts_on = $4, ends_on = $5, rent_amount = $6, services_amount = $7,
  deposit_amount = $8, due_day = $9, notice_months = $10, payee_iban = $11, payee_name = $12, clauses = $13,
  property_address = $14, unit_label = $15
WHERE id = $1 AND org_id = $2 AND state IN ('draft', 'negotiating');

-- name: GetLease :one
SELECT * FROM leases WHERE id = $1;

-- name: ListOrgLeases :many
SELECT l.*, (SELECT string_agg(p.name, ', ' ORDER BY p.position) FROM lease_parties p
  WHERE p.lease_id = l.id AND p.role <> 'landlord')::text AS tenant_names
FROM leases l WHERE l.org_id = sqlc.arg(org_id)
  AND (sqlc.narg(before)::uuid IS NULL
    OR (l.created_at, l.id) < (SELECT x.created_at, x.id FROM leases x WHERE x.id = sqlc.narg(before)::uuid))
ORDER BY l.created_at DESC, l.id DESC
LIMIT sqlc.arg(lim);

-- name: ListMyLeases :many
SELECT l.*, coalesce(org_display_name(l.org_id), '')::text AS org_name
FROM leases l
WHERE l.id IN (SELECT p.lease_id FROM lease_parties p WHERE p.user_id = $1)
ORDER BY l.created_at DESC;

-- name: SetLeaseState :execrows
UPDATE leases SET state = sqlc.arg(state), change_request = sqlc.narg(change_request)
WHERE id = sqlc.arg(id) AND state = ANY(sqlc.arg(from_states)::text[]);

-- name: MarkLeaseSigned :execrows
-- Only a proposed lease becomes signed (a concurrent request for changes or
-- a new proposal wins; the caller answers 409 on 0 rows).
UPDATE leases SET state = 'signed', signed_at = now(), workflow_id = $2 WHERE id = $1 AND state = 'proposed';

-- name: LeaseNoticeGiven :one
-- Whether a notice event exists (lease_events_lease_kind index).
SELECT EXISTS (SELECT 1 FROM lease_events WHERE lease_id = $1 AND kind = 'notice_given')::boolean;

-- name: SetLeaseNotice :execrows
UPDATE leases SET state = 'notice_given', notice_on = $2 WHERE id = $1 AND state IN ('active', 'signed');

-- name: GetLeaseForUpdate :one
SELECT * FROM leases WHERE id = $1 FOR UPDATE;

-- name: AddLeaseParty :one
INSERT INTO lease_parties (lease_id, org_id, role, user_id, name, email, share_bps, position)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING *;

-- name: DeleteLeaseTenants :exec
DELETE FROM lease_parties WHERE lease_id = $1 AND role <> 'landlord';

-- name: ListLeaseParties :many
SELECT * FROM lease_parties WHERE lease_id = $1 ORDER BY position;

-- name: ConfirmSettlement :execrows
UPDATE lease_parties SET settlement_ok_at = now() WHERE lease_id = $1 AND user_id = $2 AND settlement_ok_at IS NULL;

-- name: LastLeaseEvent :one
SELECT seq, hash FROM lease_events WHERE lease_id = $1 ORDER BY seq DESC LIMIT 1;

-- name: InsertLeaseEvent :one
INSERT INTO lease_events (lease_id, org_id, seq, kind, payload, prev_hash, hash)
VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *;

-- name: ListLeaseEvents :many
SELECT * FROM lease_events WHERE lease_id = $1 ORDER BY seq;

-- name: InsertLeaseDocument :one
INSERT INTO lease_documents (lease_id, org_id, kind, version, object_key, filename, sha256)
VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *;

-- name: ListLeaseDocuments :many
SELECT * FROM lease_documents WHERE lease_id = $1 ORDER BY created_at;

-- name: LatestLeaseDocument :one
SELECT * FROM lease_documents WHERE lease_id = $1 AND kind = $2 ORDER BY version DESC LIMIT 1;

-- name: CountLeaseDocuments :one
SELECT count(*)::int FROM lease_documents WHERE lease_id = $1;

-- name: InsertSignature :one
INSERT INTO signatures (lease_id, org_id, document_id, party_id, provider) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (document_id, party_id) DO UPDATE SET provider = excluded.provider
RETURNING *;

-- name: CompleteSignature :execrows
UPDATE signatures SET status = 'signed', signed_at = now(), external_id = $3, evidence = $4, provider = $5
WHERE document_id = $1 AND party_id = $2 AND status = 'pending';

-- name: ListSignatures :many
SELECT s.*, p.name AS party_name, p.role AS party_role FROM signatures s JOIN lease_parties p ON p.id = s.party_id
WHERE s.document_id = $1 ORDER BY p.position;

-- name: CountPendingSignatures :one
SELECT count(*)::int FROM signatures WHERE document_id = $1 AND status <> 'signed';

-- ---------------------------------------------------------------------------
-- Schedule and ledger.

-- name: InsertObligation :one
INSERT INTO payment_obligations (lease_id, org_id, kind, period, due_on, amount, currency)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (lease_id, kind, period) DO NOTHING
RETURNING *;

-- name: InsertSplit :one
INSERT INTO obligation_splits (obligation_id, lease_id, org_id, party_id, amount) VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: ListObligations :many
SELECT o.id, o.kind, o.period, o.due_on, o.amount, o.currency, o.status,
  s.id AS split_id, s.party_id, s.amount AS split_amount, s.paid_amount, p.name AS party_name, p.position
FROM payment_obligations o
JOIN obligation_splits s ON s.obligation_id = o.id
JOIN lease_parties p ON p.id = s.party_id
WHERE o.lease_id = $1 AND o.status <> 'cancelled'
ORDER BY o.due_on, o.kind, p.position;

-- name: GetSplit :one
SELECT s.*, o.due_on, o.kind, o.period, o.currency, o.status AS obligation_status, l.code, l.payee_iban, l.payee_name,
  l.origin AS lease_origin, p.position, p.name AS party_name, p.user_id AS party_user_id
FROM obligation_splits s
JOIN payment_obligations o ON o.id = s.obligation_id
JOIN leases l ON l.id = s.lease_id
JOIN lease_parties p ON p.id = s.party_id
WHERE s.id = $1;

-- name: LockSplit :one
SELECT * FROM obligation_splits WHERE id = $1 FOR UPDATE;

-- name: AddSplitPayment :one
-- Never more than what is due: no row (pgx.ErrNoRows) when the payment
-- would exceed the share.
UPDATE obligation_splits SET paid_amount = paid_amount + $2
WHERE id = $1 AND paid_amount + $2 <= amount
RETURNING *;

-- name: CloseObligationIfPaid :exec
UPDATE payment_obligations o SET status = 'paid'
WHERE o.id = $1 AND NOT EXISTS (SELECT 1 FROM obligation_splits s WHERE s.obligation_id = o.id AND s.paid_amount < s.amount);

-- name: InsertLedgerEntry :exec
INSERT INTO ledger_entries (lease_id, org_id, posting_id, account, party_id, split_id, amount, memo, booked_on)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: ListLedger :many
SELECT e.*, coalesce(p.name, '')::text AS party_name FROM ledger_entries e
LEFT JOIN lease_parties p ON p.id = e.party_id
WHERE e.lease_id = $1 ORDER BY e.booked_on, e.created_at, e.account;

-- name: DebtByParty :many
-- Receivable balance per party for items due by a date (the debt).
SELECT p.id AS party_id, p.name, coalesce(sum(e.amount), 0)::bigint AS debt
FROM lease_parties p
LEFT JOIN ledger_entries e ON e.party_id = p.id AND e.account = 'receivable' AND e.booked_on <= sqlc.arg(as_of)::date
WHERE p.lease_id = sqlc.arg(lease_id) AND p.role <> 'landlord'
GROUP BY p.id, p.name, p.position ORDER BY p.position;

-- name: LastRentPeriod :one
SELECT coalesce(max(period), '')::text FROM payment_obligations WHERE lease_id = $1 AND kind = 'rent';

-- name: OverdueSplitsForReminder :many
-- Open splits of a lease due on a given date (workflow reminders, system context).
SELECT s.id, s.amount, s.paid_amount, o.due_on, o.kind, o.period, p.user_id, p.name, p.email, u.locale
FROM obligation_splits s
JOIN payment_obligations o ON o.id = s.obligation_id
JOIN lease_parties p ON p.id = s.party_id
LEFT JOIN users u ON u.id = p.user_id
WHERE s.lease_id = $1 AND o.due_on = $2 AND s.paid_amount < s.amount AND o.status = 'open';

-- name: LeaseDueDates :many
SELECT DISTINCT due_on FROM payment_obligations WHERE lease_id = $1 AND status = 'open' AND due_on >= $2 ORDER BY due_on;

-- ---------------------------------------------------------------------------
-- Bank.

-- name: CreateBankConnection :one
INSERT INTO bank_connections (org_id, provider, institution_id, requisition_id, status, created_by)
VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: ListBankConnections :many
SELECT * FROM bank_connections WHERE org_id = $1 ORDER BY created_at;

-- name: GetBankConnection :one
SELECT * FROM bank_connections WHERE id = $1;

-- name: SetBankConnectionLinked :exec
UPDATE bank_connections SET status = $2, account_id = $3, iban = $4 WHERE id = $1;

-- name: TouchBankConnection :exec
UPDATE bank_connections SET last_synced_at = now() WHERE id = $1;

-- name: LinkedBankConnections :many
-- Connections the periodic sync reads; file accounts have no provider behind them.
SELECT * FROM bank_connections WHERE status = 'linked' AND provider <> 'file' ORDER BY last_synced_at NULLS FIRST LIMIT 200;

-- name: CreateFileBankAccount :one
-- An account fed by statement files: linked at once. The same IBAN again
-- returns the existing account.
INSERT INTO bank_connections (org_id, provider, account_id, iban, status, created_by)
VALUES ($1, 'file', sqlc.arg(iban)::text, sqlc.arg(iban)::text, 'linked', $2)
ON CONFLICT (org_id, iban) WHERE provider = 'file' DO UPDATE SET status = 'linked'
RETURNING *;

-- name: OrgBankConnectionsByIBAN :many
-- System context (terractl): the organization's linked accounts with this IBAN.
SELECT * FROM bank_connections WHERE org_id = $1 AND iban = $2 AND status = 'linked' ORDER BY (provider = 'file') DESC, created_at;

-- name: SetBankImportMapping :exec
UPDATE bank_connections SET import_mapping = $2 WHERE id = $1;

-- name: OrgRentSharesOfPeriod :many
-- System context (terractl bank synth): the open shares of a month's rent of
-- the organization's running leases.
SELECT l.id AS lease_id, l.code, coalesce(l.variable_symbol, l.code::text)::text AS symbol, p.position, p.name,
  (s.amount - s.paid_amount)::bigint AS open_amount, o.due_on
FROM obligation_splits s
JOIN payment_obligations o ON o.id = s.obligation_id
JOIN leases l ON l.id = s.lease_id
JOIN lease_parties p ON p.id = s.party_id
WHERE l.org_id = sqlc.arg(org_id) AND l.state IN ('signed', 'active', 'notice_given')
  AND o.kind = 'rent' AND o.period = sqlc.arg(period)::text AND o.status = 'open' AND s.paid_amount < s.amount
ORDER BY l.code, p.position;

-- name: InsertBankTransaction :one
INSERT INTO bank_transactions (org_id, connection_id, external_id, booked_on, amount, currency, variable_symbol,
  specific_symbol, counterparty_name, counterparty_account, remittance, constant_symbol)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
ON CONFLICT (connection_id, external_id) DO NOTHING
RETURNING *;

-- name: BankTransactionByExternalID :one
SELECT * FROM bank_transactions WHERE connection_id = $1 AND external_id = $2;

-- name: ListBankTransactions :many
SELECT t.* FROM bank_transactions t WHERE t.org_id = sqlc.arg(org_id)
  AND (sqlc.narg(status)::text IS NULL OR t.match_status = sqlc.narg(status)::text)
  AND (sqlc.narg(before)::uuid IS NULL
    OR (t.booked_on, t.created_at, t.id) < (SELECT x.booked_on, x.created_at, x.id FROM bank_transactions x WHERE x.id = sqlc.narg(before)::uuid))
ORDER BY t.booked_on DESC, t.created_at DESC, t.id DESC
LIMIT sqlc.arg(lim);

-- name: GetBankTransaction :one
SELECT * FROM bank_transactions WHERE id = $1;

-- name: SetTransactionMatch :exec
UPDATE bank_transactions SET match_status = $2, split_id = $3, match_note = $4 WHERE id = $1;

-- name: MatchTransaction :execrows
-- Marks a transaction matched unless it already is (concurrent confirmations).
UPDATE bank_transactions SET match_status = 'matched', split_id = $2, match_note = $3
WHERE id = $1 AND match_status <> 'matched';

-- name: OpenSplitsForSymbol :many
-- Unpaid splits of the organization's lease with this variable symbol (the
-- lease's own variable_symbol when set, else its code), oldest first.
SELECT s.id, s.amount, s.paid_amount, o.due_on, p.position, p.name, l.id AS lease_id
FROM obligation_splits s
JOIN payment_obligations o ON o.id = s.obligation_id
JOIN leases l ON l.id = s.lease_id
JOIN lease_parties p ON p.id = s.party_id
WHERE l.org_id = sqlc.arg(org_id) AND coalesce(l.variable_symbol, l.code::text) = sqlc.arg(symbol)::text
  AND s.paid_amount < s.amount AND o.status = 'open'
  AND o.currency = sqlc.arg(currency)::text
ORDER BY o.due_on, p.position;

-- name: OpenSplitsByAmount :many
-- Unpaid splits of the organization with this exact outstanding amount, due around a date.
SELECT s.id, s.amount, s.paid_amount, o.due_on, p.position, p.name, l.id AS lease_id
FROM obligation_splits s
JOIN payment_obligations o ON o.id = s.obligation_id
JOIN leases l ON l.id = s.lease_id
JOIN lease_parties p ON p.id = s.party_id
WHERE l.org_id = $1 AND s.amount - s.paid_amount = $2 AND o.status = 'open'
  AND o.currency = sqlc.arg(currency)::text
  AND o.due_on BETWEEN sqlc.arg(day)::date - 10 AND sqlc.arg(day)::date + 10
ORDER BY o.due_on;

-- name: LockLease :one
SELECT id FROM leases WHERE id = $1 FOR UPDATE;

-- name: ClaimLeaseParties :exec
-- Links parties invited by e-mail to the account with that address, only
-- once the account proved it owns the address (verified e-mail). Parties of
-- an imported lease are linked only after the landlord invited them
-- (invited_at): the paper contract is no consent to the tenant portal.
UPDATE lease_parties p SET user_id = u.id
FROM users u
WHERE u.id = $1 AND u.email_verified_at IS NOT NULL AND u.pseudonymized_at IS NULL
  AND p.user_id IS NULL AND p.email = u.email::citext
  AND (p.invited_at IS NOT NULL OR NOT EXISTS (SELECT 1 FROM leases l WHERE l.id = p.lease_id AND l.origin = 'imported'));

-- name: VerifiedUserByEmail :one
-- The account with a verified e-mail address (lease parties link only to it).
SELECT * FROM users WHERE email = $1 AND email_verified_at IS NOT NULL AND pseudonymized_at IS NULL;

-- name: LeaseEventExists :one
-- Whether an event of a kind with data.due_on already exists (idempotent reminders).
SELECT EXISTS (SELECT 1 FROM lease_events WHERE lease_id = $1 AND kind = $2
  AND payload->'data'->>'due_on' = sqlc.arg(due_on)::text)::boolean;

-- name: CancelObligationsAfter :exec
UPDATE payment_obligations SET status = 'cancelled' WHERE lease_id = $1 AND status = 'open' AND due_on > $2;

-- name: SetLeaseEnd :exec
UPDATE leases SET ends_on = $2 WHERE id = $1;

-- name: SystemSetLeaseState :exec
UPDATE leases SET state = $2 WHERE id = $1;

-- name: OldestOverdueDue :one
-- Dev: the oldest due date with an unpaid share (simulated escalation).
SELECT min(o.due_on)::date FROM payment_obligations o JOIN obligation_splits s ON s.obligation_id = o.id
WHERE o.lease_id = $1 AND o.status = 'open' AND s.paid_amount < s.amount AND o.due_on <= $2;

-- ---------------------------------------------------------------------------
-- M9: existing (imported) leases.

-- name: ImportLease :one
-- A lease signed on paper: created directly in its running state.
INSERT INTO leases (org_id, listing_id, jurisdiction_code, currency, state, template, template_version,
  property_address, unit_label, starts_on, ends_on, rent_amount, services_amount, deposit_amount, due_day,
  notice_months, payee_iban, payee_name, clauses, terms, created_by, origin, cutover_on, variable_symbol, deposit_held,
  tenant_locale)
VALUES (sqlc.arg(org_id), sqlc.narg(listing_id), sqlc.arg(jurisdiction_code), sqlc.arg(currency), sqlc.arg(state),
  sqlc.arg(template), sqlc.arg(template_version), sqlc.arg(property_address), sqlc.arg(unit_label), sqlc.arg(starts_on),
  sqlc.narg(ends_on), sqlc.arg(rent_amount), sqlc.arg(services_amount), sqlc.arg(deposit_amount), sqlc.arg(due_day),
  sqlc.arg(notice_months), sqlc.arg(payee_iban), sqlc.arg(payee_name), '{}', '{}'::jsonb, sqlc.narg(created_by),
  'imported', sqlc.arg(cutover_on), sqlc.narg(variable_symbol), sqlc.arg(deposit_held), sqlc.narg(tenant_locale))
RETURNING *;

-- name: SetLeaseWorkflow :exec
UPDATE leases SET workflow_id = $2 WHERE id = $1;

-- name: VariableSymbolTaken :one
-- Whether a lease of the organization that is not cancelled already uses
-- the symbol for payments (its custom symbol or its code).
SELECT EXISTS (SELECT 1 FROM leases WHERE org_id = sqlc.arg(org_id) AND state <> 'cancelled'
  AND coalesce(variable_symbol, code::text) = sqlc.arg(symbol)::text)::boolean;

-- name: AddImportedParty :one
-- A tenant-side party of an imported lease: never linked to an account here.
INSERT INTO lease_parties (lease_id, org_id, role, name, email, share_bps, position)
VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *;

-- name: InviteLeaseParty :execrows
-- The landlord invites a tenant-side party without an account to the tenant
-- portal (the e-mail may be set or corrected on the way).
UPDATE lease_parties SET email = sqlc.arg(email), invited_at = now()
WHERE id = sqlc.arg(id) AND lease_id = sqlc.arg(lease_id) AND role <> 'landlord' AND user_id IS NULL;

-- name: SetLeaseTenantLocale :exec
-- The language of the messages to the lease's tenants without an account.
UPDATE leases SET tenant_locale = sqlc.arg(tenant_locale) WHERE id = sqlc.arg(id);

-- name: LeaseTenantLocale :one
-- The language that applies to a lease: its own, else the organization's
-- (a tenant does not see the organization's row: cs then, and it is the
-- landlord who needs the answer).
SELECT coalesce(l.tenant_locale, o.tenant_locale, 'cs')::text AS locale
FROM leases l LEFT JOIN organizations o ON o.id = l.org_id
WHERE l.id = $1;

-- name: LeasePaidTotal :one
-- Everything recorded as paid on the lease's shares. Cancelling an import
-- needs zero: a paid share has ledger and event entries that must stay.
SELECT coalesce(sum(paid_amount), 0)::bigint FROM obligation_splits WHERE lease_id = $1;

-- name: CancelImportedLease :execrows
-- A wrongly imported, still running lease becomes cancelled (system context,
-- after the landlord's access was checked); its variable symbol is free again.
UPDATE leases SET state = 'cancelled'
WHERE id = $1 AND origin = 'imported' AND state IN ('signed', 'active', 'notice_given');

-- name: CancelLeaseObligations :execrows
UPDATE payment_obligations SET status = 'cancelled' WHERE lease_id = $1 AND status = 'open';

-- name: ReverseLeaseLedger :execrows
-- The ledger is append-only: every posting of the lease gets a mirror posting
-- on the same day, so the balances are zero at any date.
INSERT INTO ledger_entries (lease_id, org_id, posting_id, account, party_id, split_id, amount, memo, booked_on)
SELECT e.lease_id, e.org_id, md5(e.posting_id::text || ':cancelled')::uuid, e.account, e.party_id, e.split_id, -e.amount,
  'cancelled: ' || e.memo, e.booked_on
FROM ledger_entries e WHERE e.lease_id = $1;

-- name: ReleaseLeaseTransactions :execrows
-- Bank transactions suggested for a share of the lease are unmatched again
-- (a new import of the lease can match them on the next sync or by hand).
UPDATE bank_transactions t SET match_status = 'unmatched', split_id = NULL, match_note = 'the suggested lease was cancelled'
WHERE t.match_status = 'suggested'
  AND t.split_id IN (SELECT s.id FROM obligation_splits s WHERE s.lease_id = $1);

-- name: OrgLeasesBySymbol :many
-- System context (terractl): leases of an organization that are not cancelled
-- and are paid with this variable symbol (their own symbol or their code).
SELECT * FROM leases WHERE org_id = sqlc.arg(org_id) AND state <> 'cancelled'
  AND coalesce(variable_symbol, code::text) = sqlc.arg(symbol)::text
ORDER BY code;

-- name: CancellableImportedLeaseIDs :many
-- System context (terractl): running imported leases of an organization
-- without any recorded payment, in import order.
SELECT l.id FROM leases l
WHERE l.org_id = $1 AND l.origin = 'imported' AND l.state IN ('signed', 'active', 'notice_given')
  AND NOT EXISTS (SELECT 1 FROM obligation_splits s WHERE s.lease_id = l.id AND s.paid_amount > 0)
ORDER BY l.code;

-- name: SyntheticLeasesForPurge :many
-- System context (terractl leases purge-synth): the organization's leases with
-- the marks of terractl leases synth (imported, paid to the generator's
-- documentation account under its payee name), whatever their state, locked.
SELECT * FROM leases
WHERE org_id = $1 AND origin = 'imported' AND payee_iban = $2 AND payee_name = $3
ORDER BY code
FOR UPDATE;

-- name: LeasesBeyondRehearsal :many
-- Of the given leases, those that are more than rehearsal data: a tenant-side
-- party with an account, an invitation or an address outside the reserved
-- domain, or an uploaded document.
SELECT l.id FROM leases l
WHERE l.id = ANY(sqlc.arg(ids)::uuid[])
  AND (EXISTS (SELECT 1 FROM lease_parties p WHERE p.lease_id = l.id AND p.role <> 'landlord'
         AND (p.user_id IS NOT NULL OR p.invited_at IS NOT NULL
              OR (p.email IS NOT NULL AND p.email::text NOT ILIKE '%@' || sqlc.arg(domain)::text)))
    OR EXISTS (SELECT 1 FROM lease_documents d WHERE d.lease_id = l.id))
ORDER BY l.code;

-- name: StatementAccountsByIBAN :many
-- System context (terractl leases purge-synth): the organization's accounts
-- fed by statement files with this IBAN, locked.
SELECT * FROM bank_connections WHERE org_id = $1 AND iban = $2 AND provider = 'file' ORDER BY created_at FOR UPDATE;

-- name: CountAccountTransactions :one
SELECT count(*) FROM bank_transactions WHERE connection_id = ANY(sqlc.arg(connections)::uuid[]);

-- name: CountAccountMatchesElsewhere :one
-- Transactions of the accounts that are matched to a share of a lease outside
-- the given ones.
SELECT count(*) FROM bank_transactions t JOIN obligation_splits s ON s.id = t.split_id
WHERE t.connection_id = ANY(sqlc.arg(connections)::uuid[]) AND NOT (s.lease_id = ANY(sqlc.arg(leases)::uuid[]));

-- name: DeleteBankConnections :execrows
-- Their transactions go with them (ON DELETE CASCADE).
DELETE FROM bank_connections WHERE id = ANY(sqlc.arg(ids)::uuid[]);

-- name: DeleteLeases :execrows
-- Parties, events, obligations, shares and ledger entries go with them (ON
-- DELETE CASCADE). Only for rehearsal data (leasing.PurgeSynthetic).
DELETE FROM leases WHERE id = ANY(sqlc.arg(ids)::uuid[]);

-- name: SetLeaseContractScan :exec
UPDATE leases SET contract_media_id = $2 WHERE id = $1;

-- name: GetLeaseDocument :one
SELECT * FROM lease_documents WHERE id = $1;

-- name: OrganizationsByName :many
-- System context (terractl): organizations with this name, case-insensitive.
SELECT * FROM organizations WHERE lower(name) = lower(sqlc.arg(name)::text) AND deleted_at IS NULL ORDER BY created_at;

-- name: FirstOrgOwner :one
-- System context (terractl): the longest-standing owner of an organization.
SELECT user_id FROM memberships WHERE org_id = $1 AND role = 'owner' ORDER BY created_at LIMIT 1;
