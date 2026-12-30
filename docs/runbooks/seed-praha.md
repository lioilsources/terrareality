# Runbook: seed Praha (addresses, boundaries, pilot owners, existing leases)

Launch region for M8 is Praha and its surroundings (Praha 1–22, Praha-východ/-západ towns, Beroun, Kladno,
Mělník). Everything below runs with `terractl` against the target database (`DATABASE_URL`, `APP_ENV`,
`WEB_BASE_URL` from the environment). Nothing here needs network access unless you pass `--url`.

## 1. Addresses (RÚIAN "Adresní místa")

Official source: ČÚZK open data, monthly CSV export of all address points, one file per municipality,
semicolon separated, windows-1250:

    https://vdp.cuzk.cz/vymenny_format/csv/<YYYYMMDD>_OB_ADR_csv.zip

`<YYYYMMDD>` is the last day of the previous month (e.g. `20260930_OB_ADR_csv.zip`). The index of exports is
at https://vdp.cuzk.cz/ (Výměnný formát RÚIAN → CSV → Adresní místa). Licence: CC BY 4.0, attribute ČÚZK.

    # offline / dev: embedded sample (2 synthetic points per Praha district and nearby town)
    terractl import-ruian --region praha

    # production: download the latest export and keep only the region
    terractl import-ruian --region praha --url official

    # or from a file downloaded beforehand (ZIP or a single CSV)
    terractl import-ruian --region praha --file ~/Downloads/20260930_OB_ADR_csv.zip

The region filter of `praha` keeps the municipalities listed in `ol1n_platform_kit/ruian/region.go` (Praha
554782, Říčany, Brandýs n. L.-St. Boleslav, Úvaly, Čelákovice, Jesenice, Černošice, Roztoky, Hostivice, Rudná,
Beroun, Kladno, Mělník). ZIP entries of other municipalities are skipped without reading. The command prints
a warning listing municipalities with no rows: if one appears after a real import, its code in `region.go`
is wrong; fix it from the RÚIAN register of municipalities. Re-running is safe (upsert by address code).

Outside the launch region (`services/api/internal/ruian/region.go`):

    # the whole register: every municipality of the Czech Republic
    terractl import-ruian --region cz --url official

    # one kraj, by the code, slug or name of its administrative unit
    terractl import-ruian --region "kraj:Středočeský kraj" --file <addresses.zip>

A kraj is read from the administrative units in the database (section 2): its municipalities are the
level-2 units below it, so import the boundaries first (`terractl admin import <units.geojson>`, or
`--boundaries` of an earlier run). With boundaries from `scripts/ruian-boundaries.sh` the codes are `K` +
the VÚSC code (`kraj:K27`). The command ends with the time taken and the size of the
register (`ruian_places` with indexes) and of the database.

Measured on the NAS (two cores, spinning disks) on 18 December 2026, load average 5 before and 10–15
during the runs:

| Region                | Address points | Municipalities | Import | `ruian_places` with indexes |
| --------------------- | -------------- | -------------- | ------ | --------------------------- |
| `praha` (as on QA)    | 182 030        | launch region  | –      | 94 MB                       |
| Karlovarský kraj      | 70 553         | 134            | 52 s   | 31 MB                       |
| whole register (`cz`) | 3 023 987      | 6 256          | 54 min | 899 MB                      |

The import runs in batches of 5 000 and ends by refreshing the planner statistics of the table (`ANALYZE`).
That needs the owner of the table; run by another role the command prints a note and autovacuum does the same
within minutes.

On that box import only the regions that are needed, outside working hours. The whole register does not fit
into the memory the database has there, and a query that has to read from the disks is slow. Autocomplete
measured with the box otherwise idle (load average 5):

| Register              | From the disks (first query) | Cached (repeated) |
| --------------------- | ---------------------------- | ----------------- |
| launch region (QA)    | 1.6–14 s                     | 0.02 s            |
| whole register (`cz`) | 4.7–64 s                     | 0.17–0.42 s       |

A common street name is the worst case: "Školní 10" has 108 candidate rows in the launch region and 8 144 in
the whole register. Right after the import of the whole register the first queries took 16–74 s for the same
reason: nothing of the index was in memory yet. The pending list of the trigram index is not the cause (with
and without it a cached query took the same 0.2–0.5 s).

## 2. Boundaries (administrative units)

