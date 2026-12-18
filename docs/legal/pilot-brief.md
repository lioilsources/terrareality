# Pilot legal brief: one property manager with existing leases

> **Status: proposal, not approved by counsel (Stav: návrh, neschváleno právníkem).** Every answer, clause
> and number in this document is a proposal written by the engineering team. Nothing here has been reviewed,
> approved, decided or confirmed by a lawyer. References to statutes are our reading and are part of what
> counsel is asked to check.

Prepared on 2026-12-18 as increment R10 of the pilot plan, for the operator's lawyer.

Language: the framing is in English, like `docs/legal-questions.md`. The agreement template in section 4 is
in Czech, because it is meant to be signed under Czech law. Question IDs refer to `docs/legal-questions.md`.
`[doplnit]` marks a value we cannot fill in, `[ověřit]` a statement that must be checked before signing.

Terminology: "správce" means two different things here. The pilot customer is a property manager (správce
nemovitostí); "controller" is správce osobních údajů (art. 4(7) GDPR). This brief says "manager" for the
first and "controller" for the second.

## 1. Summary

### 1.1 The pilot

One property manager brings about 60 residential leases that were signed on paper. The manager, or the
operator's staff on the manager's instruction, imports them from a CSV file. Tenants hear nothing from the
platform until the manager invites a tenant by e-mail to the tenant portal. Payment prescriptions are
generated from a cutover date, payments are matched against the manager's bank account (open banking, or a
CSV statement the manager uploads), and reminders go only to tenants who accepted the invitation. The
platform never receives, holds or forwards money: payments go from the tenant to the landlord's account
(ADR 0002). The lease risk score is switched off for the pilot and AI features are not part of this flow.

### 1.2 Proposed roles

- **Manager / landlord = controller** of the tenants' lease and payment data.
- **Platform operator = processor** under art. 28 GDPR, with a data processing agreement (section 4) signed
  before the first import.
- If the manager runs the leases for the owners of the flats, the owners may be the controllers, the manager
  their processor and the operator a sub-processor (Q-GDPR-7). The template has an alternative clause.
- **Operator = controller of its own** only for user accounts (including the account a tenant creates after
  an invitation), the consent log, security and audit logs, and its own invoicing.

### 1.3 Questions at a glance

No row is answered by counsel yet. "Blocks" says which step of the pilot waits for the answer.

| ID | Question in short | Proposed answer in short | Blocks |
| --- | --- | --- | --- |
| Q-LEASE-5 (a) | DPA before the first import, who signs | Yes; signed by the manager's authorised person before any import | first import |
| Q-LEASE-5 (b) | Who informs tenants (art. 13/14), by when | The landlord, from our template; at the latest with the invitation | first invitation |
| Q-LEASE-5 (c) | Reminders and the invitation e-mail | Processor acts on instruction; no consent; reminders only after link | first invitation |
| Q-LEASE-5 (d) | Retention of the scan and the opening balance | Lease term plus 3 years, set by the controller | end of a lease |
| Q-LEASE-5 (e) | Is the "imported" event evidence | Only of the landlord's declaration; the paper original prevails | nothing |
| Q-LEASE-5 (f) | Risk score for tenants without an account | No; stays off until Q-RISK-1 is answered | nothing (off) |
| Q-GDPR-7 | Manager acting for owners: role chain | Manager declares its role; sub-processor variant of the DPA | first import |
| Q-GDPR-8 | Third parties in bank data | Legitimate interest; incoming only; delete unmatched after 90 days | bank data |
| Q-GDPR-9 | Content of contract scans | Lease documents only, no identity documents; warning and DPA clause | first scan |
| Q-GDPR-10 | Deletion or return at the end; wrong imports | Export, then deletion within 30 + 30 days; wrong imports pseudonymised | end of the pilot |
| Q-GDPR-11 | Hosting and sub-processors of the pilot | List them in annex 3; update the privacy draft and the DPA checklist | first import |
| Q-GDPR-2 | 30-day erasure grace period | Acceptable with an immediate option; lease records stay with landlord | nothing |
| Q-GDPR-3 | Terms and privacy texts are drafts | No invitation before the texts are signed off (Q-LEGAL-5) | first invitation |
| Q-GDPR-4 | Consent at Google/Apple sign-up | Notice next to the button is enough; no checkbox | first invitation |
| Q-GDPR-5 | Audit log retention | 3 years; lease-related entries as long as the lease records | nothing |
| Q-GDPR-6 | Data protection officer | Not mandatory for the pilot; privacy contact | nothing |

Q-GDPR-7 to Q-GDPR-11 are new and were added to `docs/legal-questions.md` with this brief. Q-GDPR-1 (identity
data after erasure) is not touched: the existing-lease flow verifies no identity.

## 2. Facts about the pilot

