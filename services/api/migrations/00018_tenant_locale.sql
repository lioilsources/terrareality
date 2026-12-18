-- +goose Up
-- Language of the messages to tenants who have no account yet (the
-- invitation of an imported lease's tenant, reminders to a party without an
-- account): the lease's own, else the organization's. A tenant with an
-- account keeps the language of the account (users.locale).
ALTER TABLE organizations ADD COLUMN tenant_locale text NOT NULL DEFAULT 'cs'
  CHECK (tenant_locale IN ('cs', 'en'));
ALTER TABLE leases ADD COLUMN tenant_locale text CHECK (tenant_locale IN ('cs', 'en'));

-- +goose Down
ALTER TABLE leases DROP COLUMN IF EXISTS tenant_locale;
ALTER TABLE organizations DROP COLUMN IF EXISTS tenant_locale;
