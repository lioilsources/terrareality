# Runbook: pilot „jeden správce, existující nájmy“

Pilot má jediný cíl: jeden správce nemovitostí převede své běžící papírové nájmy do TerraReality a
měsíc co měsíc v ní vede předpisy, páruje platby z bankovního výpisu, posílá upomínky a exportuje
rent roll. Do pilotu nepatří tržiště a propagace, AI návrhy, Bank iD, platby přes platformu ani
mobilní aplikace v obchodech.

Běží na JODĚ v profilu `prod` (`infra/nas/README.md`). Skutečná data smí dovnitř až po bodech z §1.
Příkazy `terractl` se na nasazeném stacku pouštějí v kontejneru `api`:

    scripts/joda.sh compose prod exec -T api /app/terractl <příkaz>

Soubor z Macu se předá na standardní vstup (`--csv /dev/stdin < soubor.csv`); obraz nemá shell.

## 1. Než vstoupí skutečná data

Výběr z `launch.md`: jen to, co tento pilot potřebuje. Číslo v závorce je sekce `launch.md`.

### Musí být

- [ ] **Vývojové hodnoty jsou přepsané** (§2): vlastní `APP_SECRET_KEY`, hesla databáze, klíče
      imgproxy a S3; `MOCK_IDP` vypnuté. Profil `prod` na JODĚ běží s `APP_ENV=staging`
      (`APP_ENV=prod` vyžaduje ostrý Stripe, Revolut a banku), nebezpečné hodnoty proto api jen
      ohlásí jako varování v logu: po prvním startu log zkontroluj.
- [ ] **Zkouška obnovy** (§3): `pg_restore` poslední zálohy do `terra_restore` podle
      `infra/nas/README.md` „Backups“, se změřeným časem. `make restore-test` zkouší pgBackRest
      hostované varianty, ne zálohy na JODĚ.
- [ ] **Kontakt pro incidenty** (§4): kdo je na telefonu a jak se správce ozve, zapsané v
      `incident.md`.
- [ ] **HTTPS a HSTS** (§5): všech pět hostů odpovídá přes https (TLS končí na Cloudflare), api
      posílá `Strict-Transport-Security` (`docker-compose.prod.yml` to zapíná).
- [ ] **Role `terra_api`** (§5): api a worker se nepřipojují jako vlastník databáze
      (`select usename from pg_stat_activity`).
- [ ] **Právní texty** (§6): revize právníkem (Q-LEGAL-1), podpis verzí (Q-LEGAL-5),
      `TERMS_VERSION` a `PRIVACY_VERSION` odpovídají textům. Pozvaný nájemník i správce je při
      registraci přijímají.
- [ ] **Zpracovatelská smlouva se správcem** (§6, Q-LEASE-5 a Q-GDPR-7): podepsaná před prvním
      importem. Podklad a šablona: `docs/legal/pilot-brief.md` (návrh, právník ho neschválil).
- [ ] **Poskytovatel e-mailu a jeho DPA** (§6): stack bez `SMTP_ADDR` běží, ale e-maily jen
      zapisuje do logu (bez textu), takže pozvánka, přihlašovací odkaz ani upomínka nikomu
      nepřijde. První nasazení bez pošty jde; správce se zve až s poštou (§2).
- [ ] **Pracovníci provozovatele mají MFA** (§7): `STAFF_REQUIRE_MFA` je mimo vývoj zapnuté.
- [ ] **AI je vypnutá** (§9): `LLM_BASE_URL=` prázdné nebo
      `FEATURE_FLAGS=-ai.attributes,-ai.text,-ai.vision,-ai.moderation,-ai.applications`;
      `ai.cloud_fallback` zůstává vypnutý.
- [ ] **Komunikace v den spuštění** (§10): kdo píše správci a kam se hlásí problém.

### Jinak než v `launch.md`

- **Druhá kopie záloh** (§1, §3): zálohy i média leží na stejném disku jako databáze. Kopii mimo
  JODU dělá nástroj mimo toto repo; stack `prod` se do něj přidá hned po prvním nasazení (dumpy
  všech tří databází a média z `TERRA_POOL_DIR`).
- **DNS** (§1): pět CNAME na Cloudflare Tunnel místo záznamů A/AAAA.
- **Tajemství** (§2): jen `infra/nas/.env.prod` (chmod 600) s podmnožinou proměnných z
  `.env.example`; Stripe, FCM, Alertmanager a pgBackRest se netýkají.
