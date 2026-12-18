import { fail, redirect } from '@sveltejs/kit';
import { errorMessage } from '#lib/errors.js';
import { statementMappingFromForm } from '#lib/leasing.js';
import { m } from '#lib/paraglide/messages.js';
import { PAGE_SIZE, cursorFrom, pageLinks } from '#lib/paging.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, locals, url }) => {
	const finish = url.searchParams.get('connection');
	if (finish) {
		// Back from the bank's consent page.
		await locals.api.POST('/v1/orgs/{orgId}/bank/connections/{connectionId}/finish', {
			params: { path: { orgId: params.orgId, connectionId: finish } }
		});
	}
	const { data } = await locals.api.GET('/v1/orgs/{orgId}/bank', {
		params: { path: { orgId: params.orgId }, query: { before: cursorFrom(url), limit: PAGE_SIZE } }
	});
	return {
		bank: data ?? { connections: [], transactions: [] },
		paging: pageLinks(url, 'before', data?.transactions_next_before, ['connection'])
	};
};

const path = (orgId: string) => ({ params: { path: { orgId } } });

/** The api's limit of a statement file. */
const MAX_STATEMENT_BYTES = 5 * 1024 * 1024;

export const actions: Actions = {
	connect: async ({ request, params, locals, url }) => {
		const f = await request.formData();
		const { data, error } = await locals.api.POST('/v1/orgs/{orgId}/bank/connections', {
			...path(params.orgId),
			body: {
				institution_id: String(f.get('institution_id') ?? '') || undefined,
				redirect_uri: `${url.origin}${url.pathname}`
			}
		});
		if (error) return fail(400, { error: errorMessage(error) });
		if (data.connection.status !== 'linked' && data.link) {
			// Bank consent page (GoCardless, or the mock bank on API_PUBLIC_URL) is cross-origin.
			redirect(303, data.link, { external: true });
		}
	},
	account: async ({ request, params, locals }) => {
		const f = await request.formData();
		const { error } = await locals.api.POST('/v1/orgs/{orgId}/bank/accounts', {
			...path(params.orgId),
			body: { iban: String(f.get('iban') ?? '').trim() }
		});
		if (error) return fail(400, { error: errorMessage(error) });
		return { accountAdded: true };
	},
	// A statement file: checked first (dry run), stored when the landlord confirms the preview.
	statement: async ({ request, params, locals }) => {
		const f = await request.formData();
		const connectionId = String(f.get('connection_id') ?? '');
		const file = f.get('file');
		if (!(file instanceof File) || file.size === 0)
			return fail(400, { error: m.bank_statement_missing(), statementFor: connectionId });
		if (file.size > MAX_STATEMENT_BYTES)
			return fail(400, { error: m.bank_statement_too_large(), statementFor: connectionId });
		const { data, error } = await locals.api.POST(
			'/v1/orgs/{orgId}/bank/connections/{connectionId}/statements',
			{
				params: { path: { orgId: params.orgId, connectionId } },
				body: {
					content: Buffer.from(await file.arrayBuffer()).toString('base64'),
					filename: (file.name || 'statement.csv').slice(0, 200),
					mapping: statementMappingFromForm(f),
					save_mapping: f.get('save_mapping') === 'on',
					dry_run: f.get('mode') !== 'import'
				}
			}
		);
		if (error) return fail(400, { error: errorMessage(error), statementFor: connectionId });
		return { statement: data, statementFor: connectionId };
	},
	sync: async ({ params, locals }) => {
		const { data, error } = await locals.api.POST('/v1/orgs/{orgId}/bank/sync', path(params.orgId));
		if (error) return fail(400, { error: errorMessage(error) });
		return { synced: data };
	},
	match: async ({ request, params, locals }) => {
		const f = await request.formData();
		const ignore = f.get('ignore') === 'true';
		const { error } = await locals.api.POST(
			'/v1/orgs/{orgId}/bank/transactions/{transactionId}/match',
			{
				params: { path: { orgId: params.orgId, transactionId: String(f.get('transaction_id')) } },
				body: ignore ? { ignore: true } : { share_id: String(f.get('share_id')) }
			}
		);
		if (error) return fail(400, { error: errorMessage(error) });
	}
};
