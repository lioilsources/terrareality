import { expect, test } from '@playwright/test';
import { apiRegisterVerified, call, login } from './api';
import { PASSWORD, uniqueEmail } from './helpers';

const day = (d: Date) => d.toISOString().slice(0, 10);

// Acceptance M10: a landlord without open banking adds the account by its
// IBAN and uploads the CSV export of the bank. The preview shows what is
// new and how it will be matched and stores nothing; after the confirmation
// the rent is paid; the same file again has nothing new.
test('upload a bank statement: preview, import, no duplicates', async ({ browser }) => {
	test.setTimeout(120_000);
	const owner = uniqueEmail('statement');
	const ownerToken = await apiRegisterVerified(owner, 'Karel Správce');
	const me = await call<{ organizations: { organization: { id: string } }[] }>(
		ownerToken,
		'GET',
		'/v1/me'
	);
	const orgId = me.organizations[0].organization.id;
	const now = new Date();
	const cutover = day(new Date(Date.UTC(now.getFullYear(), now.getMonth(), 1)));
	const lease = await call<{ lease: { id: string } }>(
		ownerToken,
		'POST',
		`/v1/orgs/${orgId}/leases/import`,
		{
			template: 'byt_doba_neurcita',
			starts_on: '2023-05-01',
			rent_amount: 1_500_000,
			services_amount: 250_000,
			deposit_amount: 3_000_000,
			deposit_held: true,
			due_day: 15,
			payee_iban: 'CZ65 0800 0000 1920 0014 5399',
			payee_name: 'Karel Správce',
			property_address: 'Vzorová 4, Kolín',
			variable_symbol: '6601',
			cutover_on: cutover,
			parties: [{ name: 'Dana Vzorek', role: 'tenant' }]
		}
	);

	const o = await login(browser, owner, PASSWORD, `/admin/orgs/${orgId}/banka`);
	await o.getByLabel('IBAN účtu').fill('CZ65 0800 0000 1920 0014 5399');
	await o.getByRole('button', { name: 'Přidat účet pro výpisy' }).click();
	const connection = o.getByTestId('bank-connection');
	await expect(connection).toContainText('výpisy ze souboru');

	const today = `${now.getDate()}.${now.getMonth() + 1}.${now.getFullYear()}`;
	const statement = [
		'Datum;Objem;Měna;VS;SS;Název protiúčtu;Zpráva pro příjemce;ID pohybu',
		`${today};17 500,00;CZK;6601;1;Dana Vzorek;nájem;E2E-1`,
		`${today};-990,00;CZK;;;Banka;poplatek;E2E-2`,
		`${today};1 234,50;CZK;;;Neznámý plátce;dar;E2E-3`
	].join('\r\n');
	const file = { name: 'vypis.csv', mimeType: 'text/csv', buffer: Buffer.from(statement, 'utf8') };

	await connection.getByText('Nahrát výpis').click();
	await connection.getByLabel('Soubor s výpisem (CSV)').setInputFiles(file);
	await connection.getByRole('button', { name: 'Zkontrolovat výpis' }).click();
	await expect(connection.getByTestId('statement-state')).toHaveText(
		'Náhled – zatím se nic neuložilo.'
	);
	await expect(connection.getByTestId('statement-summary')).toContainText(
		'Ve výpisu: 3. Nové: 3, už nahrané: 0.'
	);
	await expect(connection.getByTestId('statement-summary')).toContainText(
		'spárováno 1, k potvrzení 0, nespárováno 1, odchozí 1'
	);
	await expect(connection.getByTestId('statement-rows').locator('li')).toHaveCount(3);
	// Nothing is stored by the preview.
	await expect(o.getByTestId('bank-transactions').locator('li')).toHaveCount(0);

	await connection.getByRole('button', { name: 'Nahrát 3 nových plateb' }).click();
	await expect(connection.getByTestId('statement-state')).toHaveText('Výpis je nahraný.');
	await expect(o.getByTestId('bank-transactions').locator('li')).toHaveCount(3);
	const shares = await call<{ kind: string; period: string; paid_amount: number }[]>(
		ownerToken,
		'GET',
		`/v1/leases/${lease.lease.id}/obligations`
	);
	expect(
		shares.find((s) => s.kind === 'rent' && s.period === cutover.slice(0, 7))?.paid_amount
	).toBe(1_750_000);

	// The same file again: nothing new, nothing to upload.
	await connection.getByRole('button', { name: 'Zkontrolovat výpis' }).click();
	await expect(connection.getByTestId('statement-state')).toHaveText('Ve výpisu není nic nového.');
	await expect(connection.getByTestId('statement-summary')).toContainText(
		'Nové: 0, už nahrané: 3.'
	);
	await expect(connection.getByRole('button', { name: /Nahrát \d+ nových/ })).toHaveCount(0);

	// A broken line is reported with its number and nothing is stored.
	const broken = {
		name: 'spatny.csv',
		mimeType: 'text/csv',
		buffer: Buffer.from(`Datum;Objem\r\n${today};100\r\n${today};sto korun\r\n`, 'utf8')
	};
	await connection.getByLabel('Soubor s výpisem (CSV)').setInputFiles(broken);
	await connection.getByRole('button', { name: 'Zkontrolovat výpis' }).click();
	await expect(connection.getByTestId('statement-errors')).toContainText(
		'řádek 3: neplatná částka'
	);
	await expect(o.getByTestId('bank-transactions').locator('li')).toHaveCount(3);
	await o.context().close();
});
