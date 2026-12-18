import { expect, test } from '@playwright/test';
import { apiRegisterVerified, call, login } from './api';
import { PASSWORD, uniqueEmail, waitForMail } from './helpers';

const day = (d: Date) => d.toISOString().slice(0, 10);

// Pilot R5: a foreign tenant of an imported lease is invited in English. The
// landlord picks the language with the invitation and it stays with the
// lease; the organization's setting is the default for its other leases.
test('invite a tenant of an imported lease in English', async ({ browser }) => {
	test.setTimeout(120_000);
	const owner = uniqueEmail('invite-lang');
	const ownerToken = await apiRegisterVerified(owner, 'Karel Správce');
	const me = await call<{ organizations: { organization: { id: string } }[] }>(
		ownerToken,
		'GET',
		'/v1/me'
	);
	const orgId = me.organizations[0].organization.id;
	const now = new Date();
	const importLease = (vs: string, name: string, email: string) =>
		call<{ lease: { id: string }; tenant_locale: string }>(
			ownerToken,
			'POST',
			`/v1/orgs/${orgId}/leases/import`,
			{
				template: 'byt_doba_neurcita',
				starts_on: '2023-05-01',
				rent_amount: 1_500_000,
				due_day: 15,
				payee_iban: 'CZ65 0800 0000 1920 0014 5399',
				payee_name: 'Karel Správce',
				property_address: 'Vzorová 4, Kolín',
				variable_symbol: vs,
				cutover_on: day(new Date(Date.UTC(now.getFullYear(), now.getMonth(), 1))),
				parties: [{ name, role: 'tenant', email }]
			}
		);
	const john = uniqueEmail('john');
	const first = await importLease('7701', 'John Smith', john);
	expect(first.tenant_locale).toBe('cs');

	const o = await login(browser, owner, PASSWORD, `/admin/orgs/${orgId}/smlouvy/${first.lease.id}`);
	const invite = o.getByTestId('lease-invite');
	await expect(invite.getByLabel('Jazyk pozvánky')).toHaveValue('cs');
	await invite.getByLabel('Jazyk pozvánky').selectOption('en');
	await invite.getByRole('button', { name: 'Pozvat do nájemního portálu' }).click();
	await expect(invite.getByTestId('invite-state')).toContainText('Pozváno');
	const mail = await waitForMail(john, 'Invitation to the tenant portal');
	expect(mail).toContain('your landlord Karel Správce invites you');
	expect(mail).toContain(`/smlouvy/${first.lease.id}`);
	// The language stays with the lease.
	await o.reload();
	await expect(o.getByTestId('lease-invite').getByLabel('Jazyk pozvánky')).toHaveValue('en');

	// The organization's language is the default of its other leases.
	await o.goto(`/admin/orgs/${orgId}`);
	await o.getByLabel('Jazyk zpráv nájemníkům').selectOption('en');
	await o.getByRole('button', { name: 'Uložit', exact: true }).first().click();
	await expect(o.getByText('Uloženo').first()).toBeVisible();
	const second = await importLease('7702', 'Mary Jones', uniqueEmail('mary'));
	expect(second.tenant_locale).toBe('en');
	await o.goto(`/admin/orgs/${orgId}/smlouvy/${second.lease.id}`);
	await expect(o.getByTestId('lease-invite').getByLabel('Jazyk pozvánky')).toHaveValue('en');
	await o.context().close();
});