Sources: `docs/runbooks/seed-praha.md` section 3b, ADR 0002, 0003, 0009, 0010, `infra/nas/README.md`. Items
marked † are in open pull requests (#71 cancel a wrong import, #72 statement file, #73 invitation language)
and not on `main` yet. Section 6 lists what we could not verify.

- **Import.** One CSV row per tenant: tenant's name, optional e-mail, address and label of the flat, lease
  template, start and end, rent, service advances, deposit and whether the landlord already holds it, due
  day, notice period, the landlord's IBAN and account holder, variable symbol, cutover date, payment share,
  opening balance (what the tenant owed at the cutover). The whole file is validated first and imported in
  one transaction. The lease is created as running, with an `imported` event ("signed outside the platform")
  in the hash-chained event log. That event holds amounts, dates, the variable symbol and the source, no names.
- **Who imports.** The manager in the web admin, or the operator's staff with `terractl leases import`. In
  the second case the event log and the audit log (`lease.import`, source `terractl`) name no user.
- **Tenants are not contacted.** No e-mail or push reaches a tenant of an imported lease until the landlord
  invites that tenant from the lease page. The invitation e-mail (Czech, or English †) names the landlord and
  the flat, contains a link and says that nothing more is sent unless the tenant signs in. The tenant is linked
  to the lease only after signing in with the invited, verified address. Reminders (3 days before the due
  date, 1 day after, escalation after 7 days) go only to linked tenants.
- **Scan.** The landlord may attach a scan of the paper contract (PDF, JPEG or PNG, up to 20 MB). A newer scan
  replaces it as the lease's contract scan; the earlier file stays among the lease documents. The landlord has
  no delete operation for a scan.
- **Bank data.** Transactions of the landlord's account: date, amount, currency, variable, specific and
  constant symbol, counterparty account and name, message. They come through an open banking provider (read
  only) or from a CSV statement the manager uploads †. A statement therefore contains payers who are not
  tenants. The audit log keeps the file name, its SHA-256 and counts, not the rows †. Variable symbol,
  specific symbol and exact amount match automatically; anything else is a suggestion the landlord confirms.
- **Wrong import.** An imported lease without a recorded payment can be cancelled with a reason and imported
  again †. It stays stored in state `cancelled`; the reason is in the event log and the audit log.
- **Append-only records.** Lease events and ledger entries cannot be updated or deleted by the application
  (ADR 0009). We found no job that deletes lease or bank data after a retention period.
- **Risk score.** Switched off for the pilot: not computed, stored or displayed `[ověřit]`.
- **AI.** Listing texts, application summaries and moderation exist in the product but are not part of this
  flow. AI output is always a suggestion a person approves (ADR 0003). The cloud fallback flag is off (Q-AI-1).
- **Hosting.** The operator's own server in the Czech Republic, reachable only through a Cloudflare Tunnel
  (no open inbound ports). Daily database backups, kept 14 days by default; backup encryption `[ověřit]`.

## 3. Questions with proposed answers

Each block ends with the same two lines. "Counsel's answer" is empty until a lawyer fills it in.

### 3.1 Q-LEASE-5 Tenants of imported leases without an account

The question as written in `docs/legal-questions.md`:

> A landlord (or our concierge with `terractl leases import`) imports leases signed on paper: names,
> optionally e-mails, payment shares and the debt at the cutover of tenants who have no account and never
> accepted our terms or privacy policy; the landlord may upload a scan of the paper contract (with whatever
> personal data it contains). Our assumption: the landlord is the controller of this data (lawful basis
> art. 6(1)(b) performance of the lease and 6(1)(f)/(c) for payment records), the operator is the processor
> under art. 28.

**Proposed answer to the assumption.** Keep it. The tenant's consent is not the lawful basis and is not
needed for the import: the landlord already processes this data to perform the lease (art. 6(1)(b)), to keep
its accounting and tax records (art. 6(1)(c)) and to recover debts (art. 6(1)(f)). Moving the records into a
tool run by a processor changes the means, not the purpose. A manager who is not a party to the lease is
covered by Q-GDPR-7.

- Status: proposal, not approved by counsel (návrh, neschváleno právníkem).
- Counsel's answer (yes / no / edit): not answered yet.

#### (a) DPA before the first import

**Question.** Does this require a DPA (landlord agreement with a processing annex, see Q-LEGAL-1) accepted
before the first import, and who signs it for an organization onboarded by the concierge?

**Proposed answer.** Yes. Art. 28(3) requires a written contract (electronic form counts, art. 28(9)) before
the processor touches the data.

1. For the pilot the DPA in section 4 is a separate document signed by both parties, not a click-through.
2. It is signed for the manager by its statutory body or a person with a power of attorney, and for the
   operator by its statutory body. Accepting the owner invitation in the product is not a signature of the DPA.
3. The operator's staff import a file only after the DPA is in force and on a written instruction that names
   the organization, the file and the cutover date (template clause 4.2). The operator keeps the instruction.
4. Later, for self-service landlords: the DPA becomes an annex to the landlord terms and is accepted in the
   product before the import function opens, with the version, person and time recorded.

Engineering follow-up, not a legal question: the audit record of an operator import should name the staff
member and the instruction.

- Status: proposal, not approved by counsel (návrh, neschváleno právníkem).
- Counsel's answer (yes / no / edit): not answered yet.

#### (b) Information duty toward the tenants

**Question.** Who fulfils the information duty of art. 14 toward these tenants (the landlord, with a template
we provide?) and by when?

**Proposed answer.** The landlord, as controller. The operator has no duty of its own toward a tenant without
an account, and helps with a template (art. 28(3)(e)).

1. Where the landlord collected the data from the tenant when the lease was signed, art. 13 applies and the
   news is a new recipient (a processor). Where the manager received the data from the owner, art. 14 applies
   to the manager.
2. Deadline we propose for both cases: within one month of the import (art. 14(3)(a)), and in any case no
   later than the invitation e-mail, which should link to the notice (it does not today).
3. Tenants who are never invited get the notice through the landlord's usual channel (letter, e-mail, the
   yearly statement of services).
4. The DPA obliges the controller to do this (template clause 5.2). We draft the notice template once the
   roles are settled: controller's identity, purposes, lawful bases, categories of data, the operator as
   processor, retention, rights, complaint to the Czech data protection authority (ÚOOÚ).
5. When an invited tenant creates an account, the operator's own privacy policy applies to the account data
   (Q-GDPR-3).

- Status: proposal, not approved by counsel (návrh, neschváleno právníkem).
- Counsel's answer (yes / no / edit): not answered yet.

#### (c) Payment reminders and the invitation e-mail

**Question.** May the platform send payment reminders to such tenants at all? Today we send nothing (no
e-mail, no push) until the landlord invites the tenant and the tenant signs in with the invited, verified
address. The invitation e-mail itself is sent on the landlord's instruction: is that a processor act or our
own marketing, and does it need the tenant's prior consent?

**Proposed answer.**

