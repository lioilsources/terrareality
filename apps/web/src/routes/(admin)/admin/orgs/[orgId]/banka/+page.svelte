<script lang="ts">
	import { enhance } from '$app/forms';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { formatMoney } from '#lib/catalog.js';
	import { fmtDate, fmtDateTime } from '#lib/labels.js';
	import { field } from '#lib/applications.js';
	import { matchLabel } from '#lib/leasing.js';
	import Alert from '#lib/components/Alert.svelte';
	import BankStatementForm from '#lib/components/BankStatementForm.svelte';
	import Button from '#lib/components/Button.svelte';
	import Card from '#lib/components/Card.svelte';
	import LoadMore from '#lib/components/LoadMore.svelte';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const locale = getLocale();
	// Errors and results of a statement form are shown inside it.
	const statementFor = $derived(form && 'statementFor' in form ? form.statementFor : null);
	// Off on an instance without an open-banking provider: statement files only.
	const linking = $derived(data.bank.linking_enabled === true);
	const hasSynced = $derived(linking && data.bank.connections.some((c) => c.provider !== 'file'));
</script>

<svelte:head><title>{m.bank_title()} · {m.app_name()}</title></svelte:head>
<div class="grid gap-6">
	<Card title={m.bank_title()}>
		<p class="mb-4 text-sm text-[var(--muted)]" data-testid="bank-lead">
			{#if linking}{m.bank_lead()} {m.bank_lead_file()}{:else}{m.bank_lead_files_only()}{/if}
		</p>
		{#if form?.error && !statementFor}<div class="mb-3">
				<Alert kind="error">{form.error}</Alert>
			</div>{/if}
		{#if form && 'accountAdded' in form}<div class="mb-3">
				<Alert kind="success">{m.bank_account_added()}</Alert>
			</div>{/if}
		{#if form?.synced}<div class="mb-3">
				<Alert kind="success"
					>{m.bank_synced({
						new: String(form.synced.new),
						matched: String(form.synced.matched),
						suggested: String(form.synced.suggested)
					})}</Alert
				>
			</div>{/if}
		{#if data.bank.connections.length === 0}<p class="mb-3 text-sm">{m.bank_none()}</p>{/if}
		<ul class="mb-4 grid gap-3 text-sm" data-testid="bank-connections">
			{#each data.bank.connections as c (c.id)}
				<li class="grid gap-2" data-testid="bank-connection">
					<div>
						{c.iban || c.provider} ·
						{c.provider === 'file' ? m.bank_provider_file() : c.status}
						{#if c.last_synced_at}· {fmtDateTime(c.last_synced_at, locale)}{/if}
					</div>
					{#if c.status === 'linked'}
						<BankStatementForm
							connection={c}
							{locale}
							open={statementFor === c.id}
							error={statementFor === c.id && form?.error ? form.error : null}
							result={statementFor === c.id && form && 'statement' in form ? form.statement : null}
						/>
					{/if}
				</li>
			{/each}
		</ul>
		<div class="flex flex-wrap gap-3">
			{#if linking}
				<form method="POST" action="?/connect" use:enhance class="flex gap-2">
					<input name="institution_id" placeholder={m.bank_institution()} class={field} />
					<Button type="submit" variant="secondary">{m.bank_connect()}</Button>
				</form>
			{/if}
			<form method="POST" action="?/account" use:enhance class="flex gap-2">
				<input
					name="iban"
					required
					placeholder={m.bank_account_iban()}
					aria-label={m.bank_account_iban()}
					class={field}
				/>
				<Button type="submit" variant="secondary">{m.bank_account_add()}</Button>
			</form>
			{#if hasSynced}
				<form method="POST" action="?/sync" use:enhance>
					<Button type="submit">{m.bank_sync()}</Button>
				</form>
			{/if}
		</div>
	</Card>
	<Card title={m.bank_transactions()}>
		<ul class="grid gap-2 text-sm" data-testid="bank-transactions">
			{#each data.bank.transactions as t (t.id)}
				<li
					class="flex flex-wrap items-center gap-3 rounded-lg border border-[var(--border)] px-3 py-2"
				>
					<span>{fmtDate(t.booked_on, locale)}</span>
					<strong>{formatMoney(t.amount, t.currency, locale)}</strong>
					<span class="text-[var(--muted)]"
						>{t.counterparty_name}
						{#if t.variable_symbol}· VS {t.variable_symbol}{/if}
						{#if t.specific_symbol}· SS {t.specific_symbol}{/if}</span
					>
					<span class="ml-auto rounded bg-[var(--border)]/60 px-2 py-0.5"
						>{matchLabel[t.match_status]()}</span
					>
					{#if t.match_status === 'suggested' && t.share_id}
						<form method="POST" action="?/match" use:enhance>
							<input type="hidden" name="transaction_id" value={t.id} />
							<input type="hidden" name="share_id" value={t.share_id} />
							<Button type="submit">{m.bank_confirm()}</Button>
						</form>
					{/if}
					{#if t.match_status === 'suggested' || t.match_status === 'unmatched'}
						<form method="POST" action="?/match" use:enhance>
							<input type="hidden" name="transaction_id" value={t.id} />
							<input type="hidden" name="ignore" value="true" />
							<Button type="submit" variant="secondary">{m.bank_ignore()}</Button>
						</form>
					{/if}
					{#if t.match_note}<span class="w-full text-xs text-[var(--muted)]">{t.match_note}</span
						>{/if}
				</li>
			{/each}
		</ul>
		<LoadMore next={data.paging.next} first={data.paging.first} testid="bank-more" />
	</Card>
</div>
