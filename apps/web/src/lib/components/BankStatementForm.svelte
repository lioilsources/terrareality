<script lang="ts">
	import type { components } from '@terra/contracts';
	import { enhance } from '$app/forms';
	import { m } from '#lib/paraglide/messages.js';
	import { formatMoney } from '#lib/catalog.js';
	import { fmtDate } from '#lib/labels.js';
	import { field } from '#lib/applications.js';
	import {
		matchLabel,
		statementErrorLabel,
		statementFieldLabel,
		statementFields
	} from '#lib/leasing.js';
	import Alert from '#lib/components/Alert.svelte';
	import Button from '#lib/components/Button.svelte';

	/**
	 * Upload of a bank statement file to one account: the file is checked
	 * first (a preview of what is new, a duplicate and how it would be
	 * matched), and stored only when the landlord confirms. The file stays
	 * chosen between the two steps.
	 */
	let {
		connection,
		locale,
		open = false,
		error = null,
		result = null
	}: {
		connection: components['schemas']['BankConnection'];
		locale: string;
		open?: boolean;
		error?: string | null;
		result?: components['schemas']['BankStatementResult'] | null;
	} = $props();
	// What the columns are: the last result's mapping, else the one saved with the account.
	const mapping = $derived<components['schemas']['BankStatementMapping']>(
		result?.mapping ?? connection.import_mapping ?? {}
	);
	const columns = $derived(result?.columns ?? []);
	const needsMapping = $derived(
		!!result?.errors.some((e) => e.code === 'mapping_required' || e.code === 'mapping_mismatch')
	);
	const canImport = $derived(
		!!result && result.dry_run && result.errors.length === 0 && result.new > 0
	);
	const errorText = (e: components['schemas']['BankStatementError']) =>
		statementErrorLabel[e.code]?.() ?? e.message;
	// The column choice is sent only after the landlord changed it: the
	// selects still show the previous file's columns when another file is chosen.
	let remap = $state(false);
</script>

<details {open} class="rounded-lg border border-[var(--border)] px-3 py-2" data-testid="statement">
	<summary class="cursor-pointer font-medium">{m.bank_statement_title()}</summary>
	<form
		method="POST"
		action="?/statement"
		enctype="multipart/form-data"
		use:enhance={() =>
			({ update }) =>
				update({ reset: false })}
		class="mt-3 grid gap-3"
	>
		<input type="hidden" name="connection_id" value={connection.id} />
		<input type="hidden" name="map_use" value={remap ? 'on' : ''} />
		<p class="text-xs text-[var(--muted)]">{m.bank_statement_hint()}</p>
		<input
			type="file"
			name="file"
			required
			accept=".csv,.txt,text/csv,text/plain"
			aria-label={m.bank_statement_file()}
			class="text-sm"
			onchange={() => (remap = false)}
		/>
		{#if error}<Alert kind="error">{error}</Alert>{/if}
		{#if result}
			<div class="grid gap-2" data-testid="statement-result">
				{#if result.errors.length}
					<Alert kind="error">
						<p>{m.bank_statement_errors()}</p>
						<ul class="mt-1 list-disc pl-5" data-testid="statement-errors">
							{#each result.errors as e (e.line + e.code)}
								<li>
									{e.line > 0
										? m.bank_statement_line({ line: String(e.line) }) + ': '
										: ''}{errorText(e)}
								</li>
							{/each}
						</ul>
					</Alert>
				{:else}
					<Alert kind={result.stored ? 'success' : 'info'}>
						<p data-testid="statement-state">
							{result.stored
								? m.bank_statement_stored()
								: result.new === 0
									? m.bank_statement_nothing_new()
									: m.bank_statement_previewed()}
						</p>
						<p data-testid="statement-summary">
							{m.bank_statement_summary({
								total: String(result.total),
								new: String(result.new),
								duplicates: String(result.duplicates)
							})}
							{m.bank_statement_matching({
								matched: String(result.matched),
								suggested: String(result.suggested),
								unmatched: String(result.unmatched),
								ignored: String(result.ignored)
							})}
						</p>
					</Alert>
					<ul class="grid max-h-80 gap-1 overflow-auto text-xs" data-testid="statement-rows">
						{#each result.rows as r (r.line)}
							<li class="flex flex-wrap items-center gap-2 border-b border-[var(--border)] py-1">
								<span class="text-[var(--muted)]">{r.line}</span>
								<span>{fmtDate(r.booked_on, locale)}</span>
								<strong>{formatMoney(r.amount, r.currency, locale)}</strong>
								<span class="text-[var(--muted)]"
									>{r.counterparty_name}
									{#if r.variable_symbol}· VS {r.variable_symbol}{/if}
									{#if r.specific_symbol}· SS {r.specific_symbol}{/if}</span
								>
								<span class="ml-auto rounded bg-[var(--border)]/60 px-2 py-0.5"
									>{r.status === 'duplicate'
										? m.bank_statement_duplicate()
										: m.bank_statement_new()}{#if r.match_status}
										· {matchLabel[r.match_status]()}{/if}</span
								>
							</li>
						{/each}
					</ul>
					{#if result.rows_truncated}<p class="text-xs text-[var(--muted)]">
							{m.bank_statement_rows_more()}
						</p>{/if}
				{/if}
			</div>
		{/if}
		{#if columns.length}
			<details open={needsMapping} data-testid="statement-columns">
				<summary class="cursor-pointer">{m.bank_statement_columns()}</summary>
				<p class="my-2 text-xs text-[var(--muted)]">{m.bank_statement_columns_hint()}</p>
				<div class="grid gap-2 sm:grid-cols-2">
					{#each statementFields as key (key)}
						<label class="grid gap-1"
							>{statementFieldLabel[key]()}<select
								name="map_{key}"
								class={field}
								onchange={() => (remap = true)}
							>
								<option value="">{m.bank_statement_column_none()}</option>
								{#each columns as column, i (i)}
									<option value={column} selected={mapping[key] === column}>{column}</option>
								{/each}
							</select></label
						>
					{/each}
				</div>
				<label class="mt-2 flex items-center gap-2">
					<input type="checkbox" name="save_mapping" />
					<span>{m.bank_statement_save_mapping()}</span>
				</label>
			</details>
		{/if}
		<div class="flex flex-wrap gap-2">
			<Button type="submit" name="mode" value="preview" variant="secondary"
				>{m.bank_statement_preview()}</Button
			>
			{#if canImport}
				<Button type="submit" name="mode" value="import"
					>{m.bank_statement_import({ count: String(result?.new ?? 0) })}</Button
				>
			{/if}
		</div>
	</form>
</details>