1. **Reminders: yes, but only to linked tenants.** A reminder about rent is a service message of the landlord
   within the lease, sent by the processor (art. 6(1)(b) or (f) on the landlord's side). Tenants who are not
   linked get nothing from the platform; the landlord reminds them by its own means.
2. **Invitation: a processor act, no prior consent.** Each invitation is triggered by the landlord for one
   tenant, to an address the landlord holds from the lease. We read it as a service message, not a commercial
   communication (obchodní sdělení, § 2(f) and § 7 of act no. 480/2004 Sb.), because it gives the tenant
   access to the records of their own lease and promotes nothing.
3. **Conditions we keep:** one e-mail per landlord action, no automatic repeats, no marketing content, the
   landlord and the flat are named, the e-mail says that ignoring it has no consequence, and the address is
   used for nothing else until the tenant signs in.
4. **Risk for counsel to weigh:** the e-mail asks the tenant to create an account with the operator, which
   could be read as promoting the operator's service. If counsel sees it that way, the fallback is that the
   platform only generates the link and the landlord sends it from its own mailbox or on paper.
5. Counsel is asked to review the text: key `lease_invitation` in
   `services/api/internal/notify/messages/cs.json` and `en.json`.

- Status: proposal, not approved by counsel (návrh, neschváleno právníkem).
- Counsel's answer (yes / no / edit): not answered yet.

#### (d) Retention of the scan and the opening balance

**Question.** Retention of the scan and of the opening balance after the lease ends (Q-LEASE-3).

**Proposed answer.** The controller sets the period; the DPA carries a default.

1. Default: the lease term plus 3 years after the lease ended and was settled (general limitation period,
   § 629(1) of the Civil Code), longer only while a dispute is pending.
2. After that the scan is deleted and names and e-mails in the lease records are deleted or pseudonymised.
   The opening balance stays in the ledger as an amount without a name.
3. Accounting documents the landlord must keep longer (§ 31 of act no. 563/1991 Sb.: 5 and 10 years) are the
   landlord's own archive: the landlord exports them (rent roll, ledger); the platform is not that archive.
4. Open contradiction for counsel: the privacy policy draft (section 5) says 10 years for "contracts and
   documents", while Q-LEASE-3 and Q-GDPR-1 propose 3 years after the lease ends.
5. None of this is automated yet (no retention job, no scan deletion by the landlord).

- Status: proposal, not approved by counsel (návrh, neschváleno právníkem).
- Counsel's answer (yes / no / edit): not answered yet.

#### (e) The "imported" event as evidence

**Question.** Is the "imported" event in the hash chain ("signed outside the platform", operator or landlord
as actor) adequate evidence, given the platform never saw the signatures?

**Proposed answer.** It is evidence of one thing only: that on a given day the landlord, or the operator on
the landlord's instruction, declared a lease with these terms, and that the record was not altered later.

1. It proves neither the signatures nor the content of the paper contract. The paper original stays with the
   landlord and prevails; the scan is a convenience copy.
2. The DPA and the landlord terms say that the landlord answers for the accuracy of imported data and that
   the operator does not check it against the paper contract (template clause 5.1).
3. The tenant portal should say that the lease was concluded outside the platform and that the figures were
   entered by the landlord `[ověřit text v portálu]`.

- Status: proposal, not approved by counsel (návrh, neschváleno právníkem).
- Counsel's answer (yes / no / edit): not answered yet.

#### (f) Risk score for tenants without an account

**Question.** May the lease risk score (Q-RISK-1) be computed for tenants who never had an account and were
not informed?

**Proposed answer.** No. The score stays off for the pilot: not computed, stored or displayed. It is switched
on only after Q-RISK-1 is answered (profiling, information to tenants, DPIA) and the tenants concerned were
informed. The DPA says so (template clause 4.4).

- Status: proposal, not approved by counsel (návrh, neschváleno právníkem).
- Counsel's answer (yes / no / edit): not answered yet.

### 3.2 Q-GDPR-7 Property manager acting for owners (new)

**Question.** Q-LEASE-5 and Q-LEGAL-1 assume "landlord = controller, operator = processor". The pilot
customer is a property manager. If it runs the leases for the owners of the flats, is it a controller, or the
owners' processor with the operator as sub-processor (art. 28(2) and (4))? Who signs the DPA, and who informs
the tenants?

**Proposed answer.**

1. The manager states its role in the DPA (template clause 1.3, two variants).
2. **Variant A, controller:** the manager is the landlord in the leases, or decides by itself why and how the
   lease data is processed (it chose the tool, the rent arrives on its account). It signs as controller.
3. **Variant B, processor of the owners:** the manager acts under a mandate or management contract and on the
   owners' instructions. It confirms that the owners authorised a sub-processor in writing, and the operator
   signs as sub-processor with the same duties. The information duty stays with the owners; the manager
   delivers the notice for them.
4. A portfolio with both kinds of flats is signed as variant B for the owners' flats and variant A for the
   manager's own.

- Status: proposal, not approved by counsel (návrh, neschváleno právníkem).
- Counsel's answer (yes / no / edit): not answered yet.

### 3.3 Q-GDPR-8 Third parties in bank data (new)

**Question.** Matching reads every transaction of the connected account or of an uploaded statement,
including payers who are not tenants and payments unrelated to rent. What is the lawful basis, what must be
minimised or deleted, and who informs these people?

**Proposed answer.**

1. **Basis:** the landlord's legitimate interest in identifying incoming payments (art. 6(1)(f)) and its
   bookkeeping duties (art. 6(1)(c)). The operator is a processor. The account holder supplies the data
   itself, through its own consent with the open banking provider or its own file.
2. **Information:** third-party payers are covered by the landlord's general notice; informing each of them
   would be a disproportionate effort (art. 14(5)(b)).
3. **Minimisation:** keep incoming transactions only. Unmatched ones stay 90 days for manual matching, then
   are deleted except for a fingerprint that stops the same row being imported twice. Whether outgoing
   transactions are stored today is `[ověřit]`.
4. **Recommendation in the DPA:** connect or upload only the account that receives the rent, and filter the
   statement to incoming payments where the bank allows it (template clause 5.4).
5. **Visibility:** counterparty account and name are shown to the landlord's users only, never to other
   tenants `[ověřit]`.
6. Nothing is deleted automatically today.

- Status: proposal, not approved by counsel (návrh, neschváleno právníkem).
- Counsel's answer (yes / no / edit): not answered yet.

### 3.4 Q-GDPR-9 Content of contract scans (new)

**Question.** A scan of a paper lease often carries birth numbers (rodné číslo), identity card numbers,
members of the household or a guarantor, and sometimes a copy of an identity document. May the operator store
whatever the scan contains, and what must the product do?

**Proposed answer.**

1. The scan is optional. The operator stores it as a processor on the controller's instruction; the
   controller answers for having a basis for every item in it.
2. The DPA and a warning at upload limit the content: the lease, its amendments and the handover protocol
   only. No copies of identity documents (act on identity cards, no. 269/2021 Sb. `[§ doplnit]`), no documents
   with special categories of data; birth numbers may be blacked out (§ 13c of act no. 133/2000 Sb.).
3. The scan is visible to the landlord's users with rights to the lease and to the linked tenants of that
   lease, and it is not read by AI or OCR `[ověřit]`.
4. The landlord must be able to have a scan deleted. Today that is an operator action on request; a delete
   operation for the landlord is an engineering follow-up.

- Status: proposal, not approved by counsel (návrh, neschváleno právníkem).
- Counsel's answer (yes / no / edit): not answered yet.

### 3.5 Q-GDPR-10 Deletion or return at the end, and wrong imports (new)

**Question.** Art. 28(3)(g) requires deletion or return when the service ends. Lease events and ledger
entries are append-only, a wrong import is cancelled but stays stored, and backups keep data for their
retention. What must be deleted, by when, and may the operator keep anything?

**Proposed answer.**

1. **End of the pilot or of the contract:** within 30 days the operator hands over an export (leases,
   payments, ledger, event log, scans). Within a further 30 days it deletes the production data with an
   operator procedure, because the application itself cannot delete events. Backups expire on their own
   schedule (14 days `[ověřit]`). The operator confirms the deletion in writing (template clause 13).
2. **What the operator keeps as its own controller:** the DPA, the instructions it received and the audit
   trail of its own staff's actions, without tenant data where possible, for 3 years.
3. **Wrong import:** 30 days after the cancellation the names, e-mails and address of the cancelled lease
   are pseudonymised; the technical record (ids, time, reason) stays. The reason must not contain personal
   data; the form says so.
4. **Hash chain:** for an imported lease the event payloads we checked carry ids, amounts, dates and file
   hashes, not names (the cancellation reason is free text), so pseudonymising the mutable records is treated
   as deletion. Whether that is enough is Q-LEASE-3.
5. None of this is implemented yet.

- Status: proposal, not approved by counsel (návrh, neschváleno právníkem).
- Counsel's answer (yes / no / edit): not answered yet.

### 3.6 Q-GDPR-11 Hosting and sub-processors of the pilot (new)

**Question.** The pilot runs on the operator's own server in the Czech Republic behind a Cloudflare Tunnel.
The privacy policy draft, ADR 0012 and `docs/legal/dpa-checklist.md` describe hosting at Hetzner and do not
mention Cloudflare. Which sub-processors must be listed, under which transfer mechanism, and which security
measures should the DPA promise?

**Proposed answer.**

1. Cloudflare is a sub-processor: it terminates TLS and can technically see the traffic. It is listed in
   annex 3 with its transfer mechanism (adequacy decision for certified US companies or standard contractual
   clauses `[ověřit]`).
2. The e-mail delivery provider is a sub-processor (it sees the tenant's address and the text of invitations
   and reminders) `[doplnit provider]`.
3. The open banking provider is listed only if the manager connects the account that way; its role
   (sub-processor or a controller of its own under payment services law) is `[ověřit]`.
4. The landlord gives a general authorisation for the listed sub-processors, with 30 days' notice of a change
   and a right to object (template clause 8).
5. Annex 2 promises only measures that are true on the pilot server. Before the first import the operator
   confirms backup encryption, a copy of the backups outside the server and a restore test (section 6).
6. The privacy policy draft and the DPA checklist are updated to the pilot's real recipients before the first
   import.

- Status: proposal, not approved by counsel (návrh, neschváleno právníkem).
- Counsel's answer (yes / no / edit): not answered yet.

### 3.7 Q-GDPR-2 Erasure grace period

**Question.** We schedule erasure 30 days after the request and allow cancellation. Is this compatible with
"without undue delay" (art. 17)?

**Pilot angle.** An invited tenant who created an account may ask for erasure of the account.

**Proposed answer.** Acceptable if the request is acknowledged at once, the user can ask for immediate
erasure, and the whole process ends within one month (art. 12(3)); to leave a margin the grace period could
drop to 14 days. Erasing the account does not erase the lease records, which the landlord controls: the
tenant is told so and the operator forwards the request to the landlord (template clause 10).

- Status: proposal, not approved by counsel (návrh, neschváleno právníkem).
- Counsel's answer (yes / no / edit): not answered yet.

### 3.8 Q-GDPR-3 Consent texts and versions

**Question.** Terms and privacy policy version `2026-10` are recorded in the consent log; the documents
themselves are not written yet.

**Pilot angle.** The texts now exist as drafts (`packages/attributes/legal/{cs,en}/`, marked `draft: true`,
Q-LEGAL-1 and Q-LEGAL-5). An invited tenant accepts them when creating an account.

**Proposed answer.** No invitation is sent to a real tenant before the terms and the privacy policy are
signed off (Q-LEGAL-5). The import and the matching do not depend on these texts, only on the DPA, so the
pilot may start without invitations if the sign-off is late.

- Status: proposal, not approved by counsel (návrh, neschváleno právníkem).
- Counsel's answer (yes / no / edit): not answered yet.

### 3.9 Q-GDPR-4 Social sign-up consent

**Question.** Users who sign up with Google or Apple accept the terms by continuing (notice on the sign-in
page), recorded with the current version. Is an explicit checkbox required?

**Pilot angle.** An invited tenant may sign in this way, with the invited address, if social sign-in is
enabled for the pilot `[ověřit]`.

**Proposed answer.** No checkbox. A clear notice next to the button that continuing means accepting the terms
is enough to conclude the contract (§ 1751 of the Civil Code). The privacy policy is information under
art. 13, not something to consent to, so the notice says "I have read", not "I agree". No consent to
marketing is bundled.

- Status: proposal, not approved by counsel (návrh, neschváleno právníkem).
- Counsel's answer (yes / no / edit): not answered yet.

### 3.10 Q-GDPR-5 Audit log retention

**Question.** Audit events keep IP addresses indefinitely. Proposal in the file: 3 years.

**Pilot angle.** The audit log records imports, invitations, statement uploads (file name, SHA-256, counts)
and the reason of a cancelled import.

**Proposed answer.** 3 years from the event. Entries about a lease are kept as long as the lease records
(Q-LEASE-5 (d)), because they document the controller's instructions. IP addresses are removed from entries
after 12 months. Free-text fields (cancellation reason, file name) should not carry personal data.

- Status: proposal, not approved by counsel (návrh, neschváleno právníkem).
- Counsel's answer (yes / no / edit): not answered yet.

### 3.11 Q-GDPR-6 Data protection officer

**Question.** Is a DPO mandatory (art. 37: large-scale regular monitoring through the lease risk score and
payment matching?), or is a privacy contact enough?

**Proposed answer.** Not mandatory for the pilot: about 60 leases of one manager are not large scale, the
risk score is off and no special categories are processed (art. 37(1)(b) and (c)). The operator names a
privacy contact `[doplnit]`. To be reassessed before the public launch and before the risk score is switched
on.

- Status: proposal, not approved by counsel (návrh, neschváleno právníkem).
- Counsel's answer (yes / no / edit): not answered yet.

### 3.12 Related questions not answered here

| ID | Why it matters for the pilot |
| --- | --- |
| Q-LEGAL-1 | Review of the terms and privacy drafts; landlord agreement with a DPA annex |
| Q-LEGAL-5 | Sign-off of the legal texts before the pilot with real users; blocks invitations (section 3.8) |
| Q-LEASE-3 | Append-only event log and ledger against erasure; decides 3.1 (d) and 3.5 |
| Q-RISK-1 | Profiling and DPIA for the risk score; off in the pilot. We assume no DPIA is needed while off |
| Q-IMP-1 | Staff impersonation without notifying the user; the operator's staff may enter the manager's account for support |
| Q-AI-1 | Cloud LLM fallback; the flag stays off |

## 4. Template: Smlouva o zpracování osobních údajů

> **PRACOVNÍ NÁVRH k právní revizi. Stav: návrh, neschváleno právníkem.** Text není platný, dokud jej
> neschválí právník provozovatele. Hodnoty v hranatých závorkách je nutné doplnit nebo ověřit. Lhůty a částky
> v závorkách jsou návrhy.

**SMLOUVA O ZPRACOVÁNÍ OSOBNÍCH ÚDAJŮ**

uzavřená podle čl. 28 odst. 3 nařízení Evropského parlamentu a Rady (EU) 2016/679, obecného nařízení
o ochraně osobních údajů (dále jen „GDPR“)

**Smluvní strany**

1. **[název nebo jméno a příjmení]**, IČO [doplnit], se sídlem [doplnit], zapsaná v [doplnit], zastoupená
   [doplnit] (dále jen „**Správce**“)
2. **[obchodní firma provozovatele platformy TerraReality]**, IČO [doplnit], se sídlem [doplnit], zapsaná
   v obchodním rejstříku vedeném [doplnit], zastoupená [doplnit] (dále jen „**Zpracovatel**“)

Pojmem „Správce“ se v této smlouvě rozumí správce osobních údajů podle čl. 4 bodu 7 GDPR, nikoli správce
nemovitostí.

### 1. Úvodní ustanovení

1.1 Zpracovatel provozuje platformu TerraReality (dále jen „Platforma“) a poskytuje Správci služby evidence
nájmů a plateb na základě [smlouvy o pilotním provozu / podmínek užívání] ze dne [doplnit] (dále jen „Hlavní
smlouva“).

1.2 Při poskytování služeb zpracovává Zpracovatel pro Správce osobní údaje nájemníků a dalších osob. Tato
smlouva upravuje práva a povinnosti stran při tomto zpracování.

1.3 [Varianta A] Správce prohlašuje, že je ve vztahu k osobním údajům podle Přílohy 1 správcem, protože je
pronajímatelem nebo sám určuje účely a prostředky jejich zpracování.

[Varianta B] Správce prohlašuje, že osobní údaje podle Přílohy 1 zpracovává jako zpracovatel pro vlastníky
nemovitostí (pronajímatele), že má jejich písemné povolení zapojit Zpracovatele jako dalšího zpracovatele
podle čl. 28 odst. 2 GDPR a že povinnosti z této smlouvy odpovídají povinnostem, které má vůči vlastníkům.
Ustanovení o Správci se v takovém případě použijí přiměřeně. [Vybrat variantu, viz Q-GDPR-7.]

1.4 Zpracovatel nepřijímá, nedrží ani nepřeposílá peněžní prostředky. Platby jdou přímo z účtu nájemníka
na účet pronajímatele.

### 2. Předmět a doba zpracování

2.1 Předmětem smlouvy je zpracování osobních údajů v rozsahu a k účelu podle Přílohy 1.

2.2 Zpracování trvá po dobu účinnosti Hlavní smlouvy a dále po dobu nutnou ke splnění povinností podle
článku 13 této smlouvy.

2.3 První import nájmů do Platformy se provede až po nabytí účinnosti této smlouvy.

### 3. Povaha a účel zpracování

3.1 Povahu a účel zpracování, kategorie subjektů údajů a kategorie osobních údajů popisuje Příloha 1.

3.2 Zpracovatel nezpracovává osobní údaje podle Přílohy 1 pro vlastní účely. Výjimkou je zpracování podle
článku 15 této smlouvy.

### 4. Pokyny Správce

4.1 Zpracovatel zpracovává osobní údaje jen na základě doložených pokynů Správce. Doloženým pokynem je:

- a) tato smlouva a její přílohy,
- b) úkon, který Správce nebo jím pověřený uživatel provede v Platformě, zejména import nájmů, nahrání skenu
  smlouvy, připojení bankovního účtu nebo nahrání výpisu, potvrzení spárování platby, odeslání pozvánky
  nájemníkovi a zrušení chybného importu,