Search, map aggregates and the SEO pages need units at four levels: kraj (1), obec (2), městský obvod /
městská část (3), část obce (4), imported by `search.ImportGeoJSON` from a GeoJSON FeatureCollection whose
features carry `code`, `level`, `name` and `parent` (code of the parent unit).

Source: RÚIAN VFR exchange format (ČÚZK), "základní a generalizované hranice":

    https://vdp.cuzk.cz/vymenny_format/soucasna/<YYYYMMDD>_ST_UKSG.xml.zip   # whole state, generalized

Convert with GDAL (VFR driver) and map the layers `Kraje`, `Obce`, `MomcMop`/`SpravniObvody` and
`CastiObci` to the four levels, keeping only the region (Praha + the municipalities above, with
Středočeský kraj and Hlavní město Praha as parents), e.g.:

    ogr2ogr -f GeoJSON -t_srs EPSG:4326 obce.geojson <file>.xml.zip Obce \
      -where "Kod IN (554782, 538728, ...)"
    # then add properties code/level/name/parent (jq or a short script) and merge the layers
    terractl import-ruian --region praha --file <addresses.zip> --boundaries praha-units.geojson

`--boundaries` also reassigns admin paths of all imported addresses. In `APP_ENV=dev|test` without
`--boundaries` the command derives approximate polygons around the address points (dev only, never in
production); in production it only warns.

Afterwards rebuild the search index and aggregates:

    terractl reindex

## 3. Pilot owners (20, onboarded by hand)

Each pilot owner gets a company organization with no members and an **owner invitation** e-mailed through
the outbox (the worker must run). The owner opens the link, signs in with a magic link (no password is set
by us) and becomes the organization owner. Invitations are valid 7 days; re-send from the admin
(organization → members) when one expires.

    # one owner
    terractl onboard-owner --email jana@example.cz --name "Jana Nováková" --org "Nováková Reality"

    # batch: CSV with header email,name,org[,locale][,registration_no] (comma or semicolon)
    terractl onboard-owner --csv pilot-owners.csv --dry-run
    terractl onboard-owner --csv pilot-owners.csv

Rows are validated before anything is written (e-mail format, duplicates, name). Re-running skips owners
whose existing account already owns an organization of the same name; owners who have not accepted yet get
a new organization and invitation, so check the audit log (`invitation.created`, source
`terractl onboard-owner`) before re-running a batch. Keep the CSV out of the repository (personal data).

## 3b. Existing leases of a pilot owner (paper contracts)