- **Antivirus** (§5): `prod` má ClamAV (`docker-compose.prod.yml`). Po startu trvá minuty, než
  načte signatury; do té doby api nahrání souboru odmítne.
- **Dohled** (§4): JODA nemá Prometheus ani Alertmanager. Po nasazení a pak denně
  `scripts/joda.sh check prod`: služby, zálohy mladší 26 hodin, chyby v logu, paměť, `/healthz` a
  všech pět hostů; skončí chybou, když něco nesedí.
- **Záznamy o zpracování** (§6): potřeba; DPIA k rizikovému skóre ne, dokud je skóre vypnuté.
- **Smoke test a průchod** (§10): `make smoke` kontroluje stránky tržiště; pro pilot platí
  `/healthz`, hlavičky a právní stránky. Ruční průchod je §3 a §4 tohoto dokumentu na jednom
  zkušebním nájmu.
- **Návrat k předchozí verzi** (§10): `TERRA_TAG` předchozího obrazu a nový `make deploy`;
  databáze jen z denní zálohy (žádné PITR).

### Pilot nepotřebuje

Hetzner a Terraform (§1), pgBackRest (§2, §3), stack observability (§4), penetrační test (§5),
DPA se Stripe, Bank iD, GoCardless, Revolut a Anthropic (§6), import RÚIAN pro vyhledávání a
statický web tržiště (§7), celou sekci Mobil (§8), tunel na Spark (§9).

## 2. Nasazení

První nasazení stacku je ruční krok vlastníka (`infra/nas/README.md`, „First deploy of a
profile“). Než ho spustí, musí existovat kopie záloh mimo JODU a upozornění na výpadek (podmínka
rozhodnutí o hostingu). Hodnoty (rozsah sítě, cesty na poolu, doména) jsou v soukromých poznámkách
k infrastruktuře, ne v repu. Všechno se pouští z Macu z kořene checkoutu na `main`.

1. **Datové adresáře** `prod` na poolu, jiné než má `qa`; databáze jako vlastní dataset
   (`recordsize=16k`, zakládá vlastník přes sudo). Bez datasetů nasazení založí obyčejné adresáře.
2. **Konfigurace.** Založí `.env.prod` na JODĚ (práva 600) s vlastními tajemstvími a vypíše názvy
   proměnných, které zůstaly nevyplněné. Hodnoty nevypisuje.

       scripts/joda.sh init-env prod TERRA_SUBNET=<volná /24> TERRA_DB_DIR=<…/prod/db> TERRA_POOL_DIR=<…/prod>

3. **Doména.** Pět hostů se odvodí z jedné proměnné (`terra-prod-app`, `terra-prod-api`,
   `terra-prod`, `terra-prod-img`, `terra-prod-s3` pod `TERRA_DOMAIN`). Jde zadat hned v kroku 2,
   nebo později tímtéž příkazem: na existujícím souboru `init-env` jen doplní prázdné a nevyplněné
   řádky a nastavenou hodnotu nikdy nepřepíše.

       scripts/joda.sh init-env prod TERRA_DOMAIN=<doména>

4. **Tunel a DNS.** Podle hostů v `.env.prod` založí tunel `terra-prod`, pět záznamů CNAME a
   `infra/nas/cloudflared/config-prod.yml` s pověřením. Používá přihlášení `cloudflared` na JODĚ
   (jedna zóna na přihlášení). `--dry-run` jen vypíše hosty.

       scripts/joda.sh tunnel prod

5. **Nasazení.** S nevyplněným souborem, obsazeným rozsahem sítě nebo bez konfigurace tunelu
   skončí dřív, než cokoli sestaví. Sestavení obrazů trvá na JODĚ desítky minut. Při prvním
   startu pak stojí na řádku `Container terra-prod-db-1  Waiting`: zakládá se databáze, což na
   zatížené JODĚ trvá minuty (až 20 minut je v pořádku), a zbytek na ni čeká sám.

       make deploy PROFILE=prod

6. **Kontrola.** Jen čte a skončí chybou, když něco nesedí: služby, schéma, role databáze,
   `terractl`, zálohy, paměť, chyby v logu, pošta, Temporal, rozsah sítě, HSTS, `/healthz` a
   všech pět hostů přes tunel. ClamAV načítá signatury několik minut; do té doby je u něj poznámka
   a nahrání souboru api odmítne. Poznámky `configuration warning` jsou varování api o vývojových
   hodnotách (§1) a o chybějící poště.

       scripts/joda.sh check prod