- c) písemný pokyn kontaktní osoby Správce, i e-mailem.

4.2 Požádá-li o to Správce, provede import nájmů ze souboru předaného Správcem pracovník Zpracovatele. Pokyn
musí být písemný a musí uvádět organizaci Správce, předaný soubor a datum převzetí nájmů. Zpracovatel pokyn
eviduje a předaný soubor po importu do [7] dnů smaže.

4.3 Zpracovatel neodešle nájemníkovi převzatého nájmu žádnou zprávu, dokud mu Správce nedá pokyn k odeslání
pozvánky do portálu nájemníka. Upomínky a oznámení o platbách zasílá jen nájemníkům, kteří pozvánku přijali
a přihlásili se ověřenou e-mailovou adresou.

4.4 Zpracovatel nepočítá, neukládá ani nezobrazuje hodnocení rizika nájmu, dokud se na tom strany písemně
nedohodnou. [Viz Q-LEASE-5 (f) a Q-RISK-1.]

4.5 Zpracovatel Správce neprodleně upozorní, pokud podle jeho názoru pokyn porušuje GDPR nebo jiný předpis
o ochraně údajů. Do vyjasnění může provedení pokynu odložit.

4.6 Ukládá-li Zpracovateli zpracování právo Evropské unie nebo České republiky, informuje o tom Správce před
zpracováním, pokud to tento předpis nezakazuje.