Flats an owner already rents out on paper are imported, not drafted: the lease is created directly as
`active` (or `signed` when it starts later), with no signing round and no rendered document, and the event
log records that it was signed outside the platform (`imported`). Payments are tracked from the **cutover**
(`cutover_on`, default the first day of next month; at most 31 days back and 12 months ahead, never before
the start or after the end), so no past month becomes debt, a reminder, an escalation or risk. What a tenant
owed at the cutover goes into `opening_balance` (one obligation due on the cutover day). `deposit_held`
records a deposit the owner already has (not scheduled, counts as paid in the risk score and rent roll).
`variable_symbol` keeps the tenants' standing orders working: QR codes and bank matching use it instead of
the lease code (unique among the organization's running leases).

    # one row per tenant; rows with the same lease_ref form one lease (docs/examples/existing-leases.csv)
    terractl leases import --org "Nováková Reality" --csv existing-leases.csv --dry-run
    terractl leases import --org 0193c0de-... --csv existing-leases.csv

Columns (header required, comma or semicolon): `lease_ref, address, ruian_id, unit_label, template,
starts_on, ends_on, rent, services, deposit, deposit_held, due_day, notice_months, payee_iban, payee_name,
variable_symbol, cutover_on, tenant_name, tenant_email, share_pct, opening_balance`. Amounts in whole CZK
(decimals allowed), dates `YYYY-MM-DD` or `D.M.YYYY`, `deposit_held` ano/ne (yes/no, 1/0), `share_pct` empty
for equal shares. Lease columns are taken from the first row of a lease; later rows may leave them empty
but must not contradict it. An empty `template` means `byt_doba_neurcita` without `ends_on`, else
`byt_doba_urcita`; one tenant is `tenant`, several are `co_tenant`. `tenant_email` is optional. An optional
last column `language` (`cs` or `en`) sets the language of the messages to the tenants of that lease; files
without it stay valid and the organization's language applies.

Every row is checked first and all problems are printed with their line; nothing is written unless the
whole file is valid, and then all leases are imported in one transaction (all or nothing). `--dry-run`
runs the same import and rolls it back. `--org` takes the id or the exact name. The operator acts for the
organization: the landlord party is linked to its owner (unlinked while the owner has not accepted the
invitation), and the event log and audit (`lease.import`, source `terractl`) name no user. **Tenants are
not contacted**: no e-mail or push reaches a tenant of an imported lease until the owner invites them from
the lease page (`POST /v1/orgs/{orgId}/leases/{leaseId}/parties/{partyId}/invite`) and they sign in with the
invited address (Q-LEASE-5 in `docs/legal-questions.md`). The owner can attach a scan of the paper contract
there (`contract-scan`). Keep the CSV out of the repository (personal data).

**Language of the invitation.** A tenant without an account is written to in the language of the lease
(`tenant_locale`: the `language` column, or the language the owner picks in the invitation form, "Jazyk
pozvánky", which then stays with the lease), else in the organization's language for tenants ("Jazyk zpráv
nájemníkům" in the organization's details, `PATCH /v1/orgs/{orgId}` `tenant_locale`, Czech by default).
`LeaseDetail.tenant_locale` is the one that applies. Once the tenant has an account, messages follow the
language of the account. Czech and English exist.

**A wrong import** (rent, cutover, variable symbol, a tenant's share): an imported lease cannot be edited.
As long as no payment was recorded on it, it is cancelled and imported again; the owner does it on the lease
page ("Chybný import", `POST /v1/orgs/{orgId}/leases/{leaseId}/cancel-import` with a reason), the operator
for a whole file:

    terractl leases cancel-import --org "Nováková Reality" --all --reason "wrong cutover in the file" --dry-run
    terractl leases cancel-import --org "Nováková Reality" --lease 4401,4402 --reason "rent mistyped"
    terractl leases import --org "Nováková Reality" --csv existing-leases-fixed.csv

`--lease` takes lease ids or variable symbols (the lease code when the lease has no own symbol); `--all`
takes every running imported lease of the organization that has no payment. All listed leases are cancelled
in one transaction or none is. The lease becomes `cancelled` (it stays in the list, out of the rent roll and
the risk score), its open obligations are cancelled, every ledger posting gets a mirror posting on the same
day (the ledger is append-only), payment suggestions pointing at it return to `unmatched`, the variable
symbol is free again, and the event log (`import_cancelled`) and the audit (`lease.cancel_import`) keep the
reason. Nobody is notified. A lease that already has a payment is not cancelled (`lease_has_payments`):
correct it with a one-off item or end it with a notice. A lease without an own symbol gets a new code, and
so a new variable symbol, with the new import.

## 3c. Bank statements from a file (no open banking)

An owner whose bank is not connected (or whose history is older than the bank's API returns) uploads the
CSV export of the account. The file becomes the same transactions a bank connection delivers and goes
through the same storing and matching, so the rules are unchanged: variable symbol with the specific symbol
and the exact amount is matched, anything ambiguous is a suggestion the owner confirms, outgoing payments
are ignored. The account is added by its IBAN (`POST /v1/orgs/{orgId}/bank/accounts`, provider `file`, one
per IBAN and organization; the bank sync skips it). The owner uses "Nahrát výpis" on the bank page
(`/admin/orgs/{orgId}/banka`): the file is checked first and the preview shows what is new, what was already
uploaded and how the new payments would be matched; nothing is stored until the owner confirms. The operator:

    terractl bank import --org "Nováková Reality" --account CZ6508000000192000145399 --csv vypis.csv --dry-run
    terractl bank import --org "Nováková Reality" --account CZ6508000000192000145399 --csv vypis.csv
    terractl bank import --org 0193c0de-... --account <connection-id> --csv vypis.csv \
        --map date=Datum,amount=Castka,variable_symbol=VS --save-mapping

`--account` takes the IBAN (an unknown one is added as a `file` account) or the id of a connection. The file
may be UTF-8 (with or without a byte order mark), UTF-16 with a mark or Windows-1250, delimited by semicolons,
commas or tabs, at most 5 MB and 20 000 transactions; lines about the account above the header are skipped
(the header is looked for in the first 40 lines). Dates `D.M.YYYY`, `YYYY-MM-DD` or `D/M/YYYY` (a time after
the day is ignored), amounts with a decimal comma or point, spaces as thousands separators and the sign in
front or behind; without a currency column the amounts are CZK.

**Columns.** The headers of the usual Czech exports are recognized (`Datum`, `Objem`/`Částka`, `Měna`, `VS`,
`SS`, `KS`, `Protiúčet`, `Kód banky`, `Název protiúčtu`, `Zpráva pro příjemce`, `ID pohybu`/`ID transakce`).
For another export the columns are named by their header text (`--map field=Column,...`, in the web the
"Sloupce výpisu" selects); the fields are `date`, `amount` (both required), `currency`, `variable_symbol`,
`specific_symbol`, `constant_symbol`, `counterparty_account`, `counterparty_bank_code`, `counterparty_name`,
`message`, `transaction_id`. The mapping used is saved with the account when it has none, or when asked
(`--save-mapping`, "Zapamatovat sloupce pro tento účet"), and used for the next files of that account.

**Duplicates.** A transaction is identified by the bank's transaction id; without that column by a fingerprint
of the account, the day, the amount with the currency, the variable symbol, the counterparty account and the
message (identical lines of one day are numbered). The same file twice, or two exports whose periods overlap,
add nothing twice. **All or nothing:** every line is checked first; a line that cannot be read (date, amount,
currency, a repeated transaction id) is reported with its number and nothing of the file is stored. The audit
(`bank.account_add`, `bank.statement_import`) keeps the file name, its SHA-256 and the counts, not its rows.
Keep statement files out of the repository (personal data).

For a rehearsal without real data, `terractl bank synth --org <org> [--month YYYY-MM] [--encoding
windows-1250] [--no-ids] --out vypis.csv` writes a statement that pays the organization's open rent of the
month in the shape of a bank export: most tenants exactly, the rest in the ways that go wrong (no specific
symbol, a wrong or missing variable symbol, a part of the amount, an overpayment, nothing at all) and two
outgoing payments.

## 3a. Ukázkové inzeráty (demo listings, closed beta only)

So the map is not empty before the pilot owners publish, staging can carry clearly labelled demo listings.
They show a badge "Ukázkový inzerát – nelze pronajmout" on cards, map markers and detail (web and mobile);
contacting, applying and booking a viewing are refused (409, problem code `demo_listing`). They are not
supply: SEO municipality stats, static site locality pages and the sitemap, the aggregate view, backoffice
and portfolio market statistics and saved-search digests leave them out. Allowed in every `APP_ENV`, needs
`S3_ENDPOINT` (the photos go to the object store the api serves from) and imported Praha RÚIAN addresses
(step 1). No LLM involved.

Photos directory: `manifest.json` plus one `flat-NN/` directory per flat with `living.jpg`, `kitchen.jpg`,
`bedroom.jpg` and `bathroom.jpg`:

    [{"flat": "flat-01", "type": "panel", "layout": "2+kk"},
     {"flat": "flat-02", "type": "brick", "layout": "3+1"},
     {"flat": "flat-03", "type": "new",   "layout": "1+kk"}]

    terractl demo seed --photos ./demo-photos [--org "TerraReality – ukázka"] [--count 15]
    terractl demo list
    terractl demo remove

`seed` creates (or reuses) a company organization of that name without members and publishes one listing
per flat at a distinct real Praha address (deterministic pick, approximate location on the map), with
generated area, floor, rent, deposit and availability consistent with layout and building type, a title
starting with "Ukázka: " and a description that opens with the demo disclaimer (cs and en). Photos run
through the normal media pipeline (blob store, sanitize, scan). Re-running skips flats that already have a
live demo listing. `remove` archives all demo listings, takes them out of search and deletes their photos;
re-running it is a no-op. `list` prints id, flat, status, photos, rent, title and address.

**Remove the demo listings (`terractl demo remove`) before inviting seekers** to the beta, and in any case
before launch.

## 4. Check

- `/v1/seo/municipalities?kind=apartment` lists Praha once owners publish listings.
- Site build (`npm run build -w site`) produces `/pronajem-bytu/praha`, `/pronajem-bytu/praha-1` … `praha-22`,
  the surrounding towns and the English `/en/apartments-for-rent/...` pages, plus `/sitemap.xml`.