**Pošta.** První nasazení jde bez ní (`SMTP_ADDR` prázdné): stack běží, `init-env`, nasazení i
kontrola to hlásí. Pozvat správce (§3) jde až s poštou, protože pozvánka, přihlašovací odkaz i
ověření e-mailu jsou e-maily a jejich text se do logu nepíše. Doplnění: adresa a jméno příkazem,
heslo přímo v souboru na JODĚ, pak znovu nasadit a zkontrolovat.

    scripts/joda.sh init-env prod SMTP_ADDR=<host:port> SMTP_USERNAME=<jméno>

Relay musí umět STARTTLS (587) nebo SMTPS (465); jiný api odmítne.

Další nasazení: `make deploy PROFILE=prod` a `scripts/joda.sh check prod`. Těžké úlohy (sestavení
obrazů při nasazení, zkouška obnovy) patří mimo hodiny, kdy správce pracuje: JODA má dvě jádra.
Stažení z internetu bez ztráty dat: `scripts/joda.sh compose prod stop cloudflared`.

## 3. Správce a jeho nájmy

1. **Účet a organizace** (`seed-praha.md` §3):

       terractl onboard-owner --email <e-mail> --name "<jméno>" --org "<organizace>"

2. **Jazyk zpráv nájemníkům**: výchozí je čeština. Organizace ho mění v nastavení („Jazyk zpráv
   nájemníkům“), jednotlivý nájem sloupcem `language` (`cs`, `en`) v importu nebo při pozvání.
   Platí pořadí: volba při pozvání, nájem, organizace. Nájemník s účtem dostává zprávy v jazyce
   svého účtu.
3. **Import** (sloupce a jejich význam: `seed-praha.md` §3b):

       terractl leases import --org "<organizace>" --csv /dev/stdin --dry-run < najmy.csv
       terractl leases import --org "<organizace>" --csv /dev/stdin < najmy.csv

   Běh nanečisto všechno ověří proti databázi a nic nezapíše. Soubor se importuje celý, nebo
   vůbec. `cutover_on` je den, od kterého platforma nájem sleduje: starší předpisy nevzniknou.
   Soubor obsahuje osobní údaje, do repozitáře nepatří.

4. **Chybný import**: nájem bez spárované platby jde zrušit a naimportovat znovu se stejným
   variabilním symbolem. Zrušení je v auditu a v historii nájmu i s důvodem.

       terractl leases cancel-import --org "<organizace>" --lease <VS>,<VS> --reason "<proč>" --dry-run
       terractl leases cancel-import --org "<organizace>" --lease <VS>,<VS> --reason "<proč>"

   Totéž umí správce na stránce nájmu (karta „Chybný import“). Nájem, na který už je spárovaná
   platba, zrušit nejde.

5. **Pozvánky**: nájemník nedostává žádné e-maily, dokud ho správce nepozve (stránka nájmu) a on se
   nepřihlásí. Do té doby jdou upomínky jen správci.
6. **Adresy mimo Prahu** (volitelné): našeptávač adres a `ruian_id` v importu znají jen region Praha
   (Praha a 12 měst okolo). Má-li správce nájmy jinde, doplň jeho kraj (`seed-praha.md` §1):

       terractl import-ruian --region "kraj:Středočeský kraj" --url official

   `--url official` stáhne poslední měsíční export adres (63 MB) do kontejneru; `--file` bere soubor,
   který v kontejneru už je. Na JODĚ je kraj otázka minut a desítek MB. Celý registr (`--region cz`)
   trvá 54 minut, zabere 0,9 GB a našeptávač pak při čtení z disku odpovídá 5 až 64 sekund (z paměti
   do půl sekundy). Importuj jen kraje, které správce potřebuje, a mimo jeho pracovní hodiny. Import
   nájmů funguje i bez toho: poloha nájmu se vezme z názvu obce v adrese.

## 4. Každý měsíc

1. **Předpisy** vznikají samy z nájmu (nájem a služby, splatnost podle `due_day`). Správce je
   vidí u nájmu a v rent rollu.
