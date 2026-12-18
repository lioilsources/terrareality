# Stav projektu (2026-12-18)

Plán a acceptance kritéria: `docs/02-plan.md`. Tento soubor říká, kde jsme a kde začít.

| Milník                                     | Stav                                               | Commit / PR                                              |
| ------------------------------------------ | -------------------------------------------------- | -------------------------------------------------------- |
| M1–M5                                      | hotovo, v `main`                                   | PR #1–#5                                                 |
| **M6 Leasing**                             | **hotovo, v `main`**                               | merge `b9e01c9` (PR #6), poslední commit větve `01efa27` |
| **M6b Portfolio a riziko**                 | **hotovo, v `main`**                               | merge `f981a07` (PR #7)                                  |
| **M7 Promo, billing, Revolut, backoffice** | **hotovo, v `main`**                               | merge `5eabb2e` (PR #8)                                  |
| **M8 Flutter v0, produkce, launch**        | **hotovo, v `main`**; launch čeká na externí kroky | merge `2b4c69a` (PR #9)                                  |
| **M8b Hardening a opravy z review**        | hotovo                                             | main (PR #10)                                            |
| **M9 Existující nájmy**                    | hotovo, v `main`                                   | merge `761e103` (PR #32)                                 |
| Docker na JODĚ, profily `qa` a `prod`      | hotovo, v `main`                                   | PR #44–#47                                               |
| K1 platform kit (`ol1n_platform_kit`)      | hotovo, v `main`                                   | PR #57–#60                                               |
| Mobil: release pipeline                    | hotovo, v `main`, tag `v0.1.0`                     | PR #61                                                   |
| **Pilot „jeden správce, existující nájmy“** | hotovo v řadě PR (slučovat v pořadí)               | PR #69–#75, #77–#80; právní podklad PR #76               |

U M6 i M6b prošly `make test`, `make lint`, `make gen-check` a `make e2e` lokálně i v CI.
U M7 prošly `make test`, `make lint`, `make gen-check` a `make e2e` (18/18) lokálně i v CI.
U M8 prošly `make test`, `make lint`, `make e2e` (25/25) a `make restore-test` lokálně i v CI (security job po povýšení Go 1.26.9, kin-openapi, excelize, maplibre-gl 6, basic-ftp 6).
U M8b prošly lokálně `make test`, `make lint`, `make gen-check`, `make e2e` (31/31) a `make restore-test`; CI poběží s PR.

## M6 – co se změnilo oproti plánu

- **Podpis:** hotový je jen adaptér `SignatureProvider` s implementací `mock` (jednoduchý elektronický podpis s evidencí: IP, čas, SHA-256 dokumentu).
  - `bankid_sign` čeká na smlouvu s Bank iD (OQ-19). `upload_scan` je zatím jen hodnota v DB.
  - Podpis ve Flutteru přes webview BankID není, Flutter podepisuje přes mock.
- **Platební kalendář:** tabulka `payment_schedules` nevznikla. Položky se generují přímo do `payment_obligations` a `obligation_splits`.
  - Nájem a zálohy na služby jsou jedna měsíční položka `rent`.
  - První a poslední měsíc se účtuje celý, bez poměrné části (OQ-20).
- **Platební symboly:** VS je kód smlouvy (sekvence od 2600000001), SS je pořadí strany ve smlouvě. Některé banky SS přes PSD2 nepředají, taková platba skončí jako návrh ke spárování (OQ-22).
- **Šablony** mají vodoznak DRAFT, dokud právník neschválí (`LEASE_TEMPLATES_REVIEWED=true`, Q-LEASE-1). Plán počítal s revizí před acceptance; ta zatím neproběhla.
- **Eskalace po 7 dnech** se neověřuje v E2E, ale testem workflow s posunem času (Temporal time skipping, `internal/workflows/lease_test.go`).
  - Pro E2E přibyl v M6b dev endpoint `POST /dev/leases/{id}/escalate`.
- **Vypořádání kauce:** smlouva je vypořádaná, když všechny strany potvrdí. Spor znamená, že smlouva zůstane ve stavu `terminated`; lhůta pro automatické vypořádání není.
- **Kde je co:** nájemní portál pro smlouvy je `/smlouvy/[id]` (z rozcestníku `/tenant`). Typst je v CI i v Docker image.

## M6b – co se změnilo oproti plánu

- **Riziko** se nepřepočítává háčky v leasingu. Job `lease_risk` běží každou minutu a přepočítá smlouvy s novou událostí, bez skóre, se skóre starším než den nebo z jiné verze modelu. Eskalace je v portfoliu do několika minut, plán dovoloval 1 h.
- **Pravidla pro obec nebo skupinu:** připomínky, eskalace, doporučená kauce a výpovědní doba.
  - Kopírují se do `leases.terms.rules` při vytvoření a úpravě smlouvy. Workflow čte fáze připomínek ze smlouvy.
  - Penále v pravidlech není (OQ-24).
- **Poloha smlouvy:** bere se z inzerátu, z volitelného `ruian_id`, jinak z názvu obce v textu adresy.
  - Starší smlouvy se dohledají při příštím přepočtu.
  - Do dev vzorku RÚIAN přibyla Ostrava.
- **Role `investor`** vidí nájemce jen jako iniciály a ke smlouvám nemá přístup.
- **Měna:** portfolio počítá v měně jurisdikce organizace. Portfolio ve více měnách zatím není.
- **Shrnutí od AI:** bez nastaveného LLM se použije shrnutí z pravidel (`mock-rules`).
- Detaily rozhodnutí jsou v ADR 0010.

## M7 – co se změnilo oproti plánu

- **Promo produkty** (`top_7d`, `top_30d`, `highlight_30d`, balíček) jsou globální katalog v `promo_products`, ceny bez DPH, DPH 21 % se počítá při objednávce.
  - Objednávka si kopíruje cenu, typ a délku, takže pozdější úprava katalogu nemění koupené.
  - Topování lze naplánovat (`starts_at`); job `promo_recompute` každých 5 min spouští a ukončuje okna.
- **Vyhledávání:** topované inzeráty jsou první jen u výchozího řazení a relevance; explicitní řazení (cena, plocha, nejnovější) zůstává, štítek „Topováno“ se ukáže vždy.
- **Stripe:** jediný zdroj pravdy o platbě je podepsaný webhook (`stripe_events` pro idempotenci). Zaplacení, propagace, přepočet search a faktura jsou jedna transakce.
  - Hlavička `Stripe-Signature` je v kontraktu nepovinná (generátor u povinné vyráběl kód, který neprošel staticcheckem); chybějící podpis odmítne handler kódem 400.
  - Návratové URL musí mít origin z `WEB_BASE_URL` nebo z `OIDC_REDIRECT_ALLOWLIST` (E2E běží na :4173).
- **Faktury:** číslování `TR-YYYY-NNNNNN` bez mezer (`invoice_counters`), PDF přes Typst v jobu `invoice_delivery`. E-mail obsahuje odkaz na stránku fakturace, ne přílohu (outbox přílohy neumí, PDF vyžaduje přihlášení).
- **Revolut:** majitel připojí vlastní Revolut Business merchant klíč (šifrovaný), platební odkaz vzniká na obligation share, peníze jdou přímo majiteli (ADR 0002). Flag `payments.revolut` (v dev zapnutý, staging/prod se zapíná v backoffice).
- **Feature flagy** jsou v tabulce `feature_flags` s cache 30 s; výchozí hodnoty a `FEATURE_FLAGS` z configu zůstávají jako fallback. Změny jsou auditované.
- **Backoffice:** dashboard metrik, flagy, ceník propagace, fronta AI návrhů nových atributů (`attribute_suggestions`; schválení jen označí návrh, katalog v `packages/attributes` mění vývojář – ADR 0003), přehled a náhled šablon smluv.
- **SvelteKit 3:** přesměrování na platební stránku jiného originu potřebuje `redirect(303, url, { external: true })`.
- Detaily rozhodnutí jsou v ADR 0011.

## M8 – co je hotové a co se změnilo oproti plánu

- **Flutter:** hledání se seznamem a mapou (`maplibre_gl`, při nedostupném stylu spadne na seznam), detail inzerátu (zpráva, žádost, prohlídka), moje prohlídky, v nájmu QR a Revolut odkaz (vzniká až po kliknutí), proklik z push notifikací, `CrashReporter` se Sentry jen při `SENTRY_DSN`. Spodní navigace Hledat / Zprávy / Žádosti / Nájem / Profil. Nativní nastavení iOS/Android pro MapLibre a Sentry na tomto Macu ověřit nejde (`xcodebuild`).
- **Hetzner** (`infra/hetzner`): terraform (app + db VM, privátní síť, firewall, volumy, snapshoty, buckety přes provider `minio`), produkční compose, Caddy, image db s pgBackRest (stanza `terra`, WAL `archive_timeout=60`, RPO ≤ 1 h), WireGuard jen na straně Hetzneru. `terraform validate` prošel (přes Docker image), nic se neaplikovalo.
- **Obnova ze zálohy** je ověřená lokálně: `make restore-test` (full backup, PITR na čas, kontrola dat včetně PostGIS a pgvector).
- **Observabilita** (`infra/hetzner/observability`): Prometheus, Grafana, Loki, Tempo, blackbox, Alertmanager, SLO alerty (99,9 % burn rate, p95 search > 300 ms, zálohy). API a worker mají `/metrics` na `METRICS_ADDR`. Sentry pro web je vlastní malý reporter (oficiální SDK SvelteKit 3 nepodporuje).
- **Bezpečnost:** CSP v SvelteKitu (nonce) a bezpečnostní hlavičky v API, rate limity (search, chat, webhook, žádosti, zprávy, hlášení) – limiter předtím nebyl zapojený do routeru, teď je. CI job `security` (govulncheck, npm audit, pip-audit, osv-scanner, terraform fmt). ASVS L2 checklist v `docs/security/asvs-l2.md`.
- **Cloud LLM fallback:** při výpadku Sparku a zapnutém flagu `ai.cloud_fallback` se stejný požadavek pošle na cloudový gateway (`CLOUD_LLM_*`, výchozí model `claude-sonnet-5-5`). Výstupy jsou dál jen návrhy (ADR 0003); právní otázka Q-AI-1.
- **Právní texty** (koncepty pro právníka) v `packages/attributes/legal`, stránky `/podminky`, `/soukromi`, `/cookies`, `/dsa`, informační cookie lišta (jen nezbytné cookies), seznam DPA v `docs/legal/dpa-checklist.md`.
- **DSA:** tlačítko „Nahlásit inzerát“ i pro anonymní návštěvníky, případ v moderační frontě, rozhodnutí (ponechat / stáhnout / požádat o změnu) dělá člověk, e-maily s odůvodněním. Migrace 00011.
- **Seed Praha:** `terractl import-ruian --region praha`, `terractl onboard-owner [--csv]` (pozvánka s rolí `owner`, povolená jen v DB migrací 00010, API ji dál nepovoluje), 146 stránek Astro pro Prahu, městské části a 12 obcí okolí.
- **Spuštění:** checklist `docs/runbooks/launch.md`, runbooky deploy/restore/backup/incident/seed-praha, smoke testy `make smoke` (jen čtou), nahrávání images do registru v CI, ADR 0012.

## M8b – hardening a opravy z review (`docs/05-review-implementation.md`)

- **Původní M8b:** samostatná DB role (`terra_api` v `terra_service`, `NOSUPERUSER NOBYPASSRLS`, policy `system_all`, migrace 00012; integrační testy běží pod ní), hesla ≥ 12 a kontrola uniklých hesel (HIBP, offline seznam v dev), `Cache-Control: no-store`, absolutní délka session, keyring pro secretbox a `terractl rotate-secrets`, push pro žádosti, smlouvy a platby přes durable job, druhá kopie médií (rclone do jiné lokality).
- **Opraveny všechny blokující nálezy review:** převzetí role nájemce nebo člena skupiny přes neověřený e-mail (DB i Go), CSP a `BODY_SIZE_LIMIT` pro web v produkci, Caddy health check (`/v1/version`), session a odhlášení v mobilu, podpis Android release buildu.
- **Vysoké a střední:** výpověď (kdo smí, okno data, výpověď pronajímatele s důvodem podle § 2288), souběhy (podpis × změny, souhlasy ve skupině, přijetí žádosti, platby), limit velikosti uploadu, rozmazání obličejů přes job s opakováním, doklady o příjmu jen u otevřených žádostí a stahování s auditem, utažené RLS a granty (migrace 00013: append-only tabulky, globální tabulky, rozdělené policy, indexy, CHECKy), trvalé zamykání účtu a MFA per session (migrace 00014), stránkování seznamů, oddělené `.env` a klíče záloh, healthchecky a limity v compose, TLS k PostgreSQL včetně Temporalu, akce v CI připnuté na SHA, CSP statického webu, mobil: přihlášení odkazem, reset hesla, MFA, chybové stavy, stránkování, app links.
- **Změny kontraktu:** pozvánky `POST /v1/invitations/lookup|accept` (token v těle), `LeaseDetail.sign_providers`, `reason` u výpovědi, stránkování (`before`/`limit`, moderace `after`), `getApplicantIncomeProof`, `ReviewDetail.privacy_flags`, `SessionInfo.expires_at`, zdokumentované nové chybové kódy.
- **Web TerraReality:** texty už neslibují Bank iD ani revidované šablony; stránka projektu na olin.now (`olin.now/terrareality.html`).

## M9 – existující nájmy (2026-10-20)

Majitel s už obsazenými byty naskočí bez nového podpisového kola: nájem se převezme jako podepsaný
mimo platformu (`origin = imported`, migrace 00016).
- Platby se sledují od data převzetí (`cutover_on`, výchozí 1. den příštího měsíce, max. 31 dní zpět);
  dřívější dluh jde do počátečního zůstatku (`opening_balance`), držená kauce se zaúčtuje bez pohledávky.
- Vlastní variabilní symbol (QR i párování, unikátní v organizaci), sken papírové smlouvy (`lease_documents` kind `scan`).
- Nájemníci bez účtu nedostanou žádný e-mail ani push, dokud je majitel nepozve do nájemního portálu.
- Web: „Přidat existující nájem“, panel převzaté smlouvy, pozvánky; `terractl leases import --org --csv [--dry-run]`
  (vzor `docs/examples/existing-leases.csv`, runbook `docs/runbooks/seed-praha.md` 3b).
- Právní otázka Q-LEASE-5 (údaje nájemníků bez účtu). Známé limity: vypořádání kauce vyžaduje potvrzení
  nájemníků s účtem. Pozvánku jen česky a neopravitelný cutover/VS řeší pilotní přírůstky (#73, #71).
- Testy: `make test` (Go, web 70/70), `make lint`, e2e 32/32 lokálně. Opraven DST-citlivý `TestPromoCheckoutAndInvoice`.

## Pilot „jeden správce, existující nájmy“ (2026-12-18)

Jeden správce převede běžící papírové nájmy a vede v platformě předpisy, platby z výpisu, upomínky a
rent roll. Bez tržiště, AI, Bank iD a plateb přes platformu. Postup a výběr z launch checklistu:
`docs/runbooks/pilot-portfolio.md`.

- **Syntetické portfolio a zkouška** (#70): `terractl leases synth`, test `TestPilotRehearsal` projde
  import nanečisto i naostro, předpisy, platby všemi způsoby (správný VS, bez SS, špatný nebo chybějící VS,
  částečná platba, přeplatek), upomínky, rent roll a exporty.
- **Oprava chybného importu** (#71): převzatý nájem bez spárované platby jde zrušit s důvodem v auditu
  (`cancel-import` v API, na stránce nájmu i v `terractl`) a naimportovat znovu se stejným VS.
- **M10 import bankovního výpisu ze souboru** (#72): CSV s mapováním sloupců uloženým u účtu, UTF-8 i
  windows-1250, deduplikace, stejná cesta párování jako u banky přes API; formulář „Nahrát výpis“,
  `terractl bank import` a `bank synth`. Migrace 00017.
- **Jazyk zpráv nájemníkům** (#73): pozvánka česky nebo anglicky podle volby při pozvání, nájmu nebo
  organizace. Migrace 00018.
- **Rizikové skóre za přepínačem** (#74): flag `portfolio.risk`, mimo vývoj vypnutý; vypnuto znamená
  bez výpočtu, uložení i zobrazení.
- **Výpadek Sparku** (#75): `TestLLMOutage` dokazuje, že pilotní cesta model nevolá.
- **`infra/nas` pro 16 GB** (#77): profil `prod` má Temporal na PostgreSQL, ClamAV, větší databázi,
  zálohu i databází Temporalu a vlastní rozsah sítě; limity qa 3 200 MiB, prod 6 272 MiB.
- **Podklad pro právníka** (#76): `docs/legal/pilot-brief.md` s návrhy odpovědí a šablonou zpracovatelské
  smlouvy; nic z toho právník neschválil.

- **Adresy mimo Prahu** (#80): `terractl import-ruian --region cz` (celý registr) nebo
  `--region kraj:<kód, slug nebo název>`; kraj se čte z naimportovaných hranic. Změřeno na JODĚ: celá ČR
  je 3,02 mil. adres, 54 minut a 899 MB; kraj jsou jednotky minut a desítky MB. Pro pilot stačí kraje
  správce (`docs/runbooks/pilot-portfolio.md`).

Co pilot ještě nemá: SMS bránu (ověření telefonu je vypnuté) a kopii záloh mimo JODU. Profil `prod` je
připravený, nasazený není (první nasazení dělá vlastník).

## Beta na NAS (JODA) – 2026-10-16

- Uzavřená beta běží na NAS JODA za Cloudflare Tunnel `terra`: web https://terra.ol1n.com, API `terra-api`, statický web
  `terra-www`, obrázky `terra-img`, média `terra-s3` (`.ol1n.com`). Compose `infra/nas` + `docker-compose.tunnel.yml`,
  postup v `infra/nas/README.md`; obrazy se staví na Macu (`buildx --platform linux/amd64`), na NAS se jen nahrají.
- Data na ZFS raidz1 (`pool/terra`, DB ve vlastním datasetu `pool/terra/db`), denní `pg_dump` do `pool/terra/backups`
  (14 dní); kopie mimo NAS zatím chybí. E-maily přes Resend (doména `terra.ol1n.com`).
- Adresy RÚIAN pro region Praha (oficiální export), hranice celé ČR (`scripts/ruian-boundaries.sh`: kraje, obce,
  obvody, katastrální území). Další území: `import-ruian --region kraj:<…>` nebo `--region cz` (#80).
- Stav 18. 12.: JODA má 16 GB RAM. Stack `terra-staging` je profil `qa` (`make deploy PROFILE=qa`); Docker běží
  jen na JODĚ, vývojové závislosti jako `terra-dev` (`make up`, databáze na portu z `DEPS_DB_PORT`).
- Ukázkové inzeráty: příznak `is_demo` (migrace 00015), fotky od Directora (Spark, 18. 10.), pak `terractl demo seed`.

## Otevřené body

- **Právní** (`docs/legal-questions.md`):
  - Q-LEASE-1 revize šablon;
  - Q-LEASE-2 úroveň podpisu;
  - Q-LEASE-3 neměnný log vs. výmaz;
  - **Q-RISK-1** profilace a DPIA před ukázáním skóre mimo pilot;
  - Q-STR-1/2 krátkodobé pobyty;
  - **Q-AI-1** přenos do cloudového LLM;
  - **Q-LEGAL-1..4**, **Q-GDPR-6** koncepty právních textů, DSA, nový souhlas při změně verze, cookie lišta, DPO;
  - **Q-BILL-1..3** daňový doklad § 29 vs. zjednodušený, reverse charge/OSS pro EU kupce, souhlas s e-fakturou;
  - **Q-LEASE-5**, **Q-GDPR-7..11** pilot: role správce nemovitostí, třetí osoby v bankovních datech, skeny smluv,
    výmaz a hosting (PR #76).
- **Produktové** (`docs/open-questions.md`):
  - OQ-19 Bank iD SIGN;
  - OQ-20 poměrná část nájmu;
  - OQ-21 poskytovatel open bankingu (GoCardless stále přijímá klienty v CZ?);
  - OQ-22 SS přes PSD2;
  - OQ-23 segment krátkodobých pobytů s úklidem (scope §5c.1);
  - OQ-24 úroky z prodlení a penále;
  - OQ-25 kalibrace vah a hranic pásem rizika;
  - OQ-26 tržní faktor za m²;
  - OQ-27 stav platby Revolut (webhook vs. párování z banky);
  - OQ-28 úklid nezaplacených objednávek;
  - OQ-29 jazyk faktur;
  - OQ-30 dobropisy a refundace;
  - OQ-31..38 z pilotu: přeplatky, platby před dnem převzetí, životní cyklus nájmu po obnově, prostředí pilotní
    produkce, formáty výpisů, operátor v auditu, kopie záloh mimo JODU, fronta pro úlohy modelu.
- **Technické:**
  - CI na `main` je od 1. 12. červené: `mobile` (`flutter analyze` po novém stable Flutteru) a `security`
    (govulncheck, `npm audit`). Opravu Go drží PR #51.
  - XLSX export používá novou závislost `github.com/xuri/excelize/v2`.
  - Dev data: smlouvy z dřívějších E2E běhů v dev DB se lokalizují až při přepočtu.
  - M7: stav Revolut odkazu se nesynchronizuje (zůstává `created`); selhané vytvoření Stripe session nechá objednávku `pending`; `listing_title` u objednávky je vždy česky.
  - M7: AI mock navrhuje nový atribut `sauna`, když text inzerátu obsahuje slovo „sauna“ (pro testy fronty návrhů).

## Kde pokračovat (pilot)

1. Zezelenat CI na `main` (PR #51, `npm audit`, `flutter analyze`) a sloučit řadu pilotních PR v pořadí.
2. Nasadit `qa` a zopakovat zkoušku na syntetických datech (`docs/runbooks/pilot-portfolio.md` §6).
3. První nasazení profilu `prod` (ruční krok vlastníka, `infra/nas/README.md`), zkouška obnovy ze zálohy,
   kopie záloh mimo JODU.
4. Právník: `docs/legal/pilot-brief.md`, zpracovatelská smlouva se správcem před prvním importem skutečných dat.
5. Zbývá z pilotního plánu: SMS brána a kopie záloh mimo JODU. Adresy pro města správce mimo region Praha:
   `import-ruian --region kraj:<…>` po sloučení #80.

## Kde pokračovat (launch)

1. Beta: naplnit ukázkové inzeráty (fotky 18. 10.), adresy pro města pilotního majitele, staff účet, onboarding majitele
   (`terractl onboard-owner`), test obnovy ze zálohy na NAS, kopie záloh mimo NAS.
2. Zbylé body z review (nízká priorita): OIDC v mobilu potřebuje PKCE v kontraktu a jiný redirect než Apple `form_post`; `media_id` v `PhotoVariants` (spárovat privacy flag s fotkou), `next_before` i u seznamů vracených jako pole, filtr konverzací podle inzerátu, `invoice_id` u objednávky; zrušená rezervace se v mobilu neukazuje jako zrušená (jen upozornění z push); poměrná část nájmu (OQ-20) a osobní údaje v hash řetězci smlouvy; reálný SMS adaptér (telefonní ověření je mimo dev vypnuté).
3. Projít `docs/runbooks/launch.md`, většina položek je mimo kód: účty Hetzner a registr, DNS, produkční secrets (nově oddělené `.env` pro app a db VM, klíče záloh v samostatném projektu, `APPLE_TEAM_ID`, `ANDROID_CERT_SHA256`), WireGuard peer od provozovatele Sparku, revize právních textů a DPA (Q-LEGAL-1..5, Q-LEASE-4), penetrační test, TestFlight a Play track, po nasazení `make smoke` a test obnovy na produkci.
4. Testování se živými lidmi: `docs/04-user-testing.md` (T0 příprava: staging, analytika PostHog, tlačítko zpětné vazby, registrace jen na pozvánku – zatím neimplementováno).
5. Reálné FCM čeká na OQ-14.
6. Ukázkové inzeráty pro uzavřenou betu (v `main` od PR #30): `terractl demo seed|list|remove`, viz `docs/runbooks/seed-praha.md` (3a); před pozváním hledajících je odstranit (`terractl demo remove`).

E2E `applications.e2e.ts` (skupinový chat přes Centrifugo) občas spadne na časování a při opakování projde.

Pasti prostředí (staré procesy na :8080, `source .env` u ručně spuštěného API, migrace i na `terra_test`) jsou v memory `terrareality-dev-env-quirks.md`.