### 5. Povinnosti Správce

5.1 Správce odpovídá za to, že má pro zpracování právní titul, že jsou importované údaje přesné a odpovídají
platným nájemním smlouvám a že je oprávněn je Zpracovateli předat. Zpracovatel správnost údajů proti
listinným smlouvám neověřuje.

5.2 Správce zajistí splnění informační povinnosti podle čl. 13 a 14 GDPR vůči nájemníkům, včetně informace
o zapojení Zpracovatele, a to do [jednoho měsíce] od importu, nejpozději však spolu s pozvánkou do portálu
nájemníka. Zpracovatel k tomu poskytne vzor. [Viz Q-LEASE-5 (b).]

5.3 Správce nahrává jako sken jen nájemní smlouvu, její dodatky a předávací protokol. Nenahrává kopie
dokladů totožnosti ani dokumenty se zvláštními kategoriemi osobních údajů. [Viz Q-GDPR-9.]

5.4 Správce připojí nebo nahraje jen údaje z účtu, na který přijímá platby nájemného, a je-li to možné,
omezí výpis na příchozí platby. [Viz Q-GDPR-8.]

5.5 Správce určí kontaktní osobu pro pokyny a oznámení: [doplnit]. Správce odpovídá za to, komu ve své
organizaci přidělí přístup do Platformy.