2. **Výpis z banky**: správce stáhne z bankovnictví CSV a nahraje ho na stránce Banka („Nahrát
   výpis“), nebo to udělá operátor (`seed-praha.md` §3c):

       terractl bank import --org "<organizace>" --account <IBAN> --csv /dev/stdin --dry-run < vypis.csv
       terractl bank import --org "<organizace>" --account <IBAN> --csv /dev/stdin < vypis.csv

   Sloupce se poznají podle hlavičky; jiné pojmenování řeší mapování (`--map`, ve formuláři
   mapování sloupců), které se uloží u účtu. Kódování UTF-8 i windows-1250, soubor do 5 MB.
   Formulář nejdřív ukáže náhled a ukládá až po potvrzení. Stejný výpis nahraný dvakrát nic
   nepřidá. Chybný řádek zastaví celý soubor a ohlásí se číslem řádku.

3. **Párování**: platba se správným variabilním symbolem a částkou se spáruje sama. Částečná
   platba a přeplatek jsou návrh, který správce potvrdí. Platba se špatným nebo chybějícím
   symbolem zůstane nespárovaná a správce ji přiřadí ručně.
4. **Upomínky**: 3 dny před splatností, 1 den po ní a eskalace 7. den (pravidla jdou změnit pro
   obec nebo skupinu). Eskalaci dostane i pronajímatel.
5. **Rent roll a export**: Portfolio → Rent roll, export CSV a XLSX; účetní kniha nájmu jako
   CSV (`GET /v1/leases/{leaseId}/ledger?format=csv`).

## 5. Co je v pilotu vypnuté

| Co                                             | Jak                                                                                                                                                                                     | Zapnutí                                                          |
| ---------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| AI návrhy (atributy, texty, moderace, shrnutí) | `FEATURE_FLAGS` v `.env.prod`, případně prázdné `LLM_BASE_URL`                                                                                                                          | backoffice → flagy                                               |
| Rizikové skóre nájmu                           | flag `portfolio.risk`, mimo vývoj vypnutý: nic se nepočítá, neukládá ani nezobrazuje                                                                                                    | `FEATURE_FLAGS=portfolio.risk` nebo backoffice; nejdřív Q-RISK-1 |
| Ověření telefonu                               | `PHONE_VERIFICATION=false` (chybí SMS brána): web kartu „Telefon“ ani krok „Ověřený telefon“ neukazuje                                                                                  | po dodání brány                                                  |
| Propojení banky přes open banking              | `BANK_PROVIDER=off` (výchozí v profilu `prod`): web tlačítko „Propojit účet“ neukazuje, API propojení odmítne (`bank_linking_disabled`); účet se přidá podle IBAN a nahrávají se výpisy | po výběru poskytovatele (OQ-21)                                  |

## 6. Zkouška na syntetických datech

Žádná skutečná data: jména jsou vymyšlená, e-maily končí na `example.test`, účet je dokumentační.

    terractl leases synth --count 60 --cutover <první den měsíce> > synt-najmy.csv
    terractl leases import --org "<zkušební organizace>" --csv /dev/stdin --dry-run < synt-najmy.csv
    terractl leases import --org "<zkušební organizace>" --csv /dev/stdin < synt-najmy.csv
    terractl bank synth --org "<zkušební organizace>" --encoding windows-1250 > synt-vypis.csv
    terractl bank import --org "<zkušební organizace>" --account CZ6508000000192000145399 --csv /dev/stdin < synt-vypis.csv

`bank synth` napíše výpis k předpisům běžného měsíce a střídá způsoby placení: správně (4 z 10
nájmů), bez specifického symbolu, špatný variabilní symbol, částečná platba, bez variabilního
symbolu, nezaplaceno, přeplatek; k tomu dvě odchozí platby.

Totéž běží v testech při každém PR: `TestPilotRehearsal` (mock banka), `TestPilotRehearsalCLI`
(příkazy operátora pod běhovou rolí) a `TestSynthStatementThroughImport` (výpis ze souboru).

Zkouška na QA 18. 12. 2026 (60 nájmů, 84 nájemníků, převzetí k 1. 12.; zátěž stroje 5 až 9):

| Krok                             | Výsledek                                                | Čas  |
| -------------------------------- | ------------------------------------------------------- | ---- |
| `leases import --dry-run`        | 60 nájmů v pořádku, nic zapsáno                         | 22 s |
| `leases import`                  | 60 nájmů, 60 předpisů za prosinec, 11 počátečních dluhů | 14 s |
| `bank import --dry-run`          | 74 pohybů, stejný rozpad jako naostro                   | 3 s  |
| `bank import`                    | 72 příchozích: 30 spárováno, 33 návrhů, 9 nespárováno   | 2 s  |
| `bank import` (týž soubor znovu) | 74 duplicit, nic nového                                 | 1 s  |

