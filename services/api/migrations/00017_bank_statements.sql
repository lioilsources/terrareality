-- +goose Up
-- M10: bank statements from a file. A landlord without an open-banking
-- connection (or with history the bank API no longer returns) uploads the
-- CSV export of the account. The transactions are stored and matched the
-- same way as those read by a BankProvider.

-- provider 'file': an account added by its IBAN, fed by statement files
--   only (never synced).
-- import_mapping: the column mapping of the account's statement export,
--   saved with the first import and offered for the next one.
ALTER TABLE bank_connections DROP CONSTRAINT bank_connections_provider_check;
ALTER TABLE bank_connections ADD CONSTRAINT bank_connections_provider_check
  CHECK (provider IN ('gocardless', 'mock', 'file'));
ALTER TABLE bank_connections ADD COLUMN import_mapping jsonb;

-- One file account per IBAN in an organization.
CREATE UNIQUE INDEX bank_connections_file_iban ON bank_connections (org_id, iban) WHERE provider = 'file';

-- The constant symbol of Czech payments (statement files carry it).
ALTER TABLE bank_transactions ADD COLUMN constant_symbol text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE bank_transactions DROP COLUMN IF EXISTS constant_symbol;
DROP INDEX IF EXISTS bank_connections_file_iban;
ALTER TABLE bank_connections DROP COLUMN IF EXISTS import_mapping;
DELETE FROM bank_connections WHERE provider = 'file';
ALTER TABLE bank_connections DROP CONSTRAINT bank_connections_provider_check;
ALTER TABLE bank_connections ADD CONSTRAINT bank_connections_provider_check
  CHECK (provider IN ('gocardless', 'mock'));