### 6. Mlčenlivost

6.1 Zpracovatel zajistí, že osoby oprávněné zpracovávat osobní údaje jsou zavázány mlčenlivostí nebo se
na ně vztahuje zákonná povinnost mlčenlivosti. Povinnost trvá i po skončení této smlouvy.

6.2 Přístup k osobním údajům mají jen pracovníci Zpracovatele, kteří jej potřebují pro podporu, údržbu
a bezpečnost Platformy.

### 7. Zabezpečení

7.1 Zpracovatel přijal a udržuje technická a organizační opatření podle čl. 32 GDPR uvedená v Příloze 2.

7.2 Zpracovatel může opatření měnit, pokud tím nesníží úroveň ochrany. O podstatné změně Správce informuje.

7.3 Přístup pracovníka Zpracovatele k údajům Správce jménem jeho uživatele vyžaduje uvedení důvodu a je
zaznamenán v auditním záznamu.

### 8. Další zpracovatelé

8.1 Správce uděluje Zpracovateli obecné povolení zapojit další zpracovatele uvedené v Příloze 3.

8.2 Zamýšlenou změnu oznámí Zpracovatel Správci nejméně [30] dnů předem. Správce může do [14] dnů
od oznámení vznést odůvodněnou námitku. Nedohodnou-li se strany, může Správce tuto smlouvu i Hlavní smlouvu
vypovědět ke dni účinnosti změny.

8.3 Zpracovatel uloží dalšímu zpracovateli smlouvou stejné povinnosti na ochranu údajů, jaké má podle této
smlouvy, a odpovídá Správci za jejich plnění.

### 9. Předávání do třetích zemí

9.1 Zpracovatel předává osobní údaje mimo Evropský hospodářský prostor jen dalším zpracovatelům uvedeným
v Příloze 3 a jen při splnění podmínek kapitoly V GDPR (rozhodnutí o odpovídající ochraně nebo standardní
smluvní doložky). Nástroj předání uvádí Příloha 3.

### 10. Součinnost při výkonu práv subjektů údajů

10.1 Obdrží-li Zpracovatel žádost subjektu údajů, která se týká údajů podle Přílohy 1, předá ji Správci
do [3] pracovních dnů a sám na ni neodpovídá.

10.2 Zpracovatel poskytne Správci technickou pomoc při vyřízení žádosti: export údajů o nájmu a platbách,
opravu, omezení zpracování a výmaz v rozsahu, který Platforma umožňuje.

10.3 Záznamy v protokolu událostí nájmu a účetní zápisy jsou neměnné. Oprava se provádí novým záznamem,
výmaz podle článku 13 této smlouvy. [Viz Q-LEASE-3 a Q-GDPR-10.]

10.4 Žádost, která se týká účtu uživatele (článek 15 této smlouvy), vyřizuje Zpracovatel jako samostatný
správce.

### 11. Porušení zabezpečení osobních údajů

11.1 Zpracovatel ohlásí Správci porušení zabezpečení osobních údajů bez zbytečného odkladu, nejpozději
do [48] hodin od okamžiku, kdy se o něm dozvěděl.

11.2 Ohlášení obsahuje popis povahy porušení, kategorie a přibližný počet dotčených subjektů a záznamů,
pravděpodobné důsledky, přijatá a navržená opatření a kontaktní osobu. Údaje, které nejsou hned k dispozici,
doplní Zpracovatel postupně.

11.3 Zpracovatel poskytne Správci součinnost při ohlášení dozorovému úřadu a při oznámení subjektům údajů.
Subjekty údajů sám neinformuje bez pokynu Správce.

### 12. Posouzení vlivu a záznamy

12.1 Zpracovatel poskytne Správci informace potřebné pro posouzení vlivu na ochranu osobních údajů a pro
předchozí konzultaci s dozorovým úřadem.

12.2 Zpracovatel vede záznamy o kategoriích činností zpracování podle čl. 30 odst. 2 GDPR.

### 13. Výmaz a vrácení údajů