Samo se spárovalo 30 ze 72 příchozích plateb (42 %): všechny platby se správným variabilním symbolem
a částkou (24) a všechny bez specifického symbolu (6), žádná chybně. 33 plateb (46 %) čeká jako návrh
na potvrzení: 24 se správným symbolem a jinou částkou (částečné platby a přeplatky), 9 podle částky
a data bez použitelného symbolu. 9 plateb (12 %) zůstalo nespárovaných. Syntetický výpis je záměrně
horší než skutečný: správně platí jen polovina nájmů a nájmy s více nájemníky vycházejí na
problémové způsoby placení.

Po importu se spouští životní cyklus každého nájmu (upomínky, prodlužování předpisů). Na QA se 60
startů naráz nevešlo do časového limitu: 42 z nich potřebovalo víc pokusů (až pět) a poslední doběhl
8 minut po importu. Nic se neztratí, jen s kontrolou upomínek počkej, až bude fronta prázdná.

Upomínky a rent roll na QA zkouška neověřila: první upomínka syntetických nájmů vychází až na další
dny a rent roll chce přihlášeného člena organizace. Obojí kryjí testy výše.

**Úklid po zkoušce.** Syntetické nájmy smaže jeden příkaz, i ty zrušené a ty se spárovanou platbou,
a s nimi účet pro výpisy s dokumentačním IBAN a jeho pohyby:

    terractl leases purge-synth --org <id organizace> --dry-run
    terractl leases purge-synth --org <id organizace>

Pozná je podle účtu a jména příjemce z generátoru (`leases synth` bez `--payee-iban` a
`--payee-name`). Jiných nájmů se nedotkne. Nesmaže nic a řekne proč, když má některý syntetický
nájem nájemníka s účtem, pozvánkou nebo adresou mimo `example.test`, nahraný dokument, nebo když je
pohyb toho účtu spárovaný na jiný nájem. Do té doby upomínky syntetických nájmů chodí členům
organizace (nájemníkům bez účtu nikdy): první týden po splatnosti nezaplaceného předpisu. V auditu
zůstane jeden záznam organizace; smazané nájmy už historii nemají.

## 7. Když se něco pokazí

- **Spark nebo brána modelu neběží**: pilotní cesta model nevolá (`TestLLMOutage`). Import,
  předpisy, párování, upomínky a exporty běží dál; shrnutí portfolia se napíše z pravidel.
- **ClamAV neběží**: nahrání skenu smlouvy nebo přílohy skončí chybou; ostatní funguje.
  `scripts/joda.sh compose prod ps clamav`, `logs clamav`.
- **Temporal neběží**: upomínky a prodlužování předpisů čekají a po startu se doženou. Jeho stav
  je v databázích `temporal` a `temporal_visibility`; při obnově ze zálohy obnov všechny tři
  databáze ze stejného běhu (`infra/nas/README.md` „Backups“).
- **Výpadek, ztráta dat, únik**: `incident.md`, `restore.md`.

## 8. Známá omezení

- Přeplatek nad výši předpisu se po potvrzení nikam nepřipíše a není vidět.
- Platba zaúčtovaná před `cutover_on` se může spárovat sama na první sledovaný měsíc: první výpis
  po importu nahraj až od dne převzetí.
- Import operátorem (`terractl`) nemá v auditu jméno uživatele, jen zdroj `terractl`.
- Import nanečisto ukáže u nájmu bez vlastního variabilního symbolu číslo, které ostrý import
  nepřidělí (nanečisto spotřebuje čísla z řady). Nájemníkům sděl až symbol z ostrého importu.
- Upomínka, jejíž den už minul o víc než 12 hodin, se neposílá. Nájem převzatý po splatnosti
  běžícího měsíce tak za ten měsíc upomínku nedostane; dluh je vidět v rent rollu.
- Sken smlouvy nejde smazat, jen nahradit novějším.
- Účet propojený dřív přes zkušební banku (`BANK_PROVIDER=mock`) zůstane po přepnutí na `off` v seznamu
  na stránce Banka; nesynchronizuje se a nejde smazat. Výpisy nahrávej k účtu přidanému podle IBAN.
- Mobilní aplikace: obrazovka portfolia s vypnutým skóre není vyzkoušená.