13.1 Po skončení Hlavní smlouvy umožní Zpracovatel Správci do [30] dnů export údajů: nájmy, předpisy
a platby, účetní zápisy, protokol událostí a skeny smluv.

13.2 Do dalších [30] dnů Zpracovatel osobní údaje podle Přílohy 1 smaže nebo nevratně anonymizuje. Zálohy
se přepíší nejpozději do [14] dnů od výmazu. Výmaz Zpracovatel Správci písemně potvrdí.

13.3 Za trvání smlouvy smaže Zpracovatel jednotlivý nájem nebo sken na pokyn Správce do [30] dnů.

13.4 Údaje chybně importovaného a zrušeného nájmu Zpracovatel po [30] dnech od zrušení pseudonymizuje.
[Viz Q-GDPR-10.]

13.5 Odstavce 13.1 až 13.4 se nepoužijí na údaje, které musí Zpracovatel uchovat podle právního předpisu,
a na údaje, u nichž je samostatným správcem podle článku 15 této smlouvy.

### 14. Audity a kontroly

14.1 Zpracovatel poskytne Správci informace potřebné k doložení, že plní povinnosti podle čl. 28 GDPR.

14.2 Správce může provést audit nejvýše jednou ročně, po oznámení nejméně [30] dnů předem, v pracovní době
a na vlastní náklady. Auditor je vázán mlčenlivostí. Audit nesmí ohrozit bezpečnost údajů jiných zákazníků
Zpracovatele.

14.3 Audit na místě lze nahradit [zprávou nezávislého auditora nebo výsledkem penetračního testu], pokud
s tím Správce souhlasí.

### 15. Zpracování, u nichž je Zpracovatel samostatným správcem

15.1 Zpracovatel je samostatným správcem údajů o účtech uživatelů Platformy, tedy členů organizace Správce
a nájemníků, kteří si po pozvánce vytvoří účet. Jde o přihlašovací údaje, záznam souhlasu s podmínkami,
bezpečnostní a auditní záznamy a údaje pro fakturaci Správci. Toto zpracování se řídí Zásadami ochrany
osobních údajů Platformy.

15.2 Údaje nájemníků podle Přílohy 1 Zpracovatel nepoužije pro vlastní marketing a nespojí je s jinými údaji
pro vlastní účely.

### 16. Odpovědnost

16.1 Každá strana odpovídá za újmu způsobenou porušením GDPR nebo této smlouvy v rozsahu čl. 82 GDPR.

16.2 Omezení náhrady újmy mezi stranami: [doplnit, např. do výše ceny služeb za 12 měsíců; nevztahuje se
na úmysl a hrubou nedbalost].

16.3 Smluvní pokuta: [doplnit, nebo bez smluvní pokuty]. Pojištění odpovědnosti Zpracovatele: [doplnit].

### 17. Odměna a náklady

17.1 Součinnost podle této smlouvy je zahrnuta v ceně služeb podle Hlavní smlouvy. Součinnost nad běžný
rozsah, zejména audit na místě: [doplnit].

### 18. Trvání a ukončení

18.1 Smlouva nabývá účinnosti dnem podpisu oběma stranami a trvá po dobu účinnosti Hlavní smlouvy.

18.2 Každá strana může smlouvu vypovědět bez výpovědní doby, pokud druhá strana podstatně poruší své
povinnosti a nenapraví je do [30] dnů od písemné výzvy.

18.3 Články 6, 13 a 16 trvají i po skončení smlouvy.

### 19. Závěrečná ustanovení

19.1 Smlouva se řídí právem České republiky.

19.2 Změny smlouvy vyžadují písemnou formu; elektronická forma postačí.

19.3 V otázkách ochrany osobních údajů má tato smlouva přednost před Hlavní smlouvou.

19.4 Přílohy 1 až 3 jsou součástí smlouvy.

V [doplnit] dne [doplnit]

Za Správce: [jméno, funkce, podpis]

Za Zpracovatele: [jméno, funkce, podpis]

### Příloha 1: Popis zpracování

- **Subjekty údajů:** Nájemníci a společní nájemníci převzatých nájmů, i ti bez účtu v Platformě. Osoby
  uvedené ve skenu smlouvy (členové domácnosti, ručitel). Plátci, jejichž platby jsou na připojeném účtu nebo
  ve výpisu, i když nejsou nájemníky. Pronajímatel a majitel účtu, je-li fyzickou osobou.
- **Údaje o nájmu:** Jméno a příjmení nájemníka, e-mail (nepovinný), adresa a označení bytu, nájemné, zálohy
  na služby, kauce a údaj o jejím složení, začátek a konec nájmu, výpovědní doba, den splatnosti, podíl na
  platbě, variabilní symbol, datum převzetí, počáteční zůstatek (dluh ke dni převzetí), jazyk komunikace.
- **Údaje o platbách:** Předpisy plateb, úhrady, upomínky a eskalace ode dne převzetí. IBAN a jméno majitele
  účtu pronajímatele. Bankovní transakce: datum, částka, měna, variabilní, specifický a konstantní symbol,
  číslo a název protiúčtu, zpráva pro příjemce.
- **Dokumenty:** Sken listinné nájemní smlouvy (nepovinný) s údaji, které obsahuje.
- **Pozvánka:** E-mail nájemníka, čas a jazyk pozvánky, údaj o propojení s účtem.
- **Zvláštní kategorie údajů:** Cíleně se nezpracovávají; Správce je nenahrává.
- **Účel:** Evidence nájmů, předpisy plateb a platební údaje (QR platba), párování plateb, přehled dluhu,
  upomínky pozvaným nájemníkům, zpřístupnění údajů nájemníkovi v portálu, exporty pro Správce.
- **Operace:** Import a uložení, zobrazení, párování (automaticky při shodě variabilního a specifického
  symbolu a částky, jinak návrh, který potvrzuje Správce), odesílání e-mailů, export, výmaz.
- **Profilování a rozhodování:** Žádné automatizované rozhodování. Hodnocení rizika nájmu je vypnuté. Funkce
  umělé inteligence se v tomto zpracování nepoužívají. [ověřit]
- **Doba uložení:** Po dobu Hlavní smlouvy. Údaje ukončeného nájmu [3 roky] po skončení a vypořádání nájmu,
  neurčí-li Správce jinak. Nespárované bankovní transakce [90 dnů]. [Viz Q-LEASE-5 (d), Q-GDPR-8.]
- **Místo zpracování:** Česká republika, vlastní server Zpracovatele [ověřit]. Další zpracovatelé podle
  Přílohy 3.

### Příloha 2: Technická a organizační opatření

Uvádí se jen opatření, která platí pro server pilotního provozu. Položky s [ověřit] potvrdí Zpracovatel před
podpisem.

1. **Oddělení zákazníků.** Údaje každé organizace jsou v databázi odděleny pravidly na úrovni řádků (row-level
   security); uživatel vidí jen údaje organizací, jichž je členem.
2. **Role.** Přístup uživatelů Správce se řídí rolemi (vlastník, administrátor, makléř, účetní, čtenář,
   investor); investor vidí místo jmen nájemníků iniciály.
3. **Přístup pracovníků Zpracovatele.** Administrace vyžaduje dvoufaktorové přihlášení [ověřit nastavení
   pilotního serveru]. Vstup do účtu uživatele vyžaduje důvod a zaznamenává se.
4. **Auditní záznam.** Import, pozvánka, nahrání výpisu (název souboru, otisk SHA-256, počty) a zrušení
   importu se zaznamenávají.
5. **Neměnné záznamy.** Protokol událostí nájmu je řetězen otisky; aplikace nemůže události ani účetní zápisy
   měnit ani mazat.
6. **Šifrování při přenosu.** Veškerý provoz jde přes TLS; server nemá otevřené příchozí porty a je dostupný
   jen šifrovaným tunelem.
7. **Šifrování v klidu.** Přístupové údaje k bankám a tajné klíče dvoufaktorového přihlášení jsou šifrovány
   na úrovni pole; hesla a přihlašovací tokeny se ukládají jen jako otisk. Šifrování disku: [ověřit].
8. **Zálohy.** Denní záloha databáze, uchování [14] dnů. Šifrování záloh: [ověřit]. Kopie mimo server:
   [ověřit]. Zkouška obnovy: [ověřit, datum].
9. **Nahrané soubory.** Kontrola typu a velikosti; antivirová kontrola [ověřit].
10. **Provozní záznamy.** Přístupové záznamy bez parametrů dotazu a bez tokenů pozvánek, se zkrácenou
    IP adresou; doba uložení [ověřit].
11. **Zranitelnosti.** Automatická kontrola známých zranitelností závislostí při změně kódu. Penetrační test:
    [doplnit termín].
12. **Incidenty.** Písemný postup pro bezpečnostní incidenty včetně lhůty 72 hodin podle čl. 33 GDPR.
13. **Lidé.** Pracovníci s přístupem k údajům jsou zavázáni mlčenlivostí [doplnit].

### Příloha 3: Další zpracovatelé

| Další zpracovatel | Činnost | Místo a nástroj předání |
| --- | --- | --- |
| Cloudflare [doplnit smluvní subjekt] | Šifrovaný tunel a zakončení TLS před serverem | [ověřit: EU a USA, DPF nebo SCC] |
| Poskytovatel e-mailu [doplnit] | Odeslání pozvánek a upomínek (adresa příjemce, text zprávy) | [doplnit] |
| Poskytovatel služby informování o účtu [doplnit; jen při propojení banky] | Čtení transakcí účtu pronajímatele; role [ověřit] | [doplnit] |
| Push notifikace Google a Apple [jen pokud budou v pilotu zapnuty] | Doručení oznámení do mobilní aplikace | [ověřit] |
| Sledování chyb aplikace [doplnit; jen pokud bude zapnuto] | Diagnostika chyb | [doplnit] |
| Úložiště kopie záloh mimo server [doplnit] | Uložení šifrovaných záloh | [doplnit] |

Hosting: Zpracovatel provozuje pilotní server sám, bez dalšího zpracovatele [ověřit].

## 5. What we need from counsel (Co potřebujeme od právníka)

1. For every block in section 3: yes, no, or an edited answer. The table in 1.3 can serve as the answer sheet.
2. The role of the pilot manager: variant A or B in clause 1.3 of the template (Q-GDPR-7).
3. Review or rewrite of the template in section 4, including the bracketed deadlines, the liability clause
   (article 16) and the three annexes.
4. The notice for tenants under art. 13/14 that the manager hands over: counsel drafts it, or reviews our
   draft once the roles are settled.
5. Review of the invitation e-mail text in Czech and English (section 3.1 (c)).
6. A decision whether the pilot may start with import and matching only, before the terms and the privacy
   policy are signed off (section 3.8).
7. Retention periods: lease records, scans, unmatched bank transactions, audit log, cancelled imports.
8. The sub-processor list and the transfer mechanism for Cloudflare and the e-mail provider (Q-GDPR-11).
9. Whether a DPIA is needed for the pilot while the risk score is off (Q-RISK-1); we assume it is not.

Answers are recorded in `docs/legal-questions.md` under the question, with the date and the reviewer. Until
then every item above stays a proposal.

## 6. What the operator must confirm before signing

These statements could not be verified in the repository and are marked `[ověřit]` or `[doplnit]` above.

1. Identification of the operator (company, ID, seat, representative) and of the manager.
2. The risk score is switched off for the pilot. On `main` the score job exists (ADR 0010) and we found no
   switch.
3. Backups on the pilot server are encrypted, a copy exists outside the server, and a restore was tested.
   The repository documents backup encryption for the hosted layout only (ADR 0012).
4. Disk encryption, antivirus scanning of uploads and log retention on the pilot server.
5. The uploaded statement file is not kept after parsing, and whether outgoing transactions are stored.
6. Statement upload, cancelling a wrong import and the English invitation are merged and deployed (#71–#73).
7. The e-mail delivery provider, its location and its DPA.
8. Whether the manager connects the bank through open banking (and through which provider, OQ-21) or only
   uploads statements.
9. Whether push notifications, error tracking and Google/Apple sign-in are enabled for the pilot.
10. What the tenant portal shows about an imported lease: the wording "concluded outside the platform", the
    scan, bank counterparty data.
11. Two-factor sign-in is enforced for the operator's staff on the pilot server.
